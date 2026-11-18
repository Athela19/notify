package tests

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/auth"
	"notifwa/internal/auth/mailer"
)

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

	mail := newCaptureMailer()
	svc, err := auth.New(pool, mail, auth.Options{
		Pepper:         "test-pepper",
		OTPTTL:         10 * time.Minute,
		OTPMaxAttempts: 5,
		AccessTTL:      15 * time.Minute,
		RefreshTTL:     time.Hour,
	}, discardLogger())
	if err != nil {
		t.Fatal(err)
	}

	email := fmt.Sprintf("notify.test.%d@example.com", time.Now().UnixNano())
	password := "Sinyal2026ku"
	meta := auth.Meta{IP: "198.51.100.10", UserAgent: "integration-test"}

	user, err := svc.Register(ctx, auth.RegisterInput{Name: "Uji Coba", Email: email, Password: password}, meta)
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	defer cleanupTenant(pool, user.TenantID)

	if user.Status != "unverified" {
		t.Fatalf("status awal=%s", user.Status)
	}

	code, kind := mail.code(email), mail.kind(email)
	if len(code) != 6 || kind != mailer.KindVerifyEmail {
		t.Fatalf("otp register tidak valid: code=%q kind=%s", code, kind)
	}

	if _, err := svc.VerifyEmail(ctx, auth.VerifyInput{Email: email, Code: "000000"}, meta); !errors.Is(err, auth.ErrInvalidOTP) {
		t.Fatalf("otp salah err=%v", err)
	}

	verified, err := svc.VerifyEmail(ctx, auth.VerifyInput{Email: email, Code: code}, meta)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if verified.User.Status != "active" || verified.User.EmailVerifiedAt == nil {
		t.Fatalf("user belum aktif: %+v", verified.User)
	}

	if _, err := svc.Login(ctx, auth.LoginInput{Email: email, Password: "salah-password"}, meta); !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Fatalf("login salah err=%v", err)
	}

	login, err := svc.Login(ctx, auth.LoginInput{Email: email, Password: password}, meta)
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

	if _, err := svc.Refresh(ctx, login.Tokens.Refresh, meta); !errors.Is(err, auth.ErrUnauthorized) {
		t.Fatalf("refesh reuse err=%v", err)
	}
	if _, _, _, err := svc.Authenticate(ctx, rotated.Tokens.Access, meta); !errors.Is(err, auth.ErrUnauthorized) {
		t.Fatalf("family reuse tidak dicabut: %v", err)
	}

	login, err = svc.Login(ctx, auth.LoginInput{Email: email, Password: password}, meta)
	if err != nil {
		t.Fatalf("login ulang: %v", err)
	}

	session, _, _, err := svc.Authenticate(ctx, login.Tokens.Access, meta)
	if err != nil {
		t.Fatalf("authenticate: %v", err)
	}

	updated, _, err := svc.UpdateProfile(ctx, session, auth.UpdateInput{Name: "Nama Baru"}, meta)
	if err != nil {
		t.Fatalf("update nama: %v", err)
	}
	if updated.Name != "Nama Baru" {
		t.Fatalf("nama=%s", updated.Name)
	}

	newEmail := fmt.Sprintf("notify.test.%d.baru@example.com", time.Now().UnixNano())
	_, pending, err := svc.UpdateProfile(ctx, session, auth.UpdateInput{CurrentPassword: password, NewEmail: newEmail}, meta)
	if err != nil {
		t.Fatalf("ubah email: %v", err)
	}
	if !pending {
		t.Fatal("perubahan email tidak menunggu verifikasi")
	}

	changeCode, changeKind := mail.code(newEmail), mail.kind(newEmail)
	if changeKind != mailer.KindChangeEmail {
		t.Fatalf("kind=%s", changeKind)
	}

	changed, err := svc.VerifyEmail(ctx, auth.VerifyInput{Email: newEmail, Code: changeCode}, meta)
	if err != nil {
		t.Fatalf("verify email baru: %v", err)
	}
	if changed.User.Email != newEmail || changed.User.PendingEmail != "" {
		t.Fatalf("email belum berubah: %+v", changed.User)
	}

	if err := svc.ForgotPassword(ctx, newEmail, meta); err != nil {
		t.Fatalf("forgot: %v", err)
	}
	resetCode, resetKind := mail.code(newEmail), mail.kind(newEmail)
	if resetKind != mailer.KindResetPassword {
		t.Fatalf("kind=%s", resetKind)
	}

	newPassword := "PasswordBaru2026"
	if err := svc.ResetPassword(ctx, auth.ResetInput{Email: newEmail, Code: resetCode, NewPassword: newPassword}, meta); err != nil {
		t.Fatalf("reset: %v", err)
	}

	if _, err := svc.Login(ctx, auth.LoginInput{Email: newEmail, Password: password}, meta); !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Fatalf("login password lama err=%v", err)
	}

	last, err := svc.Login(ctx, auth.LoginInput{Email: newEmail, Password: newPassword}, meta)
	if err != nil {
		t.Fatalf("login password baru: %v", err)
	}

	if err := svc.Logout(ctx, last.Tokens.Access, last.Tokens.Refresh, meta); err != nil {
		t.Fatalf("logout: %v", err)
	}
	if _, _, _, err := svc.Authenticate(ctx, last.Tokens.Access, meta); !errors.Is(err, auth.ErrUnauthorized) {
		t.Fatalf("sesi masih aktif setelah logout: %v", err)
	}
}
