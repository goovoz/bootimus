package isofile

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestInArchive(t *testing.T) {
	for _, length := range []int{0, 1, 4, 2048, 5001} {
		content := []byte(strings.Repeat("iso", length/3+1))[:length]
		reader, err := InArchive(bytes.NewReader(content), int64(length), "proxmox.iso")
		if err != nil {
			t.Fatal(err)
		}
		archive, err := io.ReadAll(reader)
		if err != nil || int64(len(archive)) != reader.Size() || len(archive)%archiveBlock != 0 {
			t.Fatalf("%d bytes of %d: %v", len(archive), reader.Size(), err)
		}
		for offset := range len(archive) {
			part := make([]byte, min(700, len(archive)-offset))
			if n, err := reader.ReadAt(part, int64(offset)); n != len(part) || !bytes.Equal(part, archive[offset:offset+n]) {
				t.Fatalf("read at %d: %d, %v", offset, n, err)
			}
		}
		tool, err := exec.LookPath("cpio")
		if err != nil {
			t.Skip("cpio is not installed")
		}
		dir := t.TempDir()
		command := exec.Command(tool, "-i", "--quiet")
		command.Dir, command.Stdin = dir, bytes.NewReader(archive)
		if out, err := command.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		if got, err := os.ReadFile(filepath.Join(dir, "proxmox.iso")); err != nil || !bytes.Equal(got, content) {
			t.Fatalf("unpacked %d bytes, %v", len(got), err)
		}
	}
	if _, err := InArchive(bytes.NewReader(nil), 1<<32, "proxmox.iso"); err == nil {
		t.Fatal("accepted a file that is too large")
	}
}
