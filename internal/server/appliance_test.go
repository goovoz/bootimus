package server

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"bootimus/internal/models"
	"bootimus/internal/unattended"
)

const (
	proxmoxImage = "proxmox-ve.iso"
	nasImage     = "TrueNAS 25.iso"
)

func newApplianceEnv(t *testing.T) *orderEnv {
	t.Helper()
	env := newOrderEnv(t)
	env.server.config.ISODir, env.server.activeSessions = t.TempDir(), &ActiveSessions{sessions: make(map[string]*ActiveSession)}
	for _, image := range []*models.Image{
		{Name: "Proxmox", Filename: proxmoxImage, Enabled: true, Public: true, BootMethod: "kernel", Extracted: true, Distro: "proxmox", KernelPath: "vmlinuz", InitrdPath: "initrd", BootParams: "initrd=initrd rw quiet "},
		{Name: "TrueNAS", Filename: nasImage, Enabled: true, Public: true, BootMethod: "kernel", Extracted: true, Distro: "truenas-scale", BootParams: "initrd=initrd boot=live "},
	} {
		if err := env.store.CreateImage(image); err != nil {
			t.Fatal(err)
		}
	}
	return env
}

func (e *orderEnv) iso(query string) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	e.server.handleISO(recorder, httptest.NewRequest(http.MethodGet, "/isos/"+proxmoxImage+query, nil))
	return recorder
}

func line(script, start string) string {
	for _, text := range strings.Split(script, "\n") {
		if strings.HasPrefix(text, start) {
			return text
		}
	}
	return ""
}

func TestProxmoxInstallBoot(t *testing.T) {
	tool, err := exec.LookPath("xorriso")
	if err != nil {
		t.Skip("xorriso is not installed")
	}
	env := newApplianceEnv(t)
	files := t.TempDir()
	dir := env.server.config.ISODir
	if err := os.Mkdir(filepath.Join(dir, "proxmox-ve"), 0o755); err != nil {
		t.Fatal(err)
	}
	for path, content := range map[string]string{filepath.Join(files, "auto-installer-capable"): "", filepath.Join(dir, "proxmox-ve", "initrd"): "the initrd"} {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if out, err := exec.Command(tool, "-as", "mkisofs", "-R", "-o", filepath.Join(dir, proxmoxImage), files).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	original, _ := os.ReadFile(filepath.Join(dir, proxmoxImage))

	if script := env.boot(); !strings.Contains(script, proxmoxImage+"?mac="+orderMAC+"&installer=1 ||") || strings.Contains(script, unattended.ProxmoxStartParam) {
		t.Errorf("an ordinary boot must start the normal installer:\n%s", script)
	}
	body := setupBody()
	body["disk_choice"] = "first"
	profile := env.create("", map[string]any{"name": "pve", "image_filename": proxmoxImage, "setup": body})
	env.order(map[string]any{"clients": []string{orderMAC}, "profile_id": profile})
	script := env.boot()
	if kernel := line(script, "kernel "); !strings.Contains(kernel, " "+unattended.ProxmoxStartParam+" ") || strings.Contains(kernel, "rootfstype") {
		t.Errorf("kernel line = %s", kernel)
	}
	if initrd := line(script, "initrd "); !strings.Contains(initrd, "&installer=1&answer=1 ") {
		t.Errorf("initrd line = %s", initrd)
	}

	if got := env.iso("").Body.Bytes(); !bytes.Equal(got, original) {
		t.Error("the plain ISO address must serve the file as it is")
	}
	normal := env.iso("?installer=1").Body.Bytes()
	if !bytes.HasPrefix(normal, []byte("070701")) || !bytes.HasSuffix(normal, []byte("the initrd")) || !bytes.Contains(normal, original) {
		t.Error("the installer file must hold the unchanged ISO and the initrd")
	}
	response := env.iso("?installer=1&answer=1&mac=" + orderMAC).Result()
	answered, err := io.ReadAll(response.Body)
	if err != nil || response.ContentLength != int64(len(answered)) || !bytes.Contains(answered, []byte(`url = "http://10.0.0.1:8080/autoinstall/`+proxmoxImage+`?mac=`)) {
		t.Errorf("the ISO does not point at its answers (%d bytes, %v)", len(answered), err)
	}

	if err := os.WriteFile(filepath.Join(dir, proxmoxImage), []byte("not an ISO"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code := env.iso("?installer=1&answer=1&mac=" + orderMAC).Code; code != http.StatusConflict {
		t.Errorf("a broken ISO = %d", code)
	}
}

func TestTrueNASInstallBoot(t *testing.T) {
	env := newApplianceEnv(t)
	profile := env.create("", map[string]any{"name": "nas", "image_filename": nasImage, "setup": map[string]any{"system": "truenas", "accounts": []map[string]any{{"password": "secret-1"}}}})
	env.order(map[string]any{"clients": []string{orderMAC}, "profile_id": profile})
	kernel := line(env.boot(), "kernel ")
	if want := `systemd.run="/bin/sh -c 'curl `; !strings.Contains(kernel, want) || !strings.Contains(kernel, "/autoinstall/TrueNAS%%2025.iso?mac="+orderMAC+`|sh'"`) || !strings.Contains(kernel, "boot=live") {
		t.Errorf("kernel line = %s", kernel)
	}
	recorder := httptest.NewRecorder()
	env.server.handleAutoInstallScript(recorder, httptest.NewRequest(http.MethodGet, "/autoinstall/TrueNAS%2025.iso?mac="+orderMAC, nil))
	if body := recorder.Body.String(); recorder.Code != http.StatusOK || !strings.Contains(body, `"password":"secret-1"`) {
		t.Errorf("answer = %d\n%s", recorder.Code, body)
	}
}
