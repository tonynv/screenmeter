// Command server runs the Screen Meter API and the iPhone install page.
//
//	go run ./api/cmd/server -db screenmeter.db
//
// Plain HTTP on -addr (:8090) is for the web preview and the simulator. HTTPS
// on -tls-addr (:8091) is what iPhones use, for the API and for installing
// the app, with a certificate from the local authority in -data.
package main

import (
	"context"
	"crypto/tls"
	"errors"
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/tonynv/screenmeter/api/internal/httpapi"
	"github.com/tonynv/screenmeter/api/internal/install"
	"github.com/tonynv/screenmeter/api/store"
)

func main() {
	home, _ := os.UserHomeDir()
	addr := flag.String("addr", ":8090", "HTTP listen address")
	tlsAddr := flag.String("tls-addr", ":8091", "HTTPS listen address for iPhones (empty to turn off)")
	data := flag.String("data", filepath.Join(home, ".screen-meter"), "folder for the certificates and the published app")
	tlsHosts := flag.String("tls-hosts", "", "extra host names for the certificate, comma separated (such as a VPN name)")
	dbPath := flag.String("db", "screenmeter.db", "SQLite database file")
	flag.Parse()

	st, err := store.Open(*dbPath)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer st.Close()

	certs := &install.Certs{Dir: filepath.Join(*data, "tls"), Hosts: install.LocalHosts(split(*tlsHosts)...)}
	inst := &install.Handler{Dir: filepath.Join(*data, "ios"), TLSPort: port(*tlsAddr), CA: certs.CAPEM}
	mux := http.NewServeMux()
	mux.Handle("/install/", inst)
	mux.Handle("/", (&httpapi.Server{Store: st}).Routes())

	servers := []*http.Server{{Addr: *addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}}
	go serve(servers[0], func() error { return servers[0].ListenAndServe() }, "http")

	if *tlsAddr != "" {
		if _, err := certs.Server(); err != nil {
			log.Fatalf("certificate: %v", err)
		}
		s := &http.Server{
			Addr: *tlsAddr, Handler: mux, ReadHeaderTimeout: 5 * time.Second,
			// Reissues the certificate when the Mac's address changes or it nears expiry.
			TLSConfig: &tls.Config{MinVersion: tls.VersionTLS12, GetCertificate: func(*tls.ClientHelloInfo) (*tls.Certificate, error) {
				return certs.ServerFor(install.LocalHosts(split(*tlsHosts)...))
			}},
		}
		servers = append(servers, s)
		go serve(s, func() error { return s.ListenAndServeTLS("", "") }, "https")
		log.Printf("install page: http://<this Mac>%s/install/ (certificate covers %s)", *addr, strings.Join(certs.Hosts, ", "))
	}
	log.Printf("Screen Meter API on %s (db %s)", *addr, *dbPath)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, s := range servers {
		_ = s.Shutdown(ctx)
	}
}

func serve(s *http.Server, run func() error, kind string) {
	log.Printf("%s listening on %s", kind, s.Addr)
	if err := run(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func split(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func port(addr string) int {
	_, p, err := net.SplitHostPort(addr)
	if err != nil {
		return 0
	}
	n, _ := strconv.Atoi(p)
	return n
}
