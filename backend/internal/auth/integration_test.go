package auth

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/auth/mailer"
)

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

type captureMailer struct {
	mu    sync.Mutex
	codes map[string]string
	kinds map[string]mailer.Kind
}

func (m *captureMailer) SendOTP(_ context.Context, to, code string, kind mailer.Kind, _ time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.codes[to] = code
	m.kinds[to] = kind
	return nil
}

func (m *captureMailer) last(to string) (string, mailer.Kind) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.codes[to], m.kinds[to]
}

func TestAuthFlowIntegration(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL tidak diisi")
	}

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

	mail := &captureMailer{codes: map[string]string{}, kinds: map[string]mailer.Kind{}}
	svc, err := New(pool, mail, Options{
		Pepper:         "test-pepper",
		OTPTTL:         10 * time.Minute,
		OTPMaxAttempts: 5,
		AccessTTL:      15 * time.Minute,
		RefreshTTL:     time.Hour,
	}, testLogger())
	if err != nil {
		t.Fatal(err)
	}

	email := fmt.Sprintf("wanot.test.%d@example.com", time.Now().UnixNano())
	password := "Sinyal2026ku"
	meta := Meta{IP: "198.51.100.10", UserAgent: "integration-test"}

	user, err := svc.Register(ctx, RegisterInput{Name: "Uji Coba", Email: email, Password: password}, meta)
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	defer cleanupUser(pool, user.TenantID, user.ID)

	if user.Status != "unverified" {
		t.Fatalf("status awal=%s", user.Status)
	}

	code, kind := mail.last(email)
	if len(code) != 6 || kind != mailer.KindVerifyEmail {
		t.Fatalf("otp register tidak valid: code=%q kind=%s", code, kind)
	}

	if _, err := svc.VerifyEmail(ctx, VerifyInput{Email: email, Code: "000000"}, meta); !errors.Is(err, ErrInvalidOTP) {
		t.Fatalf("otp salah err=%v", err)
	}

	verified, err := svc.VerifyEmail(ctx, VerifyInput{Email: email, Code: code}, meta)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if verified.User.Status != "active" || verified.User.EmailVerifiedAt == nil {
		t.Fatalf("user belum aktif: %+v", verified.User)
	}

	if _, err := svc.Login(ctx, LoginInput{Email: email, Password: "salah-password"}, meta); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("login salah err=%v", err)
	}

	login, err := svc.Login(ctx, LoginInput{Email: email, Password: password}, meta)
	if err != nil {
		t.Fatalf("login: %v", err)
	}

	rotated, err := svc.Refresh(ctx, login.Tokens.Refresh, meta)
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if rotated.Tokens.Access == login.Tokens.Access || rotated.Tokens.Refresh == login.Tokens.Refresh {
		t.Fatal("token tidak berotasi")
	}

	if _, err := svc.Refresh(ctx, login.Tokens.Refresh, meta); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("refesh reuse err=%v", err)
	}
	if _, _, _, err := svc.Authenticate(ctx, rotated.Tokens.Access, meta); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("family reuse tidak dicabut: %v", err)
	}

	login, err = svc.Login(ctx, LoginInput{Email: email, Password: password}, meta)
	if err != nil {
		t.Fatalf("login ulang: %v", err)
	}

	session, _, _, err := svc.Authenticate(ctx, login.Tokens.Access, meta)
	if err != nil {
		t.Fatalf("authenticate: %v", err)
	}

	updated, _, err := svc.UpdateProfile(ctx, session, UpdateInput{Name: "Nama Baru"}, meta)
	if err != nil {
		t.Fatalf("update nama: %v", err)
	}
	if updated.Name != "Nama Baru" {
		t.Fatalf("nama=%s", updated.Name)
	}

	newEmail := fmt.Sprintf("wanot.test.%d.baru@example.com", time.Now().UnixNano())
	_, pending, err := svc.UpdateProfile(ctx, session, UpdateInput{CurrentPassword: password, NewEmail: newEmail}, meta)
	if err != nil {
		t.Fatalf("ubah email: %v", err)
	}
	if !pending {
		t.Fatal("perubahan email tidak menunggu verifikasi")
	}

	changeCode, changeKind := mail.last(newEmail)
	if changeKind != mailer.KindChangeEmail {
		t.Fatalf("kind=%s", changeKind)
	}

	changed, err := svc.VerifyEmail(ctx, VerifyInput{Email: newEmail, Code: changeCode}, meta)
	if err != nil {
		t.Fatalf("verify email baru: %v", err)
	}
	if changed.User.Email != newEmail || changed.User.PendingEmail != "" {
		t.Fatalf("email belum berubah: %+v", changed.User)
	}

	if err := svc.ForgotPassword(ctx, newEmail, meta); err != nil {
		t.Fatalf("forgot: %v", err)
	}
	resetCode, resetKind := mail.last(newEmail)
	if resetKind != mailer.KindResetPassword {
		t.Fatalf("kind=%s", resetKind)
	}

	newPassword := "PasswordBaru2026"
	if err := svc.ResetPassword(ctx, ResetInput{Email: newEmail, Code: resetCode, NewPassword: newPassword}, meta); err != nil {
		t.Fatalf("reset: %v", err)
	}

	if _, err := svc.Login(ctx, LoginInput{Email: newEmail, Password: password}, meta); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("login password lama err=%v", err)
	}

	last, err := svc.Login(ctx, LoginInput{Email: newEmail, Password: newPassword}, meta)
	if err != nil {
		t.Fatalf("login password baru: %v", err)
	}

	if err := svc.Logout(ctx, last.Tokens.Access, last.Tokens.Refresh, meta); err != nil {
		t.Fatalf("logout: %v", err)
	}
	if _, _, _, err := svc.Authenticate(ctx, last.Tokens.Access, meta); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("sesi masih aktif setelah logout: %v", err)
	}
}

func cleanupUser(pool *pgxpool.Pool, tenantID, userID string) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	_, _ = pool.Exec(ctx, "DELETE FROM audit_logs WHERE tenant_id = $1::uuid", tenantID)
	_, _ = pool.Exec(ctx, "DELETE FROM auth_sessions WHERE user_id = $1::uuid", userID)
	_, _ = pool.Exec(ctx, "DELETE FROM auth_tokens WHERE user_id = $1::uuid", userID)
	_, _ = pool.Exec(ctx, "DELETE FROM users WHERE id = $1::uuid", userID)
	_, _ = pool.Exec(ctx, "DELETE FROM tenants WHERE id = $1::uuid", tenantID)
}
