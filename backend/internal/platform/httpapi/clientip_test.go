package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientIPIgnoresXFFWithoutTrustedProxy(t *testing.T) {
	t.Cleanup(func() { _ = SetTrustedProxies(nil) })
	_ = SetTrustedProxies(nil)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "203.0.113.10:12345"
	req.Header.Set("X-Forwarded-For", "198.51.100.1")
	if got := ClientIP(req); got != "203.0.113.10" {
		t.Fatalf("ClientIP=%q want remote addr", got)
	}
}

func TestClientIPTrustsXFFFromTrustedProxy(t *testing.T) {
	t.Cleanup(func() { _ = SetTrustedProxies(nil) })
	if err := SetTrustedProxies([]string{"10.0.0.0/8"}); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "10.0.0.5:443"
	req.Header.Set("X-Forwarded-For", "198.51.100.1, 10.0.0.5")
	if got := ClientIP(req); got != "198.51.100.1" {
		t.Fatalf("ClientIP=%q want forwarded client", got)
	}
}
