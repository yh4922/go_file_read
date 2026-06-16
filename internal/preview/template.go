package preview

// tmplDoc is the Markdown preview page. It applies the organic-flow theme and
// upgrades fenced code blocks client-side: mermaid becomes diagrams, math
// becomes KaTeX, code becomes Monaco editors.
//
// IMPORTANT: this file is a Go raw string literal delimited by backticks, so
// no backtick characters may appear anywhere below (including in comments).
const tmplDoc = `<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}} · {{.Subtitle}}</title>
<style>
:root{
	--amber-400:#FBBF24; --amber-500:#F59E0B;
	--amber-100:#FEF3C7; --amber-50:#FFFBEB;
	--sage-500:#10B981; --sage-400:#34D399; --sage-200:#A7F3D0;
	--mint-300:#6EE7B7;
	--cream:#FEF7E0; --sand:#E5DDD0; --tan:#D6C9B8;
	--brown-900:#78350F; --brown-800:#92400E; --ink:#5C4426; --muted:#9C8A6E;
	--glass:rgba(255,255,255,0.62);
	--glass-border:rgba(255,255,255,0.5);
	--shadow-soft:0 8px 30px rgba(120,81,42,0.10);
	--radius:20px; --radius-lg:28px; --radius-pill:999px;
	--code-bg:#FBF6EC;
}
*{box-sizing:border-box;margin:0;padding:0}
html{scroll-behavior:smooth}
body{font-family:'Inter','Plus Jakarta Sans','PingFang SC','Microsoft YaHei',system-ui,sans-serif;font-weight:400;font-size:16px;line-height:1.75;letter-spacing:.01em;color:var(--brown-900);min-height:100vh;position:relative;overflow-x:hidden;background:linear-gradient(135deg,#FFFBEB 0%,#FEF7E0 45%,#FEF3C7 100%)}
.blob{position:fixed;z-index:0;filter:blur(40px);opacity:.4;pointer-events:none;will-change:transform,border-radius}
.blob.b1{width:520px;height:520px;top:-180px;right:-140px;background:radial-gradient(circle at 30% 30%,#FBBF24,#FDE68A 70%,transparent);border-radius:60% 40% 30% 70% / 60% 30% 70% 40%;animation:morph 14s ease-in-out infinite}
.blob.b2{width:460px;height:460px;bottom:-200px;left:-160px;background:radial-gradient(circle at 60% 40%,#6EE7B7,#A7F3D0 70%,transparent);border-radius:30% 60% 70% 40% / 50% 60% 30% 60%;animation:morph2 16s ease-in-out infinite}
.app{position:relative;z-index:2}
header{position:sticky;top:0;z-index:10;display:flex;align-items:center;gap:14px;flex-wrap:wrap;padding:14px 24px;background:var(--glass);backdrop-filter:blur(14px) saturate(120%);-webkit-backdrop-filter:blur(14px) saturate(120%);border-bottom:1px solid var(--glass-border)}
header .file-ico{width:40px;height:40px;border-radius:12px;display:grid;place-items:center;font-size:20px;background:linear-gradient(135deg,#FBBF24,#F59E0B);box-shadow:0 6px 16px rgba(245,158,11,.35)}
header .meta{display:flex;flex-direction:column;min-width:0}
header .title{font-weight:700;font-size:.95rem;color:var(--brown-900);overflow:hidden;text-overflow:ellipsis;white-space:nowrap;max-width:46vw}
header .subtitle{font-size:.76rem;color:var(--muted);margin-top:1px}
header .actions{margin-left:auto;display:flex;gap:8px;flex-wrap:wrap}
.btn{display:inline-flex;align-items:center;gap:.45rem;font:inherit;font-weight:600;font-size:.82rem;cursor:pointer;text-decoration:none;border:none;padding:.5rem 1.1rem;border-radius:var(--radius-pill);transition:transform .18s ease,box-shadow .18s ease,background .18s ease;white-space:nowrap}
.btn-primary{background:linear-gradient(135deg,#FBBF24,#F59E0B);color:#fff;box-shadow:0 6px 18px rgba(245,158,11,.35)}
.btn-primary:hover{transform:translateY(-2px);box-shadow:0 10px 24px rgba(245,158,11,.45)}
.btn-ghost{background:rgba(255,255,255,.55);color:var(--brown-800);border:1px solid var(--glass-border)}
.btn-ghost:hover{transform:translateY(-2px);background:rgba(255,255,255,.8)}
.layout{display:flex;min-height:calc(100vh - 69px)}
nav.outline{width:260px;flex:0 0 260px;padding:24px 16px;font-size:.85rem;background:rgba(255,251,235,.5);backdrop-filter:blur(8px);border-right:1px solid var(--glass-border);overflow-y:auto;position:sticky;top:69px;align-self:flex-start;max-height:calc(100vh - 69px)}
nav.outline h4{margin:0 0 12px;font-size:.7rem;text-transform:uppercase;letter-spacing:.08em;color:var(--muted);font-weight:700}
nav.outline ul{list-style:none}
nav.outline li{margin:2px 0}
nav.outline a{color:var(--muted);text-decoration:none;display:block;padding:5px 10px;border-radius:10px;transition:all .15s ease;line-height:1.4}
nav.outline a:hover{background:rgba(254,243,199,.6);color:var(--brown-900)}
nav.outline li.lvl2 a{padding-left:22px;font-size:.82rem}
nav.outline li.lvl3 a{padding-left:34px;font-size:.8rem}
main{flex:1;min-width:0;max-width:920px;margin:0 auto;padding:40px 44px}
.markdown-body{color:var(--brown-900)}
.markdown-body h1,.markdown-body h2,.markdown-body h3{font-family:'Plus Jakarta Sans','Inter',sans-serif;margin-top:28px;margin-bottom:14px;letter-spacing:-.01em;scroll-margin-top:84px}
.markdown-body h1{font-size:2em;border-bottom:1px solid var(--tan);padding-bottom:.3em}
.markdown-body h2{font-size:1.5em;border-bottom:1px solid var(--sand);padding-bottom:.3em}
.markdown-body h3{font-size:1.22em}
.markdown-body p{margin:14px 0}
.markdown-body a{color:var(--brown-800);text-decoration:underline;text-decoration-color:var(--amber-400);text-underline-offset:2px}
.markdown-body a:hover{text-decoration-color:var(--amber-500)}
.markdown-body ul,.markdown-body ol{padding-left:1.8em;margin:14px 0}
.markdown-body li{margin:5px 0}
.markdown-body blockquote{border-left:4px solid var(--amber-400);background:rgba(254,243,199,.5);padding:10px 18px;border-radius:0 12px 12px 0;color:var(--ink);margin:16px 0}
.markdown-body hr{border:none;height:1px;background:linear-gradient(90deg,transparent,var(--tan),transparent);margin:28px 0}
.markdown-body table{border-collapse:collapse;margin:16px 0;width:100%}
.markdown-body th,.markdown-body td{border:1px solid var(--sand);padding:8px 14px;text-align:left}
.markdown-body th{background:rgba(254,243,199,.5);font-weight:700}
.markdown-body img{max-width:100%;border-radius:12px;box-shadow:var(--shadow-soft)}
.markdown-body li input[type="checkbox"]{margin-right:8px;accent-color:var(--amber-500);transform:translateY(1px)}
.markdown-body li:has(input[type="checkbox"]){list-style:none;margin-left:-1.4em}
.markdown-body del{text-decoration:line-through;color:var(--muted)}
.markdown-body kbd{background:rgba(255,255,255,.7);border:1px solid var(--tan);border-bottom-width:2px;border-radius:6px;padding:1px 7px;font-family:'JetBrains Mono',Consolas,monospace;font-size:.82em;color:var(--brown-800);box-shadow:0 1px 0 rgba(120,81,42,.1)}
.markdown-body details{margin:16px 0;padding:0 18px;border:1px solid var(--sand);border-radius:12px;background:rgba(255,255,255,.4)}
.markdown-body summary{cursor:pointer;font-weight:600;padding:12px 0;color:var(--brown-800)}
.markdown-body summary:hover{color:var(--amber-500)}
.markdown-body dl{margin:16px 0}
.markdown-body dt{font-weight:700;color:var(--brown-900);margin-top:10px}
.markdown-body dd{margin:4px 0 4px 1.8em;color:var(--ink)}
.markdown-body .footnotes{font-size:.85em;color:var(--muted);border-top:1px solid var(--sand);margin-top:28px;padding-top:14px}
.markdown-body code{background:var(--code-bg);padding:2px 7px;border-radius:7px;font-family:'JetBrains Mono',Consolas,monospace;font-size:.88em;color:var(--brown-800)}
.markdown-body pre{background:#282a36;padding:18px;border-radius:16px;overflow:auto;margin:16px 0;border:1px solid #191a21;color:#f8f8f2}
.markdown-body pre code{background:none;padding:0;color:#f8f8f2}
@keyframes morph{0%,100%{border-radius:60% 40% 30% 70% / 60% 30% 70% 40%}50%{border-radius:30% 60% 70% 40% / 50% 60% 30% 60%}}
@keyframes morph2{0%,100%{border-radius:30% 60% 70% 40% / 50% 60% 30% 60%}50%{border-radius:60% 40% 30% 70% / 60% 30% 70% 40%}}
@keyframes fadeInUp{from{opacity:0;transform:translateY(20px)}to{opacity:1;transform:translateY(0)}}
main{animation:fadeInUp .6s ease-out}
@media(prefers-reduced-motion:reduce){*{animation:none!important;transition:none!important}.blob{opacity:.25}}
@media (max-width:768px){nav.outline{display:none}main{padding:24px 20px}header .title{max-width:50vw}}
.md-monaco{border-radius:14px;overflow:hidden;margin:16px 0;border:1px solid #191a21;box-shadow:0 8px 30px rgba(120,81,42,.10)}
.mermaid{margin:20px auto;padding:20px;text-align:center;background:rgba(40,42,54,.85);border-radius:16px;border:1px solid #191a21;box-shadow:0 8px 30px rgba(120,81,42,.10);display:flex;align-items:center;justify-content:center;min-height:80px}
.mermaid svg{max-width:100%;height:auto}
.math-inline{display:inline}
.math-block{display:block;margin:18px 0;text-align:center;overflow-x:auto;padding:8px 0}
.math-block .katex-display{margin:0}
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
<div class="layout">
	{{if .Outline}}
	<nav class="outline" aria-label="文档大纲">
		<h4>大纲</h4>
		<ul>
			{{range .Outline}}
			<li class="lvl{{.Level}}"><a href="#{{.ID}}">{{.Text}}</a></li>
			{{end}}
		</ul>
	</nav>
	{{end}}
	<main class="markdown-body">{{.Body}}</main>
</div>
</div>
<script>
(function(){
	var root = document.querySelector('main.markdown-body');
	if(!root) return;

	// Helper: load a script and call cb onload. KaTeX and Mermaid are loaded
	// BEFORE Monaco so the AMD loader Monaco installs does not break their UMD
	// detection.
	function loadScript(src, cb){
		var s = document.createElement('script');
		s.src = src;
		s.onload = cb;
		document.head.appendChild(s);
	}

	// Load Mermaid and KaTeX FIRST, then Monaco. Monaco installs an AMD loader
	// that can break the UMD detection these libraries use, so it must come
	// after they are fully loaded. We use a two-step barrier: both non-Monaco
	// libs finish, then Monaco loads.

	// --- Step 1a: Mermaid ---
	var mermaidBlocks = root.querySelectorAll('pre > code.language-mermaid');
	if(mermaidBlocks.length){
		mermaidBlocks.forEach(function(code){
			var pre = code.parentNode;
			var div = document.createElement('div');
			div.className = 'mermaid';
			div.textContent = code.textContent;
			pre.parentNode.replaceChild(div, pre);
		});
	}

	// --- Step 1b: KaTeX CSS (non-blocking) ---
	var cssLink = document.createElement('link');
	cssLink.rel = 'stylesheet';
	cssLink.href = '/static/katex/katex.min.css';
	document.head.appendChild(cssLink);

	var pending = 2; // mermaid + katex must finish before loading monaco
	function maybeLoadMonaco(){
		pending--;
		if(pending === 0){ loadMonaco(); }
	}

	// Load Mermaid, render diagrams, then signal done.
	if(mermaidBlocks.length){
		loadScript('/static/mermaid.min.js', function(){
			window.mermaid.initialize({startOnLoad:false, theme:'dark', securityLevel:'loose',
				fontFamily:"'Inter','PingFang SC','Microsoft YaHei',system-ui,sans-serif"});
			window.mermaid.run({querySelector:'div.mermaid'});
			maybeLoadMonaco();
		});
	} else {
		maybeLoadMonaco(); // no mermaid blocks, skip
	}

	// Load KaTeX, render math, then signal done.
	loadScript('/static/katex/katex.min.js', function(){
		var inlineEls = root.querySelectorAll('span.math-inline');
		var blockEls = root.querySelectorAll('span.math-block');
		inlineEls.forEach(function(el){
			var tex = decodeB64(el.getAttribute('data-tex'));
			try{ katex.render(tex, el, {displayMode:false, throwOnError:false}); }
			catch(e){ el.textContent = tex; }
		});
		blockEls.forEach(function(el){
			var tex = decodeB64(el.getAttribute('data-tex'));
			try{ katex.render(tex, el, {displayMode:true, throwOnError:false}); }
			catch(e){ el.textContent = tex; }
		});
		maybeLoadMonaco();
	});

	// --- Step 2: Monaco (only after mermaid + katex are done) ---
	function loadMonaco(){
		var codeBlocks = root.querySelectorAll('pre > code[class*="language-"]');
		if(!codeBlocks.length) return;
		loadScript('/static/monaco/vs/loader.js', function(){
			require.config({paths:{vs:'/static/monaco/vs'}});
			require(['vs/editor/editor.main'], function(){
				monaco.editor.defineTheme('preview-dark', {
					base:'vs-dark', inherit:true, rules:[],
					colors:{'editor.background':'#1e1e1e','editor.lineHighlightBackground':'#2a2a2a',
						'editorLineNumber.foreground':'#5a5a5a','editorLineNumber.activeForeground':'#c0c0c0',
						'editor.foldBackground':'#2d2d3a'}
				});
				codeBlocks.forEach(function(code){
					var pre = code.parentNode;
					var src = code.textContent;
					var lang = 'plaintext';
					var m = /language-([\w+-]+)/.exec(code.className);
					if(m) lang = chromaToMonaco(m[1]);
					var host = document.createElement('div');
					host.className = 'md-monaco';
					var lines = src.split('\n').length;
					host.style.height = Math.max(80, Math.min(lines*20+28, 460)) + 'px';
					pre.parentNode.replaceChild(host, pre);
					var ed = monaco.editor.create(host, {
						value:src, language:lang, theme:'preview-dark', readOnly:true,
						automaticLayout:true, fontFamily:"'JetBrains Mono',Consolas,monospace",
						fontSize:13, lineHeight:20, minimap:{enabled:false},
						folding:true, foldingStrategy:'auto', showFoldingControls:'always',
						scrollBeyondLastLine:false, renderLineHighlight:'all',
						padding:{top:12, bottom:12}, scrollbar:{vertical:'auto', horizontal:'auto'}
					});
					enableBoundaryScroll(host, ed);
				});
			});
		});
	}

	function enableBoundaryScroll(host, editor){
		host.addEventListener('wheel', function(e){
			var top = editor.getScrollTop();
			var max = editor.getScrollHeight() - editor.getLayoutInfo().height;
			if((top <= 0 && e.deltaY < 0) || (top >= max-1 && e.deltaY > 0)){
				e.stopImmediatePropagation();
			}
		}, true);
	}

	// decodeB64 decodes the base64-encoded TeX stored in data-tex so KaTeX gets
	// the raw source (goldmark never touches base64, so backslashes survive).
	function decodeB64(b64){
		if(!b64) return '';
		try{
			var bin = atob(b64);
			// Convert binary string to UTF-8 text.
			var bytes = new Uint8Array(bin.length);
			for(var i=0;i<bin.length;i++) bytes[i] = bin.charCodeAt(i);
			return new TextDecoder('utf-8').decode(bytes);
		}catch(e){ return b64; }
	}

	function chromaToMonaco(c){
		var m = {
			'go':'go','golang':'go','python':'python','py':'python','ruby':'ruby',
			'javascript':'javascript','js':'javascript','typescript':'typescript','ts':'typescript',
			'json':'json','yaml':'yaml','yml':'yaml','xml':'xml','html':'xml','htm':'xml','svg':'xml',
			'css':'css','scss':'css','less':'css','sass':'css','sql':'sql',
			'markdown':'markdown','md':'markdown','shell':'shell','bash':'shell','sh':'shell',
			'powershell':'powershell','ps1':'powershell','java':'java',
			'c':'c','h':'c','cpp':'cpp','csharp':'csharp','cs':'csharp',
			'php':'php','rust':'rust','rs':'rust','docker':'dockerfile','dockerfile':'dockerfile',
			'ini':'ini','toml':'ini','conf':'ini','cfg':'ini','bat':'bat','batch':'bat'
		};
		return m[(c||'').toLowerCase()] || 'plaintext';
	}
})();
</script>
</body>
</html>`
