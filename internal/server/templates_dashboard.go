package server

import "preview-service/internal/ui"

// adminDashboardPage is the admin overview in the organic-flow theme.
// Placeholders (all substituted server-side in admin.go):
//   {{TAB_PREVIEW}} {{TAB_DOWNLOAD}} {{TAB_FRP}}  — "active" for the current tab
//   {{TABLE_HEAD}} {{TABLE_ROWS}}                 — the active table
//   {{DOMAIN}} {{SELF_SUB}}                       — config echo
//   {{STAT_PREVIEWS}} {{STAT_DOWNLOADS}} {{STAT_PROXIES}} {{STAT_HITS}} — header counts
//   {{FRP_STATE}} {{FRP_STATE_DOT}}               — "已连接"/"本地模式" and dot class
const adminDashboardPage = `<!doctype html>
<html lang="zh-CN"><head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>管理后台 · Preview Service</title>
<style>` + ui.CSS + `
.shell{max-width:1180px;margin:0 auto;padding:32px 24px 64px}

/* header */
.topbar{display:flex;align-items:center;gap:16px;flex-wrap:wrap;margin-bottom:28px}
.brand{display:flex;align-items:center;gap:14px}
.brand-logo{width:52px;height:52px;border-radius:16px;display:grid;place-items:center;font-size:26px;
	background:linear-gradient(135deg,#FBBF24,#F59E0B);box-shadow:0 8px 22px rgba(245,158,11,.4)}
.brand h1{font-size:1.5rem;font-weight:700;line-height:1.1}
.brand .sub{font-size:.82rem;color:var(--muted);margin-top:2px}
.topbar .spacer{flex:1}
.state-chip{display:inline-flex;align-items:center;gap:.4rem;padding:.4rem .9rem;border-radius:var(--radius-pill);
	font-size:.78rem;font-weight:600;background:rgba(255,255,255,.6);border:1px solid var(--glass-border)}
.dot{width:8px;height:8px;border-radius:50%;background:var(--sage-500);box-shadow:0 0 0 4px rgba(16,185,129,.18)}
.dot.off{background:var(--amber-500);box-shadow:0 0 0 4px rgba(245,158,11,.18)}
code{background:rgba(254,243,199,.6);padding:1px 7px;border-radius:7px;font-family:'JetBrains Mono',Consolas,monospace;font-size:.78rem;color:var(--brown-900)}

/* stat cards */
.stats{display:grid;grid-template-columns:repeat(4,1fr);gap:16px;margin-bottom:28px}
.stat{padding:22px 20px;position:relative;overflow:hidden}
.stat .ico{position:absolute;right:-6px;top:-6px;width:84px;height:84px;border-radius:50%;
	opacity:.18;filter:blur(6px)}
.stat .ico-amber{background:#FBBF24}
.stat .ico-mint{background:#6EE7B7}
.stat .ico-sage{background:#34D399}
.stat .ico-sand{background:#D6C9B8}
.stat .num{font-size:2.2rem;font-weight:700;font-family:'Plus Jakarta Sans',sans-serif;line-height:1;color:var(--brown-900)}
.stat .lbl{font-size:.82rem;color:var(--muted);margin-top:6px;font-weight:500}

/* tabs */
.tabs{display:flex;gap:8px;margin-bottom:20px;padding:6px;border-radius:var(--radius-pill);
	background:rgba(255,255,255,.5);border:1px solid var(--glass-border);width:fit-content;max-width:100%;overflow:auto}
.tab{padding:.55rem 1.3rem;border-radius:var(--radius-pill);font-size:.9rem;font-weight:600;color:var(--muted);
	transition:all .18s ease;white-space:nowrap}
.tab:hover{color:var(--brown-800);background:rgba(255,255,255,.6)}
.tab.active{background:linear-gradient(135deg,#FBBF24,#F59E0B);color:#fff;box-shadow:0 4px 14px rgba(245,158,11,.4)}

/* table card */
.table-card{padding:8px;overflow:hidden}
table{width:100%;border-collapse:collapse;font-size:.88rem}
thead th{font-size:.72rem;text-transform:uppercase;letter-spacing:.06em;color:var(--muted);font-weight:600;
	padding:14px 16px;text-align:left;background:rgba(254,243,199,.4);border-bottom:1px solid rgba(214,201,184,.4)}
thead th:first-child{border-top-left-radius:18px}
thead th:last-child{border-top-right-radius:18px}
tbody td{padding:14px 16px;border-bottom:1px solid rgba(214,201,184,.3);vertical-align:top}
tbody tr:last-child td{border-bottom:none}
tbody tr{transition:background .15s ease}
tbody tr:hover{background:rgba(255,255,255,.4)}
td.path{max-width:300px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;
	font-family:'JetBrains Mono',Consolas,monospace;font-size:.78rem;color:var(--brown-800)}
/* full absolute path: allow wrapping so long paths stay readable instead of truncating */
td.path-full{max-width:340px;white-space:normal;word-break:break-all;line-height:1.5}
td.actions-cell{white-space:nowrap;text-align:right}
.row-id{font-family:'JetBrains Mono',Consolas,monospace;font-size:.78rem;font-weight:600;
	background:rgba(254,243,199,.6);padding:2px 8px;border-radius:8px;color:var(--brown-900)}
.tag{display:inline-flex;align-items:center;gap:.25rem;padding:.15rem .55rem;border-radius:var(--radius-pill);
	font-size:.68rem;font-weight:700;letter-spacing:.03em;text-transform:uppercase}
.tag-md{background:#FEF3C7;color:#92400E}
.tag-code{background:#D1FAE5;color:#065F46}
.tag-html{background:#FDE68A;color:#92400E}
.tag-active{background:#D1FAE5;color:#065F46}
.tag-stopped{background:#FEE2E2;color:#B91C1C}
.tag-self{background:#EDE9FE;color:#6B21A8}
.link-out{color:var(--brown-800);font-weight:500;border-bottom:1px dashed var(--tan);transition:border-color .15s}
.link-out:hover{border-bottom-style:solid}
.btn-open{display:inline-block;padding:.32rem .8rem;border-radius:10px;font-size:.78rem;font-weight:600;
	background:rgba(254,243,199,.7);color:var(--brown-800);margin-right:6px;transition:all .15s ease;text-decoration:none}
.btn-open:hover{background:#FEF3C7;transform:translateY(-1px)}
.btn-stop{display:inline-block;padding:.32rem .8rem;border-radius:10px;font-size:.78rem;font-weight:600;cursor:pointer;
	background:rgba(254,226,226,.7);color:#B45309;border:1px solid rgba(245,158,11,.2);transition:all .15s ease}
.btn-stop:hover{background:rgba(254,226,226,1);transform:translateY(-1px)}
.muted{color:var(--muted)}
.expired{color:#B91C1C;font-weight:600}
.never{color:var(--sage-500);font-weight:600}
.empty-row td{text-align:center;color:var(--muted);padding:48px 16px;font-size:.95rem}

/* header icon button (gear → opens password dialog) */
.icon-btn{display:inline-grid;place-items:center;padding:.5rem!important;width:38px;height:38px;border-radius:12px}
.icon-btn svg{display:block}

/* password dialog (<dialog> element, no framework).
   overflow:hidden on the dialog itself stops the browser from showing a
   scrollbar when an input gains focus (a known quirk: some engines scroll the
   dialog to bring the focused control into view even when it's already visible).
   The inner .pw-scroll region handles any real overflow instead. */
.pw-dialog{border:none;border-radius:24px;padding:0;width:min(440px,92vw);margin:auto;
	max-height:min(90vh,520px);overflow:hidden;
	background:rgba(255,253,247,.92);backdrop-filter:blur(16px) saturate(120%);-webkit-backdrop-filter:blur(16px) saturate(120%);
	border:1px solid var(--glass-border);box-shadow:0 24px 64px rgba(120,81,42,.22);
	color:var(--brown-900)}
.pw-dialog::backdrop{background:rgba(120,81,42,.32);backdrop-filter:blur(2px)}
.pw-dialog[open]{animation:dialogIn .25s ease-out}
/* neutralise the focus-scroll quirk: keep the dialog pinned while a control inside focuses */
.pw-dialog:focus-within{animation:none}
.pw-dialog-head{display:flex;align-items:center;justify-content:space-between;gap:12px;padding:24px 24px 0}
.pw-dialog-head h3{font-size:1.15rem;font-family:'Plus Jakarta Sans',sans-serif}
.pw-close{background:rgba(255,255,255,.6);border:1px solid var(--glass-border);color:var(--muted);
	width:32px;height:32px;border-radius:10px;cursor:pointer;font-size:.9rem;line-height:1;
	display:grid;place-items:center;transition:all .15s ease}
.pw-close:hover{background:rgba(254,226,226,.7);color:#B91C1C;transform:rotate(90deg)}
.pw-dialog .pw-sub{font-size:.82rem;color:var(--muted);margin:6px 24px 18px}
.pw-dialog form{padding:0 24px 24px}
.pw-grid{display:grid;grid-template-columns:1fr 1fr;gap:14px}
.pw-grid .input{scroll-margin:24px}
.pw-actions{display:flex;gap:10px;justify-content:flex-end;margin-top:18px}
@keyframes dialogIn{from{opacity:0;transform:translateY(16px) scale(.97)}to{opacity:1;transform:translateY(0) scale(1)}}
/* Lock background scroll while the modal is open — prevents the page (and the
   dialog) from jumping/scrolling when an input inside the dialog gets focus. */
body[data-modal-open]{overflow:hidden}
@media(max-width:560px){.pw-grid{grid-template-columns:1fr}}

@media (max-width:900px){
	.stats{grid-template-columns:repeat(2,1fr)}
}
@media (max-width:640px){
	.shell{padding:20px 14px 48px}
	.stats{grid-template-columns:1fr 1fr;gap:10px}
	.stat{padding:16px 14px}
	.stat .num{font-size:1.7rem}
	thead{display:none}
	tbody td{display:flex;justify-content:space-between;gap:12px;padding:10px 14px}
	tbody td::before{content:attr(data-h);font-size:.7rem;text-transform:uppercase;color:var(--muted);font-weight:600}
	tbody tr{display:block;border-radius:16px;background:rgba(255,255,255,.5);margin-bottom:12px;padding:6px}
	td.path{max-width:none}
	td.actions-cell{justify-content:flex-end}
	.pw-grid{grid-template-columns:1fr}
}
</style></head><body>
<div class="blob b1" aria-hidden="true"></div>
<div class="blob b2" aria-hidden="true"></div>
<div class="blob b3" aria-hidden="true"></div>
<div class="app shell">

	<!-- header -->
	<div class="topbar fade-up">
		<div class="brand">
			<div class="brand-logo" aria-hidden="true">🌿</div>
			<div>
				<h1>管理后台</h1>
				<div class="sub">Preview Service · {{DOMAIN}} · <code>{{SELF_SUB}}.{{DOMAIN}}</code></div>
			</div>
		</div>
		<div class="spacer"></div>
		<span class="state-chip"><span class="dot {{FRP_STATE_DOT}}"></span>frp · {{FRP_STATE}}</span>
		<button class="btn btn-ghost btn-sm icon-btn" type="button" aria-label="设置" title="修改密码" onclick="openPw()">
			<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06A1.65 1.65 0 0 0 4.6 15a1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06A1.65 1.65 0 0 0 9 4.6a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06A1.65 1.65 0 0 0 19.4 9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z"/></svg>
		</button>
		<form method="post" action="/admin/logout" style="display:inline">
			<button class="btn btn-ghost btn-sm" type="submit">退出</button>
		</form>
	</div>

	<!-- stats -->
	<div class="stats">
		<div class="glass stat fade-up d1">
			<div class="ico ico-amber" aria-hidden="true"></div>
			<div class="num">{{STAT_PREVIEWS}}</div>
			<div class="lbl">活跃预览链接</div>
		</div>
		<div class="glass stat fade-up d2">
			<div class="ico ico-mint" aria-hidden="true"></div>
			<div class="num">{{STAT_DOWNLOADS}}</div>
			<div class="lbl">下载链接</div>
		</div>
		<div class="glass stat fade-up d3">
			<div class="ico ico-sage" aria-hidden="true"></div>
			<div class="num">{{STAT_PROXIES}}</div>
			<div class="lbl">活跃 frp 代理</div>
		</div>
		<div class="glass stat fade-up d4">
			<div class="ico ico-sand" aria-hidden="true"></div>
			<div class="num">{{STAT_HITS}}</div>
			<div class="lbl">累计访问次数</div>
		</div>
	</div>

	<!-- tabs -->
	<nav class="tabs fade-up d2">
		<a class="tab {{TAB_PREVIEW}}" href="/admin?tab=preview">📄 预览</a>
		<a class="tab {{TAB_DOWNLOAD}}" href="/admin?tab=download">⬇ 下载</a>
		<a class="tab {{TAB_FRP}}" href="/admin?tab=frp">🌐 frp 代理</a>
	</nav>

	<!-- table -->
	<div class="glass table-card fade-up d3">
		<table>
			<thead>{{TABLE_HEAD}}</thead>
			<tbody>{{TABLE_ROWS}}</tbody>
		</table>
	</div>

	<!-- change password: opened from the header gear via a <dialog> -->
	<dialog id="pw-dialog" class="pw-dialog">
		<div class="pw-dialog-head">
			<h3>🔒 修改管理密码</h3>
			<button type="button" class="pw-close" aria-label="关闭" onclick="closePw()">✕</button>
		</div>
		<p class="pw-sub">修改后下次登录生效。建议使用至少 6 位的密码。</p>
		<form method="post" action="/admin/password">
			<div class="pw-grid">
				<div>
					<label for="old">当前密码</label>
					<input class="input" id="old" name="old" type="password" autocomplete="current-password" required>
				</div>
				<div>
					<label for="new">新密码</label>
					<input class="input" id="new" name="new" type="password" autocomplete="new-password" required>
				</div>
			</div>
			<div class="pw-actions">
				<button class="btn btn-ghost" type="button" onclick="closePw()">取消</button>
				<button class="btn btn-primary" type="submit">保存新密码</button>
			</div>
		</form>
	</dialog>

</div>
<script>
// Body-scroll lock while the modal is open: this is the reliable fix for the
// "dialog gains a scrollbar when an input is focused" quirk, which happens
// because the browser scrolls the underlying document to bring the focused
// control into view. Locking body overflow stops that entirely.
(function(){
	var d = document.getElementById('pw-dialog');
	window.openPw = function(){
		d.showModal();
		document.body.setAttribute('data-modal-open','');
	};
	window.closePw = function(){
		d.close();
		document.body.removeAttribute('data-modal-open');
	};
	// Esc key closes the dialog via the browser, but doesn't call closePw —
	// so clear the lock on the dialog's close event regardless of trigger.
	d.addEventListener('close', function(){ document.body.removeAttribute('data-modal-open'); });
	// Clicking the backdrop (outside the dialog content) closes too.
	d.addEventListener('click', function(e){
		if(e.target === d){ window.closePw(); }
	});
})();
</script>
</body></html>`
