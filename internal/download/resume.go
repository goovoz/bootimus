package download

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// [bootimus-fork L1] fork-patch: download-resume
// ResumeRetention is how long an idle partial download is kept for a retry.
const ResumeRetention = 7 * 24 * time.Hour

// ResumeFile is the stable work file for one destination. Unlike WorkFile it
// does not change between attempts, which is what makes a retry resumable.
func ResumeFile(destination string) string { return destination + ".part" }

func isResumeWorkFile(path string) bool {
	base := strings.ToLower(filepath.Base(path))
	return strings.HasSuffix(base, ".iso.part") || strings.HasSuffix(base, ".efi.part")
}

func isResumeMetaName(name string) bool {
	base := strings.ToLower(name)
	return strings.HasSuffix(base, ".iso.part.json") || strings.HasSuffix(base, ".efi.part.json")
}

func resumeMetaPath(workPath string) string { return workPath + ".json" }

// resumeMeta remembers enough about the origin entity to make a resume safe:
// if the file behind the URL changed, If-Range turns the response into a plain
// 200 and the download restarts instead of splicing two versions together.
type resumeMeta struct {
	URL          string    `json:"url"`
	ETag         string    `json:"etag,omitempty"`
	LastModified string    `json:"last_modified,omitempty"`
	Total        int64     `json:"total,omitempty"`
	Updated      time.Time `json:"updated"`
}

func readResumeMeta(workPath string) *resumeMeta {
	data, err := os.ReadFile(resumeMetaPath(workPath))
	if err != nil {
		return nil
	}
	var m resumeMeta
	if err := json.Unmarshal(data, &m); err != nil || strings.TrimSpace(m.URL) == "" {
		return nil
	}
	return &m
}

func writeResumeMeta(workPath string, m *resumeMeta) {
	data, err := json.Marshal(m)
	if err != nil {
		return
	}
	if err := os.WriteFile(resumeMetaPath(workPath), data, 0o600); err != nil {
		log.Printf("Failed to persist resume metadata for %s: %v", filepath.Base(workPath), err)
	}
}

// RemoveResumeMeta removes the sidecar once the partial has been committed.
func RemoveResumeMeta(workPath string) {
	if !isResumeWorkFile(workPath) {
		return
	}
	if err := os.Remove(resumeMetaPath(workPath)); err != nil && !os.IsNotExist(err) {
		log.Printf("Failed to remove resume metadata for %s: %v", filepath.Base(workPath), err)
	}
}

// DiscardResume removes a partial that is known to be unusable (for example a
// checksum mismatch) together with its metadata.
func DiscardResume(workPath string) {
	if !isResumeWorkFile(workPath) {
		return
	}
	if err := os.Remove(workPath); err != nil && !os.IsNotExist(err) {
		log.Printf("Failed to remove unfinished download %s: %v", workPath, err)
	}
	RemoveResumeMeta(workPath)
}

// RemoveStaleResumes drops leftover partial downloads that nothing is writing to
// any more. Recent ones are kept on purpose: they are what the next retry resumes from.
func RemoveStaleResumes(dir string, maxAge time.Duration) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	removed := 0
	for _, entry := range entries {
		if entry.IsDir() || !isResumeWorkFile(entry.Name()) {
			continue
		}
		info, infoErr := entry.Info()
		if infoErr != nil {
			continue
		}
		if time.Since(info.ModTime()) < maxAge {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		if err := os.Remove(path); err != nil {
			log.Printf("Failed to remove stale partial %s: %v", entry.Name(), err)
			continue
		}
		os.Remove(resumeMetaPath(path))
		removed++
		log.Printf("Removed stale partial download %s (%d bytes)", entry.Name(), info.Size())
	}
	// Metadata whose data file is already gone.
	for _, entry := range entries {
		if entry.IsDir() || !isResumeMetaName(entry.Name()) {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		if _, statErr := os.Stat(strings.TrimSuffix(path, ".json")); os.IsNotExist(statErr) {
			os.Remove(path)
		}
	}
	if removed > 0 {
		log.Printf("Cleaned up %d stale partial download(s) in %s", removed, dir)
	}
}

// parseContentRange understands "bytes 100-199/1000" as well as the "bytes */1000"
// form a 416 carries.
func parseContentRange(value string) (start, end, total int64, ok bool) {
	value = strings.TrimSpace(value)
	if len(value) < 7 || !strings.EqualFold(value[:6], "bytes ") {
		return 0, 0, 0, false
	}
	value = strings.TrimSpace(value[6:])
	slash := strings.Index(value, "/")
	if slash < 0 {
		return 0, 0, 0, false
	}
	span, totalStr := strings.TrimSpace(value[:slash]), strings.TrimSpace(value[slash+1:])
	if totalStr != "*" {
		n, err := strconv.ParseInt(totalStr, 10, 64)
		if err != nil || n < 0 {
			return 0, 0, 0, false
		}
		total = n
	}
	if span == "*" {
		return 0, 0, total, true
	}
	dash := strings.Index(span, "-")
	if dash < 0 {
		return 0, 0, 0, false
	}
	s, err1 := strconv.ParseInt(strings.TrimSpace(span[:dash]), 10, 64)
	e, err2 := strconv.ParseInt(strings.TrimSpace(span[dash+1:]), 10, 64)
	if err1 != nil || err2 != nil || s < 0 || e < s || (total > 0 && e >= total) {
		return 0, 0, 0, false
	}
	return s, e, total, true
}

// toResumeFile downloads address into a stable partial at path. Existing bytes
// are continued with Range/If-Range and always re-hashed, so the checksum still
// covers the whole file rather than only the bytes transferred in this attempt.
// Bytes already written stay on disk when the transfer fails; the caller either
// retries later or calls DiscardResume when the content is known to be unusable.
func toResumeFile(ctx context.Context, address, path string, options Options, stall time.Duration, watchdog *time.Timer) (result Result, err error) {
	meta := readResumeMeta(path)
	var offset int64
	if info, statErr := os.Stat(path); statErr == nil && info.Mode().IsRegular() {
		offset = info.Size()
	}
	if meta == nil || meta.URL != address {
		if offset > 0 {
			if meta != nil {
				log.Printf("Discarding partial %s: it was started from a different URL", filepath.Base(path))
			} else {
				log.Printf("Discarding partial %s: no resume metadata", filepath.Base(path))
			}
		}
		DiscardResume(path)
		offset = 0
		meta = &resumeMeta{URL: address}
	}
	total := int64(-1)
	if offset > 0 {
		if meta.Total > 0 {
			total = meta.Total
		}
		log.Printf("Resuming %s at byte %d (%d known total)", filepath.Base(path), offset, meta.Total)
	}

	var response *http.Response
	alreadyComplete := false
	for attempt := 0; attempt < 2; attempt++ {
		request, reqErr := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
		if reqErr != nil {
			return result, reqErr
		}
		if options.UserAgent != "" {
			request.Header.Set("User-Agent", options.UserAgent)
		}
		if offset > 0 {
			request.Header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
			// If-Range makes the mirror answer 200 instead of 206 when the file
			// it serves has changed since our partial was written.
			if meta.ETag != "" {
				request.Header.Set("If-Range", meta.ETag)
			} else if meta.LastModified != "" {
				request.Header.Set("If-Range", meta.LastModified)
			}
		}
		transport := http.DefaultTransport.(*http.Transport).Clone()
		transport.DisableCompression = true
		if options.Proxy != nil {
			transport.Proxy = http.ProxyURL(options.Proxy)
		}
		response, err = (&http.Client{Transport: transport}).Do(request)
		if err != nil {
			transport.CloseIdleConnections()
			return result, err
		}
		transport.CloseIdleConnections()
		switch response.StatusCode {
		case http.StatusOK:
			if offset > 0 {
				log.Printf("Source ignored the resume request for %s (HTTP 200); starting over", filepath.Base(path))
			}
			offset = 0
			total = response.ContentLength
		case http.StatusPartialContent:
			start, end, rangeTotal, ok := parseContentRange(response.Header.Get("Content-Range"))
			if !ok || start != offset {
				response.Body.Close()
				log.Printf("Unusable resume response for %s (%q); starting over", filepath.Base(path), response.Header.Get("Content-Range"))
				offset = 0
				total = -1
				response = nil
				continue
			}
			if rangeTotal > 0 {
				total = rangeTotal
			} else if response.ContentLength >= 0 {
				total = offset + response.ContentLength
			}
			_ = end
		case http.StatusRequestedRangeNotSatisfiable:
			_, _, rangeTotal, ok := parseContentRange(response.Header.Get("Content-Range"))
			if ok && rangeTotal > 0 && offset == rangeTotal {
				log.Printf("Partial %s already holds the whole file (%d bytes)", filepath.Base(path), rangeTotal)
				alreadyComplete, total = true, rangeTotal
			} else {
				response.Body.Close()
				log.Printf("Source rejected the resume range for %s (%q); starting over", filepath.Base(path), response.Header.Get("Content-Range"))
				offset = 0
				total = -1
				response = nil
				continue
			}
		default:
			code, status := response.StatusCode, http.StatusText(response.StatusCode)
			response.Body.Close()
			return result, &StatusError{Code: code, Status: status}
		}
		break
	}
	if response == nil {
		return result, fmt.Errorf("the server did not accept a fresh download request")
	}
	defer response.Body.Close()
	if alreadyComplete {
		watchdog.Stop()
		file, openErr := os.Open(path)
		if openErr != nil {
			return result, openErr
		}
		defer file.Close()
		hasher := sha256.New()
		copied, copyErr := io.CopyN(hasher, file, offset)
		if copyErr != nil || copied != offset {
			return result, fmt.Errorf("cannot hash existing partial: %v", copyErr)
		}
		result.Bytes = offset
		result.SHA256 = hex.EncodeToString(hasher.Sum(nil))
		if options.Progress != nil {
			options.Progress(result.Bytes, total)
		}
		return result, nil
	}
	if total > 0 {
		needed := total - offset
		if needed < 0 {
			needed = total
		}
		if err := checkSpace(filepath.Dir(path), needed); err != nil {
			return result, err
		}
	}
	meta.URL = address
	if offset > 0 {
		if v := response.Header.Get("ETag"); v != "" {
			meta.ETag = v
		}
		if v := response.Header.Get("Last-Modified"); v != "" {
			meta.LastModified = v
		}
	} else {
		meta.ETag = response.Header.Get("ETag")
		meta.LastModified = response.Header.Get("Last-Modified")
	}
	meta.Total = total
	if meta.Total < 0 {
		meta.Total = 0
	}
	meta.Updated = time.Now()
	writeResumeMeta(path, meta)

	hasher := sha256.New()
	if offset > 0 {
		existing, openErr := os.Open(path)
		if openErr != nil {
			return result, openErr
		}
		copied, copyErr := io.CopyN(hasher, existing, offset)
		existing.Close()
		if copyErr != nil || copied != offset {
			return result, fmt.Errorf("cannot hash existing partial: %v", copyErr)
		}
	}
	flags := os.O_WRONLY | os.O_CREATE
	if offset == 0 {
		flags |= os.O_TRUNC
	}
	file, err := os.OpenFile(path, flags, 0o644)
	if err != nil {
		return result, err
	}
	defer file.Close()
	if offset > 0 {
		if _, err := file.Seek(offset, io.SeekStart); err != nil {
			return result, err
		}
	}
	result.Bytes = offset
	buffer := make([]byte, 128*1024)
	report := func() {
		if options.Progress != nil {
			options.Progress(result.Bytes, total)
		}
	}
	report()
	for {
		n, readErr := response.Body.Read(buffer)
		if n > 0 {
			watchdog.Reset(stall)
			if _, err := file.Write(buffer[:n]); err != nil {
				return result, writeError(err)
			}
			hasher.Write(buffer[:n])
			result.Bytes += int64(n)
			report()
		}
		if readErr == io.EOF {
			break
		}
		if readErr == io.ErrUnexpectedEOF {
			return result, incomplete(result.Bytes, total)
		}
		if readErr != nil {
			return result, readErr
		}
	}
	watchdog.Stop()
	if total >= 0 && result.Bytes != total {
		return result, incomplete(result.Bytes, total)
	}
	if err := file.Sync(); err != nil {
		return result, writeError(err)
	}
	if err := file.Close(); err != nil {
		return result, writeError(err)
	}
	result.SHA256 = hex.EncodeToString(hasher.Sum(nil))
	return result, nil
}
