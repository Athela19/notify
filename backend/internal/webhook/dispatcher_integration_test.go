package webhook

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// capturedRequest adalah satu request masuk yang diterima receiver uji.
type capturedRequest struct {
	DeliveryID string
	Event      string
	Timestamp  string
	Signatures []string
	Body       []byte
}

// dispatcherTestEnv menyiapkan tenant + service webhook pada DB uji dan
// receiver HTTP lokal. Dispatcher yang dibuat test memakai client milik
// server uji (loopback), sehingga guard SSRF dial-time dilewati secara
// sadar — guard itu sendiri diuji terpisah di ssrf_test.go
// (TestSafeHTTPClientBlocksPrivateAndLoopbackHosts).
type dispatcherTestEnv struct {
	pool     *pgxpool.Pool
	svc      *Service
	key      []byte
	tenantID string
	receiver *httptest.Server
	status   atomic.Int32
	respond  atomic.Value // func(capturedRequest) (int, string)

	mu       sync.Mutex
	captured []capturedRequest
}

func newDispatcherTestEnv(t *testing.T) *dispatcherTestEnv {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL tidak diisi")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
	t.Cleanup(cancel)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := pool.Ping(ctx); err != nil {
		t.Fatal(err)
	}

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	keyHex := strings.Repeat("ab", 32)
	svc, err := New(pool, log, Options{SecretKey: keyHex})
	if err != nil {
		t.Fatal(err)
	}
	key, err := decodeKey(keyHex)
	if err != nil {
		t.Fatal(err)
	}

	env := &dispatcherTestEnv{pool: pool, svc: svc, key: key}
	env.status.Store(200)
	env.respond.Store(func(capturedRequest) (int, string) { return 200, "ok" })
	env.receiver = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		capReq := capturedRequest{
			DeliveryID: r.Header.Get("X-Notify-Delivery"),
			Event:      r.Header.Get("X-Notify-Event"),
			Timestamp:  r.Header.Get("X-Notify-Timestamp"),
			Signatures: append([]string{}, r.Header.Values("X-Notify-Signature")...),
			Body:       body,
		}
		env.mu.Lock()
		env.captured = append(env.captured, capReq)
		env.mu.Unlock()
		code, reply := env.respond.Load().(func(capturedRequest) (int, string))(capReq)
		w.WriteHeader(code)
		_, _ = w.Write([]byte(reply))
	}))
	t.Cleanup(env.receiver.Close)

	var tenantID string
	if err := pool.QueryRow(ctx, `INSERT INTO tenants (name) VALUES ($1) RETURNING id::text`,
		fmt.Sprintf("Webhook Dispatcher Test %d", time.Now().UnixNano())).Scan(&tenantID); err != nil {
		t.Fatal(err)
	}
	env.tenantID = tenantID
	t.Cleanup(func() {
		cctx, ccancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer ccancel()
		stmts := []string{
			`DELETE FROM webhook_deliveries WHERE tenant_id = $1::uuid`,
			`DELETE FROM webhook_endpoints WHERE tenant_id = $1::uuid`,
			`DELETE FROM webhook_events WHERE tenant_id = $1::uuid`,
			`DELETE FROM tenants WHERE id = $1::uuid`,
		}
		for _, stmt := range stmts {
			if _, err := pool.Exec(cctx, stmt, tenantID); err != nil {
				t.Errorf("cleanup %q: %v", stmt, err)
			}
		}
	})

	// Karantina delivery pending tenant lain agar Claim dispatcher uji
	// tidak ikut mengantarkan delivery sisa test yang gagal sebelumnya
	// (Claim memilih lintas tenant berdasarkan next_attempt_at).
	if _, err := pool.Exec(ctx, `
		UPDATE webhook_deliveries SET next_attempt_at = now() + interval '1 hour'
		WHERE status IN ('pending', 'failed') AND next_attempt_at <= now() AND tenant_id <> $1::uuid`, tenantID); err != nil {
		t.Fatal(err)
	}
	return env
}

// seedEndpoint menyisipkan endpoint aktif langsung via SQL (melewati
// validasi URL service, yang memang akan menolak URL loopback receiver).
func (e *dispatcherTestEnv) seedEndpoint(t *testing.T, secret string, prevSecret *string, rotatedAt *time.Time) string {
	t.Helper()
	ctx := context.Background()
	enc, err := encryptSecret(e.key, []byte(secret))
	if err != nil {
		t.Fatal(err)
	}
	var encPrev []byte
	if prevSecret != nil {
		if encPrev, err = encryptSecret(e.key, []byte(*prevSecret)); err != nil {
			t.Fatal(err)
		}
	}
	var id string
	if err := e.pool.QueryRow(ctx, `
		INSERT INTO webhook_endpoints (tenant_id, url, secret_encrypted, secret_prev_encrypted, secret_rotated_at, events, status)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, 'active') RETURNING id::text`,
		e.tenantID, e.receiver.URL+"/hook", enc, encPrev, rotatedAt, []string{"message.sent"}).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func (e *dispatcherTestEnv) seedDelivery(t *testing.T, endpointID string) string {
	t.Helper()
	ctx := context.Background()
	eventID, err := newID()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	payload, err := json.Marshal(eventPayload{
		ID: eventID, Type: "message.sent", OccurredAt: now,
		Data: map[string]any{"message_id": "m-test"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := e.svc.repo.InsertEvent(ctx, e.pool, Event{
		ID: eventID, TenantID: e.tenantID, Type: "message.sent", Payload: payload, OccurredAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	deliveryID, err := e.svc.repo.InsertDelivery(ctx, e.pool, e.tenantID, endpointID, eventID, now)
	if err != nil {
		t.Fatal(err)
	}
	return deliveryID
}

type deliveryRow struct {
	Status        string
	Attempt       int
	HTTPStatus    *int
	NextAttemptAt *time.Time
}

func (e *dispatcherTestEnv) delivery(t *testing.T, deliveryID string) deliveryRow {
	t.Helper()
	var row deliveryRow
	if err := e.pool.QueryRow(context.Background(), `
		SELECT status, attempt, http_status, next_attempt_at FROM webhook_deliveries WHERE id = $1::uuid`,
		deliveryID).Scan(&row.Status, &row.Attempt, &row.HTTPStatus, &row.NextAttemptAt); err != nil {
		t.Fatal(err)
	}
	return row
}

func (e *dispatcherTestEnv) endpointState(t *testing.T, endpointID string) (status string, failures int) {
	t.Helper()
	if err := e.pool.QueryRow(context.Background(), `
		SELECT status, consecutive_failures FROM webhook_endpoints WHERE id = $1::uuid`, endpointID).
		Scan(&status, &failures); err != nil {
		t.Fatal(err)
	}
	return status, failures
}

// runUntilSettled menjalankan dispatcher berulang (Claim bersifat global
// lintas tenant) sampai delivery uji tidak lagi berstatus pending.
func (e *dispatcherTestEnv) runUntilSettled(t *testing.T, d *Dispatcher, deliveryID string) deliveryRow {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	for i := 0; i < 60; i++ {
		if _, err := d.RunOnce(ctx); err != nil {
			t.Fatalf("RunOnce: %v", err)
		}
		row := e.delivery(t, deliveryID)
		if row.Status != "pending" {
			return row
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatalf("delivery %s tidak selesai diproses", deliveryID)
	return deliveryRow{}
}

func (e *dispatcherTestEnv) requestsFor(deliveryID string) []capturedRequest {
	e.mu.Lock()
	defer e.mu.Unlock()
	var out []capturedRequest
	for _, c := range e.captured {
		if c.DeliveryID == deliveryID {
			out = append(out, c)
		}
	}
	return out
}

func (e *dispatcherTestEnv) resetReceiver(status int, body string) {
	e.status.Store(int32(status))
	e.respond.Store(func(capturedRequest) (int, string) { return status, body })
	e.mu.Lock()
	e.captured = nil
	e.mu.Unlock()
}

func TestDispatcherDeliverSuccessSignsPayload(t *testing.T) {
	env := newDispatcherTestEnv(t)
	endpointID := env.seedEndpoint(t, "test-secret", nil, nil)
	deliveryID := env.seedDelivery(t, endpointID)

	env.resetReceiver(200, "ok")
	d := NewDispatcher(env.svc, slog.New(slog.NewTextHandler(io.Discard, nil)))
	d.client = env.receiver.Client()

	row := env.runUntilSettled(t, d, deliveryID)
	if row.Status != "success" || row.Attempt != 1 || row.HTTPStatus == nil || *row.HTTPStatus != 200 {
		t.Fatalf("delivery=%+v", row)
	}
	if row.NextAttemptAt != nil {
		t.Fatalf("next_attempt_at=%v, want nil setelah sukses", row.NextAttemptAt)
	}
	if status, failures := env.endpointState(t, endpointID); status != "active" || failures != 0 {
		t.Fatalf("endpoint status=%s failures=%d", status, failures)
	}

	reqs := env.requestsFor(deliveryID)
	if len(reqs) != 1 {
		t.Fatalf("receiver mendapat %d request untuk delivery ini, want 1", len(reqs))
	}
	req := reqs[0]
	if req.Event != "message.sent" || req.Timestamp == "" {
		t.Fatalf("headers event=%q ts=%q", req.Event, req.Timestamp)
	}
	wantSig := signatureValues("test-secret", nil, nil, req.Timestamp, req.Body)
	if len(req.Signatures) != 1 || req.Signatures[0] != wantSig[0] {
		t.Fatalf("signatures=%v want [%s]", req.Signatures, wantSig[0])
	}
	var payload eventPayload
	if err := json.Unmarshal(req.Body, &payload); err != nil || payload.Type != "message.sent" {
		t.Fatalf("body payload=%s err=%v", req.Body, err)
	}
}

func TestDispatcherFailureRetryExhaustionAndGone(t *testing.T) {
	env := newDispatcherTestEnv(t)
	d := NewDispatcher(env.svc, slog.New(slog.NewTextHandler(io.Discard, nil)))
	d.client = env.receiver.Client()
	ctx := context.Background()

	t.Run("http500_menjadi_failed_dengan_retry", func(t *testing.T) {
		endpointID := env.seedEndpoint(t, "test-secret", nil, nil)
		deliveryID := env.seedDelivery(t, endpointID)
		env.resetReceiver(500, "boom-error")

		row := env.runUntilSettled(t, d, deliveryID)
		if row.Status != "failed" || row.Attempt != 1 || row.HTTPStatus == nil || *row.HTTPStatus != 500 {
			t.Fatalf("delivery=%+v", row)
		}
		if row.NextAttemptAt == nil || time.Until(*row.NextAttemptAt) < 20*time.Second {
			t.Fatalf("next_attempt_at=%v, want sekitar +30s (retryDelay(1))", row.NextAttemptAt)
		}
		if status, failures := env.endpointState(t, endpointID); status != "active" || failures != 1 {
			t.Fatalf("endpoint status=%s failures=%d, want active/1", status, failures)
		}
		// Belum jatuh tempo: RunOnce berikutnya tidak mengirim ulang.
		before := len(env.requestsFor(deliveryID))
		if _, err := d.RunOnce(ctx); err != nil {
			t.Fatal(err)
		}
		if got := len(env.requestsFor(deliveryID)); got != before {
			t.Fatalf("delivery dikirim ulang sebelum jatuh tempo: %d -> %d", before, got)
		}
	})

	t.Run("attempt_terakhir_menjadi_exhausted", func(t *testing.T) {
		endpointID := env.seedEndpoint(t, "test-secret", nil, nil)
		deliveryID := env.seedDelivery(t, endpointID)
		env.resetReceiver(500, "still-down")
		if _, err := env.pool.Exec(ctx, `
			UPDATE webhook_deliveries SET status = 'failed', attempt = 4, next_attempt_at = now()
			WHERE id = $1::uuid`, deliveryID); err != nil {
			t.Fatal(err)
		}
		row := env.runUntilSettled(t, d, deliveryID)
		if row.Status != "exhausted" || row.Attempt != 5 || row.NextAttemptAt != nil {
			t.Fatalf("delivery=%+v, want exhausted/attempt 5/next nil", row)
		}
	})

	t.Run("http410_menonaktifkan_endpoint", func(t *testing.T) {
		endpointID := env.seedEndpoint(t, "test-secret", nil, nil)
		deliveryID := env.seedDelivery(t, endpointID)
		env.resetReceiver(410, "gone")
		row := env.runUntilSettled(t, d, deliveryID)
		if row.Status != "exhausted" {
			t.Fatalf("delivery=%+v, want exhausted setelah 410", row)
		}
		if status, _ := env.endpointState(t, endpointID); status != "disabled" {
			t.Fatalf("endpoint status=%s, want disabled setelah 410", status)
		}
	})
}

func TestDispatcherSignsWithRotatedPreviousSecret(t *testing.T) {
	env := newDispatcherTestEnv(t)
	rotatedAt := time.Now().UTC().Add(-time.Hour)
	oldSecret := "old-secret"
	endpointID := env.seedEndpoint(t, "new-secret", &oldSecret, &rotatedAt)
	deliveryID := env.seedDelivery(t, endpointID)
	env.resetReceiver(200, "ok")

	d := NewDispatcher(env.svc, slog.New(slog.NewTextHandler(io.Discard, nil)))
	d.client = env.receiver.Client()
	row := env.runUntilSettled(t, d, deliveryID)
	if row.Status != "success" {
		t.Fatalf("delivery=%+v", row)
	}
	reqs := env.requestsFor(deliveryID)
	if len(reqs) != 1 {
		t.Fatalf("requests=%d, want 1", len(reqs))
	}
	wantOld := signatureValues("new-secret", []byte("old-secret"), &rotatedAt, reqs[0].Timestamp, reqs[0].Body)
	if len(reqs[0].Signatures) != 2 {
		t.Fatalf("signatures=%v, want 2 (baru + lama masa rotasi)", reqs[0].Signatures)
	}
	for _, want := range wantOld {
		found := false
		for _, got := range reqs[0].Signatures {
			if got == want {
				found = true
			}
		}
		if !found {
			t.Fatalf("signature %s tidak ada di %v", want, reqs[0].Signatures)
		}
	}
}
