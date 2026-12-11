// Package install serves the Screen Meter iPhone app over the home network
// for an over-the-air install, with no App Store and no TestFlight, the same
// way Orange Mic and Heater do it.
//
//	GET /install/                  the page: certificate, then Install
//	GET /install/ca.crt            this Mac's certificate authority (once per iPhone)
//	GET /install/manifest.plist    what iOS reads to install (served over HTTPS)
//	GET /install/ScreenMeter.ipa   the app (served over HTTPS)
//	GET /install/icon.png          its icon
//
// iOS installs an app only from an HTTPS manifest that it trusts, so the
// server also listens with TLS, using a certificate from a small authority it
// makes for itself in its data folder. Each iPhone installs and trusts that
// authority once. Its key never leaves the Mac.
//
// utility/ota-publish.sh builds the app and puts ScreenMeter.ipa, app.json
// and icon.png in the install folder.
package install

import (
	"encoding/json"
	"fmt"
	"html"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// App is what app.json beside the .ipa says about the build.
type App struct {
	BundleID string `json:"bundleID"`
	Version  string `json:"version"`
	Build    string `json:"build"`
	Title    string `json:"title"`
}

// Handler serves /install/ from Dir. TLSPort is where the HTTPS listener is,
// so a page opened over plain HTTP can point iOS at the HTTPS manifest.
type Handler struct {
	Dir     string
	TLSPort int
	CA      func() ([]byte, error) // the authority's certificate, PEM
}

// Published returns the app in Dir, or nil when none has been published.
func (h *Handler) Published() *App {
	if _, err := os.Stat(filepath.Join(h.Dir, "ScreenMeter.ipa")); err != nil {
		return nil
	}
	a := &App{BundleID: "com.tonynv.screenmeter", Version: "0.1.0", Build: "1", Title: "Screen Meter"}
	if b, err := os.ReadFile(filepath.Join(h.Dir, "app.json")); err == nil {
		_ = json.Unmarshal(b, a)
	}
	return a
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	app := h.Published()
	secure := h.secureBase(r)
	switch strings.TrimPrefix(r.URL.Path, "/install/") {
	case "":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, page(app, secure))
	case "ca.crt":
		pem, err := h.CA()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/x-x509-ca-cert")
		w.Header().Set("Content-Disposition", `attachment; filename="Screen-Meter-CA.crt"`)
		w.Write(pem)
	case "manifest.plist":
		if app == nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/xml")
		fmt.Fprint(w, Manifest(app, secure))
	case "ScreenMeter.ipa":
		if app == nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		http.ServeFile(w, r, filepath.Join(h.Dir, "ScreenMeter.ipa"))
	case "icon.png":
		w.Header().Set("Content-Type", "image/png")
		http.ServeFile(w, r, filepath.Join(h.Dir, "icon.png"))
	default:
		http.NotFound(w, r)
	}
}

// secureBase is the HTTPS address of /install/ on the host the phone used.
func (h *Handler) secureBase(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.Host)
	if err != nil {
		host = r.Host
	}
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	return "https://" + host + ":" + strconv.Itoa(h.TLSPort) + "/install/"
}

// Manifest is the itms-services manifest for app, with files under base.
func Manifest(app *App, base string) string {
	x := func(s string) string { return html.EscapeString(s) }
	return `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict><key>items</key><array><dict>
  <key>assets</key><array>
    <dict><key>kind</key><string>software-package</string><key>url</key><string>` + x(base) + `ScreenMeter.ipa</string></dict>
    <dict><key>kind</key><string>display-image</string><key>url</key><string>` + x(base) + `icon.png</string></dict>
    <dict><key>kind</key><string>full-size-image</string><key>url</key><string>` + x(base) + `icon.png</string></dict>
  </array>
  <key>metadata</key><dict>
    <key>bundle-identifier</key><string>` + x(app.BundleID) + `</string>
    <key>bundle-version</key><string>` + x(app.Version) + `</string>
    <key>kind</key><string>software</string>
    <key>title</key><string>` + x(app.Title) + `</string>
  </dict>
</dict></array></dict></plist>
`
}

func page(app *App, secure string) string {
	x := html.EscapeString
	body := `<p class="note">No build has been published yet. Run <code>utility/ota-publish.sh</code> on the Mac.</p>`
	if app != nil {
		body = `<div class="ver">Version ` + x(app.Version) + ` · build ` + x(app.Build) + `</div>
<a class="btn" href="itms-services://?action=download-manifest&amp;url=` + x(secure) + `manifest.plist">Install on this iPhone</a>`
	}
	return `<!doctype html><html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover"><title>Install Screen Meter</title>
<style>
body{margin:0;background:#FFF8F0;color:#2B2118;font:15px/1.45 -apple-system,system-ui,sans-serif}
main{max-width:560px;margin:0 auto;padding:32px 20px}
h1{font-size:30px;font-weight:900;color:#FF7A2F;margin:0}
.ver{color:#8A7A6B;font-size:13px;margin-top:6px}
.btn{display:flex;align-items:center;justify-content:center;height:56px;margin:20px 0 8px;border-radius:14px;background:#FF7A2F;color:#fff;font-weight:800;text-decoration:none}
.step{background:#fff;border:1px solid #F0E4D6;border-radius:16px;padding:14px 16px;margin-top:14px}
.note{color:#8A7A6B;font-size:13px}a{color:#FF7A2F}
</style></head><body><main>
<h1>Screen Meter</h1>
` + body + `
<div class="step"><b>First time on this iPhone?</b>
<p class="note">1. Open this page in Safari and download the <a href="ca.crt">Screen Meter certificate</a>.<br>
2. Settings, General, VPN &amp; Device Management: install the downloaded profile.<br>
3. Settings, General, About, Certificate Trust Settings: turn on Screen Meter Local CA.<br>
4. Come back here and tap Install.</p></div>
<p class="note">The app installs only on iPhones registered to the developer team.</p>
</main></body></html>
`
}
