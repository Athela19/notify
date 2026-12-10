package limits

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func testService() *Service {
	return New(nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func TestResolveLimitsDefaults(t *testing.T) {
	got := resolveLimits(nil, nil)
	want := DefaultLimits()
	if got != want {
		t.Fatalf("defaults=%+v want %+v", got, want)
	}
	if got.PricePerMessageIDR != 500 {
		t.Fatalf("price=%d want 500", got.PricePerMessageIDR)
	}
}

func TestResolveLimitsTenantOverridesGlobal(t *testing.T) {
	global := map[Key]int64{KeyDeviceLimit: 20, KeyPricePerMessageIDR: 750}
	tenant := map[Key]int64{KeyDeviceLimit: 3}
	got := resolveLimits(global, tenant)
	if got.DeviceLimit != 3 {
		t.Fatalf("device limit=%d want tenant override 3", got.DeviceLimit)
	}
	if got.PricePerMessageIDR != 750 {
		t.Fatalf("price=%d want global 750", got.PricePerMessageIDR)
	}
	if got.APIKeyRateLimitPerMinute != 120 {
		t.Fatalf("apikey limit=%d want default 120", got.APIKeyRateLimitPerMinute)
	}
}

func TestPricePerMessageIDRDefault(t *testing.T) {
	svc := testService()
	if got := svc.PricePerMessageIDR(context.Background()); got != 500 {
		t.Fatalf("price=%d want 500", got)
	}
	if got := svc.PricePerMessageIDRForTenant(context.Background(), "tenant-x"); got != 500 {
		t.Fatalf("tenant price=%d want 500", got)
	}
}

func TestValidate(t *testing.T) {
	if err := Validate(KeyPricePerMessageIDR, 0); err != nil {
		t.Fatalf("price 0 should be allowed: %v", err)
	}
	if err := Validate(KeyPricePerMessageIDR, -1); err == nil {
		t.Fatal("negative price should be rejected")
	}
	if err := Validate(KeyDeviceLimit, 0); err == nil {
		t.Fatal("zero device limit should be rejected")
	}
	if err := Validate(Key("unknown"), 1); err == nil {
		t.Fatal("unknown key should be rejected")
	}
}

func TestFixedWindowStart(t *testing.T) {
	now := time.Date(2026, 11, 18, 14, 37, 22, 0, time.UTC)
	if got := FixedWindowStart(now, time.Minute); !got.Equal(time.Date(2026, 11, 18, 14, 37, 0, 0, time.UTC)) {
		t.Fatalf("minute window=%v", got)
	}
	if got := FixedWindowStart(now, 15*time.Minute); !got.Equal(time.Date(2026, 11, 18, 14, 30, 0, 0, time.UTC)) {
		t.Fatalf("15m window=%v", got)
	}
	if got := FixedWindowStart(now, time.Hour); !got.Equal(time.Date(2026, 11, 18, 14, 0, 0, 0, time.UTC)) {
		t.Fatalf("hour window=%v", got)
	}
}

func TestRateLimiterMemory(t *testing.T) {
	limiter := NewRateLimiter(nil, nil)
	ctx := context.Background()

	res, err := limiter.Take(ctx, "bucket", 2, time.Minute)
	if err != nil || !res.Allowed || res.Remaining != 1 || res.Limit != 2 {
		t.Fatalf("first=%+v err=%v", res, err)
	}
	res, _ = limiter.Take(ctx, "bucket", 2, time.Minute)
	if !res.Allowed || res.Remaining != 0 {
		t.Fatalf("second=%+v", res)
	}
	res, _ = limiter.Take(ctx, "bucket", 2, time.Minute)
	if res.Allowed || res.Remaining != 0 || res.Reset <= 0 || res.Reset > time.Minute {
		t.Fatalf("third=%+v", res)
	}

	count, err := limiter.Count(ctx, "bucket", time.Minute)
	if err != nil || count != 3 {
		t.Fatalf("count=%d err=%v", count, err)
	}
	if err := limiter.ResetBucket(ctx, "bucket"); err != nil {
		t.Fatal(err)
	}
	if count, _ := limiter.Count(ctx, "bucket", time.Minute); count != 0 {
		t.Fatalf("count after reset=%d", count)
	}
}

func TestRateLimiterSliding(t *testing.T) {
	limiter := NewRateLimiter(nil, nil)
	ctx := context.Background()
	now := time.Date(2026, 11, 18, 14, 37, 22, 0, time.UTC)
	limiter.SetNowFunc(func() time.Time { return now })

	for i := 0; i < 3; i++ {
		if err := limiter.RecordHit(ctx, "login:x"); err != nil {
			t.Fatal(err)
		}
	}
	now = now.Add(2 * time.Minute)
	for i := 0; i < 2; i++ {
		if err := limiter.RecordHit(ctx, "login:x"); err != nil {
			t.Fatal(err)
		}
	}
	count, err := limiter.SlidingCount(ctx, "login:x", 15*time.Minute)
	if err != nil || count != 5 {
		t.Fatalf("sliding count=%d err=%v want 5", count, err)
	}

	now = now.Add(14 * time.Minute)
	count, _ = limiter.SlidingCount(ctx, "login:x", 15*time.Minute)
	if count != 2 {
		t.Fatalf("sliding count after expiry=%d want 2 (only latest minute hits within window)", count)
	}

	if err := limiter.ResetBucket(ctx, "login:x"); err != nil {
		t.Fatal(err)
	}
	if count, _ := limiter.SlidingCount(ctx, "login:x", 15*time.Minute); count != 0 {
		t.Fatalf("count after reset=%d", count)
	}
}

func TestRateLimiterParallel(t *testing.T) {
	limiter := NewRateLimiter(nil, nil)
	ctx := context.Background()
	const limit = 25
	const goroutines = 100

	var wg sync.WaitGroup
	var mu sync.Mutex
	allowed := 0
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := limiter.Take(ctx, "parallel", limit, time.Minute)
			if err != nil {
				t.Errorf("take: %v", err)
			}
			if res.Allowed {
				mu.Lock()
				allowed++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if allowed != limit {
		t.Fatalf("allowed=%d want exactly %d (parallel race)", allowed, limit)
	}
}

func TestPublicIPMiddlewareHeadersAnd429(t *testing.T) {
	svc := testService()
	limiter := NewRateLimiter(nil, nil)
	mw := NewMiddleware(svc, limiter, slog.New(slog.NewTextHandler(io.Discard, nil)))
	mw.IPFunc = func(*http.Request) string { return "203.0.113.7" }

	handler := mw.PublicIP(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}
	if rec.Header().Get("X-RateLimit-Limit") != "300" {
		t.Fatalf("limit header=%q", rec.Header().Get("X-RateLimit-Limit"))
	}
	if rec.Header().Get("X-RateLimit-Remaining") != "299" {
		t.Fatalf("remaining header=%q", rec.Header().Get("X-RateLimit-Remaining"))
	}
	if rec.Header().Get("X-RateLimit-Reset") == "" {
		t.Fatal("missing reset header")
	}
}

func TestPublicIPMiddleware429(t *testing.T) {
	svc := testService()
	limiter := NewRateLimiter(nil, nil)
	ctx := context.Background()
	for i := 0; i < 300; i++ {
		if _, err := limiter.Take(ctx, "ip:203.0.113.9", 300, time.Minute); err != nil {
			t.Fatal(err)
		}
	}
	mw := NewMiddleware(svc, limiter, slog.New(slog.NewTextHandler(io.Discard, nil)))
	mw.IPFunc = func(*http.Request) string { return "203.0.113.9" }
	handler := mw.PublicIP(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("handler must not run when rate limited")
	}))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Retry-After") == "" || rec.Header().Get("X-RateLimit-Remaining") != "0" {
		t.Fatalf("headers=%v", rec.Header())
	}
}

func TestLimitReachedError(t *testing.T) {
	err := NewLimitReachedError("device", 10, "Batas device tercapai (maksimal 10). Hapus device lama.")
	if err.Error() == "" {
		t.Fatal("empty message")
	}
	var target *LimitReachedError
	if !errorAs(err, &target) || target.Limit != 10 {
		t.Fatalf("as failed: %v", err)
	}
}

func errorAs(err error, target **LimitReachedError) bool {
	for err != nil {
		if v, ok := err.(*LimitReachedError); ok {
			*target = v
			return true
		}
		type unwrapper interface{ Unwrap() error }
		u, ok := err.(unwrapper)
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}
