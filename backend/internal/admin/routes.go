package admin

import (
	"log/slog"
	"net/http"

	"notifwa/internal/auth"
)

func NewHTTP(svc *Service, guard *auth.Guard, log *slog.Logger) http.Handler {
	h := NewHandler(svc, log)
	mux := http.NewServeMux()
	secure := func(next http.HandlerFunc) http.HandlerFunc {
		return guard.Session(h.requireSuperAdmin(next))
	}
	mux.HandleFunc("GET /api/v1/admin/tenants", secure(h.listTenants))
	mux.HandleFunc("GET /api/v1/admin/tenants/{id}", secure(h.getTenant))
	mux.HandleFunc("PATCH /api/v1/admin/tenants/{id}", guard.Session(h.requireSuperAdmin(guard.CSRF(h.patchTenant))))
	mux.HandleFunc("GET /api/v1/admin/devices", secure(h.listDevices))
	mux.HandleFunc("GET /api/v1/admin/webhooks", secure(h.webhooks))
	mux.HandleFunc("GET /api/v1/admin/audit-logs", secure(h.auditLogs))
	return guard.Wrap(mux)
}
