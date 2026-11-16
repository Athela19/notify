package apikey

import (
	"log/slog"
	"net/http"

	"notifwa/internal/auth"
)

func NewHTTP(svc *Service, guard *auth.Guard, log *slog.Logger) http.Handler {
	h := NewHandler(svc, log)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/api-keys", guard.Session(h.list))
	mux.HandleFunc("POST /api/v1/api-keys", guard.Session(guard.CSRF(h.create)))
	mux.HandleFunc("DELETE /api/v1/api-keys/{id}", guard.Session(guard.CSRF(h.revoke)))
	return guard.Wrap(mux)
}
