package auth

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type fakeKeyAuth struct {
	actor     APIKeyActor
	err       error
	allowed   bool
	limit     int
	remaining int
	reset     time.Duration
}

func (f *fakeKeyAuth) AuthenticateAPIKey(context.Context, string) (APIKeyActor, error) {
	return f.actor, f.err
}

func (f *fakeKeyAuth) TakeAPIKeyLimit(context.Context, string, string, bool) (bool, int, int, time.Duration, error) {
	return f.allowed, f.limit, f.remaining, f.reset, nil
}

func testGuard() *Guard {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewGuard(nil, log, nil)
}

func TestSessionOrKeyAPIKey(t *testing.T) {
	t.Parallel()
	guard := testGuard()
	guard.SetAPIKeyAuthenticator(&fakeKeyAuth{
		actor: APIKeyActor{
			KeyID:          "11111111-1111-1111-1111-111111111111",
			KeyName:        "Integrasi",
			TenantID:       "22222222-2222-2222-2222-222222222222",
			TenantName:     "Tenant",
			TenantStatus:   "active",
			TenantTimezone: "Asia/Jakarta",
			Scopes:         []string{"messages:read"},
		},
		allowed:   true,
		limit:     120,
		remaining: 119,
		reset:     time.Minute,
	})

	var got Actor
	handler := guard.SessionOrKey(func(w http.ResponseWriter, r *http.Request) {
		got, _ = ActorFrom(r.Context())
		w.WriteHeader(http.StatusNoContent)
	})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/messages", nil)
	req.Header.Set("Authorization", "Bearer sk_live_example")
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if got.Type != "api_key" || got.KeyID == "" || got.User.Role != "api_key" {
		t.Fatalf("actor=%+v", got)
	}
	if got.User.EmailVerifiedAt == nil {
		t.Fatal("synthetic user must be verified")
	}
	if rec.Header().Get("X-RateLimit-Limit") != "120" || rec.Header().Get("X-RateLimit-Remaining") != "119" {
		t.Fatalf("rate headers=%v", rec.Header())
	}
}

func TestSessionOrKeyRateLimited(t *testing.T) {
	t.Parallel()
	guard := testGuard()
	guard.SetAPIKeyAuthenticator(&fakeKeyAuth{
		actor:     APIKeyActor{KeyID: "key", TenantID: "tenant", TenantStatus: "active"},
		allowed:   false,
		limit:     120,
		remaining: 0,
		reset:     30 * time.Second,
	})

	handler := guard.SessionOrKey(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("handler must not run when rate limited")
	})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/messages", nil)
	req.Header.Set("Authorization", "Bearer sk_live_example")
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Fatal("missing Retry-After header")
	}
}

func TestSessionOrKeyRejectsInvalidKey(t *testing.T) {
	t.Parallel()
	guard := testGuard()
	guard.SetAPIKeyAuthenticator(&fakeKeyAuth{err: errors.New("invalid")})
	handler := guard.SessionOrKey(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("handler must not run for invalid key")
	})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/messages", nil)
	req.Header.Set("Authorization", "Bearer sk_live_bad")
	rec := httptest.NewRecorder()
	handler(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestScope(t *testing.T) {
	t.Parallel()
	guard := testGuard()
	next := func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) }

	cases := []struct {
		name   string
		actor  Actor
		status int
	}{
		{"api key without scope", Actor{Type: "api_key", Scopes: []string{"messages:read"}}, http.StatusForbidden},
		{"api key with scope", Actor{Type: "api_key", Scopes: []string{"messages:send"}}, http.StatusNoContent},
		{"session user bypasses scope", Actor{Type: "user"}, http.StatusNoContent},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/messages", nil)
			req = req.WithContext(WithActor(req.Context(), tc.actor))
			rec := httptest.NewRecorder()
			guard.Scope("messages:send", next)(rec, req)
			if rec.Code != tc.status {
				t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestCSRFNoopForAPIKey(t *testing.T) {
	t.Parallel()
	guard := testGuard()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/messages", nil)
	req = req.WithContext(WithActor(req.Context(), Actor{Type: "api_key", KeyID: "key"}))
	rec := httptest.NewRecorder()
	guard.CSRF(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}
