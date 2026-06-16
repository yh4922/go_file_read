---
name: preview-link
description: 为本地文件生成在线预览 / 下载链接，或为本地服务创建 frp 内网穿透代理。当用户要求"生成文档链接 / 预览链接 / 下载链接"、"把这份文档分享出去"、"把这个本地服务暴露到公网"、查看现有链接/代理列表、或撤销某个链接时使用本技能。
---

# preview-link

把本地文件 / 本地服务快速变成一个对外可访问的链接。

本技能通过调用本机的 `preview-service` HTTP 接口工作。所有创建/管理接口都只接受**本机**请求（带 `Authorization: Bearer <LOCAL_TOKEN>`），公网只能读取预览。

## 前置准备

服务必须已经在运行（默认 `http://127.0.0.1:8080`）。读取连接信息：

- **API 基址**：环境变量 `PREVIEW_API`，默认 `http://127.0.0.1:8080`
- **本机 Token**：环境变量 `PREVIEW_TOKEN`；若未设置则读取 `~/.preview-service/token`（Windows: `%USERPROFILE%\.preview-service\token`），再退化为服务端的 `data/local.token`

如果上述任意一项缺失，先告诉用户如何启动服务（见文末"服务部署"），不要凭空捏造 URL。

把 token 放进请求头：

```
Authorization: Bearer <PREVIEW_TOKEN>
Content-Type: application/json
```

## 何时触发（必须满足其一）

1. 用户要求把一个**已存在的本地文件**变成在线链接（预览或下载）
2. 用户要求把一个**本地服务 / 端口**暴露到公网（frp 代理）
3. 用户要求**查看**当前已有的预览链接 / 下载链接 / frp 代理
4. 用户要求**撤销 / 停止**某个已有链接或代理

> ⚠️ 仅当文件**确实存在于本地**时才创建链接。先确认路径存在；若文件尚未生成，先完成生成再调用本技能。

## 操作

下面所有示例中 `$API` 代表基址、`$TOK` 代表 token。

### 1. 生成预览链接（推荐入口）

按文件类型自动选择预览方式。**优先用这个**，除非用户明确指定 kind。

```bash
curl -sS -X POST "$API/api/links" \
  -H "Authorization: Bearer $TOK" -H "Content-Type: application/json" \
  -d '{"path":"<绝对路径>","alias":"<可选短别名>","expire_days":7}'
```

可选字段：
- `alias`：自定义短链接名（如 `my-doc`），不填则随机 8 位字符串
- `expire_days`：过期天数，默认 7，设 0 表示永久
- `kind`：强制指定（一般不用，自动识别即可）— `markdown` / `html` / `code` / `download`

自动识别规则：
- `.md/.markdown` → Markdown 渲染（带大纲侧边栏 + 下载按钮）
- `.html/.htm` → 直接原文 HTML 预览
- 已知代码/文本扩展名或可识别文本 → 代码高亮 + 下载按钮
- 二进制 / 未知 → 直链下载

返回示例：

```json
{"id":"6219a6e1","url":"https://preview-svc.frp.yh.run/p/6219a6e1","raw_url":"https://preview-svc.frp.yh.run/p/6219a6e1/raw","kind":"markdown","expires_at":1782110180}
```

向用户输出 **`url`** 字段（这就是预览链接），并附上过期时间。

### 2. 明确要求 HTML 预览

```bash
curl -sS -X POST "$API/api/links" -H "Authorization: Bearer $TOK" -H "Content-Type: application/json" \
  -d '{"path":"<绝对路径>","kind":"html"}'
```

### 3. 明确要求下载链接

```bash
curl -sS -X POST "$API/api/links" -H "Authorization: Bearer $TOK" -H "Content-Type: application/json" \
  -d '{"path":"<绝对路径>","kind":"download"}'
```

输出的 `url` 即下载入口（点击或 curl 都会触发下载）。

### 4. 创建 frp 内网穿透代理

把本地某个服务暴露到公网。

```bash
curl -sS -X POST "$API/api/proxies" -H "Authorization: Bearer $TOK" -H "Content-Type: application/json" \
  -d '{"name":"test-api","target":"127.0.0.1:6655"}'
```

- `name`：唯一名称（字母/数字/横线，1–40 字符），整个服务下唯一
- `target`：`host:port` 或完整 URL（如 `http://localhost:6655`），从中解析出本地 IP+端口
- 也可分开传 `local_ip` + `local_port` 代替 `target`
- `subdomain`：可选子域名；不填则用 `name`。访问地址为 `https://<subdomain>.<BASE_DOMAIN>`

返回示例：

```json
{"name":"test-api","subdomain":"test-api","url":"https://test-api.frp.yh.run"}
```

向用户输出 **`url`**。

### 5. 查看已有列表

```bash
# 所有预览/下载链接（不含已过期）
curl -sS "$API/api/links?kind=markdown" -H "Authorization: Bearer $TOK"
# 所有 frp 代理
curl -sS "$API/api/proxies" -H "Authorization: Bearer $TOK"
```

把结果格式化成表格或清单展示给用户（id/name、类型、文件/目标、过期、访问次数）。

### 6. 撤销 / 停止

```bash
# 撤销一个预览/下载链接（立即 410）
curl -sS -X POST "$API/api/links/<id>/revoke" -H "Authorization: Bearer $TOK"
# 停止一个 frp 代理（移出 frpc 配置并 reload）
curl -sS -X POST "$API/api/proxies/<name>/stop" -H "Authorization: Bearer $TOK"
```

## 输出规范

- **创建成功**：把返回的 `url` 作为可点击链接给用户，附上类型与过期时间。例：
  > 已生成 Markdown 预览链接（7 天后过期）：
  > https://preview-svc.frp.yh.run/p/6219a6e1
- **创建失败**：原样返回服务端的 `error` 字段并附简短说明（如"路径不存在" / "别名已被占用" / "公网不可创建"）。
- **查看列表**：用表格呈现，列：标识、类型、目标、过期、状态。
- 不要捏造 URL，始终使用接口实际返回的 `url`。

## 常见错误

| 现象 | 原因 | 处理 |
|---|---|---|
| `401 missing or invalid local token` | token 错误或缺失 | 检查 `PREVIEW_TOKEN` / token 文件 |
| `403 create/manage endpoints are only callable from the local machine` | 经公网（带 XFF）调用 | 必须在本机调用 |
| `409 alias already in use` | 别名重复 | 换一个别名或不传 alias |
| `connection refused` | 服务没运行 | 参考下方"服务部署" |

## 服务部署（仅在服务未运行时告知用户）

1. 构建 frpc（若 `bin/frpc.exe` 不存在）：
   ```
   cd D:\Project\frp
   go build -o D:\Project\go_file_read\bin\frpc.exe ./cmd/frpc
   ```
2. 配置 `.env`（复制 `.env.example`，填入 `FRPC_SERVER_ADDR` / `FRPC_SERVER_PORT` / `FRPC_TOKEN` / `BASE_DOMAIN`）
3. 启动：
   ```
   cd D:\Project\go_file_read
   go run .
   ```
   首次启动会打印本地 token 并写入 `data/local.token`；管理后台默认密码 `123456`。
