package device

import (
	"context"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/auth"
	"notifwa/internal/auth/mailer"
)

type cancelTestMailer struct {
	codes map[string]string
}

func (m *cancelTestMailer) SendOTP(_ context.Context, to, code string, _ mailer.Kind, _ time.Duration) error {
	if m.codes == nil {
		m.codes = map[string]string{}
	}
	m.codes[to] = code
	return nil
}

func TestCancelPendingForDeviceOnDelete(t *testing.T) {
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

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	mail := &cancelTestMailer{}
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

	authMeta := auth.Meta{IP: "127.0.0.1", UserAgent: "cancel-delete-test"}
	email := "cancel.delete." + time.Now().Format("150405.000000000") + "@example.com"
	user, err := authSvc.Register(ctx, auth.RegisterInput{
		Name: "Cancel Delete", Email: email, Password: "Sinyal2026ku",
	}, authMeta)
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	tenantID := user.TenantID
	defer func() {
		_, _ = pool.Exec(ctx, `
			DELETE FROM broadcast_recipients WHERE tenant_id = $1::uuid;
			DELETE FROM broadcasts WHERE tenant_id = $1::uuid;
			DELETE FROM jobs WHERE tenant_id = $1::uuid;
			DELETE FROM message_status_events WHERE message_id IN (SELECT id FROM messages WHERE tenant_id = $1::uuid);
			DELETE FROM messages WHERE tenant_id = $1::uuid;
			DELETE FROM conversations WHERE tenant_id = $1::uuid;
			DELETE FROM contacts WHERE tenant_id = $1::uuid;
			DELETE FROM devices WHERE tenant_id = $1::uuid;
			DELETE FROM audit_logs WHERE tenant_id = $1::uuid;
			DELETE FROM auth_tokens WHERE user_id IN (SELECT id FROM users WHERE tenant_id = $1::uuid);
			DELETE FROM auth_sessions WHERE user_id IN (SELECT id FROM users WHERE tenant_id = $1::uuid);
			DELETE FROM users WHERE tenant_id = $1::uuid;
			DELETE FROM tenants WHERE id = $1::uuid`, tenantID)
	}()

	verified, err := authSvc.VerifyEmail(ctx, auth.VerifyInput{Email: email, Code: mail.codes[email]}, authMeta)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}

	svc := New(pool, log)
	devMeta := Meta{IP: "127.0.0.1", RequestID: "cancel-delete-test"}
	d, err := svc.Create(ctx, verified.User, verified.Tenant, CreateInput{Name: "Dev Cancel"}, devMeta)
	if err != nil {
		t.Fatalf("create device: %v", err)
	}

	var contactID, convID, msgID string
	err = pool.QueryRow(ctx, `
		INSERT INTO contacts (tenant_id, device_id, jid, phone_number)
		VALUES ($1::uuid, $2::uuid, '6281200000001@s.whatsapp.net', '+6281200000001')
		RETURNING id::text`, tenantID, d.ID).Scan(&contactID)
	if err != nil {
		t.Fatalf("contact: %v", err)
	}
	err = pool.QueryRow(ctx, `
		INSERT INTO conversations (tenant_id, device_id, contact_id)
		VALUES ($1::uuid, $2::uuid, $3::uuid)
		RETURNING id::text`, tenantID, d.ID, contactID).Scan(&convID)
	if err != nil {
		t.Fatalf("conversation: %v", err)
	}
	err = pool.QueryRow(ctx, `
		INSERT INTO messages (tenant_id, device_id, conversation_id, direction, type, content, status, source)
		VALUES ($1::uuid, $2::uuid, $3::uuid, 'outbound', 'text', '{"text":"x"}'::jsonb, 'queued', 'platform')
		RETURNING id::text`, tenantID, d.ID, convID).Scan(&msgID)
	if err != nil {
		t.Fatalf("message: %v", err)
	}
	_, err = pool.Exec(ctx, `
		INSERT INTO jobs (tenant_id, type, payload, status)
		VALUES ($1::uuid, 'send_message',
			jsonb_build_object('message_id', $2::text, 'device_id', $3::text, 'to', '+6281200000001', 'text', 'x'),
			'queued')`, tenantID, msgID, d.ID)
	if err != nil {
		t.Fatalf("job: %v", err)
	}

	var broadcastID string
	err = pool.QueryRow(ctx, `
		INSERT INTO broadcasts (tenant_id, device_id, name, type, content, status, total, queued)
		VALUES ($1::uuid, $2::uuid, 'BC', 'text', '{"text":"hi"}'::jsonb, 'queued', 1, 1)
		RETURNING id::text`, tenantID, d.ID).Scan(&broadcastID)
	if err != nil {
		t.Fatalf("broadcast: %v", err)
	}
	_, err = pool.Exec(ctx, `
		INSERT INTO broadcast_recipients (broadcast_id, tenant_id, phone_number, status)
		VALUES ($1::uuid, $2::uuid, '+6281200000001', 'queued')`, broadcastID, tenantID)
	if err != nil {
		t.Fatalf("recipient: %v", err)
	}

	if err := svc.Delete(ctx, verified.User, verified.Tenant, d.ID, devMeta); err != nil {
		t.Fatalf("delete: %v", err)
	}

	var jobStatus, msgStatus, bcStatus, recipStatus string
	if err := pool.QueryRow(ctx, `
		SELECT status FROM jobs WHERE tenant_id = $1::uuid AND payload->>'device_id' = $2`,
		tenantID, d.ID).Scan(&jobStatus); err != nil {
		t.Fatalf("job status: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT status FROM messages WHERE id = $1::uuid`, msgID).Scan(&msgStatus); err != nil {
		t.Fatalf("msg status: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT status FROM broadcasts WHERE id = $1::uuid`, broadcastID).Scan(&bcStatus); err != nil {
		t.Fatalf("bc status: %v", err)
	}
	if err := pool.QueryRow(ctx, `
		SELECT status FROM broadcast_recipients WHERE broadcast_id = $1::uuid`, broadcastID).Scan(&recipStatus); err != nil {
		t.Fatalf("recip status: %v", err)
	}

	if jobStatus != "cancelled" {
		t.Fatalf("job status=%s want cancelled", jobStatus)
	}
	if msgStatus != "cancelled" {
		t.Fatalf("msg status=%s want cancelled", msgStatus)
	}
	if bcStatus != "cancelled" {
		t.Fatalf("broadcast status=%s want cancelled", bcStatus)
	}
	if recipStatus != "skipped" {
		t.Fatalf("recipient status=%s want skipped", recipStatus)
	}
}
