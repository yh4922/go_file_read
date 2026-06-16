#!/usr/bin/env bash
# 一个示例 shell 脚本，用于测试 bash 代码高亮。
set -euo pipefail

APP_NAME="preview-service"
PORT="${PORT:-8099}"
LOG_FILE="./data/app.log"

log() {
    local level="$1"; shift
    local msg="$*"
    echo "[$(date '+%Y-%m-%d %H:%M:%S')] [$level] $msg" | tee -a "$LOG_FILE"
}

start() {
    log INFO "starting $APP_NAME on port $PORT..."
    if [[ ! -d "./data" ]]; then
        mkdir -p ./data
        log DEBUG "created data directory"
    fi
    ./$APP_NAME 2>&1 | tee -a "$LOG_FILE"
}

stop() {
    local pid
    pid=$(pgrep -f "$APP_NAME" || true)
    if [[ -z "$pid" ]]; then
        log WARN "no running $APP_NAME process"
        return 0
    fi
    log INFO "stopping $APP_NAME (pid=$pid)"
    kill -TERM "$pid"
}

case "${1:-start}" in
    start)   start ;;
    stop)    stop ;;
    restart) stop; sleep 1; start ;;
    *)       echo "usage: $0 {start|stop|restart}"; exit 1 ;;
esac
