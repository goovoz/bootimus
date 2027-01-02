package isofile

import (
	"bytes"
	"errors"
	"fmt"
	"io"
)

const (
	archiveBlock   = 512
	maxArchiveFile = 1<<32 - 1
)

func InArchive(source io.ReaderAt, size int64, name string) (*io.SectionReader, error) {
	if size > maxArchiveFile {
		return nil, errors.New("files of 4 GB or more do not fit in a boot archive")
	}
	head := archiveHeader(name, regularFile, size)
	end := append(make([]byte, roundUp(size, 4)-size), archiveHeader("TRAILER!!!", 0, 0)...)
	total := int64(len(head)) + size + int64(len(end))
	end = append(end, make([]byte, roundUp(total, archiveBlock)-total)...)
	return Join(
		io.NewSectionReader(bytes.NewReader(head), 0, int64(len(head))),
		io.NewSectionReader(source, 0, size),
		io.NewSectionReader(bytes.NewReader(end), 0, int64(len(end))),
	), nil
}

func Join(parts ...*io.SectionReader) *io.SectionReader {
	size := int64(0)
	for _, part := range parts {
		size += part.Size()
	}
	return io.NewSectionReader(&joined{parts: parts}, 0, size)
}

func archiveHeader(name string, mode, size int64) []byte {
	header := fmt.Sprintf("070701%08X%08X%08X%08X%08X%08X%08X%08X%08X%08X%08X%08X%08X%s\x00", 0, mode, 0, 0, 1, 0, size, 0, 0, 0, 0, len(name)+1, 0, name)
	return append([]byte(header), make([]byte, roundUp(int64(len(header)), 4)-int64(len(header)))...)
}

func roundUp(value, to int64) int64 {
	return (value + to - 1) / to * to
}

type joined struct {
	parts []*io.SectionReader
}

func (j *joined) ReadAt(p []byte, offset int64) (int, error) {
	read := 0
	for _, part := range j.parts {
		if offset >= part.Size() {
			offset -= part.Size()
			continue
		}
		wanted := min(int64(len(p)-read), part.Size()-offset)
		n, err := part.ReadAt(p[read:read+int(wanted)], offset)
		read += n
		if int64(n) < wanted {
			return read, err
		}
		if read == len(p) {
			return read, nil
		}
		offset = 0
	}
	return read, io.EOF
}
