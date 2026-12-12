package admin

import (
	"net/http"

	"notifwa/internal/auth"
	"notifwa/internal/platform/auditmeta"
	"notifwa/internal/platform/httpapi"
)

func (h *Handler) requireSuperAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UserFrom(r.Context())
		if !ok {
			httpapi.WriteError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi Anda sudah berakhir. Silakan masuk lagi.")
			return
		}
		if user.Role != "super_admin" {
			tenant, _ := auth.TenantFrom(r.Context())
			entry := auditmeta.Entry(r, tenant.ID, "admin.access_denied", "http_request", "")
			entry.ActorType = "user"
			entry.ActorID = user.ID
			entry.Reason = "HTTP 403 FORBIDDEN"
			h.svc.AuditAccessDenied(r.Context(), entry)
			httpapi.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "Tidak ada izin.")
			return
		}
		next(w, r)
	}
}
