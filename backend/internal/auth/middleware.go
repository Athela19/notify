package auth

import (
	"context"
	"time"
)

const (
	AccessCookie  = "notify_at"
	RefreshCookie = "notify_rt"
	CSRFCookie    = "notify_csrf"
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
	actorKey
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

// Actor describes who performed a request: a dashboard user or an API key.
type Actor struct {
	User      User
	Tenant    Tenant
	Type      string // "user" | "api_key"
	SessionID string
	KeyID     string
	Scopes    []string
}

func WithActor(ctx context.Context, a Actor) context.Context {
	ctx = context.WithValue(ctx, actorKey, a)
	ctx = context.WithValue(ctx, userKey, a.User)
	ctx = context.WithValue(ctx, tenantKey, a.Tenant)
	if a.SessionID != "" {
		ctx = context.WithValue(ctx, sessionKey, Session{ID: a.SessionID, UserID: a.User.ID})
	}
	return ctx
}

func ActorFrom(ctx context.Context) (Actor, bool) {
	a, ok := ctx.Value(actorKey).(Actor)
	return a, ok
}

func truncate(v string, max int) string {
	if len(v) > max {
		return v[:max]
	}
	return v
}
