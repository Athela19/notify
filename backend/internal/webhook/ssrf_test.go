package webhook

import (
	"net"
	"testing"
)

func TestIsBlockedIP(t *testing.T) {
	t.Parallel()
	blocked := []string{
		"127.0.0.1",
		"10.1.2.3",
		"172.16.0.1",
		"192.168.1.1",
		"169.254.169.254",
		"100.64.0.1",
		"0.0.0.0",
		"::1",
		"fc00::1",
		"fe80::1",
	}
	for _, raw := range blocked {
		if !IsBlockedIP(net.ParseIP(raw)) {
			t.Fatalf("%s should be blocked", raw)
		}
	}
	for _, raw := range []string{"8.8.8.8", "1.1.1.1", "2001:4860:4860::8888"} {
		if IsBlockedIP(net.ParseIP(raw)) {
			t.Fatalf("%s should be allowed", raw)
		}
	}
}

func TestValidateURL(t *testing.T) {
	t.Parallel()
	if _, err := validateURL("https://example.com/hooks", false); err != nil {
		t.Fatal(err)
	}
	if _, err := validateURL("http://example.com/hooks", false); err == nil {
		t.Fatal("http allowed in production mode")
	}
	if _, err := validateURL("http://localhost:8080/hook", true); err == nil {
		t.Fatal("loopback URL allowed")
	}
	if _, err := validateURL("ftp://example.com/hook", true); err == nil {
		t.Fatal("ftp URL allowed")
	}
	if _, err := validateURL("https://user:pass@example.com/hook", true); err == nil {
		t.Fatal("URL with credentials allowed")
	}
	if _, err := validateURL("", true); err == nil {
		t.Fatal("empty URL allowed")
	}
}
