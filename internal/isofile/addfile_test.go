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

func buildISO(t *testing.T, files map[string]string) []byte {
	t.Helper()
	tool, err := exec.LookPath("xorriso")
	if err != nil {
		t.Skip("xorriso is not installed")
	}
	dir := t.TempDir()
	tree := filepath.Join(dir, "tree")
	for name, content := range files {
		path := filepath.Join(tree, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	image := filepath.Join(dir, "image.iso")
	if out, err := exec.Command(tool, "-as", "mkisofs", "-quiet", "-R", "-o", image, tree).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	content, err := os.ReadFile(image)
	if err != nil {
		t.Fatal(err)
	}
	return content
}

func listISO(t *testing.T, content []byte) map[string]string {
	t.Helper()
	dir := t.TempDir()
	image, out := filepath.Join(dir, "image.iso"), filepath.Join(dir, "out")
	if err := os.WriteFile(image, content, 0o644); err != nil {
		t.Fatal(err)
	}
	if output, err := exec.Command("xorriso", "-indev", image, "-osirrox", "on", "-extract", "/", out).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, output)
	}
	files := map[string]string{}
	filepath.WalkDir(out, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			t.Fatal(err)
		}
		if !entry.IsDir() {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			files[strings.TrimPrefix(path, out+"/")] = string(data)
		}
		return nil
	})
	return files
}

func TestWithRootFileAddsAndReplacesAFile(t *testing.T) {
	files := map[string]string{"auto-installer-capable": "", ".cd-info": "RELEASE='9.3'\n", "boot/linux26": strings.Repeat("kernel", 900)}
	for i := range 60 {
		files["package-with-a-long-name-"+strings.Repeat("x", i)] = strings.Repeat("y", i*70)
	}
	for _, existing := range []string{"", "mode = \"iso\"\n"} {
		if existing != "" {
			files["auto-installer-mode.toml"] = existing
		}
		original := buildISO(t, files)
		before := bytes.Clone(original)
		const added = "mode = \"http\"\n"
		reader, err := WithRootFile(bytes.NewReader(original), int64(len(original)), "auto-installer-mode.toml", []byte(added))
		if err != nil {
			t.Fatal(err)
		}
		combined, err := io.ReadAll(reader)
		if err != nil {
			t.Fatal(err)
		}
		if int64(len(combined)) != reader.Size() {
			t.Fatalf("read %d bytes of %d", len(combined), reader.Size())
		}
		if !bytes.Equal(original, before) {
			t.Fatal("the original ISO changed")
		}
		got := listISO(t, combined)
		for name, content := range files {
			if name != "auto-installer-mode.toml" && got[name] != content {
				t.Fatalf("%s changed", name)
			}
		}
		if got["auto-installer-mode.toml"] != added {
			t.Fatalf("added file is %q", got["auto-installer-mode.toml"])
		}
		small := make([]byte, 0, len(combined))
		for offset := int64(0); offset < reader.Size(); offset += 999 {
			part := make([]byte, min(999, reader.Size()-offset))
			if _, err := reader.ReadAt(part, offset); err != nil && err != io.EOF {
				t.Fatal(err)
			}
			small = append(small, part...)
		}
		if !bytes.Equal(small, combined) {
			t.Fatal("reading in parts gives different content")
		}
	}
}

func TestWithRootFileRefusesOtherFiles(t *testing.T) {
	for _, content := range [][]byte{nil, make([]byte, 100), make([]byte, 64*sectorSize)} {
		if _, err := WithRootFile(bytes.NewReader(content), int64(len(content)), "a.toml", []byte("x")); err == nil {
			t.Fatalf("accepted %d bytes that are not an ISO", len(content))
		}
	}
	iso := buildISO(t, map[string]string{"a": "b"})
	for _, name := range []string{"", "a/b", strings.Repeat("n", 101)} {
		if _, err := WithRootFile(bytes.NewReader(iso), int64(len(iso)), name, []byte("x")); err == nil {
			t.Fatalf("accepted the name %q", name)
		}
	}
}
