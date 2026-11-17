package dashboard

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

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

func (h *Handler) overview(w http.ResponseWriter, r *http.Request) {
	user, tenant, ok := h.actor(w, r)
	if !ok {
		return
	}
	o, err := h.svc.Overview(r.Context(), user, tenant.ID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpapi.WriteData(w, http.StatusOK, map[string]any{"overview": o}, nil)
}

func (h *Handler) stats(w http.ResponseWriter, r *http.Request) {
	user, tenant, ok := h.actor(w, r)
	if !ok {
		return
	}
	period := StatsPeriod(strings.TrimSpace(r.URL.Query().Get("period")))
	if period == "" {
		period = PeriodToday
	}
	s, err := h.svc.Stats(r.Context(), user, tenant, period)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpapi.WriteData(w, http.StatusOK, map[string]any{"stats": s}, nil)
}

func (h *Handler) activities(w http.ResponseWriter, r *http.Request) {
	user, tenant, ok := h.actor(w, r)
	if !ok {
		return
	}
	limit := 20
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil {
			limit = n
		}
	}
	offset := 0
	if raw := strings.TrimSpace(r.URL.Query().Get("offset")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			offset = n
		}
	}
	items, err := h.svc.Activities(r.Context(), user, tenant.ID, limit, offset)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpapi.WriteData(w, http.StatusOK, map[string]any{"activities": items}, nil)
}

func (h *Handler) usage(w http.ResponseWriter, r *http.Request) {
	user, tenant, ok := h.actor(w, r)
	if !ok {
		return
	}
	u, err := h.svc.Usage(r.Context(), user, tenant)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpapi.WriteData(w, http.StatusOK, map[string]any{"usage": u}, nil)
}

func (h *Handler) actor(w http.ResponseWriter, r *http.Request) (auth.User, auth.Tenant, bool) {
	user, ok := auth.UserFrom(r.Context())
	if !ok {
		httpapi.WriteError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi Anda sudah berakhir. Silakan masuk lagi.")
		return auth.User{}, auth.Tenant{}, false
	}
	tenant, ok := auth.TenantFrom(r.Context())
	if !ok {
		httpapi.WriteError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi Anda sudah berakhir. Silakan masuk lagi.")
		return auth.User{}, auth.Tenant{}, false
	}
	return user, tenant, true
}

func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	status, code, message := http.StatusInternalServerError, "INTERNAL_ERROR", httpapi.GenericFailure
	switch {
	case errors.Is(err, ErrEmailNotVerified):
		status, code, message = http.StatusForbidden, "EMAIL_NOT_VERIFIED", "Email Anda belum diverifikasi. Verifikasi dulu ya."
	case errors.Is(err, ErrInvalidPeriod):
		status, code, message = http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Periode tidak valid. Gunakan today, 7d, atau 30d."
	case errors.Is(err, auth.ErrUnauthorized):
		status, code, message = http.StatusUnauthorized, "UNAUTHORIZED", "Sesi Anda sudah berakhir. Silakan masuk lagi."
	}
	h.logFailure(r, status, code, err)
	httpapi.WriteError(w, r, status, code, message)
}

func (h *Handler) logFailure(r *http.Request, status int, code string, err error) {
	level := slog.LevelInfo
	if status >= 500 {
		level = slog.LevelError
	} else if status == 401 || status == 403 {
		level = slog.LevelWarn
	}
	h.log.Log(r.Context(), level, "dashboard request failed",
		"request_id", httpapi.RequestIDFrom(r.Context()),
		"method", r.Method,
		"path", r.URL.Path,
		"ip", httpapi.ClientIP(r),
		"status", status,
		"code", code,
		"error", err,
	)
}
