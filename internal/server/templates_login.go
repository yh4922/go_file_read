package server

import "preview-service/internal/ui"

// adminLoginPage is the password login screen in the organic-flow theme.
// {{ERR}} is substituted with a message on a failed attempt (empty by default).
const adminLoginPage = `<!doctype html>
<html lang="zh-CN"><head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>登录 · Preview Service</title>
<style>` + ui.CSS + `
.login-wrap{min-height:100vh;display:flex;align-items:center;justify-content:center;padding:24px}
.login-card{width:100%;max-width:420px;padding:48px 40px}
.login-brand{display:flex;align-items:center;gap:14px;margin-bottom:8px}
.login-logo{width:56px;height:56px;border-radius:18px;display:grid;place-items:center;
	background:linear-gradient(135deg,#FBBF24,#F59E0B);box-shadow:0 8px 24px rgba(245,158,11,.4);font-size:28px}
.login-card h1{font-size:1.7rem;font-weight:700;margin-top:8px}
.login-sub{color:var(--muted);font-size:.95rem;margin:.4rem 0 2rem}
.login-err{background:rgba(254,226,226,.7);color:#92400E;border:1px solid rgba(245,158,11,.25);
	padding:.7rem 1rem;border-radius:14px;font-size:.85rem;margin-bottom:1.2rem}
.login-err:empty{display:none}
.login-foot{margin-top:1.8rem;font-size:.8rem;color:var(--muted);text-align:center}
.login-foot a{color:var(--brown-800);font-weight:600}
.login-card .btn{width:100%;margin-top:.4rem}
</style></head><body>
<div class="blob b1" aria-hidden="true"></div>
<div class="blob b2" aria-hidden="true"></div>
<div class="blob b3" aria-hidden="true"></div>
<div class="app login-wrap">
	<form class="glass login-card fade-up" method="post" action="/admin/login">
		<div class="login-brand">
			<div class="login-logo" aria-hidden="true">🌿</div>
			<div>
				<h1>欢迎回来</h1>
				<p class="login-sub">Preview Service 管理后台</p>
			</div>
		</div>
		<label for="pw">管理密码</label>
		<input class="input" id="pw" name="password" type="password" autocomplete="current-password" autofocus required>
		<div class="login-err">{{ERR}}</div>
		<button class="btn btn-primary" type="submit">登 录 →</button>
		<p class="login-foot">仅查看与停止 · 创建请走本机 API · <a href="/">返回首页</a></p>
	</form>
</div>
</body></html>`
