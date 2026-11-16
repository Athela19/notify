package tenant

import (
	"log/slog"
	"net/http"

	"notifwa/internal/auth"
)

func NewHTTP(svc *Service, guard *auth.Guard, log *slog.Logger) http.Handler {
	h := NewHandler(svc, log)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/tenant", guard.Session(h.get))
	mux.HandleFunc("PATCH /api/v1/tenant", guard.Session(guard.CSRF(h.update)))
	return guard.Wrap(mux)
}
