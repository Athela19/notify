package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/apikey"
	"notifwa/internal/auth"
	"notifwa/internal/device"
	"notifwa/internal/messaging"
	"notifwa/internal/platform/httpapi"
	"notifwa/internal/platform/realtime"
)

type apiKeyCreateEnvelope struct {
	Data apikey.CreateResult `json:"data"`
}

type apiKeyListEnvelope struct {
	Data struct {
		Keys []apikey.Key `json:"api_keys"`
	} `json:"data"`
	Meta apikey.ListMeta `json:"meta"`
}

func TestAPIKeyHTTPIntegration(t *testing.T) {
	dsn := testDSN(t)

	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		t.Fatal(err)
	}

	log := discardLogger()
	mail := newCaptureMailer()
	authSvc, err := auth.New(pool, mail, auth.Options{
		Pepper:         "test-pepper",
		OTPTTL:         10 * time.Minute,
		OTPMaxAttempts: 5,
		AccessTTL:      15 * time.Minute,
		RefreshTTL:     time.Hour,
	}, log)
	if err != nil {
		t.Fatal(err)
	}

	origins := []string{"http://localhost:5173"}
	guard := auth.NewGuard(authSvc, log, origins)
	keySvc := apikey.New(pool, log)
	guard.SetAPIKeyAuthenticator(keySvc)
	hub := realtime.NewHub(pool, log)
	go func() { _ = hub.Run(ctx) }()

	handler := httpapi.New(httpapi.Deps{
		Log:      log,
		DB:       pool,
		Origins:  origins,
		Auth:     auth.NewHandler(authSvc, auth.HTTPConfig{Origins: origins, AccessTTL: 15 * time.Minute, RefreshTTL: time.Hour}, log),
		Devices:  device.NewHTTP(device.New(pool, log), guard, hub, origins, log),
		Messages: messaging.NewHTTP(messaging.New(pool, log), guard, log),
		APIKeys:  apikey.NewHTTP(keySvc, guard, log),
	})

	meta := auth.Meta{IP: "198.51.100.50", UserAgent: "apikey-integration"}
	password := "Sinyal2026ku"
	emailA := fmt.Sprintf("apikey.a.%d@example.com", time.Now().UnixNano())
	emailB := fmt.Sprintf("apikey.b.%d@example.com", time.Now().UnixNano())

	userA, err := authSvc.Register(ctx, auth.RegisterInput{Name: "Key A", Email: emailA, Password: password}, meta)
	if err != nil {
		t.Fatalf("register A: %v", err)
	}
	defer cleanupTenant(pool, userA.TenantID)
	userB, err := authSvc.Register(ctx, auth.RegisterInput{Name: "Key B", Email: emailB, Password: password}, meta)
	if err != nil {
		t.Fatalf("register B: %v", err)
	}
	defer cleanupTenant(pool, userB.TenantID)

	verifiedA, err := authSvc.VerifyEmail(ctx, auth.VerifyInput{Email: emailA, Code: mail.code(emailA)}, meta)
	if err != nil {
		t.Fatalf("verify A: %v", err)
	}
	verifiedB, err := authSvc.VerifyEmail(ctx, auth.VerifyInput{Email: emailB, Code: mail.code(emailB)}, meta)
	if err != nil {
		t.Fatalf("verify B: %v", err)
	}
	csrfA, cookieA := sessionCookies(verifiedA.Tokens)
	csrfB, cookieB := sessionCookies(verifiedB.Tokens)

	deviceA := insertTestDevice(t, ctx, pool, userA.TenantID, "Device Key A")
	deviceB := insertTestDevice(t, ctx, pool, userB.TenantID, "Device Key B")

	createKey := func(cookie, csrf, body string) apiKeyCreateEnvelope {
		t.Helper()
		rec := doJSON(handler, http.MethodPost, "/api/v1/api-keys", body, cookie, csrf, origins[0])
		if rec.Code != http.StatusCreated {
			t.Fatalf("create api key status=%d body=%s", rec.Code, rec.Body.String())
		}
		var env apiKeyCreateEnvelope
		if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
			t.Fatal(err)
		}
		if env.Data.Secret == "" || len(env.Data.Key.Scopes) == 0 {
			t.Fatalf("unexpected create result: %+v", env.Data)
		}
		return env
	}

	keyA := createKey(cookieA, csrfA, `{"name":"Integrasi Kasir"}`)
	keyB := createKey(cookieB, csrfB, `{"name":"Integrasi Kasir"}`)

	if rec := doJSON(handler, http.MethodPost, "/api/v1/api-keys", `{"name":"integrasi kasir"}`, cookieA, csrfA, origins[0]); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("duplicate name status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec := doJSON(handler, http.MethodPost, "/api/v1/api-keys", `{"name":"Kedaluwarsa","expires_at":"2020-01-01T00:00:00Z"}`, cookieA, csrfA, origins[0]); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("past expiry status=%d body=%s", rec.Code, rec.Body.String())
	}

	list := doJSON(handler, http.MethodGet, "/api/v1/api-keys?q=kasir&status=active", "", cookieA, csrfA, "")
	if list.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", list.Code, list.Body.String())
	}
	var listed apiKeyListEnvelope
	if err := json.Unmarshal(list.Body.Bytes(), &listed); err != nil {
		t.Fatal(err)
	}
	if len(listed.Data.Keys) != 1 || listed.Meta.Total != 1 || listed.Data.Keys[0].KeyHash != "" {
		t.Fatalf("list result=%+v meta=%+v", listed.Data.Keys, listed.Meta)
	}
	if listed.Data.Keys[0].KeyPrefix != keyA.Data.Key.KeyPrefix {
		t.Fatalf("masked prefix mismatch: %+v", listed.Data.Keys[0])
	}

	devices := doBearer(handler, http.MethodGet, "/api/v1/devices", "", keyA.Data.Secret)
	if devices.Code != http.StatusOK {
		t.Fatalf("bearer devices status=%d body=%s", devices.Code, devices.Body.String())
	}
	var lastUsedA time.Time
	if err := pool.QueryRow(ctx, `SELECT last_used_at FROM api_keys WHERE id = $1::uuid`, keyA.Data.Key.ID).Scan(&lastUsedA); err != nil {
		t.Fatal(err)
	}
	if lastUsedA.IsZero() {
		t.Fatal("last_used_at not set after first use")
	}
	if rec := doBearer(handler, http.MethodGet, "/api/v1/devices", "", keyA.Data.Secret); rec.Code != http.StatusOK {
		t.Fatalf("second bearer devices status=%d", rec.Code)
	}
	var lastUsedAgain time.Time
	if err := pool.QueryRow(ctx, `SELECT last_used_at FROM api_keys WHERE id = $1::uuid`, keyA.Data.Key.ID).Scan(&lastUsedAgain); err != nil {
		t.Fatal(err)
	}
	if !lastUsedAgain.Equal(lastUsedA) {
		t.Fatalf("last_used_at updated more than once per minute: %v -> %v", lastUsedA, lastUsedAgain)
	}

	send := doBearer(handler, http.MethodPost, "/api/v1/messages",
		fmt.Sprintf(`{"device_id":%q,"to":"081200000001","text":"halo dari api key"}`, deviceA), keyA.Data.Secret)
	if send.Code != http.StatusAccepted {
		t.Fatalf("bearer send status=%d body=%s", send.Code, send.Body.String())
	}
	var sent messageEnvelope
	if err := json.Unmarshal(send.Body.Bytes(), &sent); err != nil {
		t.Fatal(err)
	}
	if sent.Data.Message.TenantID != userA.TenantID {
		t.Fatalf("message tenant=%s want %s", sent.Data.Message.TenantID, userA.TenantID)
	}

	sendB := doBearer(handler, http.MethodPost, "/api/v1/messages",
		fmt.Sprintf(`{"device_id":%q,"to":"081200000002","text":"halo tenant B"}`, deviceB), keyB.Data.Secret)
	if sendB.Code != http.StatusAccepted {
		t.Fatalf("tenant B send status=%d body=%s", sendB.Code, sendB.Body.String())
	}
	var sentB messageEnvelope
	if err := json.Unmarshal(sendB.Body.Bytes(), &sentB); err != nil {
		t.Fatal(err)
	}
	cross := doBearer(handler, http.MethodGet, "/api/v1/messages/"+sentB.Data.Message.ID, "", keyA.Data.Secret)
	if cross.Code != http.StatusNotFound {
		t.Fatalf("cross tenant message status=%d body=%s", cross.Code, cross.Body.String())
	}

	readOnly := createKey(cookieA, csrfA, `{"name":"Hanya Baca"}`)
	if _, err := pool.Exec(ctx, `UPDATE api_keys SET scopes = '{messages:read}' WHERE id = $1::uuid`, readOnly.Data.Key.ID); err != nil {
		t.Fatal(err)
	}
	scopeDenied := doBearer(handler, http.MethodPost, "/api/v1/messages",
		fmt.Sprintf(`{"device_id":%q,"to":"081200000003","text":"ditolak"}`, deviceA), readOnly.Data.Secret)
	if scopeDenied.Code != http.StatusForbidden {
		t.Fatalf("scope denied status=%d body=%s", scopeDenied.Code, scopeDenied.Body.String())
	}

	limited := createKey(cookieA, csrfA, `{"name":"Rate Limit"}`)
	// Jenuhkan bucket read-limit secara deterministik. Cara lama (memutar
	// 300 request HTTP sungguhan) flaky: limiter memakai fixed window
	// 1 menit, dan pada DB yang lambat loop bisa melintasi batas menit
	// sehingga request ke-301 tetap berada di jendela baru dan sah.
	// Jumlahkan isi bucket pada jendela berjalan DAN berikutnya agar
	// pergantian menit di antara seed dan request tidak berpengaruh;
	// perilaku mencacah limiter-nya sendiri diuji di
	// internal/limits (TestRateLimiterMemory/Parallel).
	bucket := "apikey:" + limited.Data.Key.ID + ":read"
	windowStart := time.Now().UTC().Truncate(time.Minute)
	for _, ws := range []time.Time{windowStart, windowStart.Add(time.Minute)} {
		if _, err := pool.Exec(ctx, `
			INSERT INTO rate_limit_counters (bucket, window_start, count)
			VALUES ($1, $2, 300)
			ON CONFLICT (bucket, window_start) DO UPDATE SET count = 300`, bucket, ws); err != nil {
			t.Fatalf("seed rate counter: %v", err)
		}
	}
	over := doBearer(handler, http.MethodGet, "/api/v1/devices", "", limited.Data.Secret)
	if over.Code != http.StatusTooManyRequests {
		t.Fatalf("rate limit status=%d body=%s", over.Code, over.Body.String())
	}
	if over.Header().Get("X-RateLimit-Limit") != "300" || over.Header().Get("X-RateLimit-Remaining") != "0" || over.Header().Get("Retry-After") == "" {
		t.Fatalf("rate headers=%v", over.Header())
	}

	revoke := do(handler, http.MethodDelete, "/api/v1/api-keys/"+keyA.Data.Key.ID, nil, "", cookieA, csrfA, origins[0])
	if revoke.Code != http.StatusNoContent {
		t.Fatalf("revoke status=%d body=%s", revoke.Code, revoke.Body.String())
	}
	if again := doBearer(handler, http.MethodGet, "/api/v1/devices", "", keyA.Data.Secret); again.Code != http.StatusUnauthorized {
		t.Fatalf("revoked key status=%d body=%s", again.Code, again.Body.String())
	}
}

func doBearer(h http.Handler, method, path, body, secret string) *httptest.ResponseRecorder {
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Authorization", "Bearer "+secret)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}
