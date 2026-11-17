package httpapi

import (
	"context"
	"crypto/subtle"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	metricspkg "notifwa/internal/platform/metrics"
)

// MetricsMiddleware records HTTP request counts using the matched ServeMux
// pattern as the route label to keep cardinality bounded.
func MetricsMiddleware(reg *metricspkg.Registry) func(http.Handler) http.Handler {
	if reg == nil {
		reg = metricspkg.Default
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rec := &recorder{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(rec, r)
			route := r.Pattern
			if route == "" {
				route = "unmatched"
			} else if _, path, ok := strings.Cut(route, " "); ok {
				route = path
			}
			reg.Inc("notify_http_requests_total", map[string]string{
				"method": r.Method,
				"route":  route,
				"status": strconv.Itoa(rec.status),
			})
		})
	}
}

type metricsEndpoint struct {
	deps          Deps
	mu            sync.Mutex
	lastQueueWarn time.Time
}

func (h *metricsEndpoint) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !h.authorized(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	h.refreshGauges(r.Context())
	reg := h.deps.Metrics
	if reg == nil {
		reg = metricspkg.Default
	}
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte(reg.Render()))
}

func (h *metricsEndpoint) authorized(r *http.Request) bool {
	token := h.deps.MetricsToken
	if token != "" {
		expected := "Bearer " + token
		return subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte(expected)) == 1
	}
	if h.deps.Env == "production" {
		ip := net.ParseIP(ClientIP(r))
		return ip != nil && ip.IsLoopback()
	}
	return true
}

func (h *metricsEndpoint) refreshGauges(parent context.Context) {
	if h.deps.DB == nil {
		return
	}
	ctx, cancel := context.WithTimeout(parent, 2*time.Second)
	defer cancel()
	reg := h.deps.Metrics
	if reg == nil {
		reg = metricspkg.Default
	}

	var queued int64
	rows, err := h.deps.DB.Query(ctx, `SELECT status, COUNT(*) FROM jobs GROUP BY status`)
	if err != nil {
		h.deps.Log.Warn("metrics gauge query failed", "query", "jobs", "error", err)
	} else {
		for rows.Next() {
			var status string
			var count int64
			if err := rows.Scan(&status, &count); err != nil {
				h.deps.Log.Warn("metrics gauge scan failed", "query", "jobs", "error", err)
				break
			}
			reg.Set("notify_queue_depth", float64(count), map[string]string{"status": status})
			if status == "queued" {
				queued = count
			}
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			h.deps.Log.Warn("metrics gauge rows failed", "query", "jobs", "error", err)
		}
	}
	if queued > 1000 {
		h.mu.Lock()
		shouldWarn := time.Since(h.lastQueueWarn) > 5*time.Minute
		if shouldWarn {
			h.lastQueueWarn = time.Now()
		}
		h.mu.Unlock()
		if shouldWarn {
			h.deps.Log.Warn("queue depth threshold exceeded", "status", "queued", "depth", queued, "threshold", 1000)
		}
	}

	rows, err = h.deps.DB.Query(ctx, `SELECT status, COUNT(*) FROM devices WHERE deleted_at IS NULL GROUP BY status`)
	if err != nil {
		h.deps.Log.Warn("metrics gauge query failed", "query", "devices", "error", err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var status string
		var count int64
		if err := rows.Scan(&status, &count); err != nil {
			h.deps.Log.Warn("metrics gauge scan failed", "query", "devices", "error", err)
			return
		}
		reg.Set("notify_devices_by_status", float64(count), map[string]string{"status": status})
	}
	if err := rows.Err(); err != nil {
		h.deps.Log.Warn("metrics gauge rows failed", "query", "devices", "error", err)
	}
}
