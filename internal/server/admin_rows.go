package server

import (
	"fmt"
	"html"
	"strings"
	"time"

	"preview-service/internal/model"
)

// renderPreviewRows renders markdown/code/html link rows in the organic theme.
func renderPreviewRows(links []model.Link, selfSub string, now time.Time) string {
	if len(links) == 0 {
		return `<tr class="empty-row"><td colspan="6">暂无预览链接 ✨<br><span class="muted">通过本机 API 创建第一个链接吧</span></td></tr>`
	}
	var b strings.Builder
	for _, l := range links {
		badge := kindBadge(l.Kind)
		expires := expiryLabel(l.ExpiresAt, now)
		b.WriteString(`<tr>`)
		fmt.Fprintf(&b, `<td data-h="标识"><span class="row-id">%s</span> %s</td>`, html.EscapeString(l.ID), badge)
		fmt.Fprintf(&b, `<td class="path path-full" data-h="文件路径" title="%s">%s</td>`, html.EscapeString(l.FilePath), html.EscapeString(l.FilePath))
		fmt.Fprintf(&b, `<td data-h="创建于">%s</td>`, humanTime(l.CreatedAt))
		fmt.Fprintf(&b, `<td data-h="过期">%s</td>`, expires)
		fmt.Fprintf(&b, `<td data-h="访问" style="text-align:right">%d</td>`, l.Hits)
		fmt.Fprintf(&b, `<td class="actions-cell" data-h="操作">
			<a class="btn-open" href="/p/%s" target="_blank">打开</a>
			<form method="post" action="/admin/stop-link" style="display:inline" onsubmit="return confirm('停止该链接？')">
				<input type="hidden" name="id" value="%s">
				<button class="btn-stop" type="submit">停止</button>
			</form></td>`, html.EscapeString(l.ID), html.EscapeString(l.ID))
		b.WriteString(`</tr>`)
	}
	return b.String()
}

// renderDownloadRows renders download-kind link rows.
func renderDownloadRows(links []model.Link, selfSub string, now time.Time) string {
	if len(links) == 0 {
		return `<tr class="empty-row"><td colspan="6">暂无下载链接 📦<br><span class="muted">通过本机 API 创建一个下载链接</span></td></tr>`
	}
	var b strings.Builder
	for _, l := range links {
		expires := expiryLabel(l.ExpiresAt, now)
		b.WriteString(`<tr>`)
		fmt.Fprintf(&b, `<td data-h="标识"><span class="row-id">%s</span></td>`, html.EscapeString(l.ID))
		fmt.Fprintf(&b, `<td class="path path-full" data-h="文件路径" title="%s">%s</td>`, html.EscapeString(l.FilePath), html.EscapeString(l.FilePath))
		fmt.Fprintf(&b, `<td data-h="创建于">%s</td>`, humanTime(l.CreatedAt))
		fmt.Fprintf(&b, `<td data-h="过期">%s</td>`, expires)
		fmt.Fprintf(&b, `<td data-h="下载" style="text-align:right">%d</td>`, l.Hits)
		fmt.Fprintf(&b, `<td class="actions-cell" data-h="操作">
			<a class="btn-open" href="/p/%s/raw" target="_blank">下载</a>
			<form method="post" action="/admin/stop-link" style="display:inline" onsubmit="return confirm('停止该链接？')">
				<input type="hidden" name="id" value="%s">
				<button class="btn-stop" type="submit">停止</button>
			</form></td>`, html.EscapeString(l.ID), html.EscapeString(l.ID))
		b.WriteString(`</tr>`)
	}
	return b.String()
}

// renderProxyRows renders frp proxy rows. The self-proxy stop button is shown
// disabled with a "服务自身" tag.
func renderProxyRows(proxies []model.Proxy, selfSub, domain string, now time.Time) string {
	if len(proxies) == 0 {
		return `<tr class="empty-row"><td colspan="6">暂无 frp 代理 🌐<br><span class="muted">通过本机 API 创建一个代理暴露本地服务</span></td></tr>`
	}
	var b strings.Builder
	for _, p := range proxies {
		isSelf := p.Name == selfSub
		url := ""
		if domain != "" {
			url = fmt.Sprintf("https://%s.%s", p.Subdomain, domain)
		}
		statusBadge := `<span class="tag tag-active">active</span>`
		stopCell := fmt.Sprintf(`<form method="post" action="/admin/stop-proxy" style="display:inline" onsubmit="return confirm('停止该代理？')">
				<input type="hidden" name="name" value="%s">
				<button class="btn-stop" type="submit">停止</button>
			</form>`, html.EscapeString(p.Name))
		if p.Status == model.ProxyStopped {
			statusBadge = `<span class="tag tag-stopped">stopped</span>`
			stopCell = `<span class="muted">已停止</span>`
		}
		if isSelf {
			statusBadge += ` <span class="tag tag-self">服务自身</span>`
			stopCell = `<span class="muted">不可停止</span>`
		}
		target := fmt.Sprintf("%s:%d", p.LocalIP, p.LocalPort)
		if p.TargetURL != "" {
			target = html.EscapeString(p.TargetURL) + "<br><span class=\"muted\">" + html.EscapeString(target) + "</span>"
		}
		b.WriteString(`<tr>`)
		fmt.Fprintf(&b, `<td data-h="名称"><span class="row-id">%s</span></td>`, html.EscapeString(p.Name))
		fmt.Fprintf(&b, `<td data-h="本地目标">%s</td>`, target)
		if url != "" {
			fmt.Fprintf(&b, `<td data-h="对外链接"><a class="link-out" href="%s" target="_blank">%s</a></td>`, html.EscapeString(url), html.EscapeString(url))
		} else {
			b.WriteString(`<td data-h="对外链接"><span class="muted">—</span></td>`)
		}
		fmt.Fprintf(&b, `<td data-h="创建于">%s</td>`, humanTime(p.CreatedAt))
		fmt.Fprintf(&b, `<td data-h="状态">%s</td>`, statusBadge)
		fmt.Fprintf(&b, `<td class="actions-cell" data-h="操作">%s</td>`, stopCell)
		b.WriteString(`</tr>`)
	}
	return b.String()
}

func kindBadge(k model.LinkKind) string {
	switch k {
	case model.KindMarkdown:
		return `<span class="tag tag-md">md</span>`
	case model.KindCode:
		return `<span class="tag tag-code">code</span>`
	case model.KindHTML:
		return `<span class="tag tag-html">html</span>`
	}
	return ""
}

func expiryLabel(expiresAt int64, now time.Time) string {
	if expiresAt == 0 {
		return `<span class="never">永久</span>`
	}
	t := time.Unix(expiresAt, 0)
	dur := t.Sub(now)
	if dur <= 0 {
		return `<span class="expired">已过期</span>`
	}
	return fmt.Sprintf(`<span title="%s">%s</span>`, t.Format("2006-01-02 15:04"), humanDuration(dur))
}

func humanTime(t time.Time) string {
	if t.IsZero() {
		return "—"
	}
	return t.Format("2006-01-02 15:04")
}

func humanDuration(d time.Duration) string {
	if d < time.Hour {
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}
	if d < 24*time.Hour {
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
	return fmt.Sprintf("%dd", int(d.Hours()/24))
}
