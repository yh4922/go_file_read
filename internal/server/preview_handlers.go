package server

import (
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"preview-service/internal/model"
)

// handlePreview serves /p/{id}. Dispatches on the link kind via the renderer.
func (s *Server) handlePreview(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	link, err := s.store.GetLink(id)
	if err != nil {
		writeErr(w, http.StatusNotFound, "link not found")
		return
	}
	if link.Expired(time.Now()) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusGone)
		_, _ = w.Write([]byte(expiredPage))
		return
	}

	// Best-effort hit counting; never fail the request on it.
	_ = s.store.IncrementHits(id)

	base := s.localBase(r)
	if err := s.preview.Render(w, link, base, id); err != nil {
		// Headers may already be written; log and abort.
		http.Error(w, "render failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

// handleRaw serves the file verbatim (Content-Type sniffed, supports Range).
// For text files this is what the "查看原文" link opens; for downloads it is
// the download target.
func (s *Server) handleRaw(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	link, err := s.store.GetLink(id)
	if err != nil {
		writeErr(w, http.StatusNotFound, "link not found")
		return
	}
	if link.Expired(time.Now()) {
		w.WriteHeader(http.StatusGone)
		_, _ = w.Write([]byte("link expired"))
		return
	}

	_ = s.store.IncrementHits(id)

	name := filepath.Base(link.FilePath)
	switch link.Kind {
	case model.KindDownload:
		w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
		w.Header().Set("Content-Type", "application/octet-stream")
	default:
		// text-like: serve inline with a sniffed type; http.ServeContent adds Range.
		w.Header().Set("Content-Type", sniffContentType(name))
	}
	http.ServeFile(w, r, link.FilePath)
}

// sniffContentType returns a text Content-Type for common code extensions and
// falls back to application/octet-stream so the browser offers a download.
func sniffContentType(name string) string {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
	switch ext {
	case "md", "markdown":
		return "text/markdown; charset=utf-8"
	case "json":
		return "application/json; charset=utf-8"
	case "xml", "svg":
		return "application/xml; charset=utf-8"
	case "html", "htm":
		return "text/html; charset=utf-8"
	case "css":
		return "text/css; charset=utf-8"
	case "js", "mjs":
		return "text/javascript; charset=utf-8"
	}
	if isTextExt(ext) {
		return "text/plain; charset=utf-8"
	}
	return "application/octet-stream"
}

func isTextExt(ext string) bool {
	switch ext {
	case "", "txt", "log", "ini", "cfg", "conf", "yaml", "yml", "toml",
		"go", "rs", "py", "rb", "java", "kt", "c", "h", "cpp", "cc", "hpp",
		"cs", "php", "sh", "bash", "ps1", "bat", "sql", "ts", "tsx", "jsx":
		return true
	}
	return false
}

// health is a liveness probe.
func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, 200, map[string]any{"ok": true, "frp_enabled": s.cfg.FRPEnabled})
}

// handleIndex renders the landing page using the shared theme.
func (s *Server) handleIndex(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(indexPageHTML))
}

const expiredPage = `<!doctype html><meta charset="utf-8">
<title>链接已过期 · Preview Service</title>
<style>` + themeCSS + `</style></head><body>
<div class="blob b1" aria-hidden="true"></div>
<div class="blob b2" aria-hidden="true"></div>
<div class="app">
	<div class="center-card glass fade-up">
		<div class="big-emoji" aria-hidden="true">🍂</div>
		<h1>这个链接已过期</h1>
		<p class="muted">链接已被撤销或自然过期。请联系创建者获取新的链接。</p>
		<a class="btn btn-ghost" href="/">返回首页</a>
	</div>
</div></body></html>`

const indexPageHTML = `<!doctype html><meta charset="utf-8">
<title>Preview Service</title>
<style>` + themeCSS + `
.hero{min-height:80vh;display:flex;flex-direction:column;align-items:center;justify-content:center;text-align:center;padding:48px 24px;max-width:760px;margin:0 auto}
.hero-logo{width:88px;height:88px;border-radius:28px;display:grid;place-items:center;font-size:46px;margin-bottom:24px;
	background:linear-gradient(135deg,#FBBF24,#F59E0B);box-shadow:0 16px 40px rgba(245,158,11,.4);animation:float 6s ease-in-out infinite}
.hero h1{font-size:2.6rem;font-weight:700;line-height:1.15;margin-bottom:12px}
.hero .lead{font-size:1.05rem;color:var(--muted);max-width:520px;margin:0 auto 28px}
.hero .ctas{display:flex;gap:12px;flex-wrap:wrap;justify-content:center}
@keyframes float{0%,100%{transform:translateY(0)}50%{transform:translateY(-10px)}}
@media(max-width:640px){.hero h1{font-size:2rem}}
</style></head><body>
<div class="blob b1" aria-hidden="true"></div>
<div class="blob b2" aria-hidden="true"></div>
<div class="blob b3" aria-hidden="true"></div>
<div class="app">
	<section class="hero fade-up">
		<div class="hero-logo" aria-hidden="true">🌿</div>
		<h1>让本地文件<br>自然地流向世界</h1>
		<p class="lead">把任意本地文件变成在线预览链接，把本地服务暴露到公网。温暖、简洁、即开即用。</p>
		<div class="ctas">
			<a class="btn btn-primary" href="/admin">进入管理后台 →</a>
			<a class="btn btn-ghost" href="/healthz">健康检查</a>
		</div>
	</section>
</div>
</body></html>`

// themeCSS is a short alias so the small pages can embed the shared styles
// without importing the ui package in every const block.
const themeCSS = `*{box-sizing:border-box;margin:0;padding:0}body{font-family:'Inter','PingFang SC','Microsoft YaHei',system-ui,sans-serif;min-height:100vh;color:#78350F;background:linear-gradient(135deg,#FFFBEB 0%,#FEF7E0 40%,#FEF3C7 100%);position:relative;overflow-x:hidden}
.blob{position:fixed;z-index:0;filter:blur(40px);opacity:.5;pointer-events:none;will-change:transform,border-radius}
.blob.b1{width:520px;height:520px;top:-160px;right:-120px;background:radial-gradient(circle at 30% 30%,#FBBF24,#FDE68A 70%,transparent);border-radius:60% 40% 30% 70% / 60% 30% 70% 40%;animation:m1 14s ease-in-out infinite}
.blob.b2{width:480px;height:480px;bottom:-180px;left:-140px;background:radial-gradient(circle at 60% 40%,#6EE7B7,#A7F3D0 70%,transparent);border-radius:30% 60% 70% 40% / 50% 60% 30% 60%;animation:m2 16s ease-in-out infinite}
.blob.b3{width:380px;height:380px;top:40%;left:55%;background:radial-gradient(circle at 50% 50%,#FDE68A,#FEF3C7 70%,transparent);opacity:.35;animation:m1 12s ease-in-out infinite reverse}
.app{position:relative;z-index:2}
.glass{background:rgba(255,255,255,.6);backdrop-filter:blur(12px) saturate(120%);border:1px solid rgba(255,255,255,.45);border-radius:24px;box-shadow:0 8px 30px rgba(120,81,42,.1)}
.center-card{max-width:440px;margin:20vh auto 0;padding:48px 40px;text-align:center}
.center-card h1{font-size:1.8rem;margin-bottom:12px;font-family:'Plus Jakarta Sans',sans-serif}
.big-emoji{font-size:64px;margin-bottom:16px}
.muted{color:#9C8A6E;line-height:1.7}
.btn{display:inline-flex;align-items:center;gap:.5rem;font:inherit;font-weight:600;font-size:.95rem;cursor:pointer;border:none;padding:.8rem 1.6rem;border-radius:999px;text-decoration:none;transition:transform .18s,box-shadow .18s,background .18s;margin-top:20px}
.btn-primary{background:linear-gradient(135deg,#FBBF24,#F59E0B);color:#fff;box-shadow:0 6px 20px rgba(245,158,11,.35)}
.btn-primary:hover{transform:translateY(-2px);box-shadow:0 10px 28px rgba(245,158,11,.45)}
.btn-ghost{background:rgba(255,255,255,.5);color:#92400E;border:1px solid rgba(255,255,255,.45)}
.btn-ghost:hover{transform:translateY(-2px);background:rgba(255,255,255,.75)}
.fade-up{opacity:0;animation:fu .7s ease-out forwards}
.d1{animation-delay:.1s}.d2{animation-delay:.2s}.d3{animation-delay:.3s}
@keyframes fu{from{opacity:0;transform:translateY(20px)}to{opacity:1;transform:translateY(0)}}
@keyframes m1{0%,100%{border-radius:60% 40% 30% 70% / 60% 30% 70% 40%}50%{border-radius:30% 60% 70% 40% / 50% 60% 30% 60%}}
@keyframes m2{0%,100%{border-radius:30% 60% 70% 40% / 50% 60% 30% 60%}50%{border-radius:60% 40% 30% 70% / 60% 30% 70% 40%}}
@keyframes float{0%,100%{transform:translateY(0)}50%{transform:translateY(-10px)}}
@media(prefers-reduced-motion:reduce){*{animation:none!important;transition:none!important}.fade-up{opacity:1}}`
