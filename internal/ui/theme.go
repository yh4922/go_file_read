// Package ui holds the shared "Organic Flow Workspace" CSS that every HTML
// page embeds. It maps the design tokens from the brief (warm amber + sage,
// glassmorphism, morphing blobs, generous spacing) to plain CSS so the service
// stays build-free (no Tailwind runtime / no CDN dependency).
package ui

// CSS is injected into <style> on every page via the Page() wrapper below.
const CSS = `
:root{
	--amber-400:#FBBF24; --amber-500:#F59E0B;
	--amber-100:#FEF3C7; --amber-50:#FFFBEB;
	--sage-500:#10B981; --sage-400:#34D399; --sage-200:#A7F3D0;
	--mint-300:#6EE7B7;
	--cream:#FEF7E0; --sand:#E5DDD0; --tan:#D6C9B8;
	--brown-900:#78350F; --brown-800:#92400E;
	--ink:#5C4426; --muted:#9C8A6E;
	--glass:rgba(255,255,255,0.6);
	--glass-border:rgba(255,255,255,0.45);
	--shadow-soft:0 8px 30px rgba(120,81,42,0.10);
	--shadow-hover:0 16px 48px rgba(120,81,42,0.16);
	--radius:24px; --radius-lg:32px; --radius-pill:999px;
}
*{box-sizing:border-box;margin:0;padding:0}
html{scroll-behavior:smooth}
body{
	font-family:'Inter','Plus Jakarta Sans','PingFang SC','Microsoft YaHei',system-ui,sans-serif;
	font-weight:400; font-size:16px; line-height:1.7; letter-spacing:.01em;
	color:var(--brown-900);
	min-height:100vh; position:relative; overflow-x:hidden;
	background:linear-gradient(135deg,#FFFBEB 0%,#FEF7E0 40%,#FEF3C7 100%);
}
/* fixed decorative blobs that morph slowly behind everything */
.blob{position:fixed; z-index:0; filter:blur(40px); opacity:.55; pointer-events:none; will-change:transform,border-radius}
.blob.b1{ width:520px;height:520px;top:-160px;right:-120px;
	background:radial-gradient(circle at 30% 30%,#FBBF24,#FDE68A 70%,transparent);
	animation:morph 14s ease-in-out infinite, float1 18s ease-in-out infinite}
.blob.b2{ width:480px;height:480px;bottom:-180px;left:-140px;
	background:radial-gradient(circle at 60% 40%,#6EE7B7,#A7F3D0 70%,transparent);
	animation:morph2 16s ease-in-out infinite, float2 20s ease-in-out infinite}
.blob.b3{ width:380px;height:380px;top:40%;left:55%;
	background:radial-gradient(circle at 50% 50%,#FDE68A,#FEF3C7 70%,transparent);
	opacity:.35; animation:morph 12s ease-in-out infinite reverse}
/* fine grain noise overlay for paper texture */
body::before{content:"";position:fixed;inset:0;z-index:1;pointer-events:none;opacity:.04;
	background-image:url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='160' height='160'%3E%3Cfilter id='n'%3E%3CfeTurbulence type='fractalNoise' baseFrequency='0.6' numOctaves='2' stitchTiles='stitch'/%3E%3C/filter%3E%3Crect width='100%25' height='100%25' filter='url(%23n)'/%3E%3C/svg%3E")}
.app{position:relative; z-index:2}

/* glass surface */
.glass{
	background:var(--glass); backdrop-filter:blur(12px) saturate(120%); -webkit-backdrop-filter:blur(12px) saturate(120%);
	border:1px solid var(--glass-border);
	border-radius:var(--radius); box-shadow:var(--shadow-soft);
}

/* headings */
h1,h2,h3{font-family:'Plus Jakarta Sans','Inter',sans-serif;color:var(--brown-900);letter-spacing:-.01em}
a{color:var(--brown-800);text-decoration:none}

/* buttons */
.btn{display:inline-flex;align-items:center;gap:.5rem;justify-content:center;
	font:inherit;font-weight:600;font-size:.95rem; cursor:pointer; border:none;
	padding:.8rem 1.6rem; border-radius:var(--radius-pill);
	transition:transform .18s ease, box-shadow .18s ease, background .18s ease;
	white-space:nowrap}
.btn-primary{background:linear-gradient(135deg,#FBBF24,#F59E0B);color:#fff;
	box-shadow:0 6px 20px rgba(245,158,11,.35)}
.btn-primary:hover{transform:translateY(-2px);box-shadow:0 10px 28px rgba(245,158,11,.45)}
.btn-ghost{background:rgba(255,255,255,.5);color:var(--brown-800);border:1px solid var(--glass-border);backdrop-filter:blur(8px)}
.btn-ghost:hover{transform:translateY(-2px);background:rgba(255,255,255,.75)}
.btn-danger{background:rgba(254,226,226,.7);color:#B45309;border:1px solid rgba(245,158,11,.25);padding:.45rem 1rem;font-size:.85rem}
.btn-danger:hover{background:rgba(254,226,226,1);transform:translateY(-1px)}
.btn-sm{padding:.4rem .9rem;font-size:.82rem}

/* badges / pills */
.pill{display:inline-flex;align-items:center;gap:.35rem;padding:.25rem .8rem;border-radius:var(--radius-pill);
	font-size:.75rem;font-weight:600;letter-spacing:.02em}
.pill-amber{background:#FEF3C7;color:#92400E}
.pill-sage{background:#D1FAE5;color:#065F46}
.pill-sand{background:#E5DDD0;color:#78350F}
.pill-mint{background:#A7F3D0;color:#065F46}

/* form inputs */
.input{width:100%;padding:.8rem 1rem;border:1px solid var(--sand);border-radius:16px;
	background:rgba(255,255,255,.7);font:inherit;font-size:.95rem;color:var(--brown-900);
	transition:border-color .18s ease, box-shadow .18s ease}
.input:focus{outline:none;border-color:var(--amber-500);box-shadow:0 0 0 4px rgba(245,158,11,.18)}
.input:focus-visible{outline:none}
label{display:block;font-size:.8rem;font-weight:600;color:var(--brown-800);margin-bottom:.4rem;letter-spacing:.02em}

/* animations */
@keyframes morph{
	0%,100%{border-radius:60% 40% 30% 70% / 60% 30% 70% 40%}
	50%{border-radius:30% 60% 70% 40% / 50% 60% 30% 60%}
}
@keyframes morph2{
	0%,100%{border-radius:30% 60% 70% 40% / 50% 60% 30% 60%}
	50%{border-radius:60% 40% 30% 70% / 60% 30% 70% 40%}
}
@keyframes float1{0%,100%{transform:translate(0,0)}50%{transform:translate(-20px,30px)}}
@keyframes float2{0%,100%{transform:translate(0,0)}50%{transform:translate(30px,-20px)}}
@keyframes fadeInUp{from{opacity:0;transform:translateY(20px)}to{opacity:1;transform:translateY(0)}}
.fade-up{opacity:0;animation:fadeInUp .7s ease-out forwards}
.d1{animation-delay:.05s}.d2{animation-delay:.12s}.d3{animation-delay:.2s}.d4{animation-delay:.3s}.d5{animation-delay:.4s}

@media (prefers-reduced-motion: reduce){
	*{animation:none !important; transition:none !important}
	.blob{opacity:.35}
	.fade-up{opacity:1}
}
`

// Page wraps title + body into a full HTML document embedding the shared CSS.
// It is used by the small standalone pages (index, expired, login); the larger
// dashboard/login templates embed CSS directly for readability of the markup.
func Page(title, body string) string {
	return `<!doctype html><html lang="zh-CN"><head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>` + title + `</title>
<style>` + CSS + `</style></head><body>
<div class="blob b1" aria-hidden="true"></div>
<div class="blob b2" aria-hidden="true"></div>
<div class="blob b3" aria-hidden="true"></div>
<div class="app">` + body + `</div>
</body></html>`
}
