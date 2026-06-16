#!/bin/bash
#
# uninstall-macos.sh — stop and remove the preview-service LaunchAgent.
#
# Keeps the install dir + data by default (so you keep your links/db/token).
# Pass --purge to also delete the install directory.
#
set -euo pipefail

LABEL="com.user.preview-service"
INSTALL_DIR="${PREVIEW_INSTALL_DIR:-$HOME/Applications/preview-service}"
PLIST_DST="$HOME/Library/LaunchAgents/$LABEL.plist"
PURGE=0

if [[ "${1:-}" == "--purge" ]]; then
  PURGE=1
fi

if launchctl list "$LABEL" >/dev/null 2>&1; then
  echo "Stopping agent…"
  launchctl bootout "gui/$(id -u)/$LABEL" 2>/dev/null || \
    launchctl unload "$PLIST_DST" 2>/dev/null || true
else
  echo "Agent not loaded."
fi

if [[ -f "$PLIST_DST" ]]; then
  rm -f "$PLIST_DST"
  echo "Removed plist: $PLIST_DST"
fi

if [[ $PURGE -eq 1 && -d "$INSTALL_DIR" ]]; then
  echo "Purging install dir: $INSTALL_DIR"
  rm -rf "$INSTALL_DIR"
  echo "Done (data + binary removed)."
else
  echo "Kept install dir: $INSTALL_DIR"
  echo "  (re-run with --purge to also delete binary + data)"
fi
