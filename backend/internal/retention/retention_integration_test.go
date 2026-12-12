package retention

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// TestRetentionRunOnceIntegration adalah integration test DB-gated untuk
// job retensi destruktif: dry-run tidak menghapus apa pun, run nyata
// menghapus tepat data lewat cutoff di semua tabel (termasuk file media
// dan recalc last_message conversation), data segar dan data tepat di
// batas cutoff dipertahankan.
func TestRetentionRunOnceIntegration(t *testing.T) {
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
	// Semua cleanup adalah t.Cleanup (LIFO): cleanup tenant yang
	// diregistrasi belakangan berjalan lebih dulu, baru pool ditutup.
	t.Cleanup(pool.Close)
	if err := pool.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	mediaDir := t.TempDir()
	t.Setenv("MEDIA_DIR", mediaDir)

	fixedNow := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	daysAgo := func(days int) time.Time { return fixedNow.Add(-time.Duration(days) * 24 * time.Hour) }

	var tenantID, userID, deviceID, contactID, convID string
	mustQuery := func(query string, args ...any) string {
		t.Helper()
		var id string
		if err := pool.QueryRow(ctx, query, args...).Scan(&id); err != nil {
			t.Fatalf("seed %q: %v", query, err)
		}
		return id
	}
	tenantID = mustQuery(`INSERT INTO tenants (name) VALUES ($1) RETURNING id::text`,
		fmt.Sprintf("Retention Test %d", time.Now().UnixNano()))
	t.Cleanup(func() {
		cctx, ccancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer ccancel()
		stmts := []string{
			`DELETE FROM webhook_deliveries WHERE tenant_id = $1::uuid`,
			`DELETE FROM webhook_endpoints WHERE tenant_id = $1::uuid`,
			`DELETE FROM webhook_events WHERE tenant_id = $1::uuid`,
			`DELETE FROM jobs WHERE tenant_id = $1::uuid`,
			`DELETE FROM message_status_events WHERE message_id IN (SELECT id FROM messages WHERE tenant_id = $1::uuid)`,
			`DELETE FROM messages WHERE tenant_id = $1::uuid`,
			`DELETE FROM conversations WHERE tenant_id = $1::uuid`,
			`DELETE FROM contacts WHERE tenant_id = $1::uuid`,
			`DELETE FROM audit_logs WHERE tenant_id = $1::uuid`,
			`DELETE FROM devices WHERE tenant_id = $1::uuid`,
			`DELETE FROM users WHERE tenant_id = $1::uuid`,
			`DELETE FROM tenants WHERE id = $1::uuid`,
		}
		for _, stmt := range stmts {
			if _, err := pool.Exec(cctx, stmt, tenantID); err != nil {
				t.Errorf("cleanup %q: %v", stmt, err)
			}
		}
		if _, err := pool.Exec(cctx, `DELETE FROM rate_limit_counters WHERE bucket LIKE 'retention-test-%'`); err != nil {
			t.Errorf("cleanup rate_limit_counters: %v", err)
		}
	})

	userID = mustQuery(`INSERT INTO users (tenant_id, name, email, password_hash, status, email_verified_at)
		VALUES ($1::uuid, 'Retention', $2, 'x', 'active', now()) RETURNING id::text`,
		tenantID, fmt.Sprintf("retention.%d@example.com", time.Now().UnixNano()))
	deviceID = mustQuery(`INSERT INTO devices (tenant_id, name, status) VALUES ($1::uuid, 'Retention Dev', 'connected') RETURNING id::text`, tenantID)
	contactID = mustQuery(`INSERT INTO contacts (tenant_id, device_id, jid) VALUES ($1::uuid, $2::uuid, '6281200000077@s.whatsapp.net') RETURNING id::text`, tenantID, deviceID)
	convID = mustQuery(`INSERT INTO conversations (tenant_id, device_id, contact_id) VALUES ($1::uuid, $2::uuid, $3::uuid) RETURNING id::text`, tenantID, deviceID, contactID)

	// File media untuk pesan lama.
	mediaRel := tenantID + "/old.bin"
	if err := os.MkdirAll(filepath.Join(mediaDir, tenantID), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mediaDir, filepath.FromSlash(mediaRel)), []byte("old-media"), 0o640); err != nil {
		t.Fatal(err)
	}

	seedMessage := func(content string, createdAt time.Time) string {
		t.Helper()
		return mustQuery(`
			INSERT INTO messages (tenant_id, device_id, conversation_id, direction, type, content, status, source, created_at)
			VALUES ($1::uuid, $2::uuid, $3::uuid, 'outbound', 'text', $4::jsonb, 'sent', 'platform', $5) RETURNING id::text`,
			tenantID, deviceID, convID, content, createdAt)
	}
	oldWithMedia := seedMessage(fmt.Sprintf(`{"text":"lama media","media_path":%q}`, mediaRel), daysAgo(31))
	old2 := seedMessage(`{"text":"lama 2"}`, daysAgo(32))
	old3 := seedMessage(`{"text":"lama 3"}`, daysAgo(33))
	boundary := seedMessage(`{"text":"tepat batas"}`, daysAgo(30)) // created_at == cutoff: TIDAK terhapus (syarat <)
	fresh := seedMessage(`{"text":"baru"}`, daysAgo(29))

	// Conversation menunjuk pesan lama sebagai terakhir; setelah cleanup
	// harus ter-recalc ke pesan tersisa terbaru (fresh, 29 hari).
	if _, err := pool.Exec(ctx, `UPDATE conversations SET last_message_id = $2::uuid, last_message_at = $3 WHERE id = $1::uuid`,
		convID, oldWithMedia, daysAgo(31)); err != nil {
		t.Fatal(err)
	}

	seedJob := func(status string, updatedAt time.Time) string {
		t.Helper()
		return mustQuery(`
			INSERT INTO jobs (tenant_id, type, payload, status, updated_at)
			VALUES ($1::uuid, 'send_message', '{"message_id":"x"}'::jsonb, $2, $3) RETURNING id::text`,
			tenantID, status, updatedAt)
	}
	jobOldDone := seedJob("done", daysAgo(8))
	jobFreshDone := seedJob("done", fixedNow)
	jobOldQueued := seedJob("queued", daysAgo(8))

	_ = mustQuery(`INSERT INTO audit_logs (tenant_id, actor_type, actor_id, action, resource_type, created_at)
		VALUES ($1::uuid, 'system', NULL, 'retention.test.old', 'test', $2) RETURNING id::text`, tenantID, daysAgo(366))
	auditFresh := mustQuery(`INSERT INTO audit_logs (tenant_id, actor_type, actor_id, action, resource_type, created_at)
		VALUES ($1::uuid, 'system', NULL, 'retention.test.fresh', 'test', $2) RETURNING id::text`, tenantID, fixedNow)

	endpointID := mustQuery(`
		INSERT INTO webhook_endpoints (tenant_id, url, secret_encrypted, events, status, created_at)
		VALUES ($1::uuid, 'https://example.com/hook', '\x00', ARRAY['message.sent'], 'active', $2) RETURNING id::text`,
		tenantID, daysAgo(31))
	seedEvent := func(createdAt time.Time) string {
		t.Helper()
		return mustQuery(`INSERT INTO webhook_events (tenant_id, type, payload, created_at)
			VALUES ($1::uuid, 'message.sent', '{}'::jsonb, $2) RETURNING id::text`, tenantID, createdAt)
	}
	seedDelivery := func(eventID string, createdAt time.Time) string {
		t.Helper()
		return mustQuery(`INSERT INTO webhook_deliveries (tenant_id, endpoint_id, event_id, status, created_at)
			VALUES ($1::uuid, $2::uuid, $3::uuid, 'success', $4) RETURNING id::text`,
			tenantID, endpointID, eventID, createdAt)
	}
	eventOldWithDelivery := seedEvent(daysAgo(31))
	deliveryOld := seedDelivery(eventOldWithDelivery, daysAgo(31))
	eventOldOrphan := seedEvent(daysAgo(31))
	eventFresh := seedEvent(daysAgo(29))
	deliveryFresh := seedDelivery(eventFresh, daysAgo(29))

	seedSession := func(accessHash string, refreshExpires time.Time, revokedAt *time.Time) string {
		t.Helper()
		return mustQuery(`
			INSERT INTO auth_sessions (user_id, family_id, access_hash, access_expires_at, refresh_hash, refresh_expires_at, revoked_at, created_at)
			VALUES ($1::uuid, gen_random_uuid(), $2, $3, $4, $5, $6, $7) RETURNING id::text`,
			userID, accessHash, fixedNow, accessHash+"-refresh", refreshExpires, revokedAt, fixedNow)
	}
	suffix := fmt.Sprint(time.Now().UnixNano())
	sessionOld := seedSession("ret-old-"+suffix, daysAgo(8), nil)
	revokedLongAgo := daysAgo(8)
	sessionRevokedOld := seedSession("ret-revoked-"+suffix, fixedNow.Add(24*time.Hour), &revokedLongAgo)
	// revoked_at kemarin masih di dalam retensi 7 hari: dipertahankan.
	revokedWithinSessions := seedSession("ret-revoked-fresh-"+suffix, fixedNow.Add(24*time.Hour), func() *time.Time { t2 := daysAgo(3); return &t2 }())
	sessionFresh := seedSession("ret-fresh-"+suffix, fixedNow.Add(24*time.Hour), nil)

	seedToken := func(hash string, usedAt *time.Time, expiresAt time.Time) string {
		t.Helper()
		return mustQuery(`
			INSERT INTO auth_tokens (user_id, purpose, token_hash, expires_at, used_at, created_at)
			VALUES ($1::uuid, 'verify_email', $2, $3, $4, $5) RETURNING id::text`,
			userID, hash, expiresAt, usedAt, fixedNow)
	}
	usedOldAt := daysAgo(8)
	tokenUsedOld := seedToken("tok-used-old-"+suffix, &usedOldAt, fixedNow.Add(24*time.Hour))
	tokenUnusedExpired := seedToken("tok-unused-expired-"+suffix, nil, daysAgo(8))
	tokenFresh := seedToken("tok-fresh-"+suffix, nil, fixedNow.Add(24*time.Hour))

	// Nama bucket unik per run: window_start berasal dari fixedNow yang
	// tetap, jadi nama bucket yang sama akan bertabrakan dengan sisa run
	// yang terpotong pada DB bersama.
	bucketOld := fmt.Sprintf("retention-test-%d-old", time.Now().UnixNano())
	bucketFresh := fmt.Sprintf("retention-test-%d-fresh", time.Now().UnixNano())
	if _, err := pool.Exec(ctx, `INSERT INTO rate_limit_counters (bucket, window_start, count) VALUES ($1, $2, 5), ($3, $4, 5)`,
		bucketOld, fixedNow.Add(-25*time.Hour), bucketFresh, fixedNow.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}

	newRunner := func(dryRun bool) *Runner {
		r := New(pool, log, Options{
			Enabled:        true,
			DryRun:         dryRun,
			Batch:          2, // paksa loop multi-batch
			MessagesDays:   30,
			JobsDays:       7,
			DeliveriesDays: 30,
			AuditDays:      365,
			SessionsDays:   7,
			TokensDays:     7,
		})
		r.now = func() time.Time { return fixedNow }
		return r
	}
	exists := func(query string, args ...any) bool {
		t.Helper()
		var ok bool
		if err := pool.QueryRow(ctx, query, args...).Scan(&ok); err != nil {
			t.Fatal(err)
		}
		return ok
	}
	msgExists := func(id string) bool { return exists(`SELECT EXISTS(SELECT 1 FROM messages WHERE id = $1::uuid)`, id) }

	// Fase 1: dry-run tidak menghapus apa pun.
	if err := newRunner(true).RunOnce(ctx); err != nil {
		t.Fatalf("dry run: %v", err)
	}
	for _, id := range []string{oldWithMedia, old2, old3, fresh} {
		if !msgExists(id) {
			t.Fatalf("dry-run menghapus pesan %s", id)
		}
	}
	if _, err := os.Stat(filepath.Join(mediaDir, filepath.FromSlash(mediaRel))); err != nil {
		t.Fatalf("dry-run menghapus file media: %v", err)
	}

	// Fase 2: run nyata.
	if err := newRunner(false).RunOnce(ctx); err != nil {
		t.Fatalf("runOnce: %v", err)
	}

	for _, id := range []string{oldWithMedia, old2, old3} {
		if msgExists(id) {
			t.Fatalf("pesan lama %s tidak terhapus", id)
		}
	}
	for _, id := range []string{boundary, fresh} {
		if !msgExists(id) {
			t.Fatalf("pesan %s seharusnya dipertahankan", id)
		}
	}
	if _, err := os.Stat(filepath.Join(mediaDir, filepath.FromSlash(mediaRel))); !os.IsNotExist(err) {
		t.Fatalf("file media pesan lama harus terhapus, stat err=%v", err)
	}
	var lastID *string
	if err := pool.QueryRow(ctx, `SELECT last_message_id::text FROM conversations WHERE id = $1::uuid`, convID).Scan(&lastID); err != nil {
		t.Fatal(err)
	}
	if lastID == nil || *lastID != fresh {
		t.Fatalf("last_message_id=%v, want pesan segar %s", lastID, fresh)
	}

	if exists(`SELECT EXISTS(SELECT 1 FROM jobs WHERE id = $1::uuid)`, jobOldDone) {
		t.Fatal("job done lama tidak terhapus")
	}
	if !exists(`SELECT EXISTS(SELECT 1 FROM jobs WHERE id = $1::uuid)`, jobFreshDone) {
		t.Fatal("job done segar terhapus")
	}
	if !exists(`SELECT EXISTS(SELECT 1 FROM jobs WHERE id = $1::uuid)`, jobOldQueued) {
		t.Fatal("job queued lama terhapus (hanya terminal yang disapu)")
	}
	if exists(`SELECT EXISTS(SELECT 1 FROM audit_logs WHERE action = 'retention.test.old' AND tenant_id = $1::uuid)`, tenantID) {
		t.Fatal("audit lama tidak terhapus")
	}
	if !exists(`SELECT EXISTS(SELECT 1 FROM audit_logs WHERE id = $1::uuid)`, auditFresh) {
		t.Fatal("audit segar terhapus")
	}
	if exists(`SELECT EXISTS(SELECT 1 FROM webhook_deliveries WHERE id = $1::uuid)`, deliveryOld) {
		t.Fatal("delivery lama tidak terhapus")
	}
	if exists(`SELECT EXISTS(SELECT 1 FROM webhook_events WHERE id = $1::uuid)`, eventOldWithDelivery) {
		t.Fatal("event lama (delivery ikut terhapus) tidak terhapus")
	}
	if exists(`SELECT EXISTS(SELECT 1 FROM webhook_events WHERE id = $1::uuid)`, eventOldOrphan) {
		t.Fatal("event yatim lama tidak terhapus")
	}
	if !exists(`SELECT EXISTS(SELECT 1 FROM webhook_deliveries WHERE id = $1::uuid)`, deliveryFresh) {
		t.Fatal("delivery segar terhapus")
	}
	for _, id := range []string{sessionOld, sessionRevokedOld} {
		if exists(`SELECT EXISTS(SELECT 1 FROM auth_sessions WHERE id = $1::uuid)`, id) {
			t.Fatalf("sesi kedaluwarsa %s tidak terhapus", id)
		}
	}
	for _, id := range []string{sessionFresh, revokedWithinSessions} {
		if !exists(`SELECT EXISTS(SELECT 1 FROM auth_sessions WHERE id = $1::uuid)`, id) {
			t.Fatalf("sesi %s seharusnya dipertahankan", id)
		}
	}
	for _, id := range []string{tokenUsedOld, tokenUnusedExpired} {
		if exists(`SELECT EXISTS(SELECT 1 FROM auth_tokens WHERE id = $1::uuid)`, id) {
			t.Fatalf("token usang %s tidak terhapus", id)
		}
	}
	if !exists(`SELECT EXISTS(SELECT 1 FROM auth_tokens WHERE id = $1::uuid)`, tokenFresh) {
		t.Fatal("token segar terhapus")
	}
	if exists(`SELECT EXISTS(SELECT 1 FROM rate_limit_counters WHERE bucket = $1)`, bucketOld) {
		t.Fatal("counter rate-limit lama tidak terhapus")
	}
	if !exists(`SELECT EXISTS(SELECT 1 FROM rate_limit_counters WHERE bucket = $1)`, bucketFresh) {
		t.Fatal("counter rate-limit segar terhapus")
	}
}
