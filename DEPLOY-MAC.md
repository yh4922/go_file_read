# macOS 部署指南

从零开始，在你的 Mac 上部署 preview-service 并设置开机自启动。全程在 Mac 终端操作，无需 Windows。

## 前置条件

- Mac（Apple Silicon 或 Intel 均可）
- 已安装 Git：`git --version`（没有则 `brew install git`）
- 已安装 Go 1.24+：`go version`（没有则从 [go.dev/dl](https://go.dev/dl/) 下载安装，或 `brew install go`）

```bash
# 验证环境
git --version   # >= 2.x
go version      # >= go1.24
```

---

## 第一步：克隆仓库

```bash
cd ~
git clone <你的仓库地址> preview-service
cd preview-service
```

> 如果仓库还没推到远程，也可以把项目目录整个拷到 Mac 上（U盘/空投/scp），效果一样。

---

## 第二步：编译服务

```bash
# 编译服务本体（生成 ./preview-service，Mac 原生可执行文件）
go build -o preview-service .

# 验证编译成功
./preview-service --help 2>&1 || ls -la preview-service
```

编译产物是一个约 37MB 的 `preview-service` 二进制（含嵌入的 Monaco/KaTeX/Mermaid 资源）。

---

## 第三步：编译 frpc（公网穿透需要）

服务以子进程方式管理 frpc。如果你的 frps 服务端已就绪且需要公网可达，需要构建 frpc：

**方式 A：从 frp 源码编译（推荐，版本匹配）**

```bash
# 如果你本地有 frp 源码（和开发机同一个版本）
cd /path/to/frp
go build -o /path/to/preview-service/bin/frpc ./cmd/frpc
cd /path/to/preview-service
```

**方式 B：下载官方 frpc 二进制**

```bash
# 查看 frp 版本（本项目基于 v0.66.0 开发）
# 到 https://github.com/fatedier/frp/releases 下载对应版本的 darwin_arm64 包
mkdir -p bin
# 示例（Apple Silicon）：
curl -L -o /tmp/frp.tar.gz https://github.com/fatedier/frp/releases/download/v0.66.0/frp_0.66.0_darwin_arm64.tar.gz
tar xzf /tmp/frp.tar.gz -C /tmp
cp /tmp/frp_0.66.0_darwin_arm64/frpc bin/frpc
chmod +x bin/frpc
```

**方式 C：不需要公网（本地模式）**

如果只是本地预览、不需要公网访问，跳过 frpc 构建，在 `.env` 里设 `FRP_ENABLED=false` 即可。

---

## 第四步：配置

```bash
cp .env.example .env
```

编辑 `.env`，至少设置以下项：

```bash
# 必填：对外根域名（用于拼接公网链接）
BASE_DOMAIN=frp.yh.run

# 必填（公网模式）：frps 连接信息
FRP_ENABLED=true
FRPC_SERVER_ADDR=你的frps地址
FRPC_SERVER_PORT=7000
FRPC_TOKEN=你的frps-token

# 可选：服务自身对外子域名（默认 preview-svc）
FRPC_SELF_SUBDOMAIN=preview-svc

# 可选：管理后台密码（默认 123456，首次启动后可在 /admin 修改）
ADMIN_PASSWORD=你的强密码

# 可选：本机监听端口（默认 8080）
PORT=8080
```

> **本地模式**：如果不需要公网，设 `FRP_ENABLED=false`，只填 `PORT` 和 `ADMIN_PASSWORD` 即可。

---

## 第五步：首次运行验证

```bash
./preview-service
```

看到类似输出表示成功：

```
local token written to data/local.token
frpc started; public URL: https://preview-svc.frp.yh.run
preview-service listening on http://0.0.0.0:8080
```

**验证**：

```bash
# 健康检查
curl http://127.0.0.1:8080/healthz
# 应返回 {"frp_enabled":true,"ok":true}

# 浏览器打开管理后台
open http://127.0.0.1:8080/admin
# 输入密码登录，确认能看到仪表盘

# 查看本地 token（创建链接时需要）
cat data/local.token
```

确认一切正常后，按 `Ctrl+C` 停止，进入下一步设置开机自启动。

---

## 第六步：设置开机自启动（LaunchAgent）

项目自带部署脚本，一键安装为用户级 LaunchAgent（登录后自动启动 + 崩溃自动重启）。

```bash
./deploy/macos/install-macos.sh
```

脚本会自动完成：
1. 把二进制 + 配置 + 脚本拷到 `~/Applications/preview-service/`
2. 用你的绝对路径填充 plist，写入 `~/Library/LaunchAgents/com.user.preview-service.plist`
3. 加载并立即启动服务
4. 打印访问地址、日志位置、token 位置

### 验证自启动

```bash
# 查看服务状态
~/Applications/preview-service/deploy/macos/status-macos.sh

# 重启/登出后，服务应自动运行
launchctl list | grep preview-service
# 应显示一行 com.user.preview-service，PID 非 - 表示在运行
```

---

## 日常管理

安装后，所有操作通过以下命令完成（无需 sudo）：

```bash
# 查看状态（PID / 健康检查 / 日志路径）
~/Applications/preview-service/deploy/macos/status-macos.sh

# 实时跟踪日志
~/Applications/preview-service/deploy/macos/status-macos.sh -f

# 手动重启
launchctl kickstart -k gui/$(id -u)/com.user.preview-service

# 修改配置后生效（编辑 .env 后执行）
launchctl kickstart -k gui/$(id -u)/com.user.preview-service

# 停止 + 卸载（保留 data/ 数据）
~/Applications/preview-service/deploy/macos/uninstall-macos.sh

# 彻底删除（含二进制和数据）
~/Applications/preview-service/deploy/macos/uninstall-macos.sh --purge
```

---

## 日志位置

| 日志 | 路径 |
|---|---|
| 服务 stdout | `~/Applications/preview-service/logs/preview-service.out.log` |
| 服务 stderr | `~/Applications/preview-service/logs/preview-service.err.log` |
| frpc | `~/Applications/preview-service/data/frpc.log` |
| 本机 token | `~/Applications/preview-service/data/local.token` |

---

## 升级

```bash
cd ~/preview-service          # 回到克隆的仓库
git pull                      # 拉取最新代码
go build -o preview-service . # 重新编译

# 拷贝新二进制到安装位置
cp preview-service ~/Applications/preview-service/preview-service
chmod +x ~/Applications/preview-service/preview-service

# 重启服务生效
launchctl kickstart -k gui/$(id -u)/com.user.preview-service
```

> macOS 可能拦截未签名二进制（Gatekeeper）：
> ```bash
> xattr -dr com.apple.quarantine ~/Applications/preview-service/preview-service
> xattr -dr com.apple.quarantine ~/Applications/preview-service/bin/frpc
> ```

---

## 快速参考

| 操作 | 命令 |
|---|---|
| 本地访问 | `http://127.0.0.1:8080` |
| 管理后台 | `http://127.0.0.1:8080/admin` |
| 公网入口 | `https://preview-svc.<BASE_DOMAIN>` |
| 创建链接 | `POST http://127.0.0.1:8080/api/links`（需 token） |
| 创建代理 | `POST http://127.0.0.1:8080/api/proxies`（需 token） |
| 查看状态 | `~/Applications/preview-service/deploy/macos/status-macos.sh` |
| 重启 | `launchctl kickstart -k gui/$(id -u)/com.user.preview-service` |
| 卸载 | `~/Applications/preview-service/deploy/macos/uninstall-macos.sh` |

---

## 故障排查

**服务没启动**

```bash
# 检查 launchd 状态
launchctl list | grep preview-service
# PID 为 - 表示未运行，查看日志找原因
cat ~/Applications/preview-service/logs/preview-service.err.log
```

**frpc 连接失败**

```bash
# 查看 frpc 日志
tail -50 ~/Applications/preview-service/data/frpc.log
# 常见原因：FRPC_SERVER_ADDR/PORT/TOKEN 不对，或 frps 未运行
```

**端口被占用**

修改 `.env` 里的 `PORT`，重启服务。

**Gatekeeper 拦截**

```bash
xattr -dr com.apple.quarantine ~/Applications/preview-service/preview-service
xattr -dr com.apple.quarantine ~/Applications/preview-service/bin/frpc
```

**改了 .env 不生效**

LaunchAgent 缓存了旧进程，需要重启：
```bash
launchctl kickstart -k gui/$(id -u)/com.user.preview-service
```
