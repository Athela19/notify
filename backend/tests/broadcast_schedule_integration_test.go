package tests

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/auth"
	"notifwa/internal/broadcast"
	"notifwa/internal/messaging"
)

func TestBroadcastScheduleIntegration(t *testing.T) {
	dsn := testDSN(t)

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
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

	meta := auth.Meta{IP: "198.51.100.70", UserAgent: "broadcast-schedule-test"}
	password := "Sinyal2026ku"
	email := fmt.Sprintf("broadcast.schedule.%d@example.com", time.Now().UnixNano())
	userA, err := authSvc.Register(ctx, auth.RegisterInput{Name: "Broadcast Jadwal", Email: email, Password: password}, meta)
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	defer cleanupTenant(pool, userA.TenantID)
	verified, err := authSvc.VerifyEmail(ctx, auth.VerifyInput{Email: email, Code: mail.code(email)}, meta)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	deviceID := insertTestDevice(t, ctx, pool, userA.TenantID, "Device Jadwal")
	tenant := verified.Tenant
	user := verified.User

	svc := broadcast.New(pool, messaging.New(pool, log))
	future := time.Now().Add(2 * time.Minute).Truncate(time.Second)
	created, err := svc.Create(ctx, user, tenant, broadcast.CreateInput{
		DeviceID:    deviceID,
		Name:        "Siaran Terjadwal Uji",
		Text:        "halo terjadwal",
		Recipients:  []string{"081200000001", "081200000002", "bukan-nomor"},
		ScheduledAt: &future,
	})
	if err != nil {
		t.Fatalf("create scheduled: %v", err)
	}
	if created.Status != "scheduled" {
		t.Fatalf("status=%q want scheduled", created.Status)
	}
	if got := created.AllowedActions; len(got) != 2 || got[0] != "edit_schedule" || got[1] != "cancel" {
		t.Fatalf("allowed_actions scheduled=%v want [edit_schedule cancel]", got)
	}
	if created.ScheduledAt == nil {
		t.Fatal("scheduled_at kosong")
	}
	var msgCount int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM messages WHERE tenant_id = $1::uuid`, userA.TenantID).Scan(&msgCount); err != nil {
		t.Fatal(err)
	}
	if msgCount != 0 {
		t.Fatalf("messages sebelum jatuh tempo=%d want 0", msgCount)
	}
	var pendingCount int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM broadcast_recipients WHERE broadcast_id = $1::uuid AND status = 'pending'`, created.ID).Scan(&pendingCount); err != nil {
		t.Fatal(err)
	}
	if pendingCount != 3 {
		t.Fatalf("pending=%d want 3", pendingCount)
	}

	newFuture := time.Now().Add(3 * time.Minute).Truncate(time.Second)
	newText := "isi revisi"
	updated, err := svc.UpdateSchedule(ctx, user, tenant.ID, created.ID, broadcast.UpdateInput{ScheduledAt: &newFuture, Text: &newText})
	if err != nil {
		t.Fatalf("update schedule: %v", err)
	}
	if updated.ScheduledAt == nil || !updated.ScheduledAt.Equal(newFuture) {
		t.Fatalf("scheduled_at=%v want %v", updated.ScheduledAt, newFuture)
	}

	if _, err := pool.Exec(ctx, `UPDATE broadcasts SET scheduled_at = now() - interval '1 minute' WHERE id = $1::uuid`, created.ID); err != nil {
		t.Fatal(err)
	}
	processed, err := svc.ProcessDue(ctx)
	if err != nil {
		t.Fatalf("process due: %v", err)
	}
	if processed < 1 {
		t.Fatalf("processed=%d want >=1", processed)
	}
	after, err := svc.Get(ctx, user, tenant.ID, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after.Status != "queued" {
		t.Fatalf("status setelah jatuh tempo=%q want queued", after.Status)
	}
	if after.Queued != 2 || after.Skipped != 1 {
		t.Fatalf("queued=%d skipped=%d want 2/1", after.Queued, after.Skipped)
	}
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM messages WHERE tenant_id = $1::uuid`, userA.TenantID).Scan(&msgCount); err != nil {
		t.Fatal(err)
	}
	if msgCount != 2 {
		t.Fatalf("messages setelah jatuh tempo=%d want 2", msgCount)
	}

	insertScheduled := func(name string, at time.Time, phone string) string {
		t.Helper()
		var id string
		if err := pool.QueryRow(ctx, `
			INSERT INTO broadcasts (tenant_id, device_id, name, type, content, status, total, scheduled_at)
			VALUES ($1::uuid, $2::uuid, $3, 'text', '{"text":"halo"}'::jsonb, 'scheduled', 1, $4)
			RETURNING id::text`, userA.TenantID, deviceID, name, at).Scan(&id); err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, `
			INSERT INTO broadcast_recipients (broadcast_id, tenant_id, phone_number, status)
			VALUES ($1::uuid, $2::uuid, $3, 'pending')`, id, userA.TenantID, phone); err != nil {
			t.Fatal(err)
		}
		return id
	}

	racedID := insertScheduled("Siaran Balapan", time.Now().Add(-time.Minute), "081200000003")
	svc2 := broadcast.New(pool, messaging.New(pool, log))
	svcs := []*broadcast.Service{svc, svc2}
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := range errs {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, errs[idx] = svcs[idx].ProcessDue(ctx)
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("concurrent process %d: %v", i, err)
		}
	}
	var racedMsgs int
	if err := pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM broadcast_recipients r JOIN messages m ON m.id = r.message_id
		WHERE r.broadcast_id = $1::uuid`, racedID).Scan(&racedMsgs); err != nil {
		t.Fatal(err)
	}
	if racedMsgs != 1 {
		t.Fatalf("raced messages=%d want 1 (no double send)", racedMsgs)
	}

	missedID := insertScheduled("Siaran Terlewat", time.Now().Add(-25*time.Hour), "081200000004")
	if _, err := svc.ProcessDue(ctx); err != nil {
		t.Fatalf("process missed: %v", err)
	}
	missed, err := svc.Get(ctx, user, tenant.ID, missedID)
	if err != nil {
		t.Fatal(err)
	}
	if missed.Status != "failed" {
		t.Fatalf("missed status=%q want failed", missed.Status)
	}
	var missedCode string
	if err := pool.QueryRow(ctx, `SELECT failure_code FROM broadcast_recipients WHERE broadcast_id = $1::uuid`, missedID).Scan(&missedCode); err != nil {
		t.Fatal(err)
	}
	if missedCode != "MISSED_SCHEDULE" {
		t.Fatalf("missed failure_code=%q want MISSED_SCHEDULE", missedCode)
	}

	cancelFuture := time.Now().Add(5 * time.Minute).Truncate(time.Second)
	toCancel, err := svc.Create(ctx, user, tenant, broadcast.CreateInput{
		DeviceID:    deviceID,
		Name:        "Siaran Dibatalkan Uji",
		Text:        "tidak jadi",
		Recipients:  []string{"081200000005"},
		ScheduledAt: &cancelFuture,
	})
	if err != nil {
		t.Fatalf("create to-cancel: %v", err)
	}
	cancelled, err := svc.Cancel(ctx, user, tenant.ID, toCancel.ID)
	if err != nil {
		t.Fatalf("cancel scheduled: %v", err)
	}
	if cancelled.Status != "cancelled" {
		t.Fatalf("cancelled status=%q want cancelled", cancelled.Status)
	}
	if _, err := svc.UpdateSchedule(ctx, user, tenant.ID, toCancel.ID, broadcast.UpdateInput{ScheduledAt: &cancelFuture}); !errors.Is(err, broadcast.ErrInvalidState) {
		t.Fatalf("update cancelled err=%v want ErrInvalidState", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE broadcasts SET scheduled_at = now() - interval '1 minute' WHERE id = $1::uuid`, toCancel.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ProcessDue(ctx); err != nil {
		t.Fatalf("process after cancel: %v", err)
	}
	var cancelledMsgs int
	if err := pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM broadcast_recipients r JOIN messages m ON m.id = r.message_id
		WHERE r.broadcast_id = $1::uuid`, toCancel.ID).Scan(&cancelledMsgs); err != nil {
		t.Fatal(err)
	}
	if cancelledMsgs != 0 {
		t.Fatalf("cancelled messages=%d want 0", cancelledMsgs)
	}
}
