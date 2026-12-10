package webhook

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"notifwa/internal/auth"
	"notifwa/internal/limits"
	"notifwa/internal/platform/httpapi"
)

type Handler struct {
	svc *Service
	log *slog.Logger
}

func NewHandler(svc *Service, log *slog.Logger) *Handler {
	return &Handler{svc: svc, log: log}
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	_, tenant, ok := h.actor(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	items, meta, err := h.svc.List(r.Context(), tenant.ID, ListFilter{
		Q:       strings.TrimSpace(q.Get("q")),
		Status:  strings.TrimSpace(q.Get("status")),
		Page:    queryInt(q.Get("page"), 1),
		PerPage: queryInt(q.Get("per_page"), 10),
	})
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpapi.WriteData(w, http.StatusOK, map[string]any{"endpoints": items}, meta)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	user, tenant, ok := h.actor(w, r)
	if !ok {
		return
	}
	var body EndpointInput
	if !h.decode(w, r, &body) {
		return
	}
	result, err := h.svc.Create(r.Context(), user, tenant.ID, body, h.meta(r))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpapi.WriteData(w, http.StatusCreated, result, nil)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	user, tenant, ok := h.actor(w, r)
	if !ok {
		return
	}
	var body EndpointInput
	if !h.decode(w, r, &body) {
		return
	}
	updated, err := h.svc.Update(r.Context(), user, tenant.ID, r.PathValue("id"), body, h.meta(r))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpapi.WriteData(w, http.StatusOK, map[string]any{"endpoint": updated}, nil)
}

func (h *Handler) remove(w http.ResponseWriter, r *http.Request) {
	user, tenant, ok := h.actor(w, r)
	if !ok {
		return
	}
	if err := h.svc.Delete(r.Context(), user, tenant.ID, r.PathValue("id"), h.meta(r)); err != nil {
		h.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) rotate(w http.ResponseWriter, r *http.Request) {
	user, tenant, ok := h.actor(w, r)
	if !ok {
		return
	}
	result, err := h.svc.Rotate(r.Context(), user, tenant.ID, r.PathValue("id"), h.meta(r))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpapi.WriteData(w, http.StatusOK, result, nil)
}

func (h *Handler) test(w http.ResponseWriter, r *http.Request) {
	user, tenant, ok := h.actor(w, r)
	if !ok {
		return
	}
	result, err := h.svc.Test(r.Context(), user, tenant.ID, r.PathValue("id"), h.meta(r))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpapi.WriteData(w, http.StatusOK, result, nil)
}

func (h *Handler) deliveries(w http.ResponseWriter, r *http.Request) {
	_, tenant, ok := h.actor(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	items, meta, err := h.svc.Deliveries(r.Context(), tenant.ID, r.PathValue("id"), DeliveryFilter{
		Status:    strings.TrimSpace(q.Get("status")),
		EventType: strings.TrimSpace(q.Get("event_type")),
		Page:      queryInt(q.Get("page"), 1),
		PerPage:   queryInt(q.Get("per_page"), 10),
	})
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpapi.WriteData(w, http.StatusOK, map[string]any{"deliveries": items}, meta)
}

func (h *Handler) redeliver(w http.ResponseWriter, r *http.Request) {
	user, tenant, ok := h.actor(w, r)
	if !ok {
		return
	}
	created, err := h.svc.Redeliver(r.Context(), user, tenant.ID, r.PathValue("id"), h.meta(r))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpapi.WriteData(w, http.StatusOK, map[string]any{"delivery": created}, nil)
}

func (h *Handler) meta(r *http.Request) Meta {
	return Meta{IP: httpapi.ClientIP(r), RequestID: httpapi.RequestIDFrom(r.Context())}
}

func (h *Handler) actor(w http.ResponseWriter, r *http.Request) (auth.User, auth.Tenant, bool) {
	user, ok := auth.UserFrom(r.Context())
	if !ok {
		h.fail(w, r, ErrUnauthorized)
		return auth.User{}, auth.Tenant{}, false
	}
	tenant, ok := auth.TenantFrom(r.Context())
	if !ok {
		h.fail(w, r, ErrUnauthorized)
		return auth.User{}, auth.Tenant{}, false
	}
	return user, tenant, true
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
	case errors.Is(err, limits.ErrLimitReached):
		status, code, message = http.StatusUnprocessableEntity, "LIMIT_REACHED", err.Error()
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
	h.log.Log(r.Context(), level, "webhook request failed",
		"request_id", httpapi.RequestIDFrom(r.Context()),
		"method", r.Method,
		"path", r.URL.Path,
		"ip", httpapi.ClientIP(r),
		"status", status,
		"code", code,
		"error", err,
	)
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
