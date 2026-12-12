package tests

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/auth"
	"notifwa/internal/tenant"
)

func TestTenantAndSessionIntegration(t *testing.T) {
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
	tenantSvc := tenant.New(pool, discardLogger())
	meta := auth.Meta{IP: "198.51.100.20", UserAgent: "tenant-integration-test", RequestID: "req-tenant-test"}

	password := "Sinyal2026ku"
	email := fmt.Sprintf("notify.tenant.%d@example.com", time.Now().UnixNano())
	user, err := authSvc.Register(ctx, auth.RegisterInput{Name: "Tenant Uji", Email: email, Password: password}, meta)
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	defer cleanupTenant(pool, user.TenantID)

	verified, err := authSvc.VerifyEmail(ctx, auth.VerifyInput{Email: email, Code: mail.code(email)}, meta)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}

	if err := authSvc.Logout(ctx, verified.Tokens.Access, verified.Tokens.Refresh, meta); err != nil {
		t.Fatalf("logout verify session: %v", err)
	}
	login, err := authSvc.Login(ctx, auth.LoginInput{Email: email, Password: password}, meta)
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	session, currentUser, _, err := authSvc.Authenticate(ctx, login.Tokens.Access, meta)
	if err != nil {
		t.Fatalf("authenticate: %v", err)
	}

	otherEmail := fmt.Sprintf("notify.tenant.other.%d@example.com", time.Now().UnixNano())
	otherUser, err := authSvc.Register(ctx, auth.RegisterInput{Name: "Tenant Lain", Email: otherEmail, Password: password}, meta)
	if err != nil {
		t.Fatalf("register other: %v", err)
	}
	defer cleanupTenant(pool, otherUser.TenantID)
	otherBefore, err := tenantSvc.Get(ctx, otherUser.TenantID)
	if err != nil {
		t.Fatalf("get other tenant: %v", err)
	}

	name := "Toko Sumber Rejeki"
	timezone := "Asia/Makassar"
	country := "62"
	updated, err := tenantSvc.Update(ctx, currentUser, user.TenantID, tenant.UpdateInput{
		Name:               &name,
		Timezone:           &timezone,
		DefaultCountryCode: &country,
	}, tenant.Meta{IP: meta.IP, RequestID: meta.RequestID})
	if err != nil {
		t.Fatalf("update tenant: %v", err)
	}
	if updated.Name != name || updated.Timezone != timezone || updated.DefaultCountryCode != country {
		t.Fatalf("updated tenant=%+v", updated)
	}

	otherAfter, err := tenantSvc.Get(ctx, otherUser.TenantID)
	if err != nil {
		t.Fatalf("get other tenant after update: %v", err)
	}
	if otherAfter.Name != otherBefore.Name || otherAfter.Timezone != otherBefore.Timezone {
		t.Fatalf("other tenant changed: before=%+v after=%+v", otherBefore, otherAfter)
	}

	if _, err := tenantSvc.Update(ctx, currentUser, user.TenantID, tenant.UpdateInput{
		Name: &name,
	}, tenant.Meta{IP: meta.IP, RequestID: meta.RequestID}); err == nil {
		t.Fatal("expected validation error when nothing changes")
	}

	var auditCount int
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FROM audit_logs
		WHERE tenant_id = $1::uuid AND action = 'tenant.update' AND request_id = $2`,
		user.TenantID, meta.RequestID).Scan(&auditCount); err != nil {
		t.Fatalf("audit query: %v", err)
	}
	if auditCount != 1 {
		t.Fatalf("tenant.update audit count=%d", auditCount)
	}

	sessions, err := authSvc.ListSessions(ctx, currentUser.ID, session.ID)
	if err != nil {
		t.Fatalf("list sessions: %v", err)
	}
	if len(sessions) != 1 || !sessions[0].Current || sessions[0].UserAgent != meta.UserAgent {
		t.Fatalf("sessions=%+v", sessions)
	}

	if err := authSvc.RevokeSession(ctx, currentUser.ID, user.TenantID, session.ID, meta); err != nil {
		t.Fatalf("revoke session: %v", err)
	}
	if _, _, _, err := authSvc.Authenticate(ctx, login.Tokens.Access, meta); !errors.Is(err, auth.ErrUnauthorized) {
		t.Fatalf("revoked access still valid: %v", err)
	}
	if _, err := authSvc.Refresh(ctx, login.Tokens.Refresh, meta); !errors.Is(err, auth.ErrUnauthorized) {
		t.Fatalf("revoked refresh still valid: %v", err)
	}
	sessions, err = authSvc.ListSessions(ctx, currentUser.ID, session.ID)
	if err != nil {
		t.Fatalf("list sessions after revoke: %v", err)
	}
	if len(sessions) != 0 {
		t.Fatalf("revoked session still listed: %+v", sessions)
	}

	if err := pool.QueryRow(ctx, `
		SELECT count(*) FROM audit_logs
		WHERE tenant_id = $1::uuid AND action = 'auth.session_revoke' AND resource_id = $2::uuid`,
		user.TenantID, session.ID).Scan(&auditCount); err != nil {
		t.Fatalf("session audit query: %v", err)
	}
	if auditCount != 1 {
		t.Fatalf("auth.session_revoke audit count=%d", auditCount)
	}
}
