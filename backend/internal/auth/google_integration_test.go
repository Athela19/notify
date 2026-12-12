package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/auth/mailer"
)

type googleTestMailer struct {
	mu    sync.Mutex
	codes map[string]string
}

func (m *googleTestMailer) SendOTP(_ context.Context, to, code string, _ mailer.Kind, _ time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.codes == nil {
		m.codes = map[string]string{}
	}
	m.codes[to] = code
	return nil
}

func (m *googleTestMailer) code(to string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.codes[to]
}

// fakeGoogle menjalankan server palsu untuk endpoint token dan userinfo
// OAuth Google, dengan profil yang bisa diatur per subtest.
type fakeGoogle struct {
	srv     *httptest.Server
	mu      sync.Mutex
	profile googleProfile
}

func newFakeGoogle(t *testing.T, profile googleProfile) *fakeGoogle {
	t.Helper()
	f := &fakeGoogle{profile: profile}
	mux := http.NewServeMux()
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil || r.Form.Get("grant_type") != "authorization_code" || r.Form.Get("code") == "" {
			http.Error(w, "bad token request", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "token-palsu", "token_type": "Bearer"})
	})
	mux.HandleFunc("/userinfo", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer token-palsu" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		f.mu.Lock()
		p := f.profile
		f.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(p)
	})
	f.srv = httptest.NewServer(mux)
	t.Cleanup(f.srv.Close)

	oldToken, oldUser := googleTokenURL, googleUserURL
	googleTokenURL = f.srv.URL + "/token"
	googleUserURL = f.srv.URL + "/userinfo"
	t.Cleanup(func() { googleTokenURL, googleUserURL = oldToken, oldUser })
	return f
}

// TestLoginWithGoogleIntegration adalah integration test DB-gated untuk
// LoginWithGoogle: pembuatan akun baru, klaim akun unverified (jalur
// sensitif yang merotasi password dan mencabut sesi), penolakan email
// belum terverifikasi Google, akun suspended, dan bootstrap super_admin.
func TestLoginWithGoogleIntegration(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL tidak diisi")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Second)
	t.Cleanup(cancel)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := pool.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	mail := &googleTestMailer{}

	var seq int
	nextMeta := func() Meta {
		seq++
		return Meta{IP: fmt.Sprintf("198.51.100.%d", 150+seq), UserAgent: "google-integration"}
	}

	newSvc := func(superAdmins ...string) *Service {
		svc, err := New(pool, mail, Options{
			Pepper:           "test-pepper",
			OTPTTL:           10 * time.Minute,
			OTPMaxAttempts:   5,
			AccessTTL:        15 * time.Minute,
			RefreshTTL:       time.Hour,
			SuperAdminEmails: superAdmins,
			Google: GoogleConfig{
				ClientID:     "client-uji",
				ClientSecret: "secret-uji",
				RedirectURL:  "http://localhost:5173/api/v1/auth/google/callback",
			},
		}, log)
		if err != nil {
			t.Fatal(err)
		}
		return svc
	}

	cleanupTenantFor := func(tenantID string) {
		t.Cleanup(func() {
			cctx, ccancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer ccancel()
			stmts := []string{
				`DELETE FROM audit_logs WHERE tenant_id = $1::uuid`,
				`DELETE FROM auth_tokens WHERE user_id IN (SELECT id FROM users WHERE tenant_id = $1::uuid)`,
				`DELETE FROM auth_sessions WHERE user_id IN (SELECT id FROM users WHERE tenant_id = $1::uuid)`,
				`DELETE FROM users WHERE tenant_id = $1::uuid`,
				`DELETE FROM tenants WHERE id = $1::uuid`,
			}
			for _, stmt := range stmts {
				if _, err := pool.Exec(cctx, stmt, tenantID); err != nil {
					t.Errorf("cleanup %q: %v", stmt, err)
				}
			}
		})
	}

	auditCount := func(tenantID, action string) int {
		t.Helper()
		var n int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_logs WHERE tenant_id = $1::uuid AND action = $2`, tenantID, action).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	t.Run("pengguna_baru_terverifikasi", func(t *testing.T) {
		newFakeGoogle(t, googleProfile{Email: fmt.Sprintf("gbaru.%d@example.com", time.Now().UnixNano()), EmailVerified: true, Name: "G Baru"})
		svc := newSvc()
		res, err := svc.LoginWithGoogle(ctx, "kode-valid", nextMeta())
		if err != nil {
			t.Fatalf("LoginWithGoogle: %v", err)
		}
		cleanupTenantFor(res.Tenant.ID)
		if res.User.EmailVerifiedAt == nil || res.User.Status != "active" {
			t.Fatalf("user=%+v", res.User)
		}
		if _, _, _, err := svc.Authenticate(ctx, res.Tokens.Access, nextMeta()); err != nil {
			t.Fatalf("token hasil google tidak bisa authenticate: %v", err)
		}
		if n := auditCount(res.Tenant.ID, "auth.google_register"); n != 1 {
			t.Fatalf("audit google_register=%d", n)
		}
	})

	t.Run("klaim_akun_unverified", func(t *testing.T) {
		email := fmt.Sprintf("gclaim.%d@example.com", time.Now().UnixNano())
		newFakeGoogle(t, googleProfile{Email: email, EmailVerified: true, Name: "Pemilik Asli"})
		svc := newSvc()

		// Akun dibuat lewat register biasa dan TIDAK diverifikasi.
		reg, err := svc.Register(ctx, RegisterInput{Name: "Pemilik Asli", Email: email, Password: "PasswordLama2026"}, nextMeta())
		if err != nil {
			t.Fatal(err)
		}
		cleanupTenantFor(reg.TenantID)
		if reg.EmailVerifiedAt != nil {
			t.Fatalf("prasyarat gagal: user sudah terverifikasi %+v", reg)
		}

		res, err := svc.LoginWithGoogle(ctx, "kode-valid", nextMeta())
		if err != nil {
			t.Fatalf("claim via Google: %v", err)
		}
		if res.User.ID != reg.ID || res.User.TenantID != reg.TenantID {
			t.Fatalf("claim membuat akun lain: got %s/%s want %s/%s", res.User.ID, res.User.TenantID, reg.ID, reg.TenantID)
		}
		if res.User.EmailVerifiedAt == nil {
			t.Fatal("akun hasil claim belum terverifikasi")
		}
		// Password lama tidak lagi berlaku (telah dirotasi acak).
		if _, err := svc.Login(ctx, LoginInput{Email: email, Password: "PasswordLama2026"}, nextMeta()); !errors.Is(err, ErrInvalidCredentials) {
			t.Fatalf("login password lama setelah claim err=%v, want ErrInvalidCredentials", err)
		}
		if n := auditCount(reg.TenantID, "auth.google_claim"); n != 1 {
			t.Fatalf("audit google_claim=%d", n)
		}
		// Login Google kedua masuk ke akun yang sama (bukan claim ulang).
		res2, err := svc.LoginWithGoogle(ctx, "kode-valid", nextMeta())
		if err != nil || res2.User.ID != reg.ID {
			t.Fatalf("login google kedua: err=%v user=%+v", err, res2.User)
		}
		if n := auditCount(reg.TenantID, "auth.google_claim"); n != 1 {
			t.Fatalf("google_claim tercatat ulang=%d", n)
		}
	})

	t.Run("email_google_belum_terverifikasi_ditolak", func(t *testing.T) {
		email := fmt.Sprintf("gbelum.%d@example.com", time.Now().UnixNano())
		newFakeGoogle(t, googleProfile{Email: email, EmailVerified: false, Name: "Belum"})
		svc := newSvc()
		if _, err := svc.LoginWithGoogle(ctx, "kode-valid", nextMeta()); !errors.Is(err, ErrSSOEmail) {
			t.Fatalf("err=%v, want ErrSSOEmail", err)
		}
		var n int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM users WHERE lower(email) = lower($1)`, email).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatalf("user tak terverifikasi ikut tercipta=%d", n)
		}
	})

	t.Run("akun_suspended_ditolak", func(t *testing.T) {
		email := fmt.Sprintf("gsuspend.%d@example.com", time.Now().UnixNano())
		newFakeGoogle(t, googleProfile{Email: email, EmailVerified: true, Name: "Tersuspensi"})
		svc := newSvc()
		reg, err := svc.Register(ctx, RegisterInput{Name: "Tersuspensi", Email: email, Password: "PasswordLama2026"}, nextMeta())
		if err != nil {
			t.Fatal(err)
		}
		cleanupTenantFor(reg.TenantID)
		if _, err := svc.VerifyEmail(ctx, VerifyInput{Email: email, Code: mail.code(email)}, nextMeta()); err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, `UPDATE users SET status = 'suspended' WHERE id = $1::uuid`, reg.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := svc.LoginWithGoogle(ctx, "kode-valid", nextMeta()); !errors.Is(err, ErrAccountSuspended) {
			t.Fatalf("err=%v, want ErrAccountSuspended", err)
		}
	})

	t.Run("bootstrap_super_admin_via_google", func(t *testing.T) {
		email := fmt.Sprintf("gadmin.%d@example.com", time.Now().UnixNano())
		newFakeGoogle(t, googleProfile{Email: email, EmailVerified: true, Name: "Admin Google"})
		svc := newSvc(email)
		res, err := svc.LoginWithGoogle(ctx, "kode-valid", nextMeta())
		if err != nil {
			t.Fatal(err)
		}
		cleanupTenantFor(res.Tenant.ID)
		if res.User.Role != "super_admin" {
			t.Fatalf("role=%q, want super_admin", res.User.Role)
		}
		if n := auditCount(res.Tenant.ID, "admin.role_granted"); n != 1 {
			t.Fatalf("audit role_granted=%d", n)
		}
	})
}
