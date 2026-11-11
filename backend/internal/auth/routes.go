package auth

import (
	"log/slog"
	"net/http"
)

func NewHandler(svc *Service, cfg HTTPConfig, log *slog.Logger) http.Handler {
	h := &Handler{svc: svc, cfg: cfg, log: log}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/auth/register", h.register)
	mux.HandleFunc("POST /api/v1/auth/verify-email", h.verifyEmail)
	mux.HandleFunc("POST /api/v1/auth/resend-verification", h.resendVerification)
	mux.HandleFunc("POST /api/v1/auth/login", h.login)
	mux.HandleFunc("GET /api/v1/auth/google", h.googleStart)
	mux.HandleFunc("GET /api/v1/auth/google/callback", h.googleCallback)
	mux.HandleFunc("POST /api/v1/auth/refresh", h.refresh)
	mux.HandleFunc("POST /api/v1/auth/logout", h.csrf(h.logout))
	mux.HandleFunc("POST /api/v1/auth/forgot-password", h.forgotPassword)
	mux.HandleFunc("POST /api/v1/auth/reset-password", h.resetPassword)
	mux.HandleFunc("GET /api/v1/auth/me", h.requireSession(h.me))
	mux.HandleFunc("PATCH /api/v1/auth/me", h.requireSession(h.csrf(h.updateMe)))

	return h.noStore(h.origin(mux))
}

func (h *Handler) noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}
