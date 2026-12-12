package webhook

import (
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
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

// TestSafeHTTPClientBlocksPrivateAndLoopbackHosts membuktikan guard
// dial-time pada safeHTTPClient (ssrf.go DialContext): hostname yang
// me-resolve ke alamat privat/loopback/link-local ditolak pada saat dial,
// bukan hanya IP literal pada validateURL. Inilah satu-satunya pertahanan
// melawan DNS rebinding antara validasi URL dan pengiriman.
func TestSafeHTTPClientBlocksPrivateAndLoopbackHosts(t *testing.T) {
	t.Parallel()
	client := safeHTTPClient(2 * time.Second)
	cases := []string{
		"http://127.0.0.1:1/hook",
		"https://127.0.0.1:1/hook",
		"http://[::1]:1/hook",
		"http://10.0.0.1:1/hook",
		"http://192.168.1.1:1/hook",
		"http://169.254.169.254/latest/meta-data",
		"http://localhost:1/hook",
	}
	for _, raw := range cases {
		req, err := http.NewRequest(http.MethodPost, raw, strings.NewReader(`{}`))
		if err != nil {
			t.Fatalf("%s: %v", raw, err)
		}
		if _, err := client.Do(req); err == nil {
			t.Fatalf("%s: request ke alamat terblokir harus gagal di dial", raw)
		} else if !strings.Contains(err.Error(), "blocked address") {
			t.Fatalf("%s: error bukan penolakan SSRF: %v", raw, err)
		}
	}
}

// TestSafeHTTPClientDoesNotFollowRedirects mengunci kebijakan
// CheckRedirect: respons 3xx diperlakukan sebagai respons akhir oleh
// dispatcher (delivery gagal tercatat), tidak diikuti ke tujuan lain
// yang bisa saja berada di jaringan privat.
func TestSafeHTTPClientDoesNotFollowRedirects(t *testing.T) {
	t.Parallel()
	client := safeHTTPClient(time.Second)
	if client.CheckRedirect == nil {
		t.Fatal("safeHTTPClient harus memasang CheckRedirect")
	}
	first := httptest.NewRequest(http.MethodGet, "https://example.com/hook", nil)
	next := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/admin", nil)
	if err := client.CheckRedirect(next, []*http.Request{first}); !errors.Is(err, http.ErrUseLastResponse) {
		t.Fatalf("CheckRedirect err=%v, want ErrUseLastResponse", err)
	}
}
