package auth

import (
	"context"
	"time"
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

func truncate(v string, max int) string {
	if len(v) > max {
		return v[:max]
	}
	return v
}
