package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	metricspkg "notifwa/internal/platform/metrics"
)

func TestMetricsEndpointAuthorization(t *testing.T) {
	t.Parallel()
	reg := metricspkg.New()
	reg.Counter("requests_total", "")
	reg.Inc("requests_total", nil)
	handler := &metricsEndpoint{deps: Deps{Metrics: reg, MetricsToken: "secret"}}

	unauthorized := httptest.NewRecorder()
	handler.ServeHTTP(unauthorized, httptest.NewRequest(http.MethodGet, "/internal/metrics", nil))
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized status=%d", unauthorized.Code)
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/internal/metrics", nil)
	req.Header.Set("Authorization", "Bearer secret")
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("authorized status=%d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "requests_total") {
		t.Fatalf("metrics body=%q", rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/plain; version=0.0.4") {
		t.Fatalf("content-type=%q", got)
	}
}

func TestMetricsEndpointProductionWithoutTokenAllowsLoopbackOnly(t *testing.T) {
	t.Parallel()
	handler := &metricsEndpoint{deps: Deps{Env: "production"}}

	local := httptest.NewRequest(http.MethodGet, "/internal/metrics", nil)
	local.RemoteAddr = "127.0.0.1:1234"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, local)
	if rec.Code != http.StatusOK {
		t.Fatalf("loopback status=%d", rec.Code)
	}

	remote := httptest.NewRequest(http.MethodGet, "/internal/metrics", nil)
	remote.RemoteAddr = "203.0.113.5:1234"
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, remote)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("remote status=%d", rec.Code)
	}
}

func TestMetricsMiddlewareUsesServeMuxPattern(t *testing.T) {
	t.Parallel()
	reg := metricspkg.New()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/things/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
	})
	handler := Chain(mux, MetricsMiddleware(reg))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/things/abc", nil))
	text := reg.Render()
	if !strings.Contains(text, `route="/api/v1/things/{id}"`) || !strings.Contains(text, `status="201"`) {
		t.Fatalf("metrics=%s", text)
	}
}
