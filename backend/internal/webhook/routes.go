package webhook

import (
	"log/slog"
	"net/http"

	"notifwa/internal/auth"
)

func NewHTTP(svc *Service, guard *auth.Guard, log *slog.Logger) http.Handler {
	h := NewHandler(svc, log)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/webhooks", guard.Session(h.list))
	mux.HandleFunc("POST /api/v1/webhooks", guard.Session(guard.CSRF(h.create)))
	mux.HandleFunc("PUT /api/v1/webhooks/{id}", guard.Session(guard.CSRF(h.update)))
	mux.HandleFunc("DELETE /api/v1/webhooks/{id}", guard.Session(guard.CSRF(h.remove)))
	mux.HandleFunc("POST /api/v1/webhooks/{id}/rotate-secret", guard.Session(guard.CSRF(h.rotate)))
	mux.HandleFunc("POST /api/v1/webhooks/{id}/test", guard.Session(guard.CSRF(h.test)))
	mux.HandleFunc("GET /api/v1/webhooks/{id}/deliveries", guard.Session(h.deliveries))
	mux.HandleFunc("POST /api/v1/webhooks/deliveries/{id}/redeliver", guard.Session(guard.CSRF(h.redeliver)))
	return guard.Wrap(mux)
}
