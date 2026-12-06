package main

import (
	"bufio"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// liveSpec mocks the public catalogue origins for check-live. Each request is
// answered from the case tree's preview-dist with the headers Cloudflare Pages
// serves under _headers, unless a rule matches. Nothing leaves the host: both
// implementations reach the mock through an HTTPS proxy (CONNECT) that terminates
// TLS with a certificate from a per-run CA given to them in SSL_CERT_FILE.
type liveSpec struct {
	Rules []liveRule `json:"rules,omitempty"`
}

type liveRule struct {
	Host        string      `json:"host,omitempty"` // "" for any
	Path        string      `json:"path"`           // exact, or "*.ext"
	Status      int         `json:"status,omitempty"`
	Body        *string     `json:"body,omitempty"`
	BodyB64     string      `json:"body_b64,omitempty"`
	BodyReplace []string    `json:"body_replace,omitempty"`
	Set         [][2]string `json:"set,omitempty"`  // replace a header
	Drop        []string    `json:"drop,omitempty"` // remove a header
	Add         [][2]string `json:"add,omitempty"`  // append a header line
	FailFirst   int         `json:"fail_first,omitempty"`
}

type liveServer struct {
	spec     *liveSpec
	root     string
	dir      string
	ln       net.Listener
	caPool   *x509.Certificate
	caKey    *ecdsa.PrivateKey
	mu       sync.Mutex
	certs    map[string]*tls.Certificate
	counts   map[string]int
	requests []string
}

func startLive(spec *liveSpec, root, dir string) (*liveServer, error) {
	s := &liveServer{spec: spec, root: root, dir: dir, certs: map[string]*tls.Certificate{}, counts: map[string]int{}}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "design-system comparison CA"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(24 * time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign | x509.KeyUsageDigitalSignature,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return nil, err
	}
	s.caPool, _ = x509.ParseCertificate(der)
	s.caKey = key
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(dir, "ca.pem"), pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o644); err != nil {
		return nil, err
	}
	s.ln, err = net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	go s.accept()
	return s, nil
}

func (s *liveServer) Env() []string {
	proxy := "http://" + s.ln.Addr().String()
	return []string{"https_proxy=" + proxy, "HTTPS_PROXY=" + proxy, "SSL_CERT_FILE=" + filepath.Join(s.dir, "ca.pem")}
}

func (s *liveServer) Close() { s.ln.Close() }

func (s *liveServer) Requests() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.requests...)
}

func (s *liveServer) cert(host string) (*tls.Certificate, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if c, ok := s.certs[host]; ok {
		return c, nil
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()),
		Subject:      pkix.Name{CommonName: host},
		DNSNames:     []string{host},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, s.caPool, &key.PublicKey, s.caKey)
	if err != nil {
		return nil, err
	}
	c := &tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
	s.certs[host] = c
	return c, nil
}

func (s *liveServer) accept() {
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			return
		}
		go s.tunnel(conn)
	}
}

// tunnel answers one CONNECT, then serves HTTP/1.1 over TLS on the tunnel.
func (s *liveServer) tunnel(conn net.Conn) {
	defer conn.Close()
	br := bufio.NewReader(conn)
	req, err := http.ReadRequest(br)
	if err != nil || req.Method != http.MethodConnect {
		fmt.Fprint(conn, "HTTP/1.1 405 Method Not Allowed\r\nContent-Length: 0\r\nConnection: close\r\n\r\n")
		return
	}
	host, _, _ := net.SplitHostPort(req.Host)
	fmt.Fprint(conn, "HTTP/1.1 200 Connection established\r\n\r\n")
	tlsConn := tls.Server(&bufferedConn{Conn: conn, r: br}, &tls.Config{
		GetCertificate: func(hello *tls.ClientHelloInfo) (*tls.Certificate, error) { return s.cert(hello.ServerName) },
		NextProtos:     []string{"http/1.1"},
	})
	if err := tlsConn.Handshake(); err != nil {
		return
	}
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { s.serve(host, w, r) })}
	srv.Serve(&oneConn{conn: tlsConn, done: make(chan struct{})})
}

type bufferedConn struct {
	net.Conn
	r *bufio.Reader
}

func (c *bufferedConn) Read(p []byte) (int, error) { return c.r.Read(p) }

type oneConn struct {
	conn net.Conn
	once sync.Once
	done chan struct{}
	used bool
}

func (l *oneConn) Accept() (net.Conn, error) {
	if !l.used {
		l.used = true
		return &closeNotify{Conn: l.conn, l: l}, nil
	}
	<-l.done
	return nil, net.ErrClosed
}

func (l *oneConn) Close() error   { l.once.Do(func() { close(l.done) }); return nil }
func (l *oneConn) Addr() net.Addr { return l.conn.LocalAddr() }

type closeNotify struct {
	net.Conn
	l *oneConn
}

func (c *closeNotify) Close() error { c.l.Close(); return c.Conn.Close() }

var contentTypes = map[string]string{
	".html": "text/html; charset=utf-8", ".css": "text/css; charset=utf-8", ".js": "application/javascript",
	".json": "application/json", ".woff2": "font/woff2", ".sha256": "application/octet-stream", ".txt": "text/plain; charset=utf-8",
}

const csp = "default-src 'none'; script-src 'self'; style-src 'self'; font-src 'self'; connect-src 'self'; img-src 'self'; base-uri 'none'; frame-ancestors 'none'"

func (s *liveServer) serve(host string, w http.ResponseWriter, r *http.Request) {
	var hdrs []string
	for k, vs := range r.Header {
		for _, v := range vs {
			hdrs = append(hdrs, k+": "+v)
		}
	}
	sort.Strings(hdrs)
	s.mu.Lock()
	s.requests = append(s.requests, fmt.Sprintf("%s %s %s %s close=%v | %s", r.Method, host, r.Host, r.RequestURI, r.Close, strings.Join(hdrs, " | ")))
	s.mu.Unlock()

	route := r.URL.Path
	file := route
	if file == "/" {
		file = "/index.html"
	}
	status := 200
	body, err := os.ReadFile(filepath.Join(s.root, "preview-dist", filepath.FromSlash(strings.TrimPrefix(file, "/"))))
	if err != nil {
		status, body = 404, []byte("not found")
	}
	header := [][2]string{{"Content-Type", contentTypes[path.Ext(file)]}, {"X-Content-Type-Options", "nosniff"}, {"Content-Security-Policy", csp}, {"Referrer-Policy", "no-referrer"}}
	if strings.HasPrefix(file, "/assets/fonts/") {
		header = append(header, [2]string{"Cache-Control", "public, max-age=31536000, immutable"})
	} else {
		header = append(header, [2]string{"Cache-Control", "public, max-age=0, must-revalidate"})
	}
	for _, rule := range s.spec.Rules {
		if rule.Host != "" && rule.Host != host {
			continue
		}
		if rule.Path != route && !(strings.HasPrefix(rule.Path, "*") && strings.HasSuffix(route, rule.Path[1:])) {
			continue
		}
		if rule.FailFirst > 0 {
			key := host + route
			s.mu.Lock()
			s.counts[key]++
			n := s.counts[key]
			s.mu.Unlock()
			if n <= rule.FailFirst {
				status, body = 503, []byte("busy")
				continue
			}
		}
		if rule.Status != 0 {
			status = rule.Status
		}
		if rule.Body != nil {
			body = []byte(*rule.Body)
		}
		if rule.BodyB64 != "" {
			body, _ = base64.StdEncoding.DecodeString(rule.BodyB64)
		}
		if len(rule.BodyReplace) == 2 {
			body = []byte(strings.Replace(string(body), rule.BodyReplace[0], rule.BodyReplace[1], 1))
		}
		for _, d := range rule.Drop {
			var kept [][2]string
			for _, h := range header {
				if !strings.EqualFold(h[0], d) {
					kept = append(kept, h)
				}
			}
			header = kept
		}
		for _, set := range rule.Set {
			found := false
			for i := range header {
				if strings.EqualFold(header[i][0], set[0]) {
					header[i][1], found = set[1], true
				}
			}
			if !found {
				header = append(header, set)
			}
		}
		header = append(header, rule.Add...)
	}
	for _, h := range header {
		w.Header().Add(h[0], h[1])
	}
	w.Header().Set("Content-Length", fmt.Sprint(len(body)))
	w.WriteHeader(status)
	w.Write(body)
}
