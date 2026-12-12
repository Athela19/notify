package meta

import (
	"log/slog"
	"net/http"

	"notifwa/internal/auth"
	"notifwa/internal/broadcast"
	"notifwa/internal/device"
	"notifwa/internal/messaging"
	"notifwa/internal/platform/httpapi"
	"notifwa/internal/webhook"
)

type Handler struct {
	log *slog.Logger
}

func NewHandler(log *slog.Logger) *Handler {
	return &Handler{log: log}
}

type Meta struct {
	WebhookEvents     []string `json:"webhook_events"`
	DeviceStatuses    []string `json:"device_statuses"`
	BroadcastStatuses []string `json:"broadcast_statuses"`
	MessageStatuses   []string `json:"message_statuses"`
	APIKeyStatuses    []string `json:"api_key_statuses"`
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	if _, ok := auth.TenantFrom(r.Context()); !ok {
		httpapi.WriteError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi Anda sudah berakhir. Silakan masuk lagi.")
		return
	}
	httpapi.WriteData(w, http.StatusOK, Meta{
		WebhookEvents:     webhook.SupportedEvents(),
		DeviceStatuses:    device.StatusOptions,
		BroadcastStatuses: broadcast.StatusOptions,
		MessageStatuses:   messaging.StatusOptions,
		APIKeyStatuses:    []string{"active", "revoked"},
	}, nil)
}
