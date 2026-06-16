package preview

// tmplMonacoCode is the standalone code preview page. Instead of rendering
// syntax-highlighted HTML server-side, it loads Monaco Editor from the embedded
// /static/monaco assets and feeds it the raw source. Monaco provides real
// language-aware folding, minimap, dark theme, etc.
//
// Placeholders (pageData):
//   {{.Title}} {{.Subtitle}} {{.DownloadURL}} {{.RawURL}}
//   {{.MonacoLang}}  — Monaco language id ("go", "python", "plaintext", ...)
//   {{.RawSource}}    — file content, JS-string-safe (template.JS)
const tmplMonacoCode = `<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}} · {{.Subtitle}}</title>
<style>
:root{
	--amber-400:#FBBF24; --amber-500:#F59E0B;
	--sage-500:#10B981;
	--brown-900:#78350F; --brown-800:#92400E; --muted:#9C8A6E;
	--glass:rgba(255,255,255,0.62); --glass-border:rgba(255,255,255,0.5);
	--shadow-soft:0 8px 30px rgba(120,81,42,0.10);
	--radius-pill:999px;
}
*{box-sizing:border-box;margin:0;padding:0}
html,body{height:100%}
body{
	font-family:'Inter','PingFang SC','Microsoft YaHei',system-ui,sans-serif;
	font-size:16px;color:var(--brown-900);min-height:100vh;overflow:hidden;
	background:linear-gradient(135deg,#FFFBEB 0%,#FEF7E0 45%,#FEF3C7 100%);
	position:relative;
}
.blob{position:fixed;z-index:0;filter:blur(40px);opacity:.35;pointer-events:none}
.blob.b1{width:520px;height:520px;top:-180px;right:-140px;background:radial-gradient(circle at 30% 30%,#FBBF24,#FDE68A 70%,transparent);border-radius:60% 40% 30% 70% / 60% 30% 70% 40%;animation:morph 14s ease-in-out infinite}
.blob.b2{width:460px;height:460px;bottom:-200px;left:-160px;background:radial-gradient(circle at 60% 40%,#6EE7B7,#A7F3D0 70%,transparent);border-radius:30% 60% 70% 40% / 50% 60% 30% 60%;animation:morph2 16s ease-in-out infinite}
.app{position:relative;z-index:2;display:flex;flex-direction:column;height:100vh}
header{
	flex:0 0 auto;display:flex;align-items:center;gap:14px;flex-wrap:wrap;padding:14px 24px;
	background:var(--glass);backdrop-filter:blur(14px) saturate(120%);border-bottom:1px solid var(--glass-border);
}
.file-ico{width:40px;height:40px;border-radius:12px;display:grid;place-items:center;font-size:20px;
	background:linear-gradient(135deg,#FBBF24,#F59E0B);box-shadow:0 6px 16px rgba(245,158,11,.35)}
.meta{display:flex;flex-direction:column;min-width:0}
.title{font-weight:700;font-size:.95rem;color:var(--brown-900);overflow:hidden;text-overflow:ellipsis;white-space:nowrap;max-width:46vw}
.subtitle{font-size:.76rem;color:var(--muted);margin-top:1px}
.actions{margin-left:auto;display:flex;gap:8px;flex-wrap:wrap}
.btn{display:inline-flex;align-items:center;gap:.45rem;font:inherit;font-weight:600;font-size:.82rem;cursor:pointer;
	text-decoration:none;border:none;padding:.5rem 1.1rem;border-radius:var(--radius-pill);transition:transform .18s ease,box-shadow .18s ease,background .18s ease;white-space:nowrap}
.btn-primary{background:linear-gradient(135deg,#FBBF24,#F59E0B);color:#fff;box-shadow:0 6px 18px rgba(245,158,11,.35)}
.btn-primary:hover{transform:translateY(-2px);box-shadow:0 10px 24px rgba(245,158,11,.45)}
.btn-ghost{background:rgba(255,255,255,.55);color:var(--brown-800);border:1px solid var(--glass-border)}
.btn-ghost:hover{transform:translateY(-2px);background:rgba(255,255,255,.8)}
/* Monaco container fills the remaining viewport, capped at 1200px and centered */
.editor-wrap{flex:1 1 auto;position:relative;margin:16px auto;max-width:1200px;width:100%;
	border-radius:16px;overflow:hidden;background:#1e1e1e;box-shadow:var(--shadow-soft);border:1px solid rgba(0,0,0,.15)}
#monaco{position:absolute;inset:0}
.loading{position:absolute;inset:0;display:flex;align-items:center;justify-content:center;color:#9C8A6E;font-size:.9rem}
@keyframes morph{0%,100%{border-radius:60% 40% 30% 70% / 60% 30% 70% 40%}50%{border-radius:30% 60% 70% 40% / 50% 60% 30% 60%}}
@keyframes morph2{0%,100%{border-radius:30% 60% 70% 40% / 50% 60% 30% 60%}50%{border-radius:60% 40% 30% 70% / 60% 30% 70% 40%}}
@media(prefers-reduced-motion:reduce){*{animation:none!important}.blob{opacity:.2}}
@media(max-width:768px){.title{max-width:50vw}.editor-wrap{margin:8px}}
</style>
</head>
<body>
<div class="blob b1" aria-hidden="true"></div>
<div class="blob b2" aria-hidden="true"></div>
<div class="app">
<header>
	<div class="file-ico" aria-hidden="true">📄</div>
	<div class="meta">
		<span class="title" title="{{.Title}}">{{.Title}}</span>
		<span class="subtitle">{{.Subtitle}}</span>
	</div>
	<span class="actions">
		<a class="btn btn-primary" href="{{.DownloadURL}}" download>⬇ 下载</a>
		<a class="btn btn-ghost" href="{{.RawURL}}" target="_blank">查看原文</a>
	</span>
</header>
<div class="editor-wrap">
	<div id="monaco"></div>
	<div class="loading" id="loading">正在加载代码编辑器…</div>
</div>
</div>
<script src="/static/monaco/vs/loader.js"></script>
<script>
require.config({ paths: { vs: '/static/monaco/vs' } });
require(['vs/editor/editor.main'], function () {
	var loading = document.getElementById('loading');
	if (loading) loading.style.display = 'none';
	// monaco.editor.defineTheme is sync; define a warm-tinted dark theme.
	monaco.editor.defineTheme('preview-dark', {
		base: 'vs-dark', inherit: true,
		rules: [],
		colors: {
			'editor.background': '#1e1e1e',
			'editor.lineHighlightBackground': '#2a2a2a',
			'editorLineNumber.foreground': '#5a5a5a',
			'editorLineNumber.activeForeground': '#c0c0c0',
			'editor.foldBackground': '#2d2d3a'
		}
	});
	var model = monaco.editor.createModel(
		{{.RawSource}},
		"{{.MonacoLang}}"
	);
	var editor = monaco.editor.create(document.getElementById('monaco'), {
		model: model,
		theme: 'preview-dark',
		readOnly: true,
		automaticLayout: true,
		fontFamily: "'JetBrains Mono', Consolas, 'SF Mono', Menlo, monospace",
		fontSize: 13.5,
		lineHeight: 20,
		minimap: { enabled: true, maxColumn: 80 },
		folding: true,
		foldingStrategy: 'auto',
		showFoldingControls: 'always',
		scrollBeyondLastLine: false,
		smoothScrolling: true,
		cursorBlinking: 'smooth',
		renderLineHighlight: 'all',
		roundedSelection: true,
		padding: { top: 14, bottom: 14 }
	});
	// Fold all top-level blocks by default for a clean overview?
	// Keep unfolded by default — user can fold via the gutter.
});
</script>
</body>
</html>`
