package auditapi

import (
	"log/slog"
	"net/http"

	"notifwa/internal/audit"
	"notifwa/internal/auth"
)

func NewHTTP(svc *audit.Service, guard *auth.Guard, log *slog.Logger) http.Handler {
	h := NewHandler(svc, log)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/audit-logs", guard.Session(h.list))
	return guard.Wrap(mux)
}
