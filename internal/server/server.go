// Package server wires the HTTP layer: routes, middleware, handlers, and the
// admin UI.
package server

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"preview-service/internal/config"
	"preview-service/internal/frp"
	"preview-service/internal/preview"
	"preview-service/internal/store"
	"preview-service/internal/web"
)

// Server holds all collaborators for serving HTTP.
type Server struct {
	cfg      *config.Config
	store    *store.Store
	preview  *preview.Renderer
	frp      *frp.Manager
	sessions *sessionStore // admin session tokens -> expiry

	mux *http.ServeMux
}

// New constructs a Server.
func New(cfg *config.Config, st *store.Store, rend *preview.Renderer, fm *frp.Manager) *Server {
	s := &Server{
		cfg:      cfg,
		store:    st,
		preview:  rend,
		frp:      fm,
		sessions: newSessionStore(),
	}
	s.routes()
	return s
}

// Handler returns the root http.Handler, wrapped with request logging.
func (s *Server) Handler() http.Handler { return s.logging(s.mux) }

// routes registers every endpoint. Method+path patterns require Go 1.22+ mux.
func (s *Server) routes() {
	mux := http.NewServeMux()

	// --- static assets (Monaco + Mermaid) embedded in the binary ---
	// Served at /static/... — maps to the embedded internal/web/ tree which
	// contains monaco/vs/* and mermaid.min.js. Registered before the catch-all
	// GET / so the longer prefix wins.
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(web.Assets))))

	// --- public, read-only (reachable via the tunnel) ---
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /p/{id}", s.handlePreview)
	mux.HandleFunc("GET /p/{id}/raw", s.handleRaw)
	mux.HandleFunc("GET /", s.handleIndex)

	// --- local-only create / manage API (guarded by localOnly) ---
	mux.Handle("POST /api/links", s.localOnly(http.HandlerFunc(s.createLink)))
	mux.Handle("GET /api/links", s.localOnly(http.HandlerFunc(s.listLinks)))
	mux.Handle("POST /api/links/{id}/revoke", s.localOnly(http.HandlerFunc(s.revokeLink)))
	mux.Handle("POST /api/proxies", s.localOnly(http.HandlerFunc(s.createProxy)))
	mux.Handle("GET /api/proxies", s.localOnly(http.HandlerFunc(s.listProxies)))
	mux.Handle("POST /api/proxies/{name}/stop", s.localOnly(http.HandlerFunc(s.stopProxy)))

	// --- admin UI (public, password-gated) ---
	mux.HandleFunc("GET /admin/login", s.adminLoginForm)
	mux.HandleFunc("POST /admin/login", s.adminLogin)
	mux.HandleFunc("POST /admin/logout", s.adminLogout)
	mux.HandleFunc("GET /admin", s.requireAdmin(s.adminDashboard))
	mux.HandleFunc("GET /admin/", s.requireAdmin(s.adminDashboard)) // ?tab=...
	mux.HandleFunc("POST /admin/stop-link", s.requireAdmin(s.adminStopLink))
	mux.HandleFunc("POST /admin/stop-proxy", s.requireAdmin(s.adminStopProxy))
	mux.HandleFunc("POST /admin/password", s.requireAdmin(s.adminChangePassword))

	s.mux = mux
}

// ----- shared helpers -----

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

// localBase returns the URL prefix used for building self-referential links.
// For the preview renderer we prefer the computed public base URL so links
// work from the browser; we fall back to the local origin if no domain is set.
func (s *Server) localBase(r *http.Request) string {
	if s.cfg.PublicBaseURL != "" {
		return s.cfg.PublicBaseURL
	}
	// Build from the request so previews still work in local-only mode.
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

// publicBase returns https://{subdomain}.{domain} for a given subdomain.
func (s *Server) publicBase(subdomain string) string {
	if s.cfg.BaseDomain == "" {
		return ""
	}
	return "https://" + subdomain + "." + s.cfg.BaseDomain
}

// ----- middleware -----

// localOnly allows a request only when it originates from the local machine
// (no X-Forwarded-For header, i.e. not tunnelled through frp) AND carries the
// correct bearer token. Tunnelled requests always carry XFF because frps sets
// it from the real client IP.
func (s *Server) localOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Any non-empty XFF ⇒ came through frp ⇒ public. Refuse.
		if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
			writeErr(w, http.StatusForbidden, "create/manage endpoints are only callable from the local machine")
			return
		}
		// Require bearer token.
		got := bearerToken(r)
		if got == "" || !constTimeEq(got, s.cfg.LocalToken) {
			writeErr(w, http.StatusUnauthorized, "missing or invalid local token")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// logging wraps the whole mux for request logging.
func (s *Server) logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &statusRecorder{ResponseWriter: w, status: 200}
		next.ServeHTTP(rw, r)
		log.Printf("%s %s %d %s", r.Method, r.URL.Path, rw.status, time.Since(start))
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func bearerToken(r *http.Request) string {
	v := r.Header.Get("Authorization")
	const p = "Bearer "
	if len(v) > len(p) && strings.EqualFold(v[:len(p)], p) {
		return strings.TrimSpace(v[len(p):])
	}
	return ""
}
