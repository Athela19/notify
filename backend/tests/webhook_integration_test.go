package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/auth"
	"notifwa/internal/platform/httpapi"
	"notifwa/internal/webhook"
)

type webhookCreateEnvelope struct {
	Data webhook.CreateResult `json:"data"`
}

type webhookListEnvelope struct {
	Data struct {
		Endpoints []webhook.Endpoint `json:"endpoints"`
	} `json:"data"`
	Meta webhook.ListMeta `json:"meta"`
}

type webhookDeliveriesEnvelope struct {
	Data struct {
		Deliveries []webhook.Delivery `json:"deliveries"`
	} `json:"data"`
	Meta webhook.ListMeta `json:"meta"`
}

type webhookRotateEnvelope struct {
	Data webhook.RotateResult `json:"data"`
}

type webhookTestEnvelope struct {
	Data webhook.TestResult `json:"data"`
}

type webhookRedeliverEnvelope struct {
	Data struct {
		Delivery webhook.Delivery `json:"delivery"`
	} `json:"data"`
}

// TestWebhookHTTPIntegration menguji seluruh permukaan HTTP webhook:
// create/list/update/delete/rotate/test/deliveries/redeliver, validasi
// URL/event, isolasi tenant di semua route ber-ID, penegakan batas
// endpoint aktif, dan bahwa secret hanya muncul sekali saat pembuatan.
func TestWebhookHTTPIntegration(t *testing.T) {
	dsn := testDSN(t)

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Second)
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
	hookSvc, err := webhook.New(pool, log, webhook.Options{
		SecretKey: strings.Repeat("cd", 32),
	})
	if err != nil {
		t.Fatal(err)
	}

	origins := []string{"http://localhost:5173"}
	guard := auth.NewGuard(authSvc, log, origins)
	handler := httpapi.New(httpapi.Deps{
		Log:      log,
		DB:       pool,
		Origins:  origins,
		Auth:     auth.NewHandler(authSvc, auth.HTTPConfig{Origins: origins, AccessTTL: 15 * time.Minute, RefreshTTL: time.Hour}, log),
		Webhooks: webhook.NewHTTP(hookSvc, guard, log),
	})

	meta := auth.Meta{IP: "198.51.100.90", UserAgent: "webhook-integration"}
	password := "Sinyal2026ku"

	register := func(prefix string) (userID, tenantID, csrf, cookie string) {
		email := fmt.Sprintf("%s.%d@example.com", prefix, time.Now().UnixNano())
		u, err := authSvc.Register(ctx, auth.RegisterInput{Name: "Webhook Uji", Email: email, Password: password}, meta)
		if err != nil {
			t.Fatalf("register %s: %v", prefix, err)
		}
		verified, err := authSvc.VerifyEmail(ctx, auth.VerifyInput{Email: email, Code: mail.code(email)}, meta)
		if err != nil {
			t.Fatalf("verify %s: %v", prefix, err)
		}
		c, ck := sessionCookies(verified.Tokens)
		return u.ID, u.TenantID, c, ck
	}

	_, tenantA, csrfA, cookieA := register("webhook.a")
	defer cleanupTenant(pool, tenantA)
	userB, tenantB, csrfB, cookieB := register("webhook.b")
	_ = userB
	defer cleanupTenant(pool, tenantB)

	// --- Validasi input create ---
	invalidBodies := map[string]string{
		"http_ditolak":        `{"url":"http://example.com/hook","events":["message.sent"]}`,
		"scheme_ftp":          `{"url":"ftp://example.com/hook","events":["message.sent"]}`,
		"url_berkredensial":   `{"url":"https://user:pass@example.com/hook","events":["message.sent"]}`,
		"url_kosong":          `{"url":"","events":["message.sent"]}`,
		"event_tidak_dikenal": `{"url":"https://example.com/hook","events":["meledak.pagi"]}`,
		"events_kosong":       `{"url":"https://example.com/hook","events":[]}`,
		"ip_loopback":         `{"url":"https://127.0.0.1/hook","events":["message.sent"]}`,
	}
	for name, body := range invalidBodies {
		rec := doJSON(handler, http.MethodPost, "/api/v1/webhooks", body, cookieA, csrfA, origins[0])
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("invalid %s: status=%d body=%s, want 422", name, rec.Code, rec.Body.String())
		}
	}

	// Tanpa CSRF dan tanpa sesi harus ditolak sebelum service jalan.
	if rec := doJSON(handler, http.MethodPost, "/api/v1/webhooks", `{"url":"https://example.com/hook","events":["message.sent"]}`, cookieA, "", origins[0]); rec.Code != http.StatusForbidden {
		t.Fatalf("create tanpa csrf status=%d, want 403", rec.Code)
	}
	if rec := doJSON(handler, http.MethodGet, "/api/v1/webhooks", "", "", "", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("list tanpa sesi status=%d, want 401", rec.Code)
	}

	// --- Create sukses: secret hanya muncul di respons ini ---
	createRec := doJSON(handler, http.MethodPost, "/api/v1/webhooks",
		`{"url":"https://example.com/hook","events":["message.read","message.sent","message.read"]}`, cookieA, csrfA, origins[0])
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", createRec.Code, createRec.Body.String())
	}
	var created webhookCreateEnvelope
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	endpointA := created.Data.Endpoint
	if endpointA.ID == "" || endpointA.Status != "active" || !endpointA.HasSecret {
		t.Fatalf("endpoint hasil create=%+v", endpointA)
	}
	if created.Data.Secret == "" {
		t.Fatal("secret hasil create kosong")
	}
	// Event ter-dedupe dan terurut sesuai urutan kanonis supportedEvents:
	// message.sent mendahului message.read.
	if len(endpointA.Events) != 2 || endpointA.Events[0] != "message.sent" || endpointA.Events[1] != "message.read" {
		t.Fatalf("events=%v", endpointA.Events)
	}

	// List tidak membocorkan secret.
	listRec := doJSON(handler, http.MethodGet, "/api/v1/webhooks", "", cookieA, "", "")
	if listRec.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", listRec.Code, listRec.Body.String())
	}
	if strings.Contains(listRec.Body.String(), created.Data.Secret) {
		t.Fatal("secret bocor di respons list")
	}
	var listed webhookListEnvelope
	if err := json.Unmarshal(listRec.Body.Bytes(), &listed); err != nil {
		t.Fatal(err)
	}
	if len(listed.Data.Endpoints) != 1 || listed.Meta.Total != 1 {
		t.Fatalf("listed=%+v meta=%+v", listed.Data.Endpoints, listed.Meta)
	}
	// Tenant B tidak melihat endpoint A.
	listB := doJSON(handler, http.MethodGet, "/api/v1/webhooks", "", cookieB, "", "")
	var listedB webhookListEnvelope
	if err := json.Unmarshal(listB.Body.Bytes(), &listedB); err != nil {
		t.Fatal(err)
	}
	if len(listedB.Data.Endpoints) != 0 {
		t.Fatalf("tenant B melihat endpoint tenant A: %v", listedB.Data.Endpoints)
	}

	// --- Test event + deliveries ---
	testRec := doJSON(handler, http.MethodPost, "/api/v1/webhooks/"+endpointA.ID+"/test", "", cookieA, csrfA, origins[0])
	if testRec.Code != http.StatusOK {
		t.Fatalf("test status=%d body=%s", testRec.Code, testRec.Body.String())
	}
	var testRes webhookTestEnvelope
	if err := json.Unmarshal(testRec.Body.Bytes(), &testRes); err != nil {
		t.Fatal(err)
	}
	if testRes.Data.DeliveryID == "" || testRes.Data.EventID == "" {
		t.Fatalf("test result=%+v", testRes.Data)
	}
	deliveriesRec := doJSON(handler, http.MethodGet, "/api/v1/webhooks/"+endpointA.ID+"/deliveries", "", cookieA, "", "")
	var deliveries webhookDeliveriesEnvelope
	if err := json.Unmarshal(deliveriesRec.Body.Bytes(), &deliveries); err != nil {
		t.Fatal(err)
	}
	if len(deliveries.Data.Deliveries) != 1 || deliveries.Data.Deliveries[0].ID != testRes.Data.DeliveryID ||
		deliveries.Data.Deliveries[0].EventType != "webhook.test" || deliveries.Data.Deliveries[0].Status != "pending" {
		t.Fatalf("deliveries=%+v", deliveries.Data.Deliveries)
	}

	// Redeliver atas delivery pending ditolak; setelah ditandai sukses
	// oleh "dispatcher" (SQL), redeliver membuat delivery baru pending.
	redeliverPending := doJSON(handler, http.MethodPost, "/api/v1/webhooks/deliveries/"+testRes.Data.DeliveryID+"/redeliver", "", cookieA, csrfA, origins[0])
	if redeliverPending.Code != http.StatusUnprocessableEntity {
		t.Fatalf("redeliver pending status=%d body=%s, want 422", redeliverPending.Code, redeliverPending.Body.String())
	}
	if _, err := pool.Exec(ctx, `UPDATE webhook_deliveries SET status = 'success', attempt = 1 WHERE id = $1::uuid`, testRes.Data.DeliveryID); err != nil {
		t.Fatal(err)
	}
	redeliverRec := doJSON(handler, http.MethodPost, "/api/v1/webhooks/deliveries/"+testRes.Data.DeliveryID+"/redeliver", "", cookieA, csrfA, origins[0])
	if redeliverRec.Code != http.StatusOK {
		t.Fatalf("redeliver status=%d body=%s", redeliverRec.Code, redeliverRec.Body.String())
	}
	var redelivered webhookRedeliverEnvelope
	if err := json.Unmarshal(redeliverRec.Body.Bytes(), &redelivered); err != nil {
		t.Fatal(err)
	}
	if redelivered.Data.Delivery.ID == "" || redelivered.Data.Delivery.ID == testRes.Data.DeliveryID ||
		redelivered.Data.Delivery.EventID != testRes.Data.EventID || redelivered.Data.Delivery.Status != "pending" {
		t.Fatalf("redelivered=%+v", redelivered.Data.Delivery)
	}

	// --- Isolasi tenant: semua route ber-ID milik A harus 404 untuk B ---
	cross := []struct {
		method, path, body string
	}{
		{http.MethodPut, "/api/v1/webhooks/" + endpointA.ID, `{"url":"https://example.com/baru","events":["message.sent"],"status":"paused"}`},
		{http.MethodPost, "/api/v1/webhooks/" + endpointA.ID + "/rotate-secret", ""},
		{http.MethodPost, "/api/v1/webhooks/" + endpointA.ID + "/test", ""},
		{http.MethodGet, "/api/v1/webhooks/" + endpointA.ID + "/deliveries", ""},
		{http.MethodDelete, "/api/v1/webhooks/" + endpointA.ID, ""},
		{http.MethodPost, "/api/v1/webhooks/deliveries/" + testRes.Data.DeliveryID + "/redeliver", ""},
	}
	for _, tc := range cross {
		rec := doJSON(handler, tc.method, tc.path, tc.body, cookieB, csrfB, origins[0])
		if rec.Code != http.StatusNotFound {
			t.Fatalf("cross-tenant %s %s status=%d body=%s, want 404", tc.method, tc.path, rec.Code, rec.Body.String())
		}
	}

	// --- Rotate: secret baru berbeda, yang lama tidak lagi dikembalikan ---
	rotateRec := doJSON(handler, http.MethodPost, "/api/v1/webhooks/"+endpointA.ID+"/rotate-secret", "", cookieA, csrfA, origins[0])
	if rotateRec.Code != http.StatusOK {
		t.Fatalf("rotate status=%d body=%s", rotateRec.Code, rotateRec.Body.String())
	}
	var rotated webhookRotateEnvelope
	if err := json.Unmarshal(rotateRec.Body.Bytes(), &rotated); err != nil {
		t.Fatal(err)
	}
	if rotated.Data.Secret == "" || rotated.Data.Secret == created.Data.Secret {
		t.Fatal("secret hasil rotasi kosong atau sama dengan secret lama")
	}

	// --- Update ke paused: test event lalu ditolak ---
	updateRec := doJSON(handler, http.MethodPut, "/api/v1/webhooks/"+endpointA.ID,
		`{"url":"https://example.com/hook","events":["message.sent"],"status":"paused"}`, cookieA, csrfA, origins[0])
	if updateRec.Code != http.StatusOK {
		t.Fatalf("update status=%d body=%s", updateRec.Code, updateRec.Body.String())
	}
	if rec := doJSON(handler, http.MethodPost, "/api/v1/webhooks/"+endpointA.ID+"/test", "", cookieA, csrfA, origins[0]); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("test pada endpoint paused status=%d body=%s, want 422", rec.Code, rec.Body.String())
	}

	// --- Batas endpoint aktif (default system_settings: 3) ---
	for i := 0; i < 3; i++ {
		body := fmt.Sprintf(`{"url":"https://example.com/hook%d","events":["message.sent"]}`, i)
		if rec := doJSON(handler, http.MethodPost, "/api/v1/webhooks", body, cookieB, csrfB, origins[0]); rec.Code != http.StatusCreated {
			t.Fatalf("create batas %d status=%d body=%s", i, rec.Code, rec.Body.String())
		}
	}
	overLimit := doJSON(handler, http.MethodPost, "/api/v1/webhooks", `{"url":"https://example.com/hook4","events":["message.sent"]}`, cookieB, csrfB, origins[0])
	if overLimit.Code != http.StatusUnprocessableEntity || !strings.Contains(overLimit.Body.String(), "LIMIT_REACHED") {
		t.Fatalf("create ke-4 status=%d body=%s, want 422 LIMIT_REACHED", overLimit.Code, overLimit.Body.String())
	}

	// --- Delete menghilang dari list tenant pemilik ---
	delRec := doJSON(handler, http.MethodDelete, "/api/v1/webhooks/"+endpointA.ID, "", cookieA, csrfA, origins[0])
	if delRec.Code != http.StatusNoContent {
		t.Fatalf("delete status=%d body=%s", delRec.Code, delRec.Body.String())
	}
	afterDel := doJSON(handler, http.MethodGet, "/api/v1/webhooks", "", cookieA, "", "")
	var afterList webhookListEnvelope
	if err := json.Unmarshal(afterDel.Body.Bytes(), &afterList); err != nil {
		t.Fatal(err)
	}
	if len(afterList.Data.Endpoints) != 0 || afterList.Meta.Total != 0 {
		t.Fatalf("setelah delete listed=%v meta=%+v", afterList.Data.Endpoints, afterList.Meta)
	}
	// Audit webhook.create/delete tercatat untuk tenant A.
	var auditCreates, auditDeletes int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM audit_logs WHERE tenant_id = $1::uuid AND action = 'webhook.create'`, tenantA).Scan(&auditCreates)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM audit_logs WHERE tenant_id = $1::uuid AND action = 'webhook.delete'`, tenantA).Scan(&auditDeletes)
	if auditCreates < 1 || auditDeletes < 1 {
		t.Fatalf("audit webhook.create=%d delete=%d", auditCreates, auditDeletes)
	}
}
