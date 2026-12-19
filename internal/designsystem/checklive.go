package designsystem

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/abakuc/design-system/internal/difflib"
	"github.com/abakuc/design-system/internal/pyerr"
)

// ApprovedOrigins are the only origins check-live.py accepts.
var ApprovedOrigins = []string{"https://design.abakuc.com", "https://abakuc-design-system.pages.dev"}

// LiveOptions carry check-live.py's fixed timings; tests shorten them.
type LiveOptions struct {
	Attempts int
	Sleep    time.Duration
	Timeout  time.Duration
	Stdout   io.Writer
}

// DefaultLiveOptions are check-live.py's values: 12 attempts, 5 s apart, with a
// 30 s socket timeout.
func DefaultLiveOptions(stdout io.Writer) LiveOptions {
	return LiveOptions{Attempts: 12, Sleep: 5 * time.Second, Timeout: 30 * time.Second, Stdout: stdout}
}

// CheckLive is check-live.py: compare every file of ./preview-dist (except _headers)
// with the bytes and security headers each origin serves.
func CheckLive(origins []string, o LiveOptions) {
	root := "preview-dist"
	var files []string
	if exists(root) {
		for _, rel := range rglobFiles(root) {
			if filepath.Base(rel) != "_headers" {
				files = append(files, rel)
			}
		}
	}
	if len(files) == 0 {
		pyerr.SystemExit("No verified catalogue artifact")
	}
	client := liveClient(o.Timeout)
	for _, origin := range origins {
		approved := false
		for _, a := range ApprovedOrigins {
			approved = approved || origin == a
		}
		if !approved {
			pyerr.SystemExit("Unapproved deployment origin")
		}
		for _, rel := range files {
			route := rel
			if route == "index.html" {
				route = ""
			}
			shown := route
			if shown == "" {
				shown = "/"
			}
			path := filepath.Join(root, filepath.FromSlash(rel))
			var body []byte
			for attempt := 0; attempt < o.Attempts; attempt++ {
				var err *pyerr.Exception
				body, err = fetchOnce(client, origin+"/"+route, path, rel, shown, attempt == o.Attempts-1, o.Stdout)
				if err == nil {
					break
				}
				if attempt == o.Attempts-1 {
					panic(err)
				}
				time.Sleep(o.Sleep)
			}
			sum := sha256.Sum256(body)
			fmt.Fprintln(o.Stdout, origin, shown, hex.EncodeToString(sum[:]))
		}
	}
}

func fetchOnce(client *http.Client, target, path, rel, shown string, last bool, stdout io.Writer) (body []byte, exc *pyerr.Exception) {
	defer func() {
		if r := recover(); r != nil {
			e, ok := r.(*pyerr.Exception)
			if !ok {
				panic(r)
			}
			exc = e
		}
	}()
	req, err := http.NewRequest("GET", target, nil)
	if err != nil {
		return nil, &pyerr.Exception{Class: "ValueError", Msg: err.Error()}
	}
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("User-Agent", "Abakuc-Catalogue-Verification/1.0")
	req.Header.Set("Accept-Encoding", "identity")
	req.Close = true
	resp, err := client.Do(req)
	if err != nil {
		return nil, urlError(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		reason := strings.TrimSpace(strings.TrimPrefix(resp.Status, fmt.Sprint(resp.StatusCode)))
		return nil, &pyerr.Exception{Class: "urllib.error.HTTPError", Msg: fmt.Sprintf("HTTP Error %d: %s", resp.StatusCode, reason)}
	}
	body, err = io.ReadAll(resp.Body)
	if err != nil {
		return nil, urlError(err)
	}
	local := readBytes(path)
	if !bytes.Equal(body, local) {
		if last && suffix(filepath.Base(rel)) == ".html" {
			a := difflib.SplitLines(readText(path), true)
			b := difflib.SplitLines(decodeReplace(body), true)
			fmt.Fprintln(stdout, difflib.UnifiedDiff(a, b, "", ""))
		}
		return nil, &pyerr.Exception{Class: "AssertionError", Msg: "Byte mismatch: " + shown}
	}
	assertion := &pyerr.Exception{Class: "AssertionError"}
	if rel == "index.html" && !protectsHTML(resp.Header) {
		return nil, &pyerr.Exception{Class: "AssertionError", Msg: "Catalogue HTML requires Cache-Control: public, no-transform"}
	}
	if headerGet(resp.Header, "X-Content-Type-Options") != "nosniff" {
		return nil, assertion
	}
	if !strings.Contains(headerGet(resp.Header, "Content-Security-Policy"), "font-src 'self'") {
		return nil, assertion
	}
	if suffix(filepath.Base(rel)) == ".woff2" {
		if contentType(resp.Header) != "font/woff2" {
			return nil, assertion
		}
		if !strings.Contains(headerGet(resp.Header, "Cache-Control"), "immutable") {
			return nil, assertion
		}
	}
	return body, nil
}

func headerGet(h http.Header, name string) string {
	if v := h.Values(name); len(v) > 0 {
		return v[0]
	}
	return ""
}

// contentType is email.message.Message.get_content_type.
func contentType(h http.Header) string {
	v := h.Values("Content-Type")
	if len(v) == 0 {
		return "text/plain"
	}
	ctype, _, _ := strings.Cut(v[0], ";")
	ctype = strings.ToLower(pyStrip(ctype))
	if strings.Count(ctype, "/") != 1 {
		return "text/plain"
	}
	return ctype
}

func urlError(err error) *pyerr.Exception {
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return &pyerr.Exception{Class: "TimeoutError", Msg: "The read operation timed out"}
	}
	var ue *url.Error
	if errors.As(err, &ue) {
		err = ue.Err
	}
	return &pyerr.Exception{Class: "urllib.error.URLError", Msg: "<urlopen error " + err.Error() + ">"}
}

// liveClient follows redirects like urllib and applies the timeout to each socket
// operation, as Python's socket timeout does, rather than to the whole request.
func liveClient(timeout time.Duration) *http.Client {
	dialer := &net.Dialer{Timeout: timeout}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		c, err := dialer.DialContext(ctx, network, addr)
		if err != nil {
			return nil, err
		}
		return &deadlineConn{Conn: c, timeout: timeout}, nil
	}
	transport.TLSHandshakeTimeout = timeout
	transport.ResponseHeaderTimeout = timeout
	transport.DisableCompression = true
	// Clone can inherit h2 in TLSClientConfig even when the HTTP/2 handler
	// is disabled. Advertise only the protocol this verifier speaks.
	transport.Protocols = new(http.Protocols)
	transport.Protocols.SetHTTP1(true)
	if transport.TLSClientConfig != nil {
		transport.TLSClientConfig.NextProtos = []string{"http/1.1"}
	}
	return &http.Client{Transport: transport}
}

type deadlineConn struct {
	net.Conn
	timeout time.Duration
}

func (c *deadlineConn) Read(p []byte) (int, error) {
	c.Conn.SetReadDeadline(time.Now().Add(c.timeout))
	return c.Conn.Read(p)
}

func (c *deadlineConn) Write(p []byte) (int, error) {
	c.Conn.SetWriteDeadline(time.Now().Add(c.timeout))
	return c.Conn.Write(p)
}

// decodeReplace is bytes.decode('utf-8', errors='replace'): each maximal
// ill-formed subpart becomes one U+FFFD.
func decodeReplace(b []byte) string {
	var out strings.Builder
	for i := 0; i < len(b); {
		r, size := utf8.DecodeRune(b[i:])
		if r != utf8.RuneError || size > 1 {
			out.WriteRune(r)
			i += size
			continue
		}
		out.WriteRune(utf8.RuneError)
		i += maximalSubpart(b[i:])
	}
	return out.String()
}

func maximalSubpart(b []byte) int {
	c := b[0]
	var need int
	lo, hi := byte(0x80), byte(0xbf)
	switch {
	case c >= 0xc2 && c <= 0xdf:
		need = 1
	case c == 0xe0:
		need, lo = 2, 0xa0
	case c >= 0xe1 && c <= 0xec, c == 0xee, c == 0xef:
		need = 2
	case c == 0xed:
		need, hi = 2, 0x9f
	case c == 0xf0:
		need, lo = 3, 0x90
	case c >= 0xf1 && c <= 0xf3:
		need = 3
	case c == 0xf4:
		need, hi = 3, 0x8f
	default:
		return 1
	}
	n := 1
	for k := 0; k < need && n < len(b); k++ {
		if b[n] < lo || b[n] > hi {
			break
		}
		lo, hi = 0x80, 0xbf
		n++
	}
	return n
}

// The catalogue uses simple directives. Reject ambiguous quoted extensions.
func protectsHTML(h http.Header) bool {
	var public, protected bool
	for _, v := range h.Values("Cache-Control") {
		if strings.Contains(v, "\"") {
			return false
		}
		for _, part := range strings.Split(v, ",") {
			switch strings.ToLower(strings.TrimSpace(part)) {
			case "public":
				public = true
			case "no-transform":
				protected = true
			case "private":
				return false
			}
		}
	}
	return public && protected
}
