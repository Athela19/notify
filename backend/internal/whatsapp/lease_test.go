package whatsapp

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestLeaseClaimFree(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL tidak diisi")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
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

	claimed, ok, err := a.Claim(ctx, []string{deviceID})
	if err != nil || !ok || claimed.ID != deviceID {
		t.Fatalf("claim A: ok=%v err=%v id=%s", ok, err, claimed.ID)
	}

	_, ok, err = a.Claim(ctx, []string{deviceID})
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("engine A tidak boleh reclaim lease aktif sendiri")
	}

	_, ok, err = b.Claim(ctx, []string{deviceID})
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("engine B tidak boleh klaim lease aktif A")
	}

	if _, err := a.Renew(ctx); err != nil {
		t.Fatalf("renew: %v", err)
	}
	if err := a.Free(ctx, deviceID); err != nil {
		t.Fatalf("free: %v", err)
	}

	claimed, ok, err = b.Claim(ctx, []string{deviceID})
	if err != nil || !ok || claimed.ID != deviceID {
		t.Fatalf("claim B: ok=%v err=%v id=%s", ok, err, claimed.ID)
	}
	_ = b.Free(ctx, deviceID)
}

func TestLeaseClaimQRPendingOrphan(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL tidak diisi")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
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
	claimed, ok, err := lease.Claim(ctx, nil)
	if err != nil || !ok || claimed.ID != deviceID {
		t.Fatalf("claim orphan qr_pending: ok=%v err=%v id=%s", ok, err, claimed.ID)
	}
	if claimed.Status != "qr_pending" {
		t.Fatalf("status=%s", claimed.Status)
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
