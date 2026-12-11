#!/usr/bin/env bash
# Runs the Screen Meter server on this Mac as a launchd agent that starts at login and restarts if it stops.
#   ./utility/install-launchd.sh [host]   host or VPN name the phones use, added to the HTTPS certificate
# utility/ota-publish.sh calls this; run it alone after changing only the server.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
LABEL=com.tonynv.screenmeter.server
DATA="$HOME/.screen-meter"; BIN="$DATA/bin"; LOGS="$DATA/logs"
mkdir -p "$BIN" "$LOGS"
[[ -x "$BIN/screenmeter-server" ]] || (cd "$ROOT" && go build -o "$BIN/screenmeter-server" ./api/cmd/server)
PLIST="$HOME/Library/LaunchAgents/$LABEL.plist"; DOMAIN="gui/$(id -u)"
launchctl bootout "$DOMAIN/$LABEL" 2>/dev/null || true
cat > "$PLIST" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>Label</key><string>$LABEL</string>
  <key>ProgramArguments</key><array><string>$BIN/screenmeter-server</string>
    <string>-db</string><string>$DATA/screenmeter.db</string><string>-data</string><string>$DATA</string>
    <string>-tls-hosts</string><string>${1:-}</string></array>
  <key>RunAtLoad</key><true/><key>KeepAlive</key><true/>
  <key>StandardOutPath</key><string>$LOGS/server.log</string>
  <key>StandardErrorPath</key><string>$LOGS/server.log</string>
</dict></plist>
PLIST
plutil -lint -s "$PLIST"
launchctl bootstrap "$DOMAIN" "$PLIST"
for _ in 1 2 3 4 5 6 7 8 9 10; do curl -fsS http://127.0.0.1:8090/healthz >/dev/null 2>&1 && break; sleep 0.5; done
echo "==> Screen Meter server running (logs: $LOGS/server.log)"
