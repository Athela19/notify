package admin

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"notifwa/internal/auth"
	"notifwa/internal/platform/auditmeta"
	"notifwa/internal/platform/httpapi"
)

type Handler struct {
	svc *Service
	log *slog.Logger
}

func NewHandler(svc *Service, log *slog.Logger) *Handler {
	if log == nil {
		log = slog.Default()
	}
	return &Handler{svc: svc, log: log}
}

func pageParams(r *http.Request) (page, perPage int) {
	page, _ = strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("page")))
	perPage, _ = strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("per_page")))
	if page < 1 {
		page = 1
	}
	if perPage <= 0 {
		perPage = 10
	}
	if perPage > 100 {
		perPage = 100
	}
	return page, perPage
}

func listMeta(page, perPage int, total int64) map[string]any {
	totalPages := int64(0)
	if perPage > 0 {
		totalPages = (total + int64(perPage) - 1) / int64(perPage)
	}
	return map[string]any{"page": page, "per_page": perPage, "total": total, "total_pages": totalPages}
}

func (h *Handler) actor(w http.ResponseWriter, r *http.Request) (auth.User, auth.Tenant, bool) {
	user, okUser := auth.UserFrom(r.Context())
	tenant, okTenant := auth.TenantFrom(r.Context())
	if !okUser || !okTenant {
		httpapi.WriteError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi Anda sudah berakhir. Silakan masuk lagi.")
		return auth.User{}, auth.Tenant{}, false
	}
	return user, tenant, true
}

func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	status, code, message := http.StatusInternalServerError, "INTERNAL_ERROR", httpapi.GenericFailure
	switch {
	case errors.Is(err, ErrNotFound):
		status, code, message = http.StatusNotFound, "NOT_FOUND", "Tenant tidak ditemukan."
	case errors.Is(err, ErrValidation):
		status, code, message = http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Isian tidak valid."
	case errors.Is(err, ErrOwnTenant):
		status, code, message = http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Tenant Anda sendiri tidak dapat ditangguhkan."
	}
	level := slog.LevelInfo
	if status >= 500 {
		level = slog.LevelError
	}
	h.log.Log(r.Context(), level, "admin request failed",
		"request_id", httpapi.RequestIDFrom(r.Context()),
		"method", r.Method,
		"path", r.URL.Path,
		"ip", httpapi.ClientIP(r),
		"status", status,
		"code", code,
		"error", err,
	)
	httpapi.WriteError(w, r, status, code, message)
}

func (h *Handler) listTenants(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := h.actor(w, r); !ok {
		return
	}
	page, perPage := pageParams(r)
	items, total, err := h.svc.ListTenants(r.Context(), TenantFilter{
		Query: r.URL.Query().Get("q"), Status: r.URL.Query().Get("status"), Page: page, PerPage: perPage,
	})
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpapi.WriteData(w, http.StatusOK, map[string]any{"tenants": items}, listMeta(page, perPage, total))
}

func (h *Handler) getTenant(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := h.actor(w, r); !ok {
		return
	}
	tenantID := r.PathValue("id")
	if !validUUID(tenantID) {
		httpapi.WriteError(w, r, http.StatusBadRequest, "INVALID_BODY", "ID tenant tidak valid.")
		return
	}
	detail, err := h.svc.TenantDetail(r.Context(), tenantID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	data := map[string]any{"tenant": detail}
	if effective, ok := h.svc.EffectiveLimits(r.Context(), tenantID); ok {
		data["limits"] = effective
	}
	httpapi.WriteData(w, http.StatusOK, data, nil)
}

type tenantStatusRequest struct {
	Status string `json:"status"`
	Reason string `json:"reason"`
}

func (h *Handler) patchTenant(w http.ResponseWriter, r *http.Request) {
	user, actorTenant, ok := h.actor(w, r)
	if !ok {
		return
	}
	tenantID := r.PathValue("id")
	if !validUUID(tenantID) {
		httpapi.WriteError(w, r, http.StatusBadRequest, "INVALID_BODY", "ID tenant tidak valid.")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var body tenantStatusRequest
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&body); err != nil {
		httpapi.WriteError(w, r, http.StatusBadRequest, "INVALID_BODY", "Body permintaan tidak valid.")
		return
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		httpapi.WriteError(w, r, http.StatusBadRequest, "INVALID_BODY", "Body permintaan tidak valid.")
		return
	}
	entry := auditmeta.Entry(r, tenantID, "", "tenant", tenantID)
	entry.ActorID = user.ID
	updated, err := h.svc.SetTenantStatus(r.Context(), entry, actorTenant.ID, tenantID, body.Status, body.Reason)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpapi.WriteData(w, http.StatusOK, map[string]any{"tenant": updated}, nil)
}

func (h *Handler) listDevices(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := h.actor(w, r); !ok {
		return
	}
	page, perPage := pageParams(r)
	items, total, err := h.svc.ListDevices(r.Context(), DeviceFilter{
		Query: r.URL.Query().Get("q"), Status: r.URL.Query().Get("status"),
		TenantID: r.URL.Query().Get("tenant_id"), Page: page, PerPage: perPage,
	})
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpapi.WriteData(w, http.StatusOK, map[string]any{"devices": items}, listMeta(page, perPage, total))
}

func (h *Handler) webhooks(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := h.actor(w, r); !ok {
		return
	}
	page, perPage := pageParams(r)
	items, total, err := h.svc.ListWebhookFailures(r.Context(), WebhookFilter{
		Query: r.URL.Query().Get("q"), Status: r.URL.Query().Get("status"),
		TenantID: r.URL.Query().Get("tenant_id"), Page: page, PerPage: perPage,
	})
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpapi.WriteData(w, http.StatusOK, map[string]any{"webhook_failures": items}, listMeta(page, perPage, total))
}

func (h *Handler) auditLogs(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := h.actor(w, r); !ok {
		return
	}
	page, perPage := pageParams(r)
	q := r.URL.Query()
	filter := AuditFilter{
		TenantID: q.Get("tenant_id"), Action: q.Get("action"), ResourceType: q.Get("resource_type"),
		ActorType: q.Get("actor_type"), ActorID: q.Get("actor_id"), Page: page, PerPage: perPage,
	}
	if v := strings.TrimSpace(q.Get("from")); v != "" {
		parsed, err := time.Parse(time.RFC3339, v)
		if err != nil {
			h.fail(w, r, ErrValidation)
			return
		}
		filter.From = &parsed
	}
	if v := strings.TrimSpace(q.Get("to")); v != "" {
		parsed, err := time.Parse(time.RFC3339, v)
		if err != nil {
			h.fail(w, r, ErrValidation)
			return
		}
		filter.To = &parsed
	}
	items, total, err := h.svc.ListAudit(r.Context(), filter)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpapi.WriteData(w, http.StatusOK, map[string]any{"audit_logs": items}, listMeta(page, perPage, total))
}
