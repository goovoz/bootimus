package admin

import (
	"testing"

	"bootimus/internal/models"
)

// [bootimus-fork L1] fork-patch: download-proxy
// The settings API must never echo a stored proxy password back to the browser.
func TestMaskProxyConfigHidesPassword(t *testing.T) {
	cfg := &models.ProxyConfig{Address: "127.0.0.1:7890", Username: "alice", Password: "hunter2"}
	masked := maskProxyConfig(cfg)
	if masked.Password != proxyPasswordMask || masked.Address != cfg.Address || masked.Username != cfg.Username {
		t.Fatalf("masked config = %+v", masked)
	}
	if cfg.Password != "hunter2" {
		t.Fatal("masking mutated the caller's config")
	}
	if maskProxyConfig(nil) != nil {
		t.Fatal("nil config should stay nil")
	}
	empty := maskProxyConfig(&models.ProxyConfig{})
	if empty.Password != "" {
		t.Fatal("an empty password must stay empty, not become a mask")
	}
}
