package server

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"preview-service/internal/config"
	"preview-service/internal/detect"
	"preview-service/internal/model"
	"preview-service/internal/store"
)

// createLink handles POST /api/links.
//
// Body: { path, alias?, expire_days?, kind? }
// Auto-detects kind from the file when kind is omitted.
func (s *Server) createLink(w http.ResponseWriter, r *http.Request) {
	var req model.CreateLinkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json: "+err.Error())
		return
	}
	req.Path = strings.TrimSpace(req.Path)
	if req.Path == "" {
		writeErr(w, http.StatusBadRequest, "path is required")
		return
	}
	abs, err := filepath.Abs(req.Path)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "cannot resolve path: "+err.Error())
		return
	}

	// Validate the file exists and is readable. This avoids creating dead
	// links and, importantly, makes detect.File's binary sniffing reliable
	// (it can only tell a real binary from text by opening the file).
	info, err := os.Stat(abs)
	if err != nil {
		if os.IsNotExist(err) {
			writeErr(w, http.StatusBadRequest, "file does not exist: "+abs)
		} else {
			writeErr(w, http.StatusBadRequest, "cannot stat file: "+err.Error())
		}
		return
	}
	if info.IsDir() {
		writeErr(w, http.StatusBadRequest, "path is a directory, not a file: "+abs)
		return
	}

	// Detect kind/language unless the caller pinned one.
	kind := model.KindDownload
	language := ""
	if req.Kind != nil && *req.Kind != "" {
		kind = *req.Kind
		if kind == model.KindCode {
			// language may still be useful; detect from disk.
			language = detectLangForCode(abs)
		}
	} else {
		det := detect.File(abs)
		kind = model.LinkKind(det.Kind)
		language = det.Language
	}

	// Compute expiry.
	days := s.cfg.DefaultExpireDays
	if req.ExpireDays != nil {
		days = *req.ExpireDays
	}
	var expiresAt int64
	if days > 0 {
		expiresAt = time.Now().Add(time.Duration(days) * 24 * time.Hour).Unix()
	}

	link, err := s.store.CreateLink(model.Link{
		ID:        req.Alias,
		Kind:      kind,
		FilePath:  abs,
		Language:  language,
		ExpiresAt: expiresAt,
		CreatedBy: "api",
	})
	if err != nil {
		// sqlite UNIQUE constraint ⇒ alias collision
		if strings.Contains(err.Error(), "UNIQUE") || strings.Contains(err.Error(), "constraint") {
			writeErr(w, http.StatusConflict, "alias already in use")
			return
		}
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}

	base := s.publicBase(s.cfg.SelfSubdomain)
	if base == "" {
		base = s.localBase(r)
	}
	resp := model.CreateLinkResponse{
		ID:        link.ID,
		URL:       fmt.Sprintf("%s/p/%s", base, link.ID),
		RawURL:    fmt.Sprintf("%s/p/%s/raw", base, link.ID),
		Kind:      string(link.Kind),
		ExpiresAt: link.ExpiresAt,
	}
	writeJSON(w, http.StatusCreated, resp)
}

// listLinks handles GET /api/links?kind=...&include_expired=true
func (s *Server) listLinks(w http.ResponseWriter, r *http.Request) {
	kind := r.URL.Query().Get("kind")
	includeExpired := r.URL.Query().Get("include_expired") == "true"

	links, err := s.store.ListLinks(kind)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := links
	if !includeExpired {
		now := time.Now()
		filtered := make([]model.Link, 0, len(links))
		for _, l := range links {
			if !l.Expired(now) {
				filtered = append(filtered, l)
			}
		}
		out = filtered
	}
	writeJSON(w, http.StatusOK, map[string]any{"links": out})
}

// revokeLink handles POST /api/links/{id}/revoke.
func (s *Server) revokeLink(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.store.RevokeLink(id); err != nil {
		if err == store.ErrNotFound {
			writeErr(w, http.StatusNotFound, "link not found")
			return
		}
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "revoked"})
}

// createProxy handles POST /api/proxies.
//
// Body: { name, subdomain?, target? | local_ip+local_port }
// target may be "host:port" or a full URL like "http://host:port/path".
func (s *Server) createProxy(w http.ResponseWriter, r *http.Request) {
	var req model.CreateProxyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json: "+err.Error())
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		writeErr(w, http.StatusBadRequest, "name is required")
		return
	}
	if !validProxyName(req.Name) {
		writeErr(w, http.StatusBadRequest, "name must be alphanumeric/dash, 1-40 chars")
		return
	}

	// Resolve local IP + port from either target or explicit fields.
	localIP := req.LocalIP
	localPort := req.LocalPort
	target := strings.TrimSpace(req.Target)
	if target != "" {
		host, port, err := parseTarget(target)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid target: "+err.Error())
			return
		}
		localIP = host
		localPort = port
	}
	if localIP == "" {
		localIP = "127.0.0.1"
	}
	if localPort == 0 {
		writeErr(w, http.StatusBadRequest, "local_port (or target host:port) is required")
		return
	}

	sub := req.Subdomain
	if sub == "" {
		sub = req.Name
	}
	if !validProxyName(sub) {
		writeErr(w, http.StatusBadRequest, "subdomain must be alphanumeric/dash, 1-40 chars")
		return
	}

	// Check the self-proxy name isn't being shadowed.
	if sub == s.cfg.SelfSubdomain {
		writeErr(w, http.StatusConflict, "subdomain reserved for the service itself")
		return
	}

	p, err := s.store.UpsertProxy(model.Proxy{
		Name:      req.Name,
		LocalIP:   localIP,
		LocalPort: localPort,
		Subdomain: sub,
		TargetURL: target,
		Status:    model.ProxyActive,
	})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Rewrite frpc config from the active proxy list and reload.
	if err := s.reloadFrpcFromStore(); err != nil {
		writeErr(w, http.StatusBadGateway, "proxy saved but frpc reload failed: "+err.Error())
		return
	}

	publicURL := s.publicBase(sub)
	resp := model.CreateProxyResponse{
		Name:      p.Name,
		Subdomain: p.Subdomain,
		URL:       publicURL,
	}
	writeJSON(w, http.StatusCreated, resp)
}

// listProxies handles GET /api/proxies?status=active
func (s *Server) listProxies(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	proxies, err := s.store.ListProxies(status)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"proxies": proxies})
}

// stopProxy handles POST /api/proxies/{name}/stop.
func (s *Server) stopProxy(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if err := s.store.SetProxyStatus(name, model.ProxyStopped); err != nil {
		if err == store.ErrNotFound {
			writeErr(w, http.StatusNotFound, "proxy not found")
			return
		}
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := s.reloadFrpcFromStore(); err != nil {
		writeErr(w, http.StatusBadGateway, "status set but frpc reload failed: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "stopped"})
}

// ----- helpers -----

// reloadFrpcFromStore is the single chokepoint that rewrites frpc.toml and
// reloads. It reads all proxies so the on-disk config is always authoritative
// and always re-injects the service's own preview proxy.
func (s *Server) reloadFrpcFromStore() error {
	if !s.cfg.FRPEnabled {
		return fmt.Errorf("frp disabled")
	}
	proxies, err := s.store.ListProxies("")
	if err != nil {
		return err
	}
	proxies = withSelfProxy(proxies, s.cfg)
	return s.frp.Reload(proxies)
}

// withSelfProxy ensures the service's own preview proxy is in the list and
// active, even after a manual DB edit or a reload during startup.
func withSelfProxy(proxies []model.Proxy, cfg *config.Config) []model.Proxy {
	for i, p := range proxies {
		if p.Name == cfg.SelfSubdomain {
			proxies[i].Status = model.ProxyActive
			proxies[i].LocalIP = "127.0.0.1"
			proxies[i].LocalPort = cfg.Port
			proxies[i].Subdomain = cfg.SelfSubdomain
			return proxies
		}
	}
	return append(proxies, model.Proxy{
		Name:      cfg.SelfSubdomain,
		LocalIP:   "127.0.0.1",
		LocalPort: cfg.Port,
		Subdomain: cfg.SelfSubdomain,
		Status:    model.ProxyActive,
	})
}

// detectLangForCode returns a chroma language name for a code file.
func detectLangForCode(path string) string {
	d := detect.File(path)
	if d.Kind == "code" {
		return d.Language
	}
	return ""
}

// parseTarget accepts "host:port" or a URL with a host:port. Returns the host
// and integer port. The host may be an IP or hostname (frpc will resolve it).
func parseTarget(target string) (string, int, error) {
	// URL form?
	if strings.Contains(target, "://") {
		u, err := url.Parse(target)
		if err != nil {
			return "", 0, err
		}
		host := u.Hostname()
		portStr := u.Port()
		if portStr == "" {
			if u.Scheme == "https" {
				portStr = "443"
			} else {
				portStr = "80"
			}
		}
		port, err := strconv.Atoi(portStr)
		if err != nil {
			return "", 0, fmt.Errorf("invalid port %q", portStr)
		}
		if host == "" {
			return "", 0, fmt.Errorf("missing host")
		}
		return host, port, nil
	}
	// host:port form.
	host, portStr, err := net.SplitHostPort(target)
	if err != nil {
		return "", 0, err
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return "", 0, fmt.Errorf("invalid port %q", portStr)
	}
	return host, port, nil
}

func validProxyName(s string) bool {
	if len(s) == 0 || len(s) > 40 {
		return false
	}
	for _, r := range s {
		ok := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == '-'
		if !ok {
			return false
		}
	}
	return true
}
