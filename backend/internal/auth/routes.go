package auth

import (
	"log/slog"
	"net/http"
)

func NewHandler(svc *Service, cfg HTTPConfig, log *slog.Logger) http.Handler {
	h := &Handler{svc: svc, cfg: cfg, log: log}
	g := NewGuard(svc, log, cfg.Origins)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/auth/register", h.register)
	mux.HandleFunc("POST /api/v1/auth/verify-email", h.verifyEmail)
	mux.HandleFunc("POST /api/v1/auth/resend-verification", h.resendVerification)
	mux.HandleFunc("POST /api/v1/auth/login", h.login)
	mux.HandleFunc("GET /api/v1/auth/google", h.googleStart)
	mux.HandleFunc("GET /api/v1/auth/google/callback", h.googleCallback)
	mux.HandleFunc("POST /api/v1/auth/refresh", h.refresh)
	mux.HandleFunc("POST /api/v1/auth/logout", g.CSRF(h.logout))
	mux.HandleFunc("POST /api/v1/auth/forgot-password", h.forgotPassword)
	mux.HandleFunc("POST /api/v1/auth/reset-password", h.resetPassword)
	mux.HandleFunc("GET /api/v1/auth/me", g.Session(h.me))
	mux.HandleFunc("PATCH /api/v1/auth/me", g.Session(g.CSRF(h.updateMe)))
	mux.HandleFunc("GET /api/v1/auth/sessions", g.Session(h.sessions))
	mux.HandleFunc("DELETE /api/v1/auth/sessions/{id}", g.Session(g.CSRF(h.revokeSession)))
	mux.HandleFunc("POST /api/v1/auth/logout-all", g.Session(g.CSRF(h.logoutAll)))

	return g.Wrap(mux)
}
