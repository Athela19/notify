package dashboard

import (
	"log/slog"
	"net/http"

	"notifwa/internal/auth"
)

func NewHTTP(svc *Service, guard *auth.Guard, log *slog.Logger) http.Handler {
	h := NewHandler(svc, log)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/dashboard/overview", guard.Session(h.overview))
	mux.HandleFunc("GET /api/v1/dashboard/stats", guard.Session(h.stats))
	mux.HandleFunc("GET /api/v1/dashboard/activities", guard.Session(h.activities))
	mux.HandleFunc("GET /api/v1/usage", guard.Session(h.usage))
	return guard.Wrap(mux)
}
