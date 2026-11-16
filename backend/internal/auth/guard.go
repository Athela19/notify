package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"time"

	"notifwa/internal/platform/httpapi"
)

type Guard struct {
	svc     *Service
	log     *slog.Logger
	origins []string
	keys    APIKeyAuthenticator
}

func NewGuard(svc *Service, log *slog.Logger, origins []string) *Guard {
	return &Guard{svc: svc, log: log, origins: append([]string{}, origins...)}
}

// SetAPIKeyAuthenticator enables Bearer API key authentication on SessionOrKey.
func (g *Guard) SetAPIKeyAuthenticator(a APIKeyAuthenticator) {
	g.keys = a
}

func (g *Guard) Session(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := cookie(r, AccessCookie)
		session, user, tenant, err := g.svc.Authenticate(r.Context(), token, Meta{
			IP:        httpapi.ClientIP(r),
			UserAgent: truncate(r.UserAgent(), 512),
			RequestID: httpapi.RequestIDFrom(r.Context()),
		})
		if err != nil {
			g.writeAuthError(w, r, err)
			return
		}

		ctx := WithActor(r.Context(), Actor{
			User:      user,
			Tenant:    tenant,
			Type:      "user",
			SessionID: session.ID,
		})
		next(w, r.WithContext(ctx))
	}
}

func (g *Guard) CSRF(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if actor, ok := ActorFrom(r.Context()); ok && actor.Type == "api_key" {
			next(w, r)
			return
		}
		header := r.Header.Get(csrfHeader)
		cookieValue := cookie(r, CSRFCookie)
		if header == "" || cookieValue == "" || !constantTimeEqual(header, cookieValue) {
			g.failGuard(w, r, http.StatusForbidden, "FORBIDDEN", "Permintaan tidak valid.", errors.New("csrf token mismatch"))
			return
		}
		next(w, r)
	}
}

func (g *Guard) Wrap(next http.Handler) http.Handler {
	return g.noStore(g.origin(next))
}

func (g *Guard) origin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions && !hasBearerScheme(r) {
			origin := r.Header.Get("Origin")
			if origin == "" || !slices.Contains(g.origins, origin) {
				msg := "Asal permintaan tidak diizinkan."
				if origin == "" {
					msg = "Permintaan tidak valid."
				}
				g.failGuard(w, r, http.StatusForbidden, "FORBIDDEN", msg, fmt.Errorf("origin %q not allowed", origin))
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (g *Guard) noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func (g *Guard) writeAuthError(w http.ResponseWriter, r *http.Request, err error) {
	status, code, message := http.StatusInternalServerError, "INTERNAL_ERROR", httpapi.GenericFailure
	switch {
	case errors.Is(err, ErrUnauthorized):
		status, code, message = http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak valid. Silakan masuk kembali."
	case errors.Is(err, ErrAccountSuspended):
		status, code, message = http.StatusForbidden, "ACCOUNT_SUSPENDED", "Akun tidak aktif. Hubungi dukungan."
	}
	g.failGuard(w, r, status, code, message, err)
}

func (g *Guard) failGuard(w http.ResponseWriter, r *http.Request, status int, code, message string, err error) {
	g.logFailure(r, status, code, err)
	g.auditFailure(r, status, code)
	httpapi.WriteError(w, r, status, code, message)
}

func (g *Guard) logFailure(r *http.Request, status int, code string, err error) {
	level := slog.LevelInfo
	switch {
	case status >= http.StatusInternalServerError:
		level = slog.LevelError
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		level = slog.LevelWarn
	}
	g.log.Log(r.Context(), level, "auth guard failed",
		"request_id", httpapi.RequestIDFrom(r.Context()),
		"method", r.Method,
		"path", r.URL.Path,
		"ip", httpapi.ClientIP(r),
		"status", status,
		"code", code,
		"error", err,
	)
}

func (g *Guard) auditFailure(r *http.Request, status int, code string) {
	if g.svc == nil || g.svc.pool == nil {
		return
	}

	actorType, actorID, tenantID := "system", "", ""
	if actor, ok := ActorFrom(r.Context()); ok {
		switch actor.Type {
		case "api_key":
			actorType, actorID = "api_key", actor.KeyID
		case "user":
			actorType, actorID = "user", actor.User.ID
		}
	}
	if tenant, ok := TenantFrom(r.Context()); ok {
		tenantID = tenant.ID
	}

	action := failureAction(r)
	reason := fmt.Sprintf("HTTP %d %s", status, code)

	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 2*time.Second)
	defer cancel()

	if err := insertAudit(ctx, g.svc.pool, tenantID, actorType, actorID, action, "http_request", "", httpapi.ClientIP(r), httpapi.RequestIDFrom(r.Context()), reason); err != nil {
		g.log.Warn("audit failure insert failed", "action", action, "request_id", httpapi.RequestIDFrom(r.Context()), "error", err)
	}
}
