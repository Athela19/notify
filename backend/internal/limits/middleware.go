package limits

import (
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"time"
)

type Middleware struct {
	svc     *Service
	limiter *RateLimiter
	log     *slog.Logger
	IPFunc  func(*http.Request) string
}

func NewMiddleware(svc *Service, limiter *RateLimiter, log *slog.Logger) *Middleware {
	if log == nil {
		log = slog.Default()
	}
	return &Middleware{svc: svc, limiter: limiter, log: log, IPFunc: remoteIP}
}

func remoteIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if net.ParseIP(host) == nil {
		return ""
	}
	return host
}

func SetHeaders(w http.ResponseWriter, res Result) {
	w.Header().Set("X-RateLimit-Limit", strconv.Itoa(res.Limit))
	w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(res.Remaining))
	w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(res.ResetAt.Unix(), 10))
	if !res.Allowed {
		retry := int(res.Reset.Seconds())
		if retry < 1 {
			retry = 1
		}
		w.Header().Set("Retry-After", strconv.Itoa(retry))
	}
}

type errorEnvelope struct {
	Success bool `json:"success"`
	Error   struct {
		Code    string `json:"code"`
		Message string `json:"message"`
		Details []any  `json:"details"`
	} `json:"error"`
	RequestID string `json:"request_id"`
}

func writeRateLimited(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusTooManyRequests)
	var body errorEnvelope
	body.Success = false
	body.Error.Code = "RATE_LIMITED"
	body.Error.Message = "Terlalu banyak permintaan. Coba lagi nanti."
	body.Error.Details = []any{}
	body.RequestID = w.Header().Get("X-Request-Id")
	_ = json.NewEncoder(w).Encode(body)
}

func (m *Middleware) PublicIP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := ""
		if m.IPFunc != nil {
			ip = m.IPFunc(r)
		}
		if ip == "" {
			next.ServeHTTP(w, r)
			return
		}
		limit := m.svc.Effective(r.Context(), "").PublicRateLimitPerMinute
		res, err := m.limiter.Take(r.Context(), "ip:"+ip, int(limit), time.Minute)
		if err != nil {
			m.log.Warn("limits: public rate limit gagal, fail-open",
				"path", r.URL.Path, "ip", ip, "error", err)
			next.ServeHTTP(w, r)
			return
		}
		SetHeaders(w, res)
		if !res.Allowed {
			writeRateLimited(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}
