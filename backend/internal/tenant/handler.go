package tenant

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"notifwa/internal/auth"
	"notifwa/internal/platform/httpapi"
)

type Handler struct {
	svc *Service
	log *slog.Logger
}

func NewHandler(svc *Service, log *slog.Logger) *Handler {
	return &Handler{svc: svc, log: log}
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := h.tenantID(w, r)
	if !ok {
		return
	}
	t, err := h.svc.Get(r.Context(), tenantID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpapi.WriteData(w, http.StatusOK, t, nil)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	user, ok := auth.UserFrom(r.Context())
	if !ok {
		h.fail(w, r, ErrUnauthorized)
		return
	}
	tenantID, ok := h.tenantID(w, r)
	if !ok {
		return
	}

	var body UpdateInput
	if !h.decode(w, r, &body) {
		return
	}

	t, err := h.svc.Update(r.Context(), user, tenantID, body, Meta{
		IP:        httpapi.ClientIP(r),
		RequestID: httpapi.RequestIDFrom(r.Context()),
	})
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpapi.WriteData(w, http.StatusOK, t, nil)
}

func (h *Handler) tenantID(w http.ResponseWriter, r *http.Request) (string, bool) {
	t, ok := auth.TenantFrom(r.Context())
	if !ok {
		h.fail(w, r, ErrUnauthorized)
		return "", false
	}
	return t.ID, true
}

func (h *Handler) decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		h.logFailure(r, http.StatusBadRequest, "INVALID_BODY", err)
		httpapi.WriteError(w, r, http.StatusBadRequest, "INVALID_BODY", "Data yang dikirim belum bisa diproses. Coba periksa kembali.")
		return false
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		h.logFailure(r, http.StatusBadRequest, "INVALID_BODY", err)
		httpapi.WriteError(w, r, http.StatusBadRequest, "INVALID_BODY", "Data yang dikirim belum bisa diproses. Coba periksa kembali.")
		return false
	}
	return true
}

func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	status, code, message := http.StatusInternalServerError, "INTERNAL_ERROR", httpapi.GenericFailure
	var details []any

	var validation ValidationError
	switch {
	case errors.As(err, &validation):
		status, code, message = http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Periksa kembali data Anda."
		details = make([]any, 0, len(validation.Fields))
		for _, f := range validation.Fields {
			details = append(details, f)
		}
	case errors.Is(err, ErrEmailNotVerified):
		status, code, message = http.StatusForbidden, "EMAIL_NOT_VERIFIED", "Email Anda belum diverifikasi. Verifikasi dulu ya."
	case errors.Is(err, ErrNotFound):
		status, code, message = http.StatusNotFound, "NOT_FOUND", "Data yang dicari tidak ditemukan."
	case errors.Is(err, ErrUnauthorized):
		status, code, message = http.StatusUnauthorized, "UNAUTHORIZED", "Sesi Anda sudah berakhir. Silakan masuk lagi."
	}

	h.logFailure(r, status, code, err)
	httpapi.WriteError(w, r, status, code, message, details...)
}

func (h *Handler) logFailure(r *http.Request, status int, code string, err error) {
	level := slog.LevelInfo
	switch {
	case status >= http.StatusInternalServerError:
		level = slog.LevelError
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		level = slog.LevelWarn
	}
	h.log.Log(r.Context(), level, "tenant request failed",
		"request_id", httpapi.RequestIDFrom(r.Context()),
		"method", r.Method,
		"path", r.URL.Path,
		"ip", httpapi.ClientIP(r),
		"status", status,
		"code", code,
		"error", err,
	)
}
