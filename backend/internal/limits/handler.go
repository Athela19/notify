package limits

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/audit"
	"notifwa/internal/platform/httpapi"
)

type ActorFunc func(r *http.Request) (tenantID, userID, role string, ok bool)

type Handler struct {
	svc   *Service
	pool  *pgxpool.Pool
	log   *slog.Logger
	actor ActorFunc
}

func NewHandler(svc *Service, pool *pgxpool.Pool, log *slog.Logger, actor ActorFunc) *Handler {
	if log == nil {
		log = slog.Default()
	}
	return &Handler{svc: svc, pool: pool, log: log, actor: actor}
}

type settingsRequest struct {
	Values map[string]int64 `json:"values"`
	Reason string           `json:"reason"`
}

func (h *Handler) getGlobal(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := h.requireSuperAdminActor(w, r); !ok {
		return
	}
	writeData(w, http.StatusOK, map[string]any{"settings": h.svc.Global(r.Context())})
}

func (h *Handler) patchGlobal(w http.ResponseWriter, r *http.Request) {
	tenantID, userID, ok := h.requireSuperAdminActor(w, r)
	if !ok {
		return
	}
	values, reason, ok := h.decodeValues(w, r)
	if !ok {
		return
	}
	entry := h.auditEntry(r, tenantID, userID, "admin.settings_update", "system_settings", "", reason)
	if err := h.svc.UpdateGlobalAudited(r.Context(), values, entry); err != nil {
		h.writeUpdateError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, map[string]any{"settings": h.svc.Global(r.Context())})
}

func (h *Handler) auditEntry(r *http.Request, tenantID, userID, action, resourceType, resourceID, reason string) audit.Entry {
	return audit.Entry{
		TenantID: tenantID, ActorType: "admin", ActorID: userID,
		Action: action, ResourceType: resourceType, ResourceID: resourceID,
		IP: httpapi.ClientIP(r), RequestID: httpapi.RequestIDFrom(r.Context()), Reason: reason,
	}
}

func (h *Handler) patchTenant(w http.ResponseWriter, r *http.Request) {
	_, userID, ok := h.requireSuperAdminActor(w, r)
	if !ok {
		return
	}
	tenantID := r.PathValue("id")
	if !validUUID(tenantID) {
		writeError(w, r, http.StatusBadRequest, "INVALID_BODY", "ID tenant tidak valid.")
		return
	}
	values, reason, ok := h.decodeValues(w, r)
	if !ok {
		return
	}
	entry := h.auditEntry(r, tenantID, userID, "admin.tenant_settings_update", "tenant", tenantID, reason)
	if err := h.svc.UpdateTenantAudited(r.Context(), tenantID, values, entry); err != nil {
		h.writeUpdateError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, map[string]any{"settings": h.svc.Effective(r.Context(), tenantID)})
}

func (h *Handler) requireSuperAdminActor(w http.ResponseWriter, r *http.Request) (tenantID, userID string, ok bool) {
	if h.actor == nil {
		writeError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi Anda sudah berakhir. Silakan masuk lagi.")
		return "", "", false
	}
	tenantID, userID, role, actorOK := h.actor(r)
	if !actorOK {
		writeError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi Anda sudah berakhir. Silakan masuk lagi.")
		return "", "", false
	}
	if role != "super_admin" {
		h.auditDenied(r, tenantID, userID)
		writeError(w, r, http.StatusForbidden, "FORBIDDEN", "Tidak ada izin.")
		return "", "", false
	}
	return tenantID, userID, true
}

func (h *Handler) auditDenied(r *http.Request, tenantID, userID string) {
	if h.pool == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 2*time.Second)
	defer cancel()
	audit.BestEffort(ctx, h.log, h.pool, audit.Entry{
		TenantID: tenantID, ActorType: "user", ActorID: userID,
		Action: "admin.access_denied", ResourceType: "http_request",
		IP: httpapi.ClientIP(r), RequestID: httpapi.RequestIDFrom(r.Context()), Reason: "HTTP 403 FORBIDDEN",
	})
}

func (h *Handler) decodeValues(w http.ResponseWriter, r *http.Request) (map[Key]int64, string, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var body settingsRequest
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&body); err != nil {
		writeError(w, r, http.StatusBadRequest, "INVALID_BODY", "Body permintaan tidak valid.")
		return nil, "", false
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		writeError(w, r, http.StatusBadRequest, "INVALID_BODY", "Body permintaan tidak valid.")
		return nil, "", false
	}
	reason := strings.TrimSpace(body.Reason)
	if n := utf8.RuneCountInString(reason); n < 10 || n > 500 {
		writeError(w, r, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Alasan 10–500 karakter.")
		return nil, "", false
	}
	if len(body.Values) == 0 {
		writeError(w, r, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Tidak ada nilai yang diubah.")
		return nil, "", false
	}
	out := make(map[Key]int64, len(body.Values))
	for rawKey, v := range body.Values {
		k := Key(rawKey)
		if !ValidKey(k) {
			writeError(w, r, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Kunci pengaturan tidak dikenal: "+rawKey)
			return nil, "", false
		}
		out[k] = v
	}
	return out, reason, true
}

func (h *Handler) writeUpdateError(w http.ResponseWriter, r *http.Request, err error) {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23503":
			writeError(w, r, http.StatusNotFound, "NOT_FOUND", "Tenant tidak ditemukan.")
		case "22P02":
			writeError(w, r, http.StatusBadRequest, "INVALID_BODY", "ID tenant tidak valid.")
		default:
			h.log.Error("admin settings update failed", "request_id", w.Header().Get("X-Request-Id"), "error", err)
			writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Ada gangguan server, silakan hubungi admin.")
		}
		return
	}
	writeError(w, r, http.StatusUnprocessableEntity, "VALIDATION_ERROR", err.Error())
}

func validUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, c := range s {
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		default:
			if (c < '0' || c > '9') && (c < 'a' || c > 'f') && (c < 'A' || c > 'F') {
				return false
			}
		}
	}
	return true
}

func writeData(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"success": true,
		"data":    data,
		"meta":    nil,
	})
}

func writeError(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"success": false,
		"error": map[string]any{
			"code":    code,
			"message": message,
			"details": []any{},
		},
		"request_id": w.Header().Get("X-Request-Id"),
	})
}
