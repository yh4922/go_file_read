#!/bin/bash
#
# status-macos.sh — show preview-service LaunchAgent status and tail logs.
#
# Usage:
#   ./status-macos.sh            # one-shot status
#   ./status-macos.sh -f         # follow logs (Ctrl-C to stop)
#
set -euo pipefail

LABEL="com.user.preview-service"
INSTALL_DIR="${PREVIEW_INSTALL_DIR:-$HOME/Applications/preview-service}"
LOG_DIR="$INSTALL_DIR/logs"
FOLLOW=0

if [[ "${1:-}" == "-f" || "${1:-}" == "--follow" ]]; then
  FOLLOW=1
fi

if ! launchctl list "$LABEL" >/dev/null 2>&1; then
  echo "❌ Agent '$LABEL' is NOT loaded."
  echo "   Install with: $INSTALL_DIR/deploy/macos/install-macos.sh"
  exit 1
fi

# launchctl list prints: PID, last exit status, label
INFO="$(launchctl list "$LABEL")"
PID="$(echo "$INFO" | awk 'NR==1{print $1}')"
EXIT="$(echo "$INFO" | awk 'NR==1{print $2}')"

echo "Label:       $LABEL"
if [[ "$PID" != "-" && -n "$PID" ]]; then
  echo "Status:      ✅ running (PID $PID)"
else
  echo "Status:      ⚠️  not running (last exit: ${EXIT:-unknown})"
fi

PORT="$(grep -E '^PORT=' "$INSTALL_DIR/.env" 2>/dev/null | cut -d= -f2 | tr -d '[:space:]')"
PORT="${PORT:-8080}"
echo "Health:      $(curl -s -o /dev/null -w '%{http_code}' "http://127.0.0.1:$PORT/healthz" 2>/dev/null || echo 'n/a') http://127.0.0.1:$PORT/healthz"
echo ""
echo "Install dir: $INSTALL_DIR"
echo "Out log:     $LOG_DIR/preview-service.out.log"
echo "Err log:     $LOG_DIR/preview-service.err.log"
echo "frpc log:    $INSTALL_DIR/data/frpc.log"

if [[ $FOLLOW -eq 1 ]]; then
  echo ""
  echo "--- following logs (Ctrl-C to stop) ---"
  tail -F "$LOG_DIR/preview-service.out.log" "$LOG_DIR/preview-service.err.log" 2>/dev/null || true
fi
