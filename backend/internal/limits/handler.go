package limits

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgconn"
)

type ActorFunc func(r *http.Request) (tenantID, role string, ok bool)

type Handler struct {
	svc   *Service
	log   *slog.Logger
	actor ActorFunc
}

func NewHandler(svc *Service, log *slog.Logger, actor ActorFunc) *Handler {
	if log == nil {
		log = slog.Default()
	}
	return &Handler{svc: svc, log: log, actor: actor}
}

type settingsRequest struct {
	Values map[string]int64 `json:"values"`
}

func (h *Handler) getGlobal(w http.ResponseWriter, r *http.Request) {
	if !h.requireSuperAdmin(w, r) {
		return
	}
	writeData(w, http.StatusOK, map[string]any{"settings": h.svc.Global(r.Context())})
}

func (h *Handler) patchGlobal(w http.ResponseWriter, r *http.Request) {
	if !h.requireSuperAdmin(w, r) {
		return
	}
	values, ok := h.decodeValues(w, r)
	if !ok {
		return
	}
	if err := h.svc.UpdateGlobal(r.Context(), values); err != nil {
		h.writeUpdateError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, map[string]any{"settings": h.svc.Global(r.Context())})
}

func (h *Handler) patchTenant(w http.ResponseWriter, r *http.Request) {
	if !h.requireSuperAdmin(w, r) {
		return
	}
	tenantID := r.PathValue("id")
	if !validUUID(tenantID) {
		writeError(w, r, http.StatusBadRequest, "INVALID_BODY", "ID tenant tidak valid.")
		return
	}
	values, ok := h.decodeValues(w, r)
	if !ok {
		return
	}
	if err := h.svc.UpdateTenant(r.Context(), tenantID, values); err != nil {
		h.writeUpdateError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, map[string]any{"settings": h.svc.Effective(r.Context(), tenantID)})
}

func (h *Handler) requireActor(w http.ResponseWriter, r *http.Request) (string, string, bool) {
	if h.actor == nil {
		writeError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi Anda sudah berakhir. Silakan masuk lagi.")
		return "", "", false
	}
	tenantID, role, ok := h.actor(r)
	if !ok {
		writeError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi Anda sudah berakhir. Silakan masuk lagi.")
		return "", "", false
	}
	return tenantID, role, true
}

func (h *Handler) requireSuperAdmin(w http.ResponseWriter, r *http.Request) bool {
	_, role, ok := h.requireActor(w, r)
	if !ok {
		return false
	}
	if role != "super_admin" {
		writeError(w, r, http.StatusForbidden, "FORBIDDEN", "Anda tidak memiliki izin untuk mengubah pengaturan.")
		return false
	}
	return true
}

func (h *Handler) decodeValues(w http.ResponseWriter, r *http.Request) (map[Key]int64, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var body settingsRequest
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&body); err != nil {
		writeError(w, r, http.StatusBadRequest, "INVALID_BODY", "Body permintaan tidak valid.")
		return nil, false
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		writeError(w, r, http.StatusBadRequest, "INVALID_BODY", "Body permintaan tidak valid.")
		return nil, false
	}
	if len(body.Values) == 0 {
		writeError(w, r, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Tidak ada nilai yang diubah.")
		return nil, false
	}
	out := make(map[Key]int64, len(body.Values))
	for rawKey, v := range body.Values {
		k := Key(rawKey)
		if !ValidKey(k) {
			writeError(w, r, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Kunci pengaturan tidak dikenal: "+rawKey)
			return nil, false
		}
		out[k] = v
	}
	return out, true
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
