package auth

import (
	"bytes"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFailHidesEmailErrorAndLogsCause(t *testing.T) {
	var logs bytes.Buffer
	h := &Handler{log: slog.New(slog.NewJSONHandler(&logs, nil))}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", nil)

	cause := errors.New("dial tcp 127.0.0.1:587: connect: connection refused")
	h.fail(rec, req, emailError("register", cause))

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
	body := rec.Body.String()
	if !strings.Contains(body, genericFailure) {
		t.Fatalf("response body does not contain generic failure: %s", body)
	}
	if strings.Contains(body, cause.Error()) {
		t.Fatalf("response body leaks internal cause: %s", body)
	}

	entry := logs.String()
	for _, want := range []string{"EMAIL_UNAVAILABLE", "register", cause.Error()} {
		if !strings.Contains(entry, want) {
			t.Fatalf("log entry missing %q: %s", want, entry)
		}
	}
}

// TestCookieFlagsProductionSecure mengunci atribut cookie sesi pada
// konfigurasi production: access & refresh HttpOnly + Secure + SameSite
// Lax dengan Path yang benar; cookie CSRF sengaja tidak HttpOnly agar
// bisa dibaca JavaScript (double-submit), tetapi tetap Secure.
func TestCookieFlagsProductionSecure(t *testing.T) {
	h := &Handler{cfg: HTTPConfig{
		CookieSecure: true,
		CookieDomain: "app.example.com",
		AccessTTL:    15 * time.Minute,
		RefreshTTL:   time.Hour,
	}}
	rec := httptest.NewRecorder()
	h.setCookies(rec, Tokens{Access: "akses", Refresh: "refresh", CSRF: "csrf"})

	byName := map[string]*http.Cookie{}
	for _, c := range rec.Result().Cookies() {
		byName[c.Name] = c
	}
	at, ok := byName[AccessCookie]
	if !ok || at.Value != "akses" || !at.HttpOnly || !at.Secure || at.SameSite != http.SameSiteLaxMode || at.Path != "/" || at.Domain != "app.example.com" {
		t.Fatalf("cookie access=%+v ok=%v", at, ok)
	}
	rt, ok := byName[RefreshCookie]
	if !ok || rt.Value != "refresh" || !rt.HttpOnly || !rt.Secure || rt.Path != "/api/v1/auth" {
		t.Fatalf("cookie refresh=%+v ok=%v", rt, ok)
	}
	csrf, ok := byName[CSRFCookie]
	if !ok || csrf.Value != "csrf" || csrf.HttpOnly || !csrf.Secure || csrf.SameSite != http.SameSiteLaxMode {
		t.Fatalf("cookie csrf=%+v ok=%v", csrf, ok)
	}

	// clearCookies mengosongkan ketiga nilai cookie.
	rec2 := httptest.NewRecorder()
	h.clearCookies(rec2)
	for _, c := range rec2.Result().Cookies() {
		if c.Value != "" {
			t.Fatalf("cookie %s setelah clear masih bernilai %q", c.Name, c.Value)
		}
	}
}
