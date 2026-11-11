package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"notifwa/internal/platform/httpapi"
)

const (
	AccessCookie  = "wanot_at"
	RefreshCookie = "wanot_rt"
	CSRFCookie    = "wanot_csrf"
	csrfHeader    = "X-CSRF-Token"
)

type HTTPConfig struct {
	CookieSecure bool
	CookieDomain string
	AccessTTL    time.Duration
	RefreshTTL   time.Duration
	Origins      []string
	AppBaseURL   string
}

type ctxKey int

const (
	userKey ctxKey = iota
	tenantKey
	sessionKey
)

func UserFrom(ctx context.Context) (User, bool) {
	u, ok := ctx.Value(userKey).(User)
	return u, ok
}

func TenantFrom(ctx context.Context) (Tenant, bool) {
	t, ok := ctx.Value(tenantKey).(Tenant)
	return t, ok
}

func SessionFrom(ctx context.Context) (Session, bool) {
	s, ok := ctx.Value(sessionKey).(Session)
	return s, ok
}

func (h *Handler) requireSession(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := cookie(r, AccessCookie)
		session, user, tenant, err := h.svc.Authenticate(r.Context(), token, h.meta(r))
		if err != nil {
			h.fail(w, r, err)
			return
		}

		ctx := context.WithValue(r.Context(), userKey, user)
		ctx = context.WithValue(ctx, tenantKey, tenant)
		ctx = context.WithValue(ctx, sessionKey, session)
		next(w, r.WithContext(ctx))
	}
}

func (h *Handler) csrf(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get(csrfHeader)
		cookieValue := cookie(r, CSRFCookie)
		if header == "" || cookieValue == "" || !constantTimeEqual(header, cookieValue) {
			h.logFailure(r, http.StatusForbidden, "FORBIDDEN", errors.New("csrf token mismatch"), nil)
			httpapi.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "Permintaan tidak valid.")
			return
		}
		next(w, r)
	}
}

func (h *Handler) origin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions {
			origin := r.Header.Get("Origin")
			if origin != "" && !slices.Contains(h.cfg.Origins, origin) {
				h.logFailure(r, http.StatusForbidden, "FORBIDDEN", fmt.Errorf("origin %q not allowed", origin), nil)
				httpapi.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "Asal permintaan tidak diizinkan.")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (h *Handler) meta(r *http.Request) Meta {
	return Meta{
		IP:        httpapi.ClientIP(r),
		UserAgent: truncate(r.UserAgent(), 512),
		RequestID: httpapi.RequestIDFrom(r.Context()),
	}
}

func truncate(v string, max int) string {
	if len(v) > max {
		return v[:max]
	}
	return v
}
