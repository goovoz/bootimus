// [bootimus-fork L0] fork 自有的 handlers。
//
// 这里的函数上游没有。放在本文件是为了让 internal/admin/handlers.go 的 diff 只剩
// 「改上游函数的那几行」——之前 39 个 hunk 里大半是整段新增，上游一动就冲突。
// 同 package 内整块移动，语义不变；下载/代理相关函数已适配上游的 job queue 与
// internal/download 包，旧内存进度管理器不再搬进来。
package admin

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"bootimus/internal/autoinstall"
	"bootimus/internal/models"
)

// [bootimus-fork L1] fork-patch: iso-catalog-resolve
// 目录里带版本号的 ISO 文件名会随上游点版本变化（debian-13.5.0 → 13.7.0），
// 前端在下载前问一次：这个 URL 还在吗？不在就按目录里最新的同类文件改掉。
// 解析失败不报错，调用方按原 URL 继续（最多是下载时报 404）。
func (h *Handler) ResolveISOCatalogURL(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.sendJSON(w, http.StatusMethodNotAllowed, Response{Success: false, Error: "Method not allowed"})
		return
	}
	var req struct {
		URL string `json:"url"`
		// [bootimus-fork L1] fork-patch: iso-catalog-resolve
		// 解析请求要和随后的下载用同一条链路（含代理），否则直连不通的用户拿到的
		// 永远是「解析失败 → 原 URL → 404」。
		UseProxy bool `json:"use_proxy"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendJSON(w, http.StatusBadRequest, Response{Success: false, Error: "Invalid body"})
		return
	}
	raw := strings.TrimSpace(req.URL)
	if raw == "" {
		h.sendJSON(w, http.StatusBadRequest, Response{Success: false, Error: "URL is required"})
		return
	}
	resolved, changed, err := resolveLatestISOURL(h.resolveClient(req.UseProxy), raw)
	data := map[string]any{"url": resolved, "changed": changed}
	if err != nil {
		data["url"] = raw
		data["changed"] = false
		data["note"] = err.Error()
	}
	h.sendJSON(w, http.StatusOK, Response{Success: true, Data: data})
}

// [bootimus-fork L1] fork-patch: download-proxy
// normalizeProxyURL accepts "host:port" or a full proxy URL and attaches credentials.
func normalizeProxyURL(addr, user, pass string) (*url.URL, error) {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return nil, fmt.Errorf("proxy address is empty")
	}
	if !strings.Contains(addr, "://") {
		addr = "http://" + addr
	}
	u, err := url.Parse(addr)
	if err != nil {
		return nil, fmt.Errorf("invalid proxy address: %w", err)
	}
	if u.Host == "" {
		return nil, fmt.Errorf("invalid proxy address: missing host")
	}
	if user != "" {
		if pass != "" {
			u.User = url.UserPassword(user, pass)
		} else {
			u.User = url.User(user)
		}
	}
	return u, nil
}

// downloadProxy resolves the proxy to use for one download. It returns nil when
// the download should go direct, together with a short note for the log.
func (h *Handler) downloadProxy(useProxy bool) (*url.URL, string) {
	if !useProxy {
		return nil, ""
	}
	if h.storage == nil {
		return nil, "proxy requested but storage is unavailable; downloading directly"
	}
	cfg, err := h.storage.GetProxyConfig()
	if err != nil || cfg == nil || strings.TrimSpace(cfg.Address) == "" {
		return nil, "proxy requested but not configured in Settings; downloading directly"
	}
	pu, err := normalizeProxyURL(cfg.Address, cfg.Username, cfg.Password)
	if err != nil {
		return nil, fmt.Sprintf("proxy config unusable (%v); downloading directly", err)
	}
	return pu, "using proxy " + pu.Redacted()
}

// resolveClient is the HTTP client used by the "is this URL still alive?" helpers
// (ISO catalogue resolution). It honours the same proxy choice as the download
// that follows, with an overall timeout because a user is waiting in a dialog.
func (h *Handler) resolveClient(useProxy bool) *http.Client {
	pu, _ := h.downloadProxy(useProxy)
	tr := http.DefaultTransport.(*http.Transport).Clone()
	if pu != nil {
		tr.Proxy = http.ProxyURL(pu)
	}
	return &http.Client{Transport: tr, Timeout: isoResolveTimeout}
}

// [bootimus-fork L1] fork-patch: autoinstall-generator
// 模板目录：只返回元数据（变量定义 + 默认文件名），正文由 /api/autoinstall/render 现渲染。
func (h *Handler) ListAutoInstallTemplates(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.sendJSON(w, http.StatusMethodNotAllowed, Response{Success: false, Error: "Method not allowed"})
		return
	}
	h.sendJSON(w, http.StatusOK, Response{
		Success: true,
		Data:    map[string]any{"templates": autoinstall.Templates()},
	})
}

// RenderAutoInstallTemplate 把表单值灌进内置模板，做格式校验后返回正文。
// 保存仍走 /api/autoinstall-files/save，因此「附加到镜像 / 按客户端覆盖」逻辑不变。
func (h *Handler) RenderAutoInstallTemplate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.sendJSON(w, http.StatusMethodNotAllowed, Response{Success: false, Error: "Method not allowed"})
		return
	}
	var req struct {
		Template string            `json:"template"`
		Values   map[string]string `json:"values"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendJSON(w, http.StatusBadRequest, Response{Success: false, Error: "Invalid body"})
		return
	}
	tpl, ok := autoinstall.TemplateByID(req.Template)
	if !ok {
		h.sendJSON(w, http.StatusBadRequest, Response{Success: false, Error: "Unknown template: " + req.Template})
		return
	}
	content, err := autoinstall.RenderTemplate(req.Template, req.Values)
	if err != nil {
		h.sendJSON(w, http.StatusBadRequest, Response{Success: false, Error: err.Error()})
		return
	}
	h.sendJSON(w, http.StatusOK, Response{
		Success: true,
		Data: map[string]any{
			"content":  content,
			"filename": tpl.Filename,
			"format":   tpl.Format,
			"distro":   tpl.Distro,
		},
	})
}

// [bootimus-fork L1] fork-patch: download-proxy
// The password is never echoed back: the API returns a mask and reuses the stored value.
const proxyPasswordMask = "********"

func maskProxyConfig(cfg *models.ProxyConfig) *models.ProxyConfig {
	if cfg == nil {
		return nil
	}
	out := *cfg
	if out.Password != "" {
		out.Password = proxyPasswordMask
	}
	return &out
}

func (h *Handler) GetProxyConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.sendJSON(w, http.StatusMethodNotAllowed, Response{Success: false, Error: "Method not allowed"})
		return
	}
	cfg, err := h.storage.GetProxyConfig()
	if err != nil {
		h.sendJSON(w, http.StatusInternalServerError, Response{Success: false, Error: err.Error()})
		return
	}
	h.sendJSON(w, http.StatusOK, Response{Success: true, Data: maskProxyConfig(cfg)})
}

func (h *Handler) UpdateProxyConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut && r.Method != http.MethodPost {
		h.sendJSON(w, http.StatusMethodNotAllowed, Response{Success: false, Error: "Method not allowed"})
		return
	}
	var cfg models.ProxyConfig
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		h.sendJSON(w, http.StatusBadRequest, Response{Success: false, Error: "Invalid request"})
		return
	}
	cfg.Address = strings.TrimSpace(cfg.Address)
	cfg.Username = strings.TrimSpace(cfg.Username)

	// 前端把掩码原样提交回来，表示「这条口令没改」
	if cfg.Password == proxyPasswordMask {
		if existing, err := h.storage.GetProxyConfig(); err == nil && existing != nil {
			cfg.Password = existing.Password
		}
	}

	if cfg.Address != "" {
		if _, err := normalizeProxyURL(cfg.Address, cfg.Username, cfg.Password); err != nil {
			h.sendJSON(w, http.StatusBadRequest, Response{Success: false, Error: err.Error()})
			return
		}
	}
	if err := h.storage.UpdateProxyConfig(&cfg); err != nil {
		h.sendJSON(w, http.StatusInternalServerError, Response{Success: false, Error: err.Error()})
		return
	}
	h.sendJSON(w, http.StatusOK, Response{Success: true, Message: "Proxy settings saved", Data: maskProxyConfig(&cfg)})
}
