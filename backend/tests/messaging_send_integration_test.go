package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/auth"
	"notifwa/internal/messaging"
	"notifwa/internal/platform/httpapi"
)

// TestMessagingSendIdempotencyIntegration menguji kontrak kirim pesan
// yang uangnya nyata: Idempotency-Key (replay, reuse, konkurensi),
// batas antrean, device tidak terhubung, nomor/teks tidak valid, dan
// isolasi device lintas tenant — semuanya lewat HTTP.
func TestMessagingSendIdempotencyIntegration(t *testing.T) {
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

	origins := []string{"http://localhost:5173"}
	guard := auth.NewGuard(authSvc, log, origins)
	msgSvc := messaging.New(pool, log)
	msgHTTP := messaging.NewHTTP(msgSvc, guard, log)
	handler := httpapi.New(httpapi.Deps{
		Log:           log,
		DB:            pool,
		Origins:       origins,
		Auth:          auth.NewHandler(authSvc, auth.HTTPConfig{Origins: origins, AccessTTL: 15 * time.Minute, RefreshTTL: time.Hour}, log),
		Messages:      msgHTTP,
		Conversations: msgHTTP,
	})

	meta := auth.Meta{IP: "198.51.100.31", UserAgent: "messaging-send-integration"}
	password := "Sinyal2026ku"

	register := func(prefix string) (tenantID, csrf, cookie string) {
		email := fmt.Sprintf("%s.%d@example.com", prefix, time.Now().UnixNano())
		u, err := authSvc.Register(ctx, auth.RegisterInput{Name: "Pengirim Uji", Email: email, Password: password}, meta)
		if err != nil {
			t.Fatalf("register %s: %v", prefix, err)
		}
		verified, err := authSvc.VerifyEmail(ctx, auth.VerifyInput{Email: email, Code: mail.code(email)}, meta)
		if err != nil {
			t.Fatalf("verify %s: %v", prefix, err)
		}
		c, ck := sessionCookies(verified.Tokens)
		return u.TenantID, c, ck
	}

	tenantA, csrfA, cookieA := register("send.a")
	defer cleanupTenant(pool, tenantA)
	tenantB, csrfB, cookieB := register("send.b")
	defer cleanupTenant(pool, tenantB)

	deviceA := insertTestDevice(t, ctx, pool, tenantA, "Device Send A")

	send := func(cookie, csrf, body, idempoKey string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/messages", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Cookie", cookie)
		req.Header.Set("X-CSRF-Token", csrf)
		req.Header.Set("Origin", origins[0])
		if idempoKey != "" {
			req.Header.Set("Idempotency-Key", idempoKey)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}
	decodeSent := func(rec *httptest.ResponseRecorder) messaging.Message {
		var env messageEnvelope
		if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
			t.Fatalf("decode sent: %v body=%s", err, rec.Body.String())
		}
		return env.Data.Message
	}
	bodyFor := func(deviceID, text string) string {
		return fmt.Sprintf(`{"device_id":%q,"to":"081200000001","text":%q}`, deviceID, text)
	}
	countMessages := func(tenantID, text string) int {
		var n int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM messages WHERE tenant_id = $1::uuid AND content->>'text' = $2`, tenantID, text).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	countQueuedJobs := func(tenantID string) int {
		var n int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM jobs WHERE tenant_id = $1::uuid AND status = 'queued'`, tenantID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	// --- Kirim teks biasa: 202 + tepat satu job queued ---
	rec := send(cookieA, csrfA, bodyFor(deviceA, "halo pertama"), "")
	if rec.Code != http.StatusAccepted {
		t.Fatalf("send status=%d body=%s", rec.Code, rec.Body.String())
	}
	first := decodeSent(rec)
	if first.ID == "" || first.Status != "queued" {
		t.Fatalf("message=%+v", first)
	}
	if n := countQueuedJobs(tenantA); n != 1 {
		t.Fatalf("queued jobs=%d, want 1", n)
	}

	// --- Idempotency: replay identik mengembalikan pesan yang sama ---
	idemBody := bodyFor(deviceA, "halo idempotent")
	rec1 := send(cookieA, csrfA, idemBody, "key-replay-1")
	if rec1.Code != http.StatusAccepted {
		t.Fatalf("send idem 1 status=%d body=%s", rec1.Code, rec1.Body.String())
	}
	msg1 := decodeSent(rec1)
	rec2 := send(cookieA, csrfA, idemBody, "key-replay-1")
	if rec2.Code != http.StatusAccepted {
		t.Fatalf("send idem replay status=%d body=%s", rec2.Code, rec2.Body.String())
	}
	if msg2 := decodeSent(rec2); msg2.ID != msg1.ID {
		t.Fatalf("replay membuat pesan baru: %s vs %s", msg1.ID, msg2.ID)
	}
	if n := countMessages(tenantA, "halo idempotent"); n != 1 {
		t.Fatalf("pesan idempotent=%d, want 1", n)
	}

	// Key yang sama dengan payload berbeda ditolak keras.
	recReuse := send(cookieA, csrfA, bodyFor(deviceA, "teks lain sama sekali"), "key-replay-1")
	if recReuse.Code != http.StatusUnprocessableEntity || !strings.Contains(recReuse.Body.String(), "IDEMPOTENCY_KEY_REUSED") {
		t.Fatalf("reuse key status=%d body=%s, want 422 IDEMPOTENCY_KEY_REUSED", recReuse.Code, recReuse.Body.String())
	}
	if n := countMessages(tenantA, "teks lain sama sekali"); n != 0 {
		t.Fatalf("pesan reuse tercipta=%d, want 0", n)
	}

	// --- Konkurensi: dua pengiriman paralel dengan key yang sama ---
	concBody := bodyFor(deviceA, "halo konkuren")
	keyConc := "key-konkuren-1"
	var wg sync.WaitGroup
	start := make(chan struct{})
	codes := make([]int, 2)
	ids := make([]string, 2)
	for i := range codes {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-start
			r := send(cookieA, csrfA, concBody, keyConc)
			codes[idx] = r.Code
			if r.Code == http.StatusAccepted {
				var env messageEnvelope
				if err := json.Unmarshal(r.Body.Bytes(), &env); err == nil {
					ids[idx] = env.Data.Message.ID
				}
			}
		}(i)
	}
	close(start)
	wg.Wait()
	accepted := 0
	for _, code := range codes {
		switch code {
		case http.StatusAccepted:
			accepted++
		case http.StatusConflict: // IDEMPOTENCY_IN_PROGRESS: pihak yang kalah balapan
		default:
			t.Fatalf("konkuren: unexpected status %d (codes=%v)", code, codes)
		}
	}
	if accepted == 0 {
		t.Fatalf("konkuren: tidak ada yang diterima (codes=%v)", codes)
	}
	if ids[0] != "" && ids[1] != "" && ids[0] != ids[1] {
		t.Fatalf("konkuren membuat dua pesan berbeda: %v", ids)
	}
	if n := countMessages(tenantA, "halo konkuren"); n != 1 {
		t.Fatalf("pesan konkuren=%d, want tepat 1", n)
	}

	// --- Validasi kirim ---
	if rec := send(cookieA, csrfA, bodyFor(deviceA, strings.Repeat("a", 4097)), ""); rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "MESSAGE_TOO_LONG") {
		t.Fatalf("teks 4097 status=%d body=%s, want 422 MESSAGE_TOO_LONG", rec.Code, rec.Body.String())
	}
	if rec := send(cookieA, csrfA, fmt.Sprintf(`{"device_id":%q,"to":"bukan-nomor","text":"halo"}`, deviceA), ""); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("nomor invalid status=%d body=%s, want 422", rec.Code, rec.Body.String())
	}
	if rec := send(cookieA, csrfA, bodyFor("11111111-1111-1111-1111-111111111111", "halo"), ""); rec.Code != http.StatusNotFound {
		t.Fatalf("device tak dikenal status=%d body=%s, want 404", rec.Code, rec.Body.String())
	}
	// Device milik tenant A tidak bisa dipakai tenant B.
	if rec := send(cookieB, csrfB, bodyFor(deviceA, "halo dari B"), ""); rec.Code != http.StatusNotFound {
		t.Fatalf("device lintas tenant status=%d body=%s, want 404", rec.Code, rec.Body.String())
	}

	// Device tidak connected: 409, dan tidak ada job/pesan baru.
	if _, err := pool.Exec(ctx, `UPDATE devices SET status = 'disconnected' WHERE id = $1::uuid`, deviceA); err != nil {
		t.Fatal(err)
	}
	jobsBefore := countQueuedJobs(tenantA)
	recDisc := send(cookieA, csrfA, bodyFor(deviceA, "halo saat mati"), "")
	if recDisc.Code != http.StatusConflict || !strings.Contains(recDisc.Body.String(), "DEVICE_NOT_CONNECTED") {
		t.Fatalf("device disconnected status=%d body=%s, want 409 DEVICE_NOT_CONNECTED", recDisc.Code, recDisc.Body.String())
	}
	if n := countQueuedJobs(tenantA); n != jobsBefore {
		t.Fatalf("job tercipta untuk device mati: %d -> %d", jobsBefore, n)
	}
	if _, err := pool.Exec(ctx, `UPDATE devices SET status = 'connected' WHERE id = $1::uuid`, deviceA); err != nil {
		t.Fatal(err)
	}

	// --- Batas antrean (tenant baru agar kedalamannya bersih) ---
	tenantC, csrfC, cookieC := register("send.c")
	defer cleanupTenant(pool, tenantC)
	deviceC := insertTestDevice(t, ctx, pool, tenantC, "Device Send C")
	msgSvc.SetQueueLimit(2)
	for i := 0; i < 2; i++ {
		rec := send(cookieC, csrfC, bodyFor(deviceC, fmt.Sprintf("antrean %d", i)), "")
		if rec.Code != http.StatusAccepted {
			t.Fatalf("send antrean %d status=%d body=%s", i, rec.Code, rec.Body.String())
		}
	}
	over := send(cookieC, csrfC, bodyFor(deviceC, "antrean ketiga"), "")
	if over.Code != http.StatusTooManyRequests || !strings.Contains(over.Body.String(), "QUEUE_LIMIT_EXCEEDED") {
		t.Fatalf("antrean penuh status=%d body=%s, want 429 QUEUE_LIMIT_EXCEEDED", over.Code, over.Body.String())
	}
	if n := countMessages(tenantC, "antrean ketiga"); n != 0 {
		t.Fatalf("pesan ketiga tercipta=%d, want 0", n)
	}
	msgSvc.SetQueueLimit(0)
}
