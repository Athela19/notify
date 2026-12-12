package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	metricspkg "notifwa/internal/platform/metrics"
)

type Deps struct {
	Log           *slog.Logger
	DB            *pgxpool.Pool
	Origins       []string
	Metrics       *metricspkg.Registry
	MetricsToken  string
	Env           string
	Auth          http.Handler
	Tenant        http.Handler
	Devices       http.Handler
	Messages      http.Handler
	Conversations http.Handler
	Broadcasts    http.Handler
	Dashboard     http.Handler
	Realtime      http.Handler
	APIKeys       http.Handler
	Webhooks      http.Handler
	AuditLogs     http.Handler
	Docs          http.Handler
	Admin         http.Handler
	Meta          http.Handler
}

func New(d Deps) http.Handler {
	mux := http.NewServeMux()

	if d.Auth != nil {
		mux.Handle("/api/v1/auth/", d.Auth)
	}
	if d.Tenant != nil {
		mux.Handle("/api/v1/tenant", d.Tenant)
	}
	if d.Devices != nil {
		mux.Handle("/api/v1/devices", d.Devices)
		mux.Handle("/api/v1/devices/", d.Devices)
	}
	if d.Messages != nil {
		mux.Handle("/api/v1/messages", d.Messages)
		mux.Handle("/api/v1/messages/", d.Messages)
	}
	if d.Conversations != nil {
		mux.Handle("/api/v1/conversations", d.Conversations)
		mux.Handle("/api/v1/conversations/", d.Conversations)
	}
	if d.Broadcasts != nil {
		mux.Handle("/api/v1/broadcasts", d.Broadcasts)
		mux.Handle("/api/v1/broadcasts/", d.Broadcasts)
	}
	if d.Dashboard != nil {
		mux.Handle("/api/v1/dashboard/", d.Dashboard)
		mux.Handle("/api/v1/usage", d.Dashboard)
	}
	if d.APIKeys != nil {
		mux.Handle("/api/v1/api-keys", d.APIKeys)
		mux.Handle("/api/v1/api-keys/", d.APIKeys)
	}
	if d.Webhooks != nil {
		mux.Handle("/api/v1/webhooks", d.Webhooks)
		mux.Handle("/api/v1/webhooks/", d.Webhooks)
	}
	if d.AuditLogs != nil {
		mux.Handle("/api/v1/audit-logs", d.AuditLogs)
	}
	if d.Realtime != nil {
		mux.Handle("/api/v1/realtime/ws", d.Realtime)
	}
	if d.Docs != nil {
		mux.Handle("/swagger/", d.Docs)
	}
	if d.Admin != nil {
		mux.Handle("/api/v1/admin/", d.Admin)
	}
	if d.Meta != nil {
		mux.Handle("/api/v1/meta", d.Meta)
	}

	metricsHTTP := &metricsEndpoint{deps: d}
	mux.Handle("GET /internal/metrics", metricsHTTP)

	mux.HandleFunc("GET /health/live", func(w http.ResponseWriter, r *http.Request) {
		WriteData(w, http.StatusOK, map[string]string{"status": "ok"}, nil)
	})
	mux.HandleFunc("GET /api/v1/health/live", func(w http.ResponseWriter, r *http.Request) {
		WriteData(w, http.StatusOK, map[string]string{"status": "ok"}, nil)
	})

	ready := func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := d.DB.Ping(ctx); err != nil {
			d.Log.Error("readiness failed", "request_id", RequestIDFrom(r.Context()), "method", r.Method, "path", r.URL.Path, "ip", ClientIP(r), "error", err)
			WriteError(w, r, http.StatusServiceUnavailable, "NOT_READY", "Layanan belum siap. Coba lagi nanti.")
			return
		}
		WriteData(w, http.StatusOK, map[string]string{"status": "ready"}, nil)
	}
	mux.HandleFunc("GET /health/ready", ready)
	mux.HandleFunc("GET /api/v1/health/ready", ready)

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "Data tidak ditemukan.")
	})

	return Chain(mux, RequestID, MetricsMiddleware(d.Metrics), Recover(d.Log), Logger(d.Log), CORS(d.Origins))
}
