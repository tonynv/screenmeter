package install

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCertsIssueAndReuse(t *testing.T) {
	dir := t.TempDir()
	c := &Certs{Dir: dir, Hosts: []string{"localhost", "127.0.0.1", "10.0.0.90", "studio.local"}}
	cert, err := c.Server()
	if err != nil {
		t.Fatal(err)
	}
	caPEM, err := c.CAPEM()
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caPEM) {
		t.Fatal("ca not PEM")
	}
	for _, h := range c.Hosts {
		if _, err := cert.Leaf.Verify(x509.VerifyOptions{DNSName: h, Roots: pool}); err != nil {
			t.Errorf("%s: %v", h, err)
		}
	}
	if days := cert.Leaf.NotAfter.Sub(cert.Leaf.NotBefore).Hours() / 24; days > 398 {
		t.Errorf("leaf lasts %.0f days, iOS allows 398", days)
	}
	if fi, _ := os.Stat(filepath.Join(dir, "ca.key")); fi.Mode().Perm() != 0o600 {
		t.Errorf("ca.key mode %v", fi.Mode().Perm())
	}

	// Same hosts: the same certificate comes back.
	again, _ := c.Server()
	if !again.Leaf.Equal(cert.Leaf) {
		t.Error("certificate reissued without a reason")
	}
	// A new address: reissued, signed by the same CA.
	c.Hosts = append(c.Hosts, "192.168.1.20")
	moved, _ := c.Server()
	if moved.Leaf.Equal(cert.Leaf) {
		t.Error("certificate not reissued for a new host")
	}
	if caAgain, _ := c.CAPEM(); string(caAgain) != string(caPEM) {
		t.Error("CA changed; phones would have to trust it again")
	}
	// Near expiry: reissued.
	c.Now = func() time.Time { return time.Now().Add(380 * 24 * time.Hour) }
	if late, _ := c.Server(); late.Leaf.Equal(moved.Leaf) {
		t.Error("certificate not renewed near expiry")
	}
}

func TestHandler(t *testing.T) {
	dir := t.TempDir()
	certs := &Certs{Dir: filepath.Join(dir, "tls"), Hosts: []string{"127.0.0.1"}}
	h := &Handler{Dir: dir, TLSPort: 8091, CA: certs.CAPEM}
	get := func(path string) (*http.Response, string) {
		r := httptest.NewRequest("GET", "http://10.0.0.90:8090"+path, nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		b, _ := io.ReadAll(w.Result().Body)
		return w.Result(), string(b)
	}

	// Nothing published yet.
	if res, body := get("/install/"); res.StatusCode != 200 || !strings.Contains(body, "No build") {
		t.Fatalf("page before publish: %d %q", res.StatusCode, body)
	}
	if res, _ := get("/install/manifest.plist"); res.StatusCode != 404 {
		t.Errorf("manifest before publish: %d", res.StatusCode)
	}

	os.WriteFile(filepath.Join(dir, "ScreenMeter.ipa"), []byte("[TEST] ipa"), 0o644)
	os.WriteFile(filepath.Join(dir, "app.json"), []byte(`{"bundleID":"com.tonynv.screenmeter","version":"0.1.0","build":"202612110700","title":"Screen Meter"}`), 0o644)

	_, body := get("/install/")
	want := "itms-services://?action=download-manifest&amp;url=https://10.0.0.90:8091/install/manifest.plist"
	if !strings.Contains(body, want) || !strings.Contains(body, "202612110700") {
		t.Errorf("page missing install link or build:\n%s", body)
	}
	res, body := get("/install/manifest.plist")
	if res.Header.Get("Content-Type") != "text/xml" || !strings.Contains(body, "https://10.0.0.90:8091/install/ScreenMeter.ipa") {
		t.Errorf("manifest: %s\n%s", res.Header.Get("Content-Type"), body)
	}
	if _, body := get("/install/ScreenMeter.ipa"); body != "[TEST] ipa" {
		t.Errorf("ipa body %q", body)
	}
	res, body = get("/install/ca.crt")
	if b, _ := pem.Decode([]byte(body)); b == nil || res.Header.Get("Content-Type") != "application/x-x509-ca-cert" {
		t.Errorf("ca.crt not served as a certificate")
	}
	if res, _ := get("/install/../go.mod"); res.StatusCode != 404 {
		t.Errorf("path outside the install files: %d", res.StatusCode)
	}
	r := httptest.NewRequest("POST", "/install/", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 405 {
		t.Errorf("POST: %d", w.Code)
	}
}

func TestTLSHandshake(t *testing.T) {
	certs := &Certs{Dir: t.TempDir(), Hosts: []string{"127.0.0.1"}}
	cert, err := certs.Server()
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "ok") }))
	srv.TLS = &tls.Config{Certificates: []tls.Certificate{cert}}
	srv.StartTLS()
	defer srv.Close()
	caPEM, _ := certs.CAPEM()
	pool := x509.NewCertPool()
	pool.AppendCertsFromPEM(caPEM)
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool}}}
	res, err := client.Get(srv.URL)
	if err != nil {
		t.Fatalf("a phone that trusts the CA can't connect: %v", err)
	}
	res.Body.Close()
}
