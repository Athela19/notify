package device

import (
	"errors"
	"log/slog"
	"net/http"

	"notifwa/internal/auth"
	"notifwa/internal/platform/realtime"
)

var errRealtimeUnavailable = errors.New("realtime unavailable")

func NewHTTP(svc *Service, guard *auth.Guard, hub *realtime.Hub, origins []string, log *slog.Logger) http.Handler {
	h := NewHandler(svc, hub, origins, log)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/devices", guard.SessionOrKey(h.list))
	mux.HandleFunc("POST /api/v1/devices", guard.Session(guard.CSRF(h.create)))
	mux.HandleFunc("GET /api/v1/devices/{id}", guard.Session(h.get))
	mux.HandleFunc("DELETE /api/v1/devices/{id}", guard.Session(guard.CSRF(h.remove)))
	mux.HandleFunc("POST /api/v1/devices/{id}/connect", guard.Session(guard.CSRF(h.connect)))
	mux.HandleFunc("POST /api/v1/devices/{id}/disconnect", guard.Session(guard.CSRF(h.disconnect)))
	mux.HandleFunc("POST /api/v1/devices/{id}/logout", guard.Session(guard.CSRF(h.logout)))
	mux.HandleFunc("POST /api/v1/devices/{id}/reconnect", guard.Session(guard.CSRF(h.reconnect)))
	mux.HandleFunc("POST /api/v1/devices/{id}/deactivate", guard.Session(guard.CSRF(h.deactivate)))
	mux.HandleFunc("POST /api/v1/devices/{id}/activate", guard.Session(guard.CSRF(h.activate)))
	mux.HandleFunc("GET /api/v1/devices/{id}/ws", guard.Session(h.ws))
	return guard.Wrap(mux)
}
