package server

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"preview-service/internal/model"
)

// Settings keys stored in the DB.
const (
	settingAdminPwdHash = "admin_pwd_hash"
)

const (
	sessionCookie = "preview_admin"
	sessionTTL    = 12 * time.Hour
)

// adminPasswordHash returns the stored bcrypt hash, seeding it with the env
// default on first run.
func (s *Server) adminPasswordHash() string {
	v, _ := s.store.GetSetting(settingAdminPwdHash)
	if v != "" {
		return v
	}
	// First-run bootstrap: hash the env default and persist it.
	if h, err := hashPassword(s.cfg.AdminPassword); err == nil {
		_ = s.store.SetSetting(settingAdminPwdHash, h)
		return h
	}
	// Fall back to env value if bcrypt fails for any reason.
	return s.cfg.AdminPassword
}

// adminLoginForm renders the login page (with an empty error placeholder).
func (s *Server) adminLoginForm(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(strings.Replace(adminLoginPage, "{{ERR}}", "", 1)))
}

// adminLogin validates the password and sets a session cookie.
func (s *Server) adminLogin(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeErr(w, http.StatusBadRequest, "bad form")
		return
	}
	pw := r.PostForm.Get("password")
	hash := s.adminPasswordHash()
	if !checkPassword(pw, hash) {
		http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", MaxAge: -1, Path: "/"})
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(strings.Replace(adminLoginPage, "{{ERR}}", "密码错误，请重试。", 1)))
		return
	}
	tok := newSessionToken()
	s.sessions.add(tok, sessionTTL)
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    tok,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(sessionTTL.Seconds()),
	})
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

// adminLogout clears the session cookie.
func (s *Server) adminLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		s.sessions.drop(c.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", MaxAge: -1, Path: "/"})
	http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
}

// requireAdmin gates admin endpoints behind a valid session cookie.
func (s *Server) requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(sessionCookie)
		if err != nil || !s.sessions.valid(c.Value) {
			http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
			return
		}
		next(w, r)
	}
}

// adminDashboard renders the active tab. Switching tabs is a navigation that
// re-renders server-side, so only one table is emitted. Header stats are
// computed across all non-expired records.
func (s *Server) adminDashboard(w http.ResponseWriter, r *http.Request) {
	tab := r.URL.Query().Get("tab")
	if tab == "" {
		tab = "preview"
	}
	if tab != "preview" && tab != "download" && tab != "frp" {
		tab = "preview"
	}

	links, _ := s.store.ListLinks("")
	proxies, _ := s.store.ListProxies("")

	now := time.Now()
	var previews, downloads []model.Link
	var totalHits int64
	for _, l := range links {
		if l.Expired(now) {
			continue
		}
		totalHits += l.Hits
		switch l.Kind {
		case model.KindDownload:
			downloads = append(downloads, l)
		default:
			previews = append(previews, l)
		}
	}
	activeProxies := 0
	for _, p := range proxies {
		if p.Status == model.ProxyActive {
			activeProxies++
		}
	}

	var head, rows string
	switch tab {
	case "preview":
		head = `<tr><th>标识 · 类型</th><th>文件路径</th><th>创建于</th><th>过期</th><th style="text-align:right">访问</th><th style="text-align:right">操作</th></tr>`
		rows = renderPreviewRows(previews, s.cfg.SelfSubdomain, now)
	case "download":
		head = `<tr><th>标识</th><th>文件路径</th><th>创建于</th><th>过期</th><th style="text-align:right">下载</th><th style="text-align:right">操作</th></tr>`
		rows = renderDownloadRows(downloads, s.cfg.SelfSubdomain, now)
	case "frp":
		head = `<tr><th>名称</th><th>本地目标</th><th>对外链接</th><th>创建于</th><th>状态</th><th style="text-align:right">操作</th></tr>`
		rows = renderProxyRows(proxies, s.cfg.SelfSubdomain, s.cfg.BaseDomain, now)
	}

	page := adminDashboardPage
	page = strings.ReplaceAll(page, "{{TAB_PREVIEW}}", attrIf(tab == "preview"))
	page = strings.ReplaceAll(page, "{{TAB_DOWNLOAD}}", attrIf(tab == "download"))
	page = strings.ReplaceAll(page, "{{TAB_FRP}}", attrIf(tab == "frp"))
	page = strings.ReplaceAll(page, "{{TABLE_HEAD}}", head)
	page = strings.ReplaceAll(page, "{{TABLE_ROWS}}", rows)
	page = strings.ReplaceAll(page, "{{DOMAIN}}", s.cfg.BaseDomain)
	page = strings.ReplaceAll(page, "{{SELF_SUB}}", s.cfg.SelfSubdomain)
	page = strings.ReplaceAll(page, "{{STAT_PREVIEWS}}", itoa(len(previews)))
	page = strings.ReplaceAll(page, "{{STAT_DOWNLOADS}}", itoa(len(downloads)))
	page = strings.ReplaceAll(page, "{{STAT_PROXIES}}", itoa(activeProxies))
	page = strings.ReplaceAll(page, "{{STAT_HITS}}", itoa64(totalHits))
	page = strings.ReplaceAll(page, "{{FRP_STATE}}", frpStateLabel(s.cfg.FRPEnabled))
	if s.cfg.FRPEnabled {
		page = strings.ReplaceAll(page, "{{FRP_STATE_DOT}}", "")
	} else {
		page = strings.ReplaceAll(page, "{{FRP_STATE_DOT}}", "off")
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(page))
}

// adminStopLink handles POST /admin/stop-link (form: id).
func (s *Server) adminStopLink(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	_ = s.store.RevokeLink(id) // soft-expire
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

// adminStopProxy handles POST /admin/stop-proxy (form: name).
func (s *Server) adminStopProxy(w http.ResponseWriter, r *http.Request) {
	name := r.FormValue("name")
	if name == s.cfg.SelfSubdomain {
		http.Error(w, "cannot stop the service's own proxy", http.StatusBadRequest)
		return
	}
	if err := s.store.SetProxyStatus(name, model.ProxyStopped); err == nil {
		_ = s.reloadFrpcFromStore()
	}
	http.Redirect(w, r, "/admin?tab=frp", http.StatusSeeOther)
}

// adminChangePassword handles POST /admin/password (form: old, new).
func (s *Server) adminChangePassword(w http.ResponseWriter, r *http.Request) {
	old := r.FormValue("old")
	newPw := r.FormValue("new")
	if len(newPw) < 6 {
		http.Error(w, "new password too short (min 6)", http.StatusBadRequest)
		return
	}
	hash := s.adminPasswordHash()
	if !checkPassword(old, hash) {
		http.Error(w, "old password incorrect", http.StatusUnauthorized)
		return
	}
	h, err := hashPassword(newPw)
	if err != nil {
		http.Error(w, "hash failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	_ = s.store.SetSetting(settingAdminPwdHash, h)
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

// ----- helpers -----

func attrIf(cond bool) string {
	if cond {
		return "active"
	}
	return ""
}

func newSessionToken() string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// itoa / itoa64 are local int-to-string helpers to avoid importing strconv
// just for the dashboard template substitutions.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [12]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func itoa64(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [21]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// frpStateLabel returns a human label for the frp-enabled state shown in the
// dashboard header.
func frpStateLabel(enabled bool) string {
	if enabled {
		return "已连接"
	}
	return "本地模式"
}

// renderPreviewRows / renderDownloadRows / renderProxyRows produce the <tr>
// bodies for each tab. They live in admin_rows.go.
