package whatsapp

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// claimAll menguras semua device eligible untuk satu lease. Claim
// produksi memilih device eligible tertua di SELURUH database
// (lease.go: ORDER BY updated_at), jadi pada DB uji bersama satu Claim
// pertama bisa mengembalikan device milik test lain. Menguras semuanya
// membuat perilaku yang diuji (device seed ter-lease, tidak bisa
// direklaim engine lain, bebas setelah Free) deterministik.
func claimAll(t *testing.T, ctx context.Context, lease *Lease, smokeIDs []string) []Dev {
	t.Helper()
	var out []Dev
	for i := 0; i < 1000; i++ {
		dev, ok, err := lease.Claim(ctx, smokeIDs)
		if err != nil {
			t.Fatalf("claimAll: %v", err)
		}
		if !ok {
			return out
		}
		out = append(out, dev)
	}
	t.Fatal("claimAll: device eligible tidak habis-habis")
	return out
}

func containsDevice(devices []Dev, id string) bool {
	for _, d := range devices {
		if d.ID == id {
			return true
		}
	}
	return false
}

func TestLeaseClaimFree(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL tidak diisi")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	_, deviceID, cleanup := seedDevice(t, ctx, pool)
	defer cleanup()

	a := NewLease(pool, "engine-a", 30*time.Second)
	b := NewLease(pool, "engine-b", 30*time.Second)
	// Lease yang dikuras di DB bersama wajib dikembalikan agar test lain
	// (dan engine nyata pada DB yang sama) tidak kehabisan device eligible.
	defer func() { _ = a.FreeAll(ctx); _ = b.FreeAll(ctx) }()

	claimed := claimAll(t, ctx, a, []string{deviceID})
	if !containsDevice(claimed, deviceID) {
		t.Fatalf("claim A: device seed %s tidak termasuk yang ter-claim: %v", deviceID, claimed)
	}

	// Semua yang eligible sudah di-lease engine A: klaim berikutnya untuk
	// A maupun B tidak boleh mengembalikan device seed.
	if dev, ok, err := a.Claim(ctx, []string{deviceID}); err != nil || (ok && dev.ID == deviceID) {
		t.Fatalf("reclaim A atas lease aktif sendiri: ok=%v err=%v dev=%s", ok, err, dev.ID)
	}
	if dev, ok, err := b.Claim(ctx, []string{deviceID}); err != nil || (ok && dev.ID == deviceID) {
		t.Fatalf("engine B klaim lease aktif A: ok=%v err=%v dev=%s", ok, err, dev.ID)
	}

	if _, err := a.Renew(ctx); err != nil {
		t.Fatalf("renew: %v", err)
	}
	if err := a.Free(ctx, deviceID); err != nil {
		t.Fatalf("free: %v", err)
	}

	// Setelah Free, device seed adalah satu-satunya yang eligible bebas
	// (yang lain masih di-lease A), jadi B harus mendapatkannya.
	claimedB, ok, err := b.Claim(ctx, []string{deviceID})
	if err != nil || !ok || claimedB.ID != deviceID {
		t.Fatalf("claim B setelah free: ok=%v err=%v id=%s", ok, err, claimedB.ID)
	}
	_ = b.Free(ctx, deviceID)
}

func TestLeaseClaimQRPendingOrphan(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL tidak diisi")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	_, deviceID, cleanup := seedDevice(t, ctx, pool)
	defer cleanup()

	if _, err := pool.Exec(ctx, `
		UPDATE devices
		SET status = 'qr_pending', engine_instance_id = NULL, lease_expires_at = NULL
		WHERE id = $1::uuid`, deviceID); err != nil {
		t.Fatal(err)
	}

	lease := NewLease(pool, "engine-orphan", 30*time.Second)
	defer func() { _ = lease.FreeAll(ctx) }()

	// Claim memilih device eligible tertua di seluruh DB; pada DB bersama
	// orphan lain bisa terpilih lebih dulu. Kuras semuanya lalu pastikan
	// device seed termasuk yang ter-claim dengan status qr_pending.
	claimed := claimAll(t, ctx, lease, nil)
	var seed *Dev
	for i := range claimed {
		if claimed[i].ID == deviceID {
			seed = &claimed[i]
			break
		}
	}
	if seed == nil {
		t.Fatalf("claim orphan qr_pending: device seed %s tidak ter-claim: %v", deviceID, claimed)
	}
	if seed.Status != "qr_pending" {
		t.Fatalf("status=%s", seed.Status)
	}
	_ = lease.Free(ctx, deviceID)
}

func seedDevice(t *testing.T, ctx context.Context, pool *pgxpool.Pool) (tenantID, deviceID string, cleanup func()) {
	t.Helper()
	email := fmt.Sprintf("wa.engine.%d@example.com", time.Now().UnixNano())

	if err := pool.QueryRow(ctx, `
		INSERT INTO tenants (name) VALUES ('Engine Test') RETURNING id::text`).Scan(&tenantID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO users (tenant_id, name, email, password_hash, status, email_verified_at)
		VALUES ($1::uuid, 'Engine', $2, 'x', 'active', now())`, tenantID, email); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO devices (tenant_id, name, status)
		VALUES ($1::uuid, $2, 'pending')
		RETURNING id::text`, tenantID, fmt.Sprintf("dev-%d", time.Now().UnixNano())).Scan(&deviceID); err != nil {
		t.Fatal(err)
	}

	cleanup = func() {
		cctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_, _ = pool.Exec(cctx, `DELETE FROM devices WHERE tenant_id = $1::uuid`, tenantID)
		_, _ = pool.Exec(cctx, `DELETE FROM users WHERE tenant_id = $1::uuid`, tenantID)
		_, _ = pool.Exec(cctx, `DELETE FROM tenants WHERE id = $1::uuid`, tenantID)
	}
	return tenantID, deviceID, cleanup
}
