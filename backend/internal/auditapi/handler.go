package auditapi

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"notifwa/internal/audit"
	"notifwa/internal/auth"
	"notifwa/internal/platform/httpapi"
)

type Handler struct {
	svc *audit.Service
	log *slog.Logger
}

func NewHandler(svc *audit.Service, log *slog.Logger) *Handler {
	return &Handler{svc: svc, log: log}
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	user, ok := auth.UserFrom(r.Context())
	if !ok {
		httpapi.WriteError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi Anda sudah berakhir. Silakan masuk lagi.")
		return
	}
	tenant, ok := auth.TenantFrom(r.Context())
	if !ok {
		httpapi.WriteError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi Anda sudah berakhir. Silakan masuk lagi.")
		return
	}
	if user.EmailVerifiedAt == nil {
		httpapi.WriteError(w, r, http.StatusForbidden, "EMAIL_NOT_VERIFIED", "Email Anda belum diverifikasi. Verifikasi dulu ya.")
		return
	}

	q := r.URL.Query()
	f := audit.Filter{
		Action:       strings.TrimSpace(q.Get("action")),
		ResourceType: strings.TrimSpace(q.Get("resource_type")),
		ActorType:    strings.TrimSpace(q.Get("actor_type")),
		ActorID:      strings.TrimSpace(q.Get("actor_id")),
		Cursor:       strings.TrimSpace(q.Get("cursor")),
		Limit:        queryInt(q.Get("limit"), 50),
	}
	if value := strings.TrimSpace(q.Get("from")); value != "" {
		parsed, err := time.Parse(time.RFC3339, value)
		if err != nil {
			h.fail(w, r, validationError("from", "Tanggal awal tidak valid."))
			return
		}
		f.From = &parsed
	}
	if value := strings.TrimSpace(q.Get("to")); value != "" {
		parsed, err := time.Parse(time.RFC3339, value)
		if err != nil {
			h.fail(w, r, validationError("to", "Tanggal akhir tidak valid."))
			return
		}
		f.To = &parsed
	}

	logs, meta, err := h.svc.List(r.Context(), tenant.ID, f)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpapi.WriteData(w, http.StatusOK, map[string]any{"logs": logs}, meta)
}

func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	status, code, message := http.StatusInternalServerError, "INTERNAL_ERROR", httpapi.GenericFailure
	var details []any
	var validation audit.ValidationError
	switch {
	case errors.As(err, &validation):
		status, code, message = http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Periksa kembali filter Anda."
		details = make([]any, 0, len(validation.Fields))
		for _, f := range validation.Fields {
			details = append(details, f)
		}
	case errors.Is(err, audit.ErrUnauthorized):
		status, code, message = http.StatusUnauthorized, "UNAUTHORIZED", "Sesi Anda sudah berakhir. Silakan masuk lagi."
	}
	level := slog.LevelInfo
	if status >= http.StatusInternalServerError {
		level = slog.LevelError
	}
	h.log.Log(r.Context(), level, "audit log request failed",
		"request_id", httpapi.RequestIDFrom(r.Context()),
		"method", r.Method,
		"path", r.URL.Path,
		"ip", httpapi.ClientIP(r),
		"status", status,
		"code", code,
		"error", err,
	)
	httpapi.WriteError(w, r, status, code, message, details...)
}

func validationError(field, message string) audit.ValidationError {
	return audit.ValidationError{Fields: []audit.FieldError{{Field: field, Message: message}}}
}

func queryInt(raw string, fallback int) int {
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return value
}
