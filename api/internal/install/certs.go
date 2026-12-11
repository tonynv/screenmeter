package install

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

// CAName is the name iPhones show in Certificate Trust Settings.
const CAName = "Screen Meter Local CA"

// Certs keeps the local certificate authority and the server certificate in
// Dir (mode 0700). The CA is made once and lasts 10 years; the server
// certificate is reissued when the host names change or it is within 30 days
// of expiry (iOS accepts at most 398 days).
type Certs struct {
	Dir   string
	Hosts []string // DNS names and IP addresses the server is reached at
	Now   func() time.Time

	mu     sync.Mutex
	cached *tls.Certificate
}

func (c *Certs) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

// CAPEM returns the authority's certificate, making the authority if needed.
func (c *Certs) CAPEM() ([]byte, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, _, err := c.ca(); err != nil {
		return nil, err
	}
	return os.ReadFile(filepath.Join(c.Dir, "ca.crt"))
}

// Server returns the TLS certificate for the server, issuing it if needed.
func (c *Certs) Server() (tls.Certificate, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.server()
}

// ServerFor is Server for a new list of hosts, safe to call on every TLS
// handshake: it reissues only when the hosts or the date call for it.
func (c *Certs) ServerFor(hosts []string) (*tls.Certificate, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Hosts = hosts
	if c.cached != nil && c.fresh(c.cached.Leaf) {
		return c.cached, nil
	}
	cert, err := c.server()
	if err != nil {
		return nil, err
	}
	c.cached = &cert
	return c.cached, nil
}

func (c *Certs) server() (tls.Certificate, error) {
	crtPath, keyPath := filepath.Join(c.Dir, "server.crt"), filepath.Join(c.Dir, "server.key")
	if cert, err := tls.LoadX509KeyPair(crtPath, keyPath); err == nil && c.fresh(cert.Leaf) {
		return cert, nil
	}
	ca, caKey, err := c.ca()
	if err != nil {
		return tls.Certificate{}, err
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, err
	}
	tmpl := &x509.Certificate{
		SerialNumber: serial(),
		Subject:      pkix.Name{CommonName: "Screen Meter server"},
		NotBefore:    c.now().Add(-time.Hour),
		NotAfter:     c.now().Add(397 * 24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	for _, h := range c.Hosts {
		if ip := net.ParseIP(h); ip != nil {
			tmpl.IPAddresses = append(tmpl.IPAddresses, ip)
		} else if h != "" {
			tmpl.DNSNames = append(tmpl.DNSNames, h)
		}
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, ca, &key.PublicKey, caKey)
	if err != nil {
		return tls.Certificate{}, err
	}
	if err := writePEM(crtPath, "CERTIFICATE", der); err != nil {
		return tls.Certificate{}, err
	}
	kb, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return tls.Certificate{}, err
	}
	if err := writePEM(keyPath, "EC PRIVATE KEY", kb); err != nil {
		return tls.Certificate{}, err
	}
	return tls.LoadX509KeyPair(crtPath, keyPath)
}

// fresh reports whether leaf covers every host and has 30 days or more left.
func (c *Certs) fresh(leaf *x509.Certificate) bool {
	if leaf == nil || c.now().Add(30*24*time.Hour).After(leaf.NotAfter) {
		return false
	}
	for _, h := range c.Hosts {
		if h != "" && leaf.VerifyHostname(h) != nil {
			return false
		}
	}
	return true
}

func (c *Certs) ca() (*x509.Certificate, *ecdsa.PrivateKey, error) {
	if err := os.MkdirAll(c.Dir, 0o700); err != nil {
		return nil, nil, err
	}
	crtPath, keyPath := filepath.Join(c.Dir, "ca.crt"), filepath.Join(c.Dir, "ca.key")
	if crt, key, err := loadCA(crtPath, keyPath); err == nil {
		return crt, key, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, nil, fmt.Errorf("read CA: %w", err)
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	tmpl := &x509.Certificate{
		SerialNumber:          serial(),
		Subject:               pkix.Name{CommonName: CAName, Organization: []string{"Screen Meter"}},
		NotBefore:             c.now().Add(-time.Hour),
		NotAfter:              c.now().AddDate(10, 0, 0),
		IsCA:                  true,
		BasicConstraintsValid: true,
		MaxPathLenZero:        true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return nil, nil, err
	}
	kb, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return nil, nil, err
	}
	if err := writePEM(keyPath, "EC PRIVATE KEY", kb); err != nil {
		return nil, nil, err
	}
	if err := writePEM(crtPath, "CERTIFICATE", der); err != nil {
		return nil, nil, err
	}
	return loadCA(crtPath, keyPath)
}

func loadCA(crtPath, keyPath string) (*x509.Certificate, *ecdsa.PrivateKey, error) {
	cb, err := os.ReadFile(crtPath)
	if err != nil {
		return nil, nil, err
	}
	kb, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, nil, err
	}
	cp, _ := pem.Decode(cb)
	kp, _ := pem.Decode(kb)
	if cp == nil || kp == nil {
		return nil, nil, errors.New("bad PEM")
	}
	crt, err := x509.ParseCertificate(cp.Bytes)
	if err != nil {
		return nil, nil, err
	}
	key, err := x509.ParseECPrivateKey(kp.Bytes)
	if err != nil {
		return nil, nil, err
	}
	return crt, key, nil
}

func writePEM(path, typ string, der []byte) error {
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if err := pem.Encode(f, &pem.Block{Type: typ, Bytes: der}); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func serial() *big.Int {
	n, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 126))
	return n
}

// LocalHosts lists this machine's names and non-loopback addresses, plus any
// extra names given (such as a VPN host name), without duplicates.
func LocalHosts(extra ...string) []string {
	hosts := []string{"localhost", "127.0.0.1"}
	if h, err := os.Hostname(); err == nil && h != "" {
		hosts = append(hosts, h)
		if !slices.Contains(hosts, h+".local") && filepath.Ext(h) == "" {
			hosts = append(hosts, h+".local")
		}
	}
	if addrs, err := net.InterfaceAddrs(); err == nil {
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok && !n.IP.IsLoopback() && !n.IP.IsLinkLocalUnicast() {
				hosts = append(hosts, n.IP.String())
			}
		}
	}
	hosts = append(hosts, extra...)
	out := hosts[:0]
	for _, h := range hosts {
		if h != "" && !slices.Contains(out, h) {
			out = append(out, h)
		}
	}
	return out
}
