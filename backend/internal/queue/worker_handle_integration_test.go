package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/platform/realtime"
)

// TestWorkerHandle dan TestRepoClaimReap adalah integration test DB-gated
// untuk cabang-cabang Worker.handle dan Repo yang sebelumnya tidak
// teruji sama sekali (semua jalur pemulihan antrean).

type queueSeed struct {
	pool       *pgxpool.Pool
	tenantID   string
	deviceID   string
	contactID  string
	convID     string
	seq        int
}

func newQueueSeed(t *testing.T, tenantStatus string) *queueSeed {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL tidak diisi")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	t.Cleanup(cancel)
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := realtime.Ensure(ctx, pool); err != nil {
		t.Fatal(err)
	}

	s := &queueSeed{pool: pool}
	if err := pool.QueryRow(ctx, `INSERT INTO tenants (name, status) VALUES ($1, $2) RETURNING id::text`,
		fmt.Sprintf("Queue Handle Test %d", time.Now().UnixNano()), tenantStatus).Scan(&s.tenantID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cctx, ccancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer ccancel()
		stmts := []string{
			`DELETE FROM device_bus_events WHERE tenant_id = $1::uuid`,
			`DELETE FROM jobs WHERE tenant_id = $1::uuid`,
			`DELETE FROM message_status_events WHERE message_id IN (SELECT id FROM messages WHERE tenant_id = $1::uuid)`,
			`DELETE FROM messages WHERE tenant_id = $1::uuid`,
			`DELETE FROM conversations WHERE tenant_id = $1::uuid`,
			`DELETE FROM contacts WHERE tenant_id = $1::uuid`,
			`DELETE FROM usage_counters WHERE tenant_id = $1::uuid`,
			`DELETE FROM audit_logs WHERE tenant_id = $1::uuid`,
			`DELETE FROM device_bus_events WHERE device_id IN (SELECT id FROM devices WHERE tenant_id = $1::uuid)`,
			`DELETE FROM devices WHERE tenant_id = $1::uuid`,
			`DELETE FROM tenants WHERE id = $1::uuid`,
		}
		for _, stmt := range stmts {
			if _, err := pool.Exec(cctx, stmt, s.tenantID); err != nil {
				t.Errorf("cleanup %q: %v", stmt, err)
			}
		}
	})

	if err := pool.QueryRow(ctx, `
		INSERT INTO devices (tenant_id, name, status) VALUES ($1::uuid, 'Device Uji', 'connected')
		RETURNING id::text`, s.tenantID).Scan(&s.deviceID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO contacts (tenant_id, device_id, jid, phone_number)
		VALUES ($1::uuid, $2::uuid, '6281200000099@s.whatsapp.net', '+6281200000099') RETURNING id::text`,
		s.tenantID, s.deviceID).Scan(&s.contactID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO conversations (tenant_id, device_id, contact_id)
		VALUES ($1::uuid, $2::uuid, $3::uuid) RETURNING id::text`,
		s.tenantID, s.deviceID, s.contactID).Scan(&s.convID); err != nil {
		t.Fatal(err)
	}
	return s
}

// seedMessageJob membuat satu pesan queued + job send_message.
// Mengembalikan (messageID, jobID, payloadJSON, createdAt).
func (s *queueSeed) seedMessageJob(t *testing.T, deviceID string, attempts int, createdAt time.Time) (string, string, []byte, time.Time) {
	t.Helper()
	ctx := context.Background()
	s.seq++
	var messageID string
	if err := s.pool.QueryRow(ctx, `
		INSERT INTO messages (tenant_id, device_id, conversation_id, direction, type, content, status, source, created_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, 'outbound', 'text', '{"text":"uji worker"}'::jsonb, 'queued', 'platform', $4)
		RETURNING id::text`, s.tenantID, deviceID, s.convID, createdAt).Scan(&messageID); err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(map[string]string{
		"message_id": messageID,
		"device_id":  deviceID,
		"to":         "6281200000099",
		"text":       "uji worker",
		"msg_type":   "text",
		"request_id": "req-queue-test",
	})
	if err != nil {
		t.Fatal(err)
	}
	var jobID string
	if err := s.pool.QueryRow(ctx, `
		INSERT INTO jobs (tenant_id, type, payload, status, attempts, created_at)
		VALUES ($1::uuid, 'send_message', $2::jsonb, 'queued', $3, $4) RETURNING id::text`,
		s.tenantID, payload, attempts, createdAt).Scan(&jobID); err != nil {
		t.Fatal(err)
	}
	return messageID, jobID, payload, createdAt
}

func (s *queueSeed) setDeviceStatus(t *testing.T, status string) {
	t.Helper()
	if _, err := s.pool.Exec(context.Background(), `UPDATE devices SET status = $2 WHERE id = $1::uuid`, s.deviceID, status); err != nil {
		t.Fatal(err)
	}
}

func (s *queueSeed) messageState(t *testing.T, messageID string) (status, code string) {
	t.Helper()
	if err := s.pool.QueryRow(context.Background(), `SELECT status, COALESCE(failure_code, '') FROM messages WHERE id = $1::uuid`, messageID).
		Scan(&status, &code); err != nil {
		t.Fatal(err)
	}
	return status, code
}

func (s *queueSeed) jobState(t *testing.T, jobID string) (status string, stage *string, lastErr string, runAt time.Time) {
	t.Helper()
	if err := s.pool.QueryRow(context.Background(), `SELECT status, stage, COALESCE(last_error, ''), run_at FROM jobs WHERE id = $1::uuid`, jobID).
		Scan(&status, &stage, &lastErr, &runAt); err != nil {
		t.Fatal(err)
	}
	return status, stage, lastErr, runAt
}

func newHandleWorker(pool *pgxpool.Pool) *Worker {
	w := NewWorker(pool, slog.New(slog.NewTextHandler(io.Discard, nil)))
	w.wait = 3 * time.Second
	w.poll = 50 * time.Millisecond
	w.SetPacing(0, 0)
	return w
}

func TestWorkerHandleDeviceStatuses(t *testing.T) {
	seed := newQueueSeed(t, "active")
	w := newHandleWorker(seed.pool)
	ctx := context.Background()
	now := time.Now().UTC()

	run := func(t *testing.T, attempts int) (msgID, jobID string) {
		t.Helper()
		msgID, jobID, payload, createdAt := seed.seedMessageJob(t, seed.deviceID, attempts, now)
		job := Job{ID: jobID, TenantID: seed.tenantID, Type: "send_message", Payload: payload, Status: "processing", Attempts: attempts, CreatedAt: createdAt}
		if err := w.handle(ctx, job); err != nil {
			t.Fatalf("handle: %v", err)
		}
		return msgID, jobID
	}

	t.Run("logged_out", func(t *testing.T) {
		seed.setDeviceStatus(t, "logged_out")
		msgID, jobID := run(t, 0)
		if status, code := seed.messageState(t, msgID); status != "failed" || code != "DEVICE_LOGGED_OUT" {
			t.Fatalf("message=%s/%s", status, code)
		}
		if status, _, _, _ := seed.jobState(t, jobID); status != "failed" {
			t.Fatalf("job=%s", status)
		}
	})

	t.Run("suspended", func(t *testing.T) {
		seed.setDeviceStatus(t, "suspended")
		msgID, _ := run(t, 0)
		if status, code := seed.messageState(t, msgID); status != "failed" || code != "ACCOUNT_SUSPENDED" {
			t.Fatalf("message=%s/%s", status, code)
		}
	})

	t.Run("disconnected_attempts_di_bawah_30_ditunda", func(t *testing.T) {
		seed.setDeviceStatus(t, "disconnected")
		msgID, jobID := run(t, 29)
		if status, _ := seed.messageState(t, msgID); status != "queued" {
			t.Fatalf("message=%s, want tetap queued (ditunda)", status)
		}
		status, stage, lastErr, runAt := seed.jobState(t, jobID)
		if status != "queued" || stage != nil || !strings.Contains(lastErr, "device not connected") {
			t.Fatalf("job=%s stage=%v err=%q", status, stage, lastErr)
		}
		if !runAt.After(time.Now().Add(10 * time.Second)) {
			t.Fatalf("run_at=%v, want ~30 detik ke depan", runAt)
		}
	})

	t.Run("disconnected_attempts_30_gagal_DEVICE_UNAVAILABLE", func(t *testing.T) {
		seed.setDeviceStatus(t, "disconnected")
		msgID, jobID := run(t, 30)
		if status, code := seed.messageState(t, msgID); status != "failed" || code != "DEVICE_UNAVAILABLE" {
			t.Fatalf("message=%s/%s", status, code)
		}
		if status, _, _, _ := seed.jobState(t, jobID); status != "failed" {
			t.Fatalf("job=%s", status)
		}
	})
}

func TestWorkerHandleTenantSuspended(t *testing.T) {
	seed := newQueueSeed(t, "suspended")
	w := newHandleWorker(seed.pool)
	ctx := context.Background()

	t.Run("baru_ditunda", func(t *testing.T) {
		msgID, jobID, payload, createdAt := seed.seedMessageJob(t, seed.deviceID, 0, time.Now().UTC())
		job := Job{ID: jobID, TenantID: seed.tenantID, Type: "send_message", Payload: payload, Status: "processing", CreatedAt: createdAt}
		if err := w.handle(ctx, job); err != nil {
			t.Fatal(err)
		}
		if status, _ := seed.messageState(t, msgID); status != "queued" {
			t.Fatalf("message=%s, want queued (ditunda)", status)
		}
		if status, _, lastErr, _ := seed.jobState(t, jobID); status != "queued" || !strings.Contains(lastErr, "tenant suspended") {
			t.Fatalf("job=%s err=%q", status, lastErr)
		}
	})

	t.Run("lewat_24_jam_gagal", func(t *testing.T) {
		old := time.Now().UTC().Add(-25 * time.Hour)
		msgID, jobID, payload, createdAt := seed.seedMessageJob(t, seed.deviceID, 0, old)
		job := Job{ID: jobID, TenantID: seed.tenantID, Type: "send_message", Payload: payload, Status: "processing", CreatedAt: createdAt}
		if err := w.handle(ctx, job); err != nil {
			t.Fatal(err)
		}
		if status, code := seed.messageState(t, msgID); status != "failed" || code != "ACCOUNT_SUSPENDED" {
			t.Fatalf("message=%s/%s", status, code)
		}
		if status, _, _, _ := seed.jobState(t, jobID); status != "failed" {
			t.Fatalf("job=%s", status)
		}
	})
}

func TestWorkerHandlePublishWaitAndTimeout(t *testing.T) {
	seed := newQueueSeed(t, "active")
	ctx := context.Background()

	t.Run("engine_menyelesaikan_job", func(t *testing.T) {
		w := newHandleWorker(seed.pool)
		w.SetPacing(10*time.Second, 0)
		msgID, jobID, payload, createdAt := seed.seedMessageJob(t, seed.deviceID, 0, time.Now().UTC())
		job := Job{ID: jobID, TenantID: seed.tenantID, Type: "send_message", Payload: payload, Status: "processing", CreatedAt: createdAt}

		done := make(chan error, 1)
		go func() { done <- w.handle(ctx, job) }()

		// Bertindak sebagai engine palsu: tunggu command di bus, cek
		// pesan sudah processing, lalu tandai job done.
		deadline := time.Now().Add(30 * time.Second)
		for {
			var cmdPayload string
			// Command worker dipublikasikan tanpa tenant_id (engine
			// mem-poll per device), jadi filter memakai device_id.
			err := seed.pool.QueryRow(ctx, `
				SELECT payload FROM device_bus_events
				WHERE device_id = $1::uuid AND type = 'command' AND payload LIKE '%' || $2 || '%'
				ORDER BY id DESC LIMIT 1`, seed.deviceID, msgID).Scan(&cmdPayload)
			if err == nil {
				var cmd map[string]string
				if err := json.Unmarshal([]byte(cmdPayload), &cmd); err != nil {
					t.Fatalf("command bukan JSON: %v", err)
				}
				// Payload command tidak memuat device_id: routing memakai
				// kolom device_bus_events.device_id (filter query di atas).
				if cmd["op"] != "send" || cmd["message_id"] != msgID || cmd["job_id"] != jobID ||
					cmd["to"] != "6281200000099" || cmd["text"] != "uji worker" || cmd["request_id"] != "req-queue-test" {
					t.Fatalf("command=%v", cmd)
				}
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("command tidak muncul di device_bus_events")
			}
			time.Sleep(50 * time.Millisecond)
		}
		if status, _ := seed.messageState(t, msgID); status != "processing" {
			t.Fatalf("message=%s sebelum engine menjawab, want processing", status)
		}
		if _, err := seed.pool.Exec(ctx, `UPDATE jobs SET status = 'done' WHERE id = $1::uuid`, jobID); err != nil {
			t.Fatal(err)
		}
		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("handle: %v", err)
			}
		case <-time.After(10 * time.Second):
			t.Fatal("handle tidak kembali setelah job done")
		}
		// Pacing berikutnya terpasang setelah pengiriman selesai.
		if _, paced := w.paceUntil(seed.deviceID); !paced {
			t.Fatal("paceUntil harus paced setelah handle selesai dengan paceMin 10s")
		}
	})

	t.Run("timeout_tanpa_jawaban_engine_OUTCOME_UNKNOWN", func(t *testing.T) {
		w := newHandleWorker(seed.pool)
		w.wait = 600 * time.Millisecond
		msgID, jobID, payload, createdAt := seed.seedMessageJob(t, seed.deviceID, 0, time.Now().UTC())
		job := Job{ID: jobID, TenantID: seed.tenantID, Type: "send_message", Payload: payload, Status: "processing", CreatedAt: createdAt}
		if err := w.handle(ctx, job); err != nil {
			t.Fatal(err)
		}
		if status, code := seed.messageState(t, msgID); status != "failed" || code != "OUTCOME_UNKNOWN" {
			t.Fatalf("message=%s/%s, want failed/OUTCOME_UNKNOWN", status, code)
		}
		if status, _, _, _ := seed.jobState(t, jobID); status != "failed" {
			t.Fatalf("job=%s", status)
		}
	})
}

func TestRepoClaimSerialPerDeviceAndRunAt(t *testing.T) {
	seed := newQueueSeed(t, "active")
	repo := NewRepo(seed.pool)
	ctx := context.Background()
	now := time.Now().UTC()

	_, job1, _, _ := seed.seedMessageJob(t, seed.deviceID, 0, now)
	_, job2, _, _ := seed.seedMessageJob(t, seed.deviceID, 0, now)
	// Job ketiga untuk device lain (seed device kedua).
	var device2 string
	if err := seed.pool.QueryRow(ctx, `
		INSERT INTO devices (tenant_id, name, status) VALUES ($1::uuid, 'Device Kedua', 'connected')
		RETURNING id::text`, seed.tenantID).Scan(&device2); err != nil {
		t.Fatal(err)
	}
	_, job3, payload3, _ := seed.seedMessageJob(t, device2, 0, now)
	_ = payload3
	// Job masa depan untuk device pertama.
	_, jobFuture, _, _ := seed.seedMessageJob(t, seed.deviceID, 0, now)
	if _, err := seed.pool.Exec(ctx, `UPDATE jobs SET run_at = now() + interval '1 hour' WHERE id = $1::uuid`, jobFuture); err != nil {
		t.Fatal(err)
	}

	first, err := repo.Claim(ctx, "worker-test-1", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if first.ID != job1 && first.ID != job3 {
		t.Fatalf("claim pertama=%s, want %s atau %s", first.ID, job1, job3)
	}
	if first.Attempts != 1 {
		t.Fatalf("attempts=%d, want 1 setelah claim", first.Attempts)
	}

	second, err := repo.Claim(ctx, "worker-test-1", time.Minute)
	if err != nil {
		t.Fatalf("claim kedua (device lain harus bebas): %v", err)
	}
	if second.ID == first.ID {
		t.Fatalf("job yang sama ter-claim dua kali: %s", second.ID)
	}
	// Sisa job device pertama tidak boleh ter-claim (serial per device),
	// dan job masa depan tidak boleh ter-claim: tidak ada kandidat.
	if _, err := repo.Claim(ctx, "worker-test-2", time.Minute); err == nil {
		t.Fatal("claim ketiga harus ErrNoRows (serial per device + run_at masa depan)")
	}
	_ = job2
}

func TestRepoReapExpiredLeases(t *testing.T) {
	seed := newQueueSeed(t, "active")
	repo := NewRepo(seed.pool)
	ctx := context.Background()
	now := time.Now().UTC()

	setProcessing := func(t *testing.T, jobID, stage string, lockedUntil time.Time) {
		t.Helper()
		if _, err := seed.pool.Exec(ctx, `
			UPDATE jobs SET status = 'processing', stage = $2, locked_until = $3 WHERE id = $1::uuid`,
			jobID, stage, lockedUntil); err != nil {
			t.Fatal(err)
		}
	}

	// claimed kedaluwarsa -> kembali queued.
	_, jobClaimed, _, _ := seed.seedMessageJob(t, seed.deviceID, 1, now)
	setProcessing(t, jobClaimed, "claimed", now.Add(-time.Minute))

	// dispatching kedaluwarsa + pesan masih queued -> job & pesan gagal OUTCOME_UNKNOWN.
	msgDispatch, jobDispatch, _, _ := seed.seedMessageJob(t, seed.deviceID, 1, now)
	setProcessing(t, jobDispatch, "dispatching", now.Add(-time.Minute))

	// dispatching kedaluwarsa + pesan sudah sent -> tidak disentuh.
	msgSent, jobSent, _, _ := seed.seedMessageJob(t, seed.deviceID, 1, now)
	if _, err := seed.pool.Exec(ctx, `UPDATE messages SET status = 'sent' WHERE id = $1::uuid`, msgSent); err != nil {
		t.Fatal(err)
	}
	setProcessing(t, jobSent, "dispatching", now.Add(-time.Minute))

	// claimed belum kedaluwarsa -> tidak disentuh.
	_, jobFresh, _, _ := seed.seedMessageJob(t, seed.deviceID, 1, now)
	setProcessing(t, jobFresh, "claimed", now.Add(time.Minute))

	if _, err := repo.Reap(ctx); err != nil {
		t.Fatalf("reap: %v", err)
	}

	if status, stage, _, _ := seed.jobState(t, jobClaimed); status != "queued" || stage != nil {
		t.Fatalf("claimed reap: job=%s stage=%v, want queued/nil", status, stage)
	}
	if status, _, lastErr, _ := seed.jobState(t, jobDispatch); status != "failed" || lastErr != "OUTCOME_UNKNOWN" {
		t.Fatalf("dispatching reap: job=%s err=%q", status, lastErr)
	}
	if status, code := seed.messageState(t, msgDispatch); status != "failed" || code != "OUTCOME_UNKNOWN" {
		t.Fatalf("dispatching reap: message=%s/%s", status, code)
	}
	if status, _, _, _ := seed.jobState(t, jobSent); status != "processing" {
		t.Fatalf("job sent tidak boleh disentuh reap: %s", status)
	}
	if status, code := seed.messageState(t, msgSent); status != "sent" || code != "" {
		t.Fatalf("message sent berubah: %s/%s", status, code)
	}
	if status, _, _, _ := seed.jobState(t, jobFresh); status != "processing" {
		t.Fatalf("job claimed belum kedaluwarsa berubah: %s", status)
	}
}
