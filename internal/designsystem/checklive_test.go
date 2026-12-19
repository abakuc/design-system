package designsystem

import (
	"crypto/x509"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestVerifierProtocol(t *testing.T) {
	s := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ProtoMajor != 1 {
			t.Errorf("unexpected protocol %s", r.Proto)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	s.EnableHTTP2 = true
	s.StartTLS()
	defer s.Close()
	client := liveClient(3 * time.Second)
	defer client.CloseIdleConnections()
	transport := client.Transport.(*http.Transport)
	if transport.TLSClientConfig == nil {
		t.Fatal("expected cloned TLS settings")
	}
	transport.TLSClientConfig.RootCAs = x509.NewCertPool()
	transport.TLSClientConfig.RootCAs.AddCert(s.Certificate())
	r, err := client.Get(s.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	if r.StatusCode != 204 || r.ProtoMajor != 1 {
		t.Fatalf("unexpected response %s %s", r.Proto, r.Status)
	}
}
