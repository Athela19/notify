package broadcast

import (
	"log/slog"
	"net/http"

	"notifwa/internal/auth"
)

func NewHTTP(svc *Service, guard *auth.Guard, log *slog.Logger) http.Handler {
	h := NewHandler(svc, log)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/broadcasts", guard.Session(h.list))
	mux.HandleFunc("POST /api/v1/broadcasts", guard.Session(guard.CSRF(h.create)))
	mux.HandleFunc("GET /api/v1/broadcasts/{id}", guard.Session(h.get))
	mux.HandleFunc("PATCH /api/v1/broadcasts/{id}", guard.Session(guard.CSRF(h.update)))
	mux.HandleFunc("GET /api/v1/broadcasts/{id}/recipients", guard.Session(h.recipients))
	mux.HandleFunc("POST /api/v1/broadcasts/{id}/cancel", guard.Session(guard.CSRF(h.cancel)))
	return guard.Wrap(mux)
}
