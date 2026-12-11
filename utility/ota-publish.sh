#!/usr/bin/env bash
# Publishes Screen Meter to the registered iPhones over the air, from this Mac (no App Store, no TestFlight),
# the same way Orange Mic and Heater are delivered.
#   ./utility/ota-publish.sh [host]     host the phones use to reach this Mac, e.g. 10.0.0.90 (default: this Mac's IP)
# Steps: build and (re)start the Screen Meter server as a launchd agent (HTTP :8090, HTTPS :8091), seed the [MOCK]
# family the first time, generate the iOS project with its three Screen Time extensions, archive it, export a
# development-signed .ipa for the team's registered devices (App Store Connect key from secret_mgr), and put it on
# the server's install page.
# Safe to re-run: each run makes a new build number (UTC time) and replaces the published app.
# On the phone: open http://<host>:8090/install/ in Safari, trust the certificate once, then tap Install.
#
# Why a development build: Screen Time (Family Controls) is allowed in development builds right away. Ad hoc,
# TestFlight and App Store builds need Apple to approve the Family Controls (Distribution) entitlement first.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
TEAM=KZWKV6U343
LABEL=com.tonynv.screenmeter.server
DATA="$HOME/.screen-meter"; BIN="$DATA/bin"; IOS="$DATA/ios"; LOGS="$DATA/logs"
HTTP_PORT=8090; TLS_PORT=8091
die() { printf 'Stopped: %s\n' "$*" >&2; exit 1; }
say() { printf '==> %s\n' "$*"; }
for c in xcodebuild pod npm go secret_mgr; do command -v "$c" >/dev/null || die "$c is missing"; done
HOST="${1:-$(ipconfig getifaddr en0 2>/dev/null || ipconfig getifaddr en1 2>/dev/null || true)}"
[[ -n "$HOST" ]] || die "pass the address the phones use to reach this Mac, e.g. ./utility/ota-publish.sh 10.0.0.90"
mkdir -p "$BIN" "$IOS" "$LOGS"; chmod 700 "$DATA"

# --- server ---------------------------------------------------------------------------------------------------
say "building the server"
(cd "$ROOT" && go test ./... >/dev/null) || die "Go tests fail; fix them before publishing"
(cd "$ROOT" && go build -o "$BIN/screenmeter-server" ./api/cmd/server)
if [[ ! -f "$DATA/screenmeter.db" ]]; then
  say "first run: seeding the [MOCK] Rivera family"
  (cd "$ROOT" && go run ./utility/seed -db "$DATA/screenmeter.db")
fi
"$ROOT/utility/install-launchd.sh" "$HOST"
curl -fsS "http://127.0.0.1:$HTTP_PORT/healthz" >/dev/null || die "the server didn't start (see $LOGS/server.log)"

# --- app ------------------------------------------------------------------------------------------------------
BUILD=$(date -u +%Y%m%d%H%M)
VERSION=$(python3 -I -c 'import json,sys;print(json.load(open(sys.argv[1]))["expo"]["version"])' "$ROOT/app/app.json")
cd "$ROOT/app"
say "installing JS packages and generating the iOS project"
npm ci --no-audit --no-fund >/dev/null
CI=1 npx expo prebuild --platform ios --no-install --clean >/dev/null
# Prebuild writes a fixed CFBundleVersion of 1; take it from the build setting so the app, its extensions and the
# install manifest all carry this run's build number.
/usr/libexec/PlistBuddy -c 'Set :CFBundleVersion $(CURRENT_PROJECT_VERSION)' ios/ScreenMeter/Info.plist
(cd ios && pod install >/dev/null)

say "archiving $VERSION ($BUILD), talking to https://$HOST:$TLS_PORT"
rm -rf ios/build/ScreenMeter.xcarchive
# Ad hoc signed here so the archive keeps its entitlements (Family Controls, the App Group shared with the
# extensions); the export below re-signs everything with the team's development signing.
EXPO_PUBLIC_API_URL="https://$HOST:$TLS_PORT" \
xcodebuild -workspace ios/ScreenMeter.xcworkspace -scheme ScreenMeter -configuration Release -destination 'generic/platform=iOS' \
  -archivePath ios/build/ScreenMeter.xcarchive CURRENT_PROJECT_VERSION="$BUILD" DEVELOPMENT_TEAM=$TEAM \
  CODE_SIGN_STYLE=Manual CODE_SIGN_IDENTITY=- PROVISIONING_PROFILE_SPECIFIER= AD_HOC_CODE_SIGNING_ALLOWED=YES archive -quiet

for n in ASC_ADMIN_KEY_ID ASC_ADMIN_KEY_P8_BASE64 NOTARY_ISSUER_ID; do secret_mgr enable "$n" >/dev/null 2>&1 || true; done
eval "$(secret_mgr load)"
[[ -n "${ASC_ADMIN_KEY_ID:-}" && -n "${ASC_ADMIN_KEY_P8_BASE64:-}" && -n "${NOTARY_ISSUER_ID:-}" ]] || die "App Store Connect key not in secret_mgr"
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT
(umask 077; printf '%s' "$ASC_ADMIN_KEY_P8_BASE64" | base64 --decode > "$work/AuthKey_$ASC_ADMIN_KEY_ID.p8")
cat > "$work/export.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>method</key><string>debugging</string>
  <key>signingStyle</key><string>automatic</string>
  <key>teamID</key><string>$TEAM</string>
  <key>thinning</key><string>&lt;none&gt;</string>
</dict></plist>
PLIST
say "exporting the .ipa (Apple signs it for the team's registered devices)"
xcodebuild -exportArchive -archivePath ios/build/ScreenMeter.xcarchive -exportOptionsPlist "$work/export.plist" \
  -exportPath "$work/export" -allowProvisioningUpdates -authenticationKeyPath "$work/AuthKey_$ASC_ADMIN_KEY_ID.p8" \
  -authenticationKeyID "$ASC_ADMIN_KEY_ID" -authenticationKeyIssuerID "$NOTARY_ISSUER_ID" -quiet

# --- publish --------------------------------------------------------------------------------------------------
say "publishing to the install page"
cp "$work/export/ScreenMeter.ipa" "$IOS/ScreenMeter.ipa.new"
sips -z 512 512 "$ROOT/app/assets/icon.png" --out "$IOS/icon.png" >/dev/null
printf '{"bundleID":"com.tonynv.screenmeter","version":"%s","build":"%s","title":"Screen Meter"}\n' "$VERSION" "$BUILD" > "$IOS/app.json.new"
mv "$IOS/ScreenMeter.ipa.new" "$IOS/ScreenMeter.ipa"
mv "$IOS/app.json.new" "$IOS/app.json"
say "done: Screen Meter $VERSION ($BUILD) at http://$HOST:$HTTP_PORT/install/"
