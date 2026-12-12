package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/admin"
	"notifwa/internal/auth"
	"notifwa/internal/limits"
)

func TestAdminConsoleIntegration(t *testing.T) {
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
	adminEmail := fmt.Sprintf("notify.admin.%d@example.com", time.Now().UnixNano())
	authSvc, err := auth.New(pool, mail, auth.Options{
		Pepper:           "test-pepper",
		OTPTTL:           10 * time.Minute,
		OTPMaxAttempts:   5,
		AccessTTL:        15 * time.Minute,
		RefreshTTL:       time.Hour,
		SuperAdminEmails: []string{adminEmail},
	}, log)
	if err != nil {
		t.Fatal(err)
	}
	origins := []string{"http://localhost:5173"}
	guard := auth.NewGuard(authSvc, log, origins)
	adminHandler := admin.NewHTTP(admin.New(pool, log), guard, log)

	limitsSvc := limits.New(pool, log)
	limitsHandler := limits.NewHTTP(limitsSvc, pool, log, func(r *http.Request) (string, string, string, bool) {
		user, okUser := auth.UserFrom(r.Context())
		tenant, okTenant := auth.TenantFrom(r.Context())
		if !okUser || !okTenant {
			return "", "", "", false
		}
		return tenant.ID, user.ID, user.Role, true
	}, guard.Session, guard.CSRF)

	meta := auth.Meta{IP: "198.51.100.60", UserAgent: "admin-integration-test", RequestID: "req-admin-test"}
	password := "Sinyal2026ku"
	regularEmail := fmt.Sprintf("notify.admin.regular.%d@example.com", time.Now().UnixNano())

	adminUser, err := authSvc.Register(ctx, auth.RegisterInput{Name: "Admin Uji", Email: adminEmail, Password: password}, meta)
	if err != nil {
		t.Fatalf("register admin: %v", err)
	}
	defer cleanupTenant(pool, adminUser.TenantID)
	regularUser, err := authSvc.Register(ctx, auth.RegisterInput{Name: "Regular Uji", Email: regularEmail, Password: password}, meta)
	if err != nil {
		t.Fatalf("register regular: %v", err)
	}
	defer cleanupTenant(pool, regularUser.TenantID)

	verifiedAdmin, err := authSvc.VerifyEmail(ctx, auth.VerifyInput{Email: adminEmail, Code: mail.code(adminEmail)}, meta)
	if err != nil {
		t.Fatalf("verify admin: %v", err)
	}
	verifiedRegular, err := authSvc.VerifyEmail(ctx, auth.VerifyInput{Email: regularEmail, Code: mail.code(regularEmail)}, meta)
	if err != nil {
		t.Fatalf("verify regular: %v", err)
	}
	if verifiedAdmin.User.Role != "super_admin" {
		t.Fatalf("bootstrap role=%q want super_admin", verifiedAdmin.User.Role)
	}
	var granted int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM audit_logs WHERE tenant_id = $1::uuid AND action = 'admin.role_granted' AND actor_type = 'admin'`, adminUser.TenantID).Scan(&granted); err != nil {
		t.Fatalf("role_granted audit: %v", err)
	}
	if granted != 1 {
		t.Fatalf("admin.role_granted audits=%d want 1", granted)
	}

	csrfAdmin, cookieAdmin := sessionCookies(verifiedAdmin.Tokens)
	csrfRegular, cookieRegular := sessionCookies(verifiedRegular.Tokens)

	decode := func(body string) map[string]any {
		t.Helper()
		var out map[string]any
		if err := json.Unmarshal([]byte(body), &out); err != nil {
			t.Fatalf("decode %q: %v", body, err)
		}
		return out
	}

	rec := doJSON(adminHandler, http.MethodGet, "/api/v1/admin/tenants", "", cookieRegular, csrfRegular, origins[0])
	if rec.Code != http.StatusForbidden {
		t.Fatalf("regular list tenants status=%d body=%s want 403", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "FORBIDDEN") {
		t.Fatalf("regular body=%s want FORBIDDEN", rec.Body.String())
	}

	rec = doJSON(adminHandler, http.MethodGet, "/api/v1/admin/tenants?q=Regular", "", cookieAdmin, csrfAdmin, origins[0])
	if rec.Code != http.StatusOK {
		t.Fatalf("admin list tenants status=%d body=%s", rec.Code, rec.Body.String())
	}
	data := decode(rec.Body.String())["data"].(map[string]any)
	tenants, _ := data["tenants"].([]any)
	if len(tenants) != 1 {
		t.Fatalf("admin q=Regular tenants=%d want 1 body=%s", len(tenants), rec.Body.String())
	}
	if tenants[0].(map[string]any)["id"] != regularUser.TenantID {
		t.Fatalf("tenant id=%v want %s", tenants[0].(map[string]any)["id"], regularUser.TenantID)
	}

	rec = doJSON(adminHandler, http.MethodGet, "/api/v1/admin/tenants/"+regularUser.TenantID, "", cookieAdmin, csrfAdmin, origins[0])
	if rec.Code != http.StatusOK {
		t.Fatalf("admin tenant detail status=%d body=%s", rec.Code, rec.Body.String())
	}
	detailData := decode(rec.Body.String())["data"].(map[string]any)["tenant"].(map[string]any)
	cost, hasCost := detailData["outbound_cost_this_month_idr"]
	successful, _ := detailData["outbound_successful_this_month"].(float64)
	if !hasCost || cost.(float64) != successful*500 {
		t.Fatalf("outbound_cost_this_month_idr=%v want %v (sukses×500) body=%s", cost, successful*500, rec.Body.String())
	}

	rec = doJSON(adminHandler, http.MethodPatch, "/api/v1/admin/tenants/"+regularUser.TenantID, `{"status":"suspended","reason":"pendek"}`, cookieAdmin, csrfAdmin, origins[0])
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("short reason status=%d body=%s want 422", rec.Code, rec.Body.String())
	}

	rec = doJSON(adminHandler, http.MethodPatch, "/api/v1/admin/tenants/"+adminUser.TenantID, `{"status":"suspended","reason":"uji coba suspend tenant sendiri"}`, cookieAdmin, csrfAdmin, origins[0])
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("self suspend status=%d body=%s want 422", rec.Code, rec.Body.String())
	}

	reason := "pelanggaran ketentuan layanan, ditangguhkan sementara"
	rec = doJSON(adminHandler, http.MethodPatch, "/api/v1/admin/tenants/"+regularUser.TenantID, fmt.Sprintf(`{"status":"suspended","reason":%q}`, reason), cookieAdmin, csrfAdmin, origins[0])
	if rec.Code != http.StatusOK {
		t.Fatalf("suspend status=%d body=%s", rec.Code, rec.Body.String())
	}
	var tenantStatus string
	if err := pool.QueryRow(ctx, `SELECT status FROM tenants WHERE id = $1::uuid`, regularUser.TenantID).Scan(&tenantStatus); err != nil {
		t.Fatal(err)
	}
	if tenantStatus != "suspended" {
		t.Fatalf("tenant status=%q want suspended", tenantStatus)
	}
	var auditReason string
	if err := pool.QueryRow(ctx, `
		SELECT reason FROM audit_logs
		WHERE tenant_id = $1::uuid AND action = 'admin.tenant_suspended' AND actor_type = 'admin'
		ORDER BY created_at DESC LIMIT 1`, regularUser.TenantID).Scan(&auditReason); err != nil {
		t.Fatalf("suspend audit: %v", err)
	}
	if auditReason != reason {
		t.Fatalf("audit reason=%q want %q", auditReason, reason)
	}

	rec = doJSON(adminHandler, http.MethodGet, "/api/v1/admin/tenants", "", cookieRegular, csrfRegular, origins[0])
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "ACCOUNT_SUSPENDED") {
		t.Fatalf("suspended regular status=%d body=%s want 403 ACCOUNT_SUSPENDED", rec.Code, rec.Body.String())
	}

	rec = doJSON(adminHandler, http.MethodPatch, "/api/v1/admin/tenants/"+regularUser.TenantID, `{"status":"active","reason":"tidak ada pelanggaran lanjutan, aktif kembali"}`, cookieAdmin, csrfAdmin, origins[0])
	if rec.Code != http.StatusOK {
		t.Fatalf("reactivate status=%d body=%s", rec.Code, rec.Body.String())
	}

	rec = doJSON(limitsHandler, http.MethodPatch, "/api/v1/admin/tenants/"+regularUser.TenantID+"/settings", `{"values":{"device_limit":3},"reason":"paket uji coba perangkat terbatas"}`, cookieAdmin, csrfAdmin, origins[0])
	if rec.Code != http.StatusOK {
		t.Fatalf("tenant settings status=%d body=%s", rec.Code, rec.Body.String())
	}
	if got := limitsSvc.Effective(ctx, regularUser.TenantID).DeviceLimit; got != 3 {
		t.Fatalf("effective device_limit=%d want 3", got)
	}

	rec = doJSON(adminHandler, http.MethodGet, "/api/v1/admin/audit-logs?action=admin.tenant_suspended", "", cookieAdmin, csrfAdmin, origins[0])
	if rec.Code != http.StatusOK {
		t.Fatalf("audit-logs status=%d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "admin.tenant_suspended") {
		t.Fatalf("audit-logs body=%s want admin.tenant_suspended", rec.Body.String())
	}
}
