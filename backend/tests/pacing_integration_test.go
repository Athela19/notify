package tests

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/auth"
	"notifwa/internal/broadcast"
	"notifwa/internal/messaging"
	"notifwa/internal/queue"
)

func TestSendPacingIntegration(t *testing.T) {
	dsn := testDSN(t)

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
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

	meta := auth.Meta{IP: "198.51.100.80", UserAgent: "pacing-integration"}
	password := "Sinyal2026ku"
	email := fmt.Sprintf("pacing.%d@example.com", time.Now().UnixNano())
	userA, err := authSvc.Register(ctx, auth.RegisterInput{Name: "Pacing", Email: email, Password: password}, meta)
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	defer cleanupTenant(pool, userA.TenantID)
	verified, err := authSvc.VerifyEmail(ctx, auth.VerifyInput{Email: email, Code: mail.code(email)}, meta)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	deviceID := insertTestDevice(t, ctx, pool, verified.Tenant.ID, "Device Pacing")

	msgSvc := messaging.New(pool, log)
	msgSvc.SetSendPace(100*time.Millisecond, 100*time.Millisecond)
	svc := broadcast.New(pool, msgSvc)

	recipients := make([]string, 0, 10)
	for i := 0; i < 10; i++ {
		recipients = append(recipients, fmt.Sprintf("08120001%04d", i))
	}
	created, err := svc.Create(ctx, verified.User, verified.Tenant, broadcast.CreateInput{
		DeviceID:   deviceID,
		Name:       "Siaran Pacing",
		Text:       "halo pacing",
		Recipients: recipients,
	})
	if err != nil {
		t.Fatalf("create broadcast: %v", err)
	}
	if created.Queued != 10 {
		t.Fatalf("queued=%d want 10", created.Queued)
	}

	rows, err := pool.Query(ctx, `
		SELECT run_at FROM jobs
		WHERE tenant_id = $1::uuid AND type = 'send_message'
		ORDER BY run_at ASC`, verified.Tenant.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var runAts []time.Time
	for rows.Next() {
		var at time.Time
		if err := rows.Scan(&at); err != nil {
			t.Fatal(err)
		}
		runAts = append(runAts, at)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(runAts) != 10 {
		t.Fatalf("jobs=%d want 10", len(runAts))
	}
	if spread := runAts[len(runAts)-1].Sub(runAts[0]); spread < 700*time.Millisecond {
		t.Fatalf("run_at tidak tersebar: spread=%v want >=700ms (ats=%v)", spread, runAts)
	}

	detail, err := svc.Get(ctx, verified.User, verified.Tenant.ID, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if detail.EstimatedFinishAt == nil || detail.EstimatedFinishAt.Before(runAts[len(runAts)-1].Add(-time.Second)) {
		t.Fatalf("estimated_finish_at=%v want >= run_at terakhir %v", detail.EstimatedFinishAt, runAts[len(runAts)-1])
	}

	repo := queue.NewRepo(pool)
	if err := repo.PauseDevice(ctx, deviceID, time.Now().UTC().Add(15*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Claim(ctx, "pacing-test-worker", time.Minute); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("claim saat device terjeda err=%v want ErrNoRows", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE devices SET send_paused_until = NULL WHERE id = $1::uuid`, deviceID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE jobs SET run_at = now() WHERE tenant_id = $1::uuid`, verified.Tenant.ID); err != nil {
		t.Fatal(err)
	}
	job, err := repo.Claim(ctx, "pacing-test-worker", time.Minute)
	if err != nil {
		t.Fatalf("claim setelah pause dibuka: %v", err)
	}
	if job.ID == "" {
		t.Fatal("claim setelah pause dibuka harus mengembalikan job")
	}
}
