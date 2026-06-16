# Preview Service

一个把**本地文件**变成在线预览/下载链接、并把**本地服务**通过 frp 暴露到公网的小服务。

- 📄 文档预览：Markdown（大纲 + 下载）/ HTML / 代码高亮 / 直链下载
- 🔗 短链：自定义别名或随机字符串，可设过期时间（默认 7 天）
- 🌐 内置 frpc：启动即生成对外预览入口，可按需为任意本地服务创建公网代理
- 🔒 本机鉴权：创建/管理接口仅本机可调（XFF + Bearer Token），公网只能访问链接
- 🛠 管理后台：密码登录，分类查看预览/下载/frp 代理，支持停止（不可创建）
- 🤖 配套 AI Skill：自然语言触发，生成链接 / 创建代理 / 查看列表

## 快速开始

### 1. 构建 frpc（首次）

服务以子进程方式管理 frpc，需要把 frpc 二进制放到 `bin/`。从本机已有的 frp 源码构建：

```bat
cd D:\Project\frp
go build -o D:\Project\go_file_read\bin\frpc.exe ./cmd/frpc
```

> 如果你只想本地预览、不需要公网可达，可跳过这步并把 `FRP_ENABLED=false`。

> 二进制名按平台自适应：Windows 用 `bin/frpc.exe`，macOS/Linux 用 `bin/frpc`。无需改 `FRPC_BIN`，除非你放在别处。

### 2. 配置

复制 `.env.example` 为 `.env`，至少填入：

```
BASE_DOMAIN=frp.yh.run
FRPC_SERVER_ADDR=<frps IP>
FRPC_SERVER_PORT=7000
FRPC_TOKEN=<frps token>
```

### 3. 运行

```bat
cd D:\Project\go_file_read
go run .
```

启动后控制台会打印：

- 本地 token（同时写入 `data/local.token`）—— 调用创建接口时用作 `Authorization: Bearer <token>`
- frpc 对外入口：`https://preview-svc.<BASE_DOMAIN>`
- 监听地址与管理后台默认密码（`123456`）

## 预览类型

| 文件 | 预览方式 |
|---|---|
| `.md / .markdown` | Markdown 渲染（大纲侧边栏 + 下载按钮 + 代码块高亮） |
| `.html / .htm` | 原文 HTML 透传 |
| 代码 / 文本（`.go .py .json .yaml ...`） | Chroma 代码高亮 + 下载按钮 |
| 二进制 / 未知 | 直链下载（`Content-Disposition: attachment`） |

类型可自动识别，也可在创建时用 `kind` 强制指定。

## 接口

所有创建/管理接口需本机调用（无 `X-Forwarded-For`）并带 `Authorization: Bearer <LOCAL_TOKEN>`。

### 创建预览 / 下载链接

```bash
curl -X POST http://127.0.0.1:8080/api/links \
  -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"path":"D:\\docs\\report.md","alias":"report","expire_days":7}'
```

字段：`path`（必填，绝对路径）、`alias?`、`expire_days?`（0=永久）、`kind?`（`markdown`/`html`/`code`/`download`，省略自动识别）。

返回：`{id, url, raw_url, kind, expires_at}`

### 创建 frp 代理

```bash
curl -X POST http://127.0.0.1:8080/api/proxies \
  -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"name":"test-api","target":"127.0.0.1:6655"}'
```

字段：`name`（唯一）、`target`（`host:port` 或 URL）或 `local_ip`+`local_port`、`subdomain?`（默认用 `name`）。
访问地址：`https://<subdomain>.<BASE_DOMAIN>`。

### 列表 / 撤销

```bash
GET  /api/links?kind=markdown            # 预览/下载链接列表
GET  /api/proxies                        # frp 代理列表
POST /api/links/{id}/revoke              # 撤销链接（立即 410）
POST /api/proxies/{name}/stop            # 停止代理（移出 frpc 配置并 reload）
```

### 公开访问（任何人）

```
GET /p/{id}       # 预览入口（按类型分发）
GET /p/{id}/raw   # 原始内容 / 下载
GET /healthz
```

## 管理后台

```
http://127.0.0.1:8080/admin     # 或经公网 https://preview-svc.<BASE_DOMAIN>/admin
```

默认密码 `123456`（首启后存数据库，可在后台修改）。三个 Tab：

- **预览**：markdown / code / html 链接
- **下载**：下载类链接
- **frp 代理**：所有代理（含状态、停止按钮）

> 后台**只能查看和停止**，不能创建（创建走本机 API / Skill）。

## frpc 工作机制

- 服务启动时把自身（`localPort=PORT`，`subdomain=preview-svc`）和数据库中所有 `active` 代理写入 `data/frpc.toml`，并以子进程启动 frpc
- 新增/停止代理 → 服务全量重写 `frpc.toml` → 调 frpc 本地 admin 的 `GET /api/reload` 热生效（不重启进程）
- frpc 异常退出会被看门狗自动重启（指数退避）
- 所有 frpc 日志写入 `data/frpc.log`

## 配置项（环境变量 / .env）

| 变量 | 默认 | 说明 |
|---|---|---|
| `PORT` | `8080` | 本地监听端口 |
| `BASE_DOMAIN` | — | 对外根域名（frp 模式必填） |
| `LOCAL_TOKEN` | 首启随机 | 本机 API Bearer token |
| `ADMIN_PASSWORD` | `123456` | 管理后台密码（首启后存 DB） |
| `FRP_ENABLED` | `true` | 是否启用 frpc |
| `FRPC_BIN` | `./bin/frpc.exe` | frpc 二进制路径 |
| `FRPC_SERVER_ADDR` | — | frps 地址（frp 模式必填） |
| `FRPC_SERVER_PORT` | `7000` | frps 端口 |
| `FRPC_TOKEN` | — | frps token（frp 模式必填） |
| `FRPC_ADMIN_PORT` | `7400` | frpc 本地 admin 端口 |
| `FRPC_SELF_SUBDOMAIN` | `preview-svc` | 服务自身对外子域名 |
| `DEFAULT_EXPIRE_DAYS` | `7` | 链接默认过期天数 |
| `DATA_DIR` | `./data` | db/token/toml/log 目录 |

## 数据目录

```
data/
├─ preview.db       # SQLite（links / proxies / settings 表）
├─ local.token      # 本机 token（权限 0600）
├─ frpc.toml        # frpc 配置（自动生成，勿手改）
└─ frpc.log         # frpc 运行日志
```

## AI Skill

`skills/preview-link/SKILL.md` 提供自然语言触发能力，典型场景：

- 文档输出完成后："把这个文档分享出去" → 生成预览链接
- "给这个本地服务一个公网地址" → 创建 frp 代理
- "现在有哪些活跃的链接？" → 列表展示
- "把这个链接撤掉" → 撤销

Skill 通过 `curl` 调用本机接口，token 从 `PREVIEW_TOKEN` 环境变量或 `~/.preview-service/token` 读取。

## 交叉编译（编译给 macOS Apple Silicon / Linux）

本项目**无 cgo 依赖**（SQLite 用纯 Go 的 `modernc.org/sqlite`，其余依赖也都是纯 Go），可从任意平台直接交叉编译。平台相关代码已用 `runtime.GOOS` 与构建标签隔离：

- frpc 二进制名：Windows → `bin/frpc.exe`，unix → `bin/frpc`（`internal/config/platform.go`）
- 优雅停止 frpc：unix 走 `SIGTERM` + 3s 超时回退 `SIGKILL`，Windows 直接 `Kill`（`internal/frp/signal_{unix,windows}.go`）
- HTTP 信号处理：`SIGINT` / `SIGTERM` 在两个平台都正常（标准库已处理）

### 编译为 macOS arm64（Apple Silicon）

在 Windows 上（或任何有 Go 的机器）执行：

```bat
:: 编译服务本体
cd D:\Project\go_file_read
set GOOS=darwin
set GOARCH=arm64
set CGO_ENABLED=0
go build -o preview-service-darwin-arm64 .

:: 编译配套的 frpc
cd D:\Project\frp
go build -o D:\Project\go_file_read\bin\frpc-darwin-arm64 ./cmd/frpc
```

### 编译为 Linux amd64

```bat
set GOOS=linux
set GOARCH=amd64
set CGO_ENABLED=0
go build -o preview-service-linux-amd64 .
```

### 部署到 macOS

把 `preview-service-darwin-arm64` 和 `bin/frpc-darwin-arm64` 拷到 Mac 上，重命名 / 软链成默认名（或用 `.env` 的 `FRPC_BIN` 指定）：

```bash
mkdir -p ~/preview && cd ~/preview
mv preview-service-darwin-arm64 preview-service
mkdir -p bin && mv frpc-darwin-arm64 bin/frpc
chmod +x preview-service bin/frpc
# macOS Gatekeeper 可能拦截未签名二进制：xattr -dr com.apple.quarantine preview-service bin/frpc
./preview-service
```

> 在 Mac 上首次运行若提示"无法验证开发者"，`xattr -dr com.apple.quarantine <文件>` 去隔离即可（或 System Settings → Privacy 里允许）。这是 macOS 对未签名二进制的通用限制，与服务无关。

## macOS 开机自启动（LaunchAgent）

仓库自带 launchd 部署脚本，把服务装成用户级 LaunchAgent——**登录后自动启动，崩溃自动重启**。装在 `~/Applications/preview-service/`，无需 sudo。

### 前置

先按上面「编译为 macOS arm64」产出到 Mac 上，确保目录里有：

```
preview-service              # darwin/arm64 二进制（已 chmod +x）
bin/frpc                     # darwin/arm64 frpc
.env                         # 配置（复制 .env.example 并填好）
deploy/macos/                # 安装脚本 + plist 模板（仓库自带）
```

二进制文件需要可执行权限，安装脚本会处理，但首次拷贝后建议确认：

```bash
chmod +x preview-service bin/frpc
```

### 安装

```bash
cd ~/path/to/preview-service   # 即仓库根目录（含 deploy/macos/）
./deploy/macos/install-macos.sh
```

脚本会：
1. 把 `preview-service` / `bin/` / `.env` / `skills/` / `deploy/` 拷到 `~/Applications/preview-service/`
2. 用你的绝对路径填充 plist 模板，写到 `~/Library/LaunchAgents/com.user.preview-service.plist`
3. `launchctl bootstrap` 加载并立即启动
4. 打印本地/公网地址、日志位置、token 位置

**开机自启**靠 plist 里的 `RunAtLoad=true`（登录即启）+ `KeepAlive`（崩溃重启）+ `ThrottleInterval=10s`（避免崩溃死循环）。

### 管理

```bash
# 查看状态（PID / 健康检查 / 日志路径）
~/Applications/preview-service/deploy/macos/status-macos.sh

# 实时跟踪日志（Ctrl-C 退出）
~/Applications/preview-service/deploy/macos/status-macos.sh -f

# 手动重启
launchctl kickstart -k gui/$(id -u)/com.user.preview-service

# 停止 + 卸载（保留 data/ 数据）
~/Applications/preview-service/deploy/macos/uninstall-macos.sh

# 彻底删除（含二进制和数据）
~/Applications/preview-service/deploy/macos/uninstall-macos.sh --purge
```

### 改配置后生效

编辑 `~/Applications/preview-service/.env`，然后重启 agent：

```bash
launchctl kickstart -k gui/$(id -u)/com.user.preview-service
```

> 注意：`KeepAlive` 配置成「仅异常退出时重启」——如果你**主动** `launchctl kill` 或进程正常退出（exit 0），launchd 不会重启它。崩溃（非 0 退出）才会自动拉起。这是预期行为，防止你 `uninstall` 后又被拉起来。

### 日志位置

| 日志 | 路径 |
|---|---|
| 服务 stdout | `~/Applications/preview-service/logs/preview-service.out.log` |
| 服务 stderr | `~/Applications/preview-service/logs/preview-service.err.log` |
| frpc | `~/Applications/preview-service/data/frpc.log` |
| 本机 token | `~/Applications/preview-service/data/local.token` |

> macOS launchd 不做日志轮转。如需轮转可装 `newsyslog` 规则或用 `logrotate`（homebrew）。日志量不大，一般无需处理。

### 升级二进制

```bash
# 在构建机上重新交叉编译，拷到 Mac 后：
cp preview-service ~/Applications/preview-service/preview-service
chmod +x ~/Applications/preview-service/preview-service
launchctl kickstart -k gui/$(id -u)/com.user.preview-service
```

### 关于 LaunchDaemon（系统级，开机即启）

如果需要**无需登录就启动**（远程服务器场景），把 plist 改装为 LaunchDaemon：

- plist 放 `/Library/LaunchDaemons/`，Label 改 `com.user.preview-service`（不带 user 前缀也行）
- 用 `sudo ./install-macos.sh` 安装，需调整 plist 加 `<key>UserName</key><string>youruser</string>` 降权运行（避免 root 访问你用户目录的文件出权限错）
- 这超出默认脚本的覆盖范围，需手动调整。一般单用户 Mac 用 LaunchAgent 就够了。

## 目录结构

```
go_file_read/
├─ main.go
├─ go.mod
├─ .env.example
├─ bin/frpc                # 你构建的 frpc（Windows 为 frpc.exe）
├─ data/                   # 运行期生成
├─ deploy/macos/           # LaunchAgent 部署：plist 模板 + 安装/卸载/状态脚本
├─ skills/preview-link/    # AI Skill
└─ internal/
   ├─ config/   # env + .env 加载 + 平台适配（platform.go）
   ├─ model/    # 数据结构
   ├─ store/    # SQLite 存储层
   ├─ detect/   # 文件类型 / 语言识别
   ├─ preview/  # markdown / code / html / download 渲染
   ├─ frp/      # frpc 子进程 + 配置 + reload + 跨平台信号
   └─ server/   # HTTP 路由 / 中间件 / admin UI
```

## 安全说明

- **公网不可创建**：经 frp 进来的请求带 `X-Forwarded-For`，创建类接口直接 403
- **本机需 token**：本机请求还需正确 Bearer Token，防止本机其它进程误用
- **管理后台**：密码 bcrypt 存储，会话 cookie `HttpOnly` + `SameSite=Lax`
- **HTML 预览**：原样输出用户自己的文件（sandbox 由浏览器同源策略约束）；如需更强隔离可后续加 CSP / iframe sandbox
