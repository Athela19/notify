package tests

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/auth"
	"notifwa/internal/dashboard"
)

func TestUsageCurrentMonthCostIntegration(t *testing.T) {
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

	mail := newCaptureMailer()
	authSvc, err := auth.New(pool, mail, auth.Options{
		Pepper:         "test-pepper",
		OTPTTL:         10 * time.Minute,
		OTPMaxAttempts: 5,
		AccessTTL:      15 * time.Minute,
		RefreshTTL:     time.Hour,
	}, discardLogger())
	if err != nil {
		t.Fatal(err)
	}
	meta := auth.Meta{IP: "198.51.100.30", UserAgent: "dashboard-usage-test", RequestID: "req-usage-test"}
	password := "Sinyal2026ku"

	register := func(prefix string) (auth.User, string) {
		email := fmt.Sprintf("%s.%d@example.com", prefix, time.Now().UnixNano())
		u, err := authSvc.Register(ctx, auth.RegisterInput{Name: "Uji Biaya", Email: email, Password: password}, meta)
		if err != nil {
			t.Fatalf("register %s: %v", prefix, err)
		}
		if _, err := authSvc.VerifyEmail(ctx, auth.VerifyInput{Email: email, Code: mail.code(email)}, meta); err != nil {
			t.Fatalf("verify %s: %v", prefix, err)
		}
		result, err := authSvc.Login(ctx, auth.LoginInput{Email: email, Password: password}, meta)
		if err != nil {
			t.Fatalf("login %s: %v", prefix, err)
		}
		_, current, _, err := authSvc.Authenticate(ctx, result.Tokens.Access, meta)
		if err != nil {
			t.Fatalf("authenticate %s: %v", prefix, err)
		}
		return current, u.TenantID
	}

	cleanup := func(tenantID string) {
		for _, q := range []string{
			`DELETE FROM messages WHERE tenant_id = $1::uuid`,
			`DELETE FROM conversations WHERE tenant_id = $1::uuid`,
			`DELETE FROM contacts WHERE tenant_id = $1::uuid`,
			`DELETE FROM devices WHERE tenant_id = $1::uuid`,
		} {
			_, _ = pool.Exec(ctx, q, tenantID)
		}
		cleanupTenant(pool, tenantID)
	}

	userA, tenantA := register("notify.usage.a")
	defer cleanup(tenantA)
	userB, tenantB := register("notify.usage.b")
	defer cleanup(tenantB)

	seedWallet := func(tenantID string) (deviceID, conversationID string) {
		if err := pool.QueryRow(ctx, `
			INSERT INTO devices (tenant_id, name) VALUES ($1::uuid, 'Perangkat Uji')
			RETURNING id::text`, tenantID).Scan(&deviceID); err != nil {
			t.Fatalf("insert device %s: %v", tenantID, err)
		}
		var contactID string
		if err := pool.QueryRow(ctx, `
			INSERT INTO contacts (tenant_id, device_id, jid)
			VALUES ($1::uuid, $2::uuid, $3)
			RETURNING id::text`, tenantID, deviceID, tenantID+"@s.whatsapp.net").Scan(&contactID); err != nil {
			t.Fatalf("insert contact %s: %v", tenantID, err)
		}
		if err := pool.QueryRow(ctx, `
			INSERT INTO conversations (tenant_id, device_id, contact_id)
			VALUES ($1::uuid, $2::uuid, $3::uuid)
			RETURNING id::text`, tenantID, deviceID, contactID).Scan(&conversationID); err != nil {
			t.Fatalf("insert conversation %s: %v", tenantID, err)
		}
		return deviceID, conversationID
	}
	deviceA, convA := seedWallet(tenantA)
	deviceB, convB := seedWallet(tenantB)

	insertMessages := func(tenantID, deviceID, convID, status string, at time.Time, n int) {
		if _, err := pool.Exec(ctx, `
			INSERT INTO messages (tenant_id, device_id, conversation_id, direction, type, status, created_at, sent_at)
			SELECT $1::uuid, $2::uuid, $3::uuid, 'outbound', 'text', $4, $5,
				CASE WHEN $4 IN ('sent', 'delivered', 'read') THEN $5 END
			FROM generate_series(1, $6)`, tenantID, deviceID, convID, status, at.UTC(), n); err != nil {
			t.Fatalf("insert messages %s %s: %v", tenantID, status, err)
		}
	}

	loc, err := time.LoadLocation("Asia/Makassar")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().In(loc)
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
	nextMonth := monthStart.AddDate(0, 1, 0)
	prevMonthLastDay := monthStart.AddDate(0, 0, -1)
	day := now.Format("2006-01-02")

	// Hanya pesan berhasil bulan berjalan yang dihitung: 60 sent + 30 delivered + 10 read.
	insertMessages(tenantA, deviceA, convA, "sent", now, 60)
	insertMessages(tenantA, deviceA, convA, "delivered", now, 30)
	insertMessages(tenantA, deviceA, convA, "read", now, 10)
	insertMessages(tenantA, deviceA, convA, "failed", now, 25)
	insertMessages(tenantA, deviceA, convA, "queued", now, 7)
	insertMessages(tenantA, deviceA, convA, "sent", prevMonthLastDay.Add(12*time.Hour), 5)
	insertMessages(tenantA, deviceA, convA, "sent", nextMonth.Add(time.Hour), 3)
	insertMessages(tenantB, deviceB, convB, "sent", now, 42)

	// Decoy: counter enqueue hari ini tidak boleh memengaruhi biaya (basisnya pesan berhasil).
	if _, err := pool.Exec(ctx, `
		INSERT INTO usage_counters (tenant_id, date, outbound_count, inbound_count)
		VALUES ($1::uuid, $2::date, 555, 0)`, tenantA, day); err != nil {
		t.Fatalf("insert usage_counters decoy: %v", err)
	}

	svc := dashboard.New(pool)
	tenant := auth.Tenant{ID: tenantA, Timezone: "Asia/Makassar"}
	usage, err := svc.Usage(ctx, userA, tenant)
	if err != nil {
		t.Fatalf("usage A: %v", err)
	}
	if usage.OutboundMonthCount != 100 {
		t.Fatalf("A outbound_month_count=%d want 100", usage.OutboundMonthCount)
	}
	if usage.CostCurrentMonthIDR != 50000 {
		t.Fatalf("A cost_current_month_idr=%d want 50000", usage.CostCurrentMonthIDR)
	}
	if usage.PricePerMessageIDR != 500 {
		t.Fatalf("A price_per_message_idr=%d want 500", usage.PricePerMessageIDR)
	}
	if usage.MonthStart != monthStart.Format("2006-01-02") {
		t.Fatalf("A month_start=%s want %s", usage.MonthStart, monthStart.Format("2006-01-02"))
	}
	if usage.Date != day || usage.Timezone != "Asia/Makassar" {
		t.Fatalf("A date/timezone=%s/%s want %s/Asia/Makassar", usage.Date, usage.Timezone, day)
	}
	if usage.OutboundCount != 555 {
		t.Fatalf("A outbound_count harian=%d want 555 (counter enqueue tetap untuk harian)", usage.OutboundCount)
	}

	usageB, err := svc.Usage(ctx, userB, auth.Tenant{ID: tenantB, Timezone: "Asia/Makassar"})
	if err != nil {
		t.Fatalf("usage B: %v", err)
	}
	if usageB.OutboundMonthCount != 42 || usageB.CostCurrentMonthIDR != 21000 {
		t.Fatalf("B outbound_month_count=%d cost=%d want 42/21000", usageB.OutboundMonthCount, usageB.CostCurrentMonthIDR)
	}
}
