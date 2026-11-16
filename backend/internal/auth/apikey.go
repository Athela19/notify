package auth

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

type APIKeyActor struct {
	KeyID          string
	KeyName        string
	TenantID       string
	TenantName     string
	TenantStatus   string
	TenantTimezone string
	Scopes         []string
}

type APIKeyAuthenticator interface {
	AuthenticateAPIKey(ctx context.Context, raw string) (APIKeyActor, error)
	TakeAPIKeyLimit(keyID string) (allowed bool, limit, remaining int, reset time.Duration)
}

// SessionOrKey accepts either the dashboard session cookie or an API key Bearer token.
func (g *Guard) SessionOrKey(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		raw, bearer := bearerToken(r)
		if !bearer {
			g.Session(next)(w, r)
			return
		}
		if g.keys == nil {
			g.failGuard(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "API key tidak valid.", errAPIKeyUnavailable)
			return
		}

		keyActor, err := g.keys.AuthenticateAPIKey(r.Context(), raw)
		if err != nil {
			g.failGuard(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "API key tidak valid.", errAPIKeyInvalid)
			return
		}
		if keyActor.TenantStatus == "suspended" {
			g.failGuard(w, r, http.StatusForbidden, "ACCOUNT_SUSPENDED", "Akun tidak aktif. Hubungi dukungan.", errAPIKeyTenantSuspended)
			return
		}

		allowed, limit, remaining, reset := g.keys.TakeAPIKeyLimit(keyActor.KeyID)
		header := w.Header()
		header.Set("X-RateLimit-Limit", strconv.Itoa(limit))
		header.Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
		header.Set("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(reset).Unix(), 10))
		if !allowed {
			retry := int(reset.Seconds())
			if retry < 1 {
				retry = 1
			}
			header.Set("Retry-After", strconv.Itoa(retry))
			g.failGuard(w, r, http.StatusTooManyRequests, "RATE_LIMITED", "Terlalu banyak permintaan. Coba lagi nanti.", errAPIKeyRateLimited)
			return
		}

		now := time.Now()
		user := User{
			ID:              keyActor.KeyID,
			TenantID:        keyActor.TenantID,
			Name:            keyActor.KeyName,
			Role:            "api_key",
			Status:          "active",
			EmailVerifiedAt: &now,
		}
		tenant := Tenant{
			ID:       keyActor.TenantID,
			Name:     keyActor.TenantName,
			Status:   keyActor.TenantStatus,
			Timezone: keyActor.TenantTimezone,
		}
		ctx := WithActor(r.Context(), Actor{
			User:   user,
			Tenant: tenant,
			Type:   "api_key",
			KeyID:  keyActor.KeyID,
			Scopes: append([]string{}, keyActor.Scopes...),
		})
		next(w, r.WithContext(ctx))
	}
}

// Scope restricts an endpoint to API key actors that own the given scope.
// Dashboard sessions are not scope-limited.
func (g *Guard) Scope(scope string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if actor, ok := ActorFrom(r.Context()); ok && actor.Type == "api_key" {
			if !slices.Contains(actor.Scopes, scope) {
				g.failGuard(w, r, http.StatusForbidden, "FORBIDDEN", "API key tidak memiliki izin untuk aksi ini.", errAPIKeyScope)
				return
			}
		}
		next(w, r)
	}
}

func bearerToken(r *http.Request) (string, bool) {
	value := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(value) < 7 || !strings.EqualFold(value[:7], "Bearer ") {
		return "", false
	}
	return strings.TrimSpace(value[7:]), true
}

func hasBearerScheme(r *http.Request) bool {
	value := strings.TrimSpace(r.Header.Get("Authorization"))
	return len(value) >= 7 && strings.EqualFold(value[:7], "Bearer ")
}
