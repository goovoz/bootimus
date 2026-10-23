package download

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestParseContentRange(t *testing.T) {
	cases := []struct {
		value             string
		start, end, total int64
		ok                bool
	}{
		{value: "bytes 100-199/1000", start: 100, end: 199, total: 1000, ok: true},
		{value: "bytes 0-0/1", start: 0, end: 0, total: 1, ok: true},
		{value: "bytes */1000", total: 1000, ok: true},
		{value: "bytes 100-199/*", start: 100, end: 199, ok: true},
		{value: "", ok: false},
		{value: "items 1-2/3", ok: false},
		{value: "bytes 100/1000", ok: false},
		{value: "bytes 1-2/abc", ok: false},
		{value: "bytes 5-2/10", ok: false},
	}
	for _, c := range cases {
		start, end, total, ok := parseContentRange(c.value)
		if ok != c.ok {
			t.Errorf("parseContentRange(%q) ok = %v, want %v", c.value, ok, c.ok)
			continue
		}
		if ok && (start != c.start || end != c.end || total != c.total) {
			t.Errorf("parseContentRange(%q) = %d,%d,%d; want %d,%d,%d", c.value, start, end, total, c.start, c.end, c.total)
		}
	}
}

func resumeServer(t *testing.T, payload []byte, onRequest func(*http.Request)) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("ETag", `"v1"`)
		if onRequest != nil {
			onRequest(r)
		}
		http.ServeContent(w, r, "test.iso", time.Unix(1700000000, 0), bytes.NewReader(payload))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func seedPartial(t *testing.T, work string, prefix []byte, url, etag string, total int64) {
	t.Helper()
	if err := os.WriteFile(work, prefix, 0o644); err != nil {
		t.Fatal(err)
	}
	writeResumeMeta(work, &resumeMeta{URL: url, ETag: etag, Total: total, Updated: time.Now()})
}

func sha(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func TestToResumeFileFreshDownload(t *testing.T) {
	payload := bytes.Repeat([]byte("a"), 200*1024)
	srv := resumeServer(t, payload, nil)
	dir := t.TempDir()
	dest := filepath.Join(dir, "plain.iso")
	work := ResumeFile(dest)
	result, err := ToFile(t.Context(), srv.URL+"/plain.iso", work, Options{Resume: true})
	if err != nil {
		t.Fatal(err)
	}
	if result.Bytes != int64(len(payload)) || result.SHA256 != sha(payload) {
		t.Fatalf("result = %+v", result)
	}
	if got, _ := os.ReadFile(work); !bytes.Equal(got, payload) {
		t.Fatalf("partial holds %d bytes, want %d", len(got), len(payload))
	}
	if err := Commit(work, dest); err != nil {
		t.Fatal(err)
	}
	RemoveResumeMeta(work)
	for _, p := range []string{work, work + ".json"} {
		if _, err := os.Lstat(p); !os.IsNotExist(err) {
			t.Errorf("%s left behind", filepath.Base(p))
		}
	}
	if got, _ := os.ReadFile(dest); !bytes.Equal(got, payload) {
		t.Fatalf("committed file has %d bytes, want %d", len(got), len(payload))
	}
}

func TestToResumeFileContinuesRangeAndHashesWholeFile(t *testing.T) {
	payload := bytes.Repeat([]byte("b"), 300*1024)
	var seenRange, seenIfRange string
	var status int
	srv := resumeServer(t, payload, func(r *http.Request) {
		seenRange, seenIfRange = r.Header.Get("Range"), r.Header.Get("If-Range")
	})
	// Observe the status the origin would return for this conditional request.
	probe, _ := http.NewRequest(http.MethodGet, srv.URL+"/resume.iso", nil)
	probe.Header.Set("Range", "bytes=122880-")
	probe.Header.Set("If-Range", "\"v1\"")
	rec := httptest.NewRecorder()
	srv.Config.Handler.ServeHTTP(rec, probe)
	status = rec.Code
	if status != http.StatusPartialContent {
		t.Fatalf("test origin status = %d, want 206", status)
	}
	var progressDone int64
	dir := t.TempDir()
	dest := filepath.Join(dir, "resume.iso")
	work := ResumeFile(dest)
	seedPartial(t, work, payload[:120*1024], srv.URL+"/resume.iso", "\"v1\"", int64(len(payload)))
	result, err := ToFile(t.Context(), srv.URL+"/resume.iso", work, Options{Resume: true, Progress: func(done, total int64) { progressDone = done }})
	if err != nil {
		t.Fatal(err)
	}
	if seenRange != "bytes=122880-" || seenIfRange != "\"v1\"" {
		t.Errorf("Range = %q If-Range = %q", seenRange, seenIfRange)
	}
	if result.Bytes != int64(len(payload)) || result.SHA256 != sha(payload) {
		t.Fatalf("result = %+v, want whole-file hash of %d bytes", result, len(payload))
	}
	if progressDone != int64(len(payload)) {
		t.Errorf("progress = %d, want %d", progressDone, len(payload))
	}
	if got, _ := os.ReadFile(work); !bytes.Equal(got, payload) {
		t.Fatalf("resumed file has %d bytes, want %d", len(got), len(payload))
	}
}

func TestToResumeFileRestartsWhenSourceIgnoresRange(t *testing.T) {
	payload := bytes.Repeat([]byte("c"), 100*1024)
	var sawRange bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawRange = r.Header.Get("Range") != ""
		w.WriteHeader(http.StatusOK)
		w.Write(payload)
	}))
	defer srv.Close()
	dir := t.TempDir()
	dest := filepath.Join(dir, "norange.iso")
	work := ResumeFile(dest)
	seedPartial(t, work, payload[:40*1024], srv.URL+"/norange.iso", "", int64(len(payload)))
	result, err := ToFile(t.Context(), srv.URL+"/norange.iso", work, Options{Resume: true})
	if err != nil {
		t.Fatal(err)
	}
	if !sawRange {
		t.Error("a partial should have produced a Range request first")
	}
	if got, _ := os.ReadFile(work); !bytes.Equal(got, payload) || result.Bytes != int64(len(payload)) || result.SHA256 != sha(payload) {
		t.Fatalf("file has %d bytes, result %+v (stale partial was not discarded)", len(got), result)
	}
}

func TestToResumeFileRestartsWhenEntityChanged(t *testing.T) {
	payload := bytes.Repeat([]byte("d"), 120*1024)
	var seenIfRange string
	srv := resumeServer(t, payload, func(r *http.Request) { seenIfRange = r.Header.Get("If-Range") })
	dir := t.TempDir()
	dest := filepath.Join(dir, "changed.iso")
	work := ResumeFile(dest)
	seedPartial(t, work, bytes.Repeat([]byte("x"), 50*1024), srv.URL+"/changed.iso", "\"old\"", int64(len(payload)))
	result, err := ToFile(t.Context(), srv.URL+"/changed.iso", work, Options{Resume: true})
	if err != nil {
		t.Fatal(err)
	}
	if seenIfRange != "\"old\"" {
		t.Errorf("If-Range = %q, want the stored validator", seenIfRange)
	}
	if got, _ := os.ReadFile(work); !bytes.Equal(got, payload) || result.SHA256 != sha(payload) {
		t.Fatalf("file has %d bytes (stale prefix kept?), result %+v", len(got), result)
	}
}

func TestToResumeFileDiscardsPartialFromOtherURL(t *testing.T) {
	payload := bytes.Repeat([]byte("e"), 90*1024)
	var sawRange bool
	srv := resumeServer(t, payload, func(r *http.Request) { sawRange = sawRange || r.Header.Get("Range") != "" })
	dir := t.TempDir()
	dest := filepath.Join(dir, "otherurl.iso")
	work := ResumeFile(dest)
	seedPartial(t, work, bytes.Repeat([]byte("z"), 30*1024), "https://elsewhere.invalid/otherurl.iso", "\"v1\"", 90*1024)
	result, err := ToFile(t.Context(), srv.URL+"/otherurl.iso", work, Options{Resume: true})
	if err != nil {
		t.Fatal(err)
	}
	if sawRange {
		t.Error("a partial from another URL must not be resumed")
	}
	if got, _ := os.ReadFile(work); !bytes.Equal(got, payload) || result.SHA256 != sha(payload) {
		t.Fatalf("file has %d bytes, result %+v", len(got), result)
	}
}

func TestToResumeFileFinishesCompletePartial(t *testing.T) {
	payload := bytes.Repeat([]byte("f"), 64*1024)
	var seenRange string
	srv := resumeServer(t, payload, func(r *http.Request) {
		seenRange = r.Header.Get("Range")
	})
	dir := t.TempDir()
	dest := filepath.Join(dir, "complete.iso")
	work := ResumeFile(dest)
	seedPartial(t, work, payload, srv.URL+"/complete.iso", "\"v1\"", int64(len(payload)))
	result, err := ToFile(t.Context(), srv.URL+"/complete.iso", work, Options{Resume: true})
	if err != nil {
		t.Fatal(err)
	}
	if seenRange != "bytes="+strconv.Itoa(len(payload))+"-" {
		t.Errorf("Range = %q", seenRange)
	}
	if result.Bytes != int64(len(payload)) || result.SHA256 != sha(payload) {
		t.Fatalf("result = %+v", result)
	}
	if got, _ := os.ReadFile(work); !bytes.Equal(got, payload) {
		t.Fatal("complete partial was modified")
	}
}

func TestToResumeFileKeepsPartialForNextAttempt(t *testing.T) {
	payload := bytes.Repeat([]byte("g"), 128*1024)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
		w.Write(payload[:32*1024])
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer srv.Close()
	dir := t.TempDir()
	dest := filepath.Join(dir, "stalled.iso")
	work := ResumeFile(dest)
	_, err := ToFile(t.Context(), srv.URL+"/stalled.iso", work, Options{Resume: true, StallTimeout: 100 * time.Millisecond})
	if !errors.Is(err, ErrStalled) {
		t.Fatalf("err = %v, want ErrStalled", err)
	}
	if info, statErr := os.Stat(work); statErr != nil || info.Size() != 32*1024 {
		t.Fatalf("partial after stall: %v, size %v", statErr, info)
	}
	if m := readResumeMeta(work); m == nil || m.URL != srv.URL+"/stalled.iso" || m.Total != int64(len(payload)) {
		t.Fatalf("resume metadata = %+v", m)
	}
	DiscardResume(work)
	for _, p := range []string{work, work + ".json"} {
		if _, statErr := os.Stat(p); !os.IsNotExist(statErr) {
			t.Errorf("%s survived DiscardResume", filepath.Base(p))
		}
	}
}

func TestToResumeFileStopsWhenCancelled(t *testing.T) {
	payload := bytes.Repeat([]byte("h"), 64*1024)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
		w.Write(payload[:1024])
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer srv.Close()
	dir := t.TempDir()
	work := ResumeFile(filepath.Join(dir, "cancel.iso"))
	progress := func(done, total int64) {
		if done >= 1024 {
			cancel()
		}
	}
	_, err := ToFile(ctx, srv.URL+"/cancel.iso", work, Options{Resume: true, Progress: progress})
	if err == nil {
		t.Fatal("cancelled download succeeded")
	}
	if _, statErr := os.Stat(work); statErr != nil {
		t.Fatalf("cancelled partial should be kept for resume: %v", statErr)
	}
}

func TestRemoveStaleResumes(t *testing.T) {
	dir := t.TempDir()
	stale := filepath.Join(dir, "stale.iso.part")
	if err := os.WriteFile(stale, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	writeResumeMeta(stale, &resumeMeta{URL: "https://example.com/stale.iso"})
	fresh := ResumeFile(filepath.Join(dir, "fresh.iso"))
	if err := os.WriteFile(fresh, []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	writeResumeMeta(fresh, &resumeMeta{URL: "https://example.com/fresh.iso"})
	unrelated := filepath.Join(dir, "notes.part")
	orphanMeta := filepath.Join(dir, "gone.iso.part.json")
	if err := os.WriteFile(unrelated, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(orphanMeta, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-30 * 24 * time.Hour)
	for _, p := range []string{stale, stale + ".json", unrelated} {
		if err := os.Chtimes(p, old, old); err != nil {
			t.Fatal(err)
		}
	}
	RemoveStaleResumes(dir, ResumeRetention)
	for _, p := range []string{stale, stale + ".json", orphanMeta} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Errorf("%s was not removed", filepath.Base(p))
		}
	}
	for _, p := range []string{fresh, fresh + ".json", unrelated} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("%s was removed: %v", filepath.Base(p), err)
		}
	}
}

func TestResumeMetaRoundTrip(t *testing.T) {
	work := ResumeFile(filepath.Join(t.TempDir(), "round.iso"))
	want := &resumeMeta{URL: "https://example.com/round.iso", ETag: "\"abc\"", LastModified: "yesterday", Total: 12345, Updated: time.Now().UTC().Truncate(time.Second)}
	writeResumeMeta(work, want)
	got := readResumeMeta(work)
	if got == nil || got.URL != want.URL || got.ETag != want.ETag || got.LastModified != want.LastModified || got.Total != want.Total {
		t.Fatalf("round trip mismatch: %+v", got)
	}
	raw, err := os.ReadFile(work + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil || payload["url"] != want.URL {
		t.Fatalf("unexpected metadata payload: %s (%v)", raw, err)
	}
	if strings.Contains(string(raw), "secret") {
		t.Fatal("unexpected credential in metadata")
	}
}
