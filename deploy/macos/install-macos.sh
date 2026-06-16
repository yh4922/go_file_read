#!/bin/bash
#
# install-macos.sh — install preview-service as a user LaunchAgent.
#
# Prerequisites (already done if you followed README's cross-compile section):
#   - ./preview-service        (darwin/arm64 binary)
#   - ./bin/frpc               (darwin/arm64 binary)
#   - ./.env                   (your config, copied from .env.example)
#
# Usage:
#   ./install-macos.sh                 # install to ~/Applications/preview-service
#   ./install-macos.sh /custom/path    # install to a custom absolute path
#
# What it does:
#   1. Copies binary + bin/ + .env + skills/ + deploy/ to the install dir
#   2. Fills in the plist template with absolute paths
#   3. Loads the LaunchAgent (starts now + auto-starts at login)
#   4. Prints the service URL and where logs/token live
#
# Re-running is safe: it stops the old agent, overwrites files, reloads.
#
set -euo pipefail

LABEL="com.user.preview-service"
PLIST_NAME="$LABEL.plist"
HERE="$(cd "$(dirname "$0")" && pwd)"
# Resolve the repo root: this script lives in deploy/macos/
ROOT="$(cd "$HERE/../.." && pwd)"

INSTALL_DIR="${1:-$HOME/Applications/preview-service}"
LOG_DIR="$INSTALL_DIR/logs"
PLIST_SRC="$HERE/$PLIST_NAME"
PLIST_DST="$HOME/Library/LaunchAgents/$PLIST_NAME"

# --- sanity checks ----------------------------------------------------------
if [[ "$(uname)" != "Darwin" ]]; then
  echo "ERROR: this installer is for macOS. Run it on the Mac, not on Windows/Linux."
  exit 1
fi
if [[ ! -x "$ROOT/preview-service" ]]; then
  # Allow the binary name to carry a -darwin-arm64 suffix during initial setup.
  if [[ -x "$ROOT/preview-service-darwin-arm64" ]]; then
    echo "NOTE: renaming preview-service-darwin-arm64 -> preview-service"
    mv "$ROOT/preview-service-darwin-arm64" "$ROOT/preview-service"
  else
    echo "ERROR: $ROOT/preview-service not found or not executable."
    echo "       Build/copy it first (see README cross-compile section), then chmod +x."
    exit 1
  fi
fi
if [[ ! -x "$ROOT/bin/frpc" ]]; then
  if [[ -x "$ROOT/bin/frpc-darwin-arm64" ]]; then
    echo "NOTE: renaming bin/frpc-darwin-arm64 -> bin/frpc"
    mv "$ROOT/bin/frpc-darwin-arm64" "$ROOT/bin/frpc"
  else
    echo "WARN: bin/frpc not found. The service will start in local-only mode."
    echo "      Set FRP_ENABLED=false in .env, or build frpc and re-run."
  fi
fi
if [[ ! -f "$ROOT/.env" ]]; then
  echo "WARN: no .env found. Copying .env.example — EDIT IT before relying on frp."
  cp "$ROOT/.env.example" "$ROOT/.env"
fi

# --- stop existing agent if loaded ------------------------------------------
if launchctl list "$LABEL" >/dev/null 2>&1; then
  echo "Stopping existing agent…"
  launchctl bootout "gui/$(id -u)/$LABEL" 2>/dev/null || \
    launchctl unload "$PLIST_DST" 2>/dev/null || true
fi

# --- install files ----------------------------------------------------------
echo "Installing to: $INSTALL_DIR"
mkdir -p "$INSTALL_DIR/bin" "$INSTALL_DIR/logs" "$INSTALL_DIR/data" "$INSTALL_DIR/deploy/macos"
mkdir -p "$HOME/Library/LaunchAgents"

cp "$ROOT/preview-service" "$INSTALL_DIR/preview-service"
chmod +x "$INSTALL_DIR/preview-service"
[[ -x "$ROOT/bin/frpc" ]] && cp "$ROOT/bin/frpc" "$INSTALL_DIR/bin/frpc" && chmod +x "$INSTALL_DIR/bin/frpc"
cp "$ROOT/.env" "$INSTALL_DIR/.env"
[[ -d "$ROOT/skills" ]] && cp -R "$ROOT/skills" "$INSTALL_DIR/skills"
cp "$PLIST_SRC" "$INSTALL_DIR/deploy/macos/$PLIST_NAME"

# --- fill in the plist template ---------------------------------------------
echo "Writing plist to: $PLIST_DST"
# macOS sed needs -i '' (empty backup suffix). Template uses literal placeholders.
sed -e "s|{{INSTALL_DIR}}|$INSTALL_DIR|g" \
    -e "s|{{LOG_DIR}}|$LOG_DIR|g" \
    -e "s|{{HOME}}|$HOME|g" \
    "$PLIST_SRC" > "$PLIST_DST"

# --- load & start -----------------------------------------------------------
echo "Loading LaunchAgent…"
# bootout/bootstrap is the modern API (macOS 10.10+); fall back to load for safety.
if ! launchctl bootstrap "gui/$(id -u)" "$PLIST_DST" 2>/dev/null; then
  launchctl load -w "$PLIST_DST"
fi

sleep 2

# --- report -----------------------------------------------------------------
echo ""
echo "✅ Installed and started."
echo ""
PORT="$(grep -E '^PORT=' "$INSTALL_DIR/.env" | cut -d= -f2 | tr -d '[:space:]')"
PORT="${PORT:-8080}"
BASE="$(grep -E '^BASE_DOMAIN=' "$INSTALL_DIR/.env" | cut -d= -f2 | tr -d '[:space:]')"
SELF="$(grep -E '^FRPC_SELF_SUBDOMAIN=' "$INSTALL_DIR/.env" | cut -d= -f2 | tr -d '[:space:]')"
SELF="${SELF:-preview-svc}"

echo "Local:    http://127.0.0.1:$PORT"
if [[ -n "$BASE" ]]; then
  echo "Public:   https://$SELF.$BASE   (after frpc connects)"
fi
echo "Admin:    http://127.0.0.1:$PORT/admin  (default password: 123456)"
echo ""
echo "Logs:         $LOG_DIR/preview-service.out.log"
echo "              $LOG_DIR/preview-service.err.log"
echo "frpc log:     $INSTALL_DIR/data/frpc.log"
echo "Local token:  $INSTALL_DIR/data/local.token"
echo ""
echo "Manage with:"
echo "  $INSTALL_DIR/deploy/macos/status-macos.sh     # check status & tail logs"
echo "  $INSTALL_DIR/deploy/macos/uninstall-macos.sh  # stop & remove"
echo "  launchctl kickstart -k gui/$(id -u)/$LABEL    # restart"
