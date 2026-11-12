package device

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/auth"
	"notifwa/internal/auth/mailer"
	"notifwa/internal/platform/httpapi"
	"notifwa/internal/platform/realtime"
)

type captureMailer struct {
	codes map[string]string
}

func (m *captureMailer) SendOTP(_ context.Context, to, code string, _ mailer.Kind, _ time.Duration) error {
	if m.codes == nil {
		m.codes = map[string]string{}
	}
	m.codes[to] = code
	return nil
}

func TestDeviceHTTPIntegration(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL tidak diisi")
	}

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

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	mail := &captureMailer{}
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

	origins := []string{"http://localhost:5173"}
	guard := auth.NewGuard(authSvc, log, origins)
	deviceSvc := New(pool, log)
	hub := realtime.NewHub(pool, log)
	go func() { _ = hub.Run(ctx) }()
	handler := httpapi.New(httpapi.Deps{
		Log:     log,
		DB:      pool,
		Origins: origins,
		Auth:    auth.NewHandler(authSvc, auth.HTTPConfig{Origins: origins, AccessTTL: 15 * time.Minute, RefreshTTL: time.Hour}, log),
		Devices: NewHTTP(deviceSvc, guard, hub, origins, log),
	})

	meta := auth.Meta{IP: "198.51.100.20", UserAgent: "device-integration"}
	emailA := fmt.Sprintf("device.a.%d@example.com", time.Now().UnixNano())
	emailB := fmt.Sprintf("device.b.%d@example.com", time.Now().UnixNano())
	password := "Sinyal2026ku"

	userA, err := authSvc.Register(ctx, auth.RegisterInput{Name: "Pemilik A", Email: emailA, Password: password}, meta)
	if err != nil {
		t.Fatalf("register A: %v", err)
	}
	defer cleanupTenant(pool, userA.TenantID)

	userB, err := authSvc.Register(ctx, auth.RegisterInput{Name: "Pemilik B", Email: emailB, Password: password}, meta)
	if err != nil {
		t.Fatalf("register B: %v", err)
	}
	defer cleanupTenant(pool, userB.TenantID)

	verifiedA, err := authSvc.VerifyEmail(ctx, auth.VerifyInput{Email: emailA, Code: mail.codes[emailA]}, meta)
	if err != nil {
		t.Fatalf("verify A: %v", err)
	}
	verifiedB, err := authSvc.VerifyEmail(ctx, auth.VerifyInput{Email: emailB, Code: mail.codes[emailB]}, meta)
	if err != nil {
		t.Fatalf("verify B: %v", err)
	}

	csrfA, cookieA := sessionCookies(verifiedA.Tokens)
	csrfB, cookieB := sessionCookies(verifiedB.Tokens)

	createRec := do(handler, http.MethodPost, "/api/v1/devices", `{"name":"Nomor Utama"}`, cookieA, csrfA, origins[0])
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", createRec.Code, createRec.Body.String())
	}
	if createRec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("missing no-store on create")
	}
	var created struct {
		Data struct {
			Device Device `json:"device"`
		} `json:"data"`
	}
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.Data.Device.Status != "pending" || created.Data.Device.Name != "Nomor Utama" {
		t.Fatalf("created=%+v", created.Data.Device)
	}
	deviceID := created.Data.Device.ID

	dup := do(handler, http.MethodPost, "/api/v1/devices", `{"name":"nomor utama"}`, cookieA, csrfA, origins[0])
	if dup.Code != http.StatusUnprocessableEntity || !bytes.Contains(dup.Body.Bytes(), []byte("VALIDATION_ERROR")) {
		t.Fatalf("dup status=%d body=%s", dup.Code, dup.Body.String())
	}

	badBody := do(handler, http.MethodPost, "/api/v1/devices", `{"name":"X","extra":true}`, cookieA, csrfA, origins[0])
	if badBody.Code != http.StatusBadRequest {
		t.Fatalf("unknown field status=%d", badBody.Code)
	}

	noCSRF := do(handler, http.MethodPost, "/api/v1/devices", `{"name":"Tanpa CSRF"}`, cookieA, "", origins[0])
	if noCSRF.Code != http.StatusForbidden {
		t.Fatalf("csrf status=%d", noCSRF.Code)
	}

	listRec := do(handler, http.MethodGet, "/api/v1/devices", "", cookieA, "", "")
	if listRec.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", listRec.Code, listRec.Body.String())
	}
	if listRec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("list missing no-store")
	}
	var listed struct {
		Data struct {
			Devices []Device `json:"devices"`
		} `json:"data"`
		Meta ListMeta `json:"meta"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &listed); err != nil {
		t.Fatal(err)
	}
	if len(listed.Data.Devices) != 1 || listed.Meta.Page != 1 || listed.Meta.Total != 1 {
		t.Fatalf("list=%+v meta=%+v", listed.Data.Devices, listed.Meta)
	}

	getRec := do(handler, http.MethodGet, "/api/v1/devices/"+deviceID, "", cookieA, "", "")
	if getRec.Code != http.StatusOK {
		t.Fatalf("get status=%d", getRec.Code)
	}

	cross := do(handler, http.MethodGet, "/api/v1/devices/"+deviceID, "", cookieB, "", "")
	if cross.Code != http.StatusNotFound {
		t.Fatalf("cross tenant get status=%d", cross.Code)
	}
	crossDel := do(handler, http.MethodDelete, "/api/v1/devices/"+deviceID, "", cookieB, csrfB, origins[0])
	if crossDel.Code != http.StatusNotFound {
		t.Fatalf("cross tenant delete status=%d", crossDel.Code)
	}

	noOrigin := do(handler, http.MethodPost, "/api/v1/devices", `{"name":"Tanpa Origin"}`, cookieA, csrfA, "")
	if noOrigin.Code != http.StatusForbidden {
		t.Fatalf("empty origin status=%d body=%s", noOrigin.Code, noOrigin.Body.String())
	}

	badID := do(handler, http.MethodGet, "/api/v1/devices/bukan-uuid", "", cookieA, "", "")
	if badID.Code != http.StatusNotFound {
		t.Fatalf("bad uuid status=%d", badID.Code)
	}

	conn := do(handler, http.MethodPost, "/api/v1/devices/"+deviceID+"/connect", "", cookieA, csrfA, origins[0])
	if conn.Code != http.StatusAccepted {
		t.Fatalf("connect status=%d body=%s", conn.Code, conn.Body.String())
	}
	var connectedBody struct {
		Data struct {
			Device Device `json:"device"`
		} `json:"data"`
	}
	_ = json.Unmarshal(conn.Body.Bytes(), &connectedBody)
	if connectedBody.Data.Device.Status != "connecting" {
		t.Fatalf("connect status field=%q", connectedBody.Data.Device.Status)
	}
	conn2 := do(handler, http.MethodPost, "/api/v1/devices/"+deviceID+"/connect", "", cookieA, csrfA, origins[0])
	if conn2.Code != http.StatusAccepted {
		t.Fatalf("connect idempotent status=%d", conn2.Code)
	}
	crossConn := do(handler, http.MethodPost, "/api/v1/devices/"+deviceID+"/connect", "", cookieB, csrfB, origins[0])
	if crossConn.Code != http.StatusNotFound {
		t.Fatalf("cross connect status=%d", crossConn.Code)
	}

	_, err = pool.Exec(ctx, `UPDATE devices SET status = 'pending' WHERE id = $1::uuid`, deviceID)
	if err != nil {
		t.Fatal(err)
	}

	_, err = pool.Exec(ctx, `
		UPDATE devices
		SET engine_instance_id = 'engine-test', lease_expires_at = now() + interval '1 hour'
		WHERE id = $1::uuid`, deviceID)
	if err != nil {
		t.Fatal(err)
	}

	del := do(handler, http.MethodDelete, "/api/v1/devices/"+deviceID, "", cookieA, csrfA, origins[0])
	if del.Code != http.StatusNoContent {
		t.Fatalf("delete status=%d body=%s", del.Code, del.Body.String())
	}
	listAfter := do(handler, http.MethodGet, "/api/v1/devices", "", cookieA, "", "")
	var listedAfter struct {
		Data struct {
			Devices []Device `json:"devices"`
		} `json:"data"`
	}
	_ = json.Unmarshal(listAfter.Body.Bytes(), &listedAfter)
	if len(listedAfter.Data.Devices) != 0 {
		t.Fatalf("list after delete=%+v", listedAfter.Data.Devices)
	}

	var deletedAt *time.Time
	var engineID *string
	var leaseExp *time.Time
	err = pool.QueryRow(ctx, `
		SELECT deleted_at, engine_instance_id, lease_expires_at
		FROM devices WHERE id = $1::uuid`, deviceID).Scan(&deletedAt, &engineID, &leaseExp)
	if err != nil || deletedAt == nil {
		t.Fatalf("soft delete missing: err=%v deleted_at=%v", err, deletedAt)
	}
	if engineID != nil || leaseExp != nil {
		t.Fatalf("soft delete must clear lease: engine=%v lease=%v", engineID, leaseExp)
	}

	recreate := do(handler, http.MethodPost, "/api/v1/devices", `{"name":"Nomor Utama"}`, cookieA, csrfA, origins[0])
	if recreate.Code != http.StatusCreated {
		t.Fatalf("recreate status=%d body=%s", recreate.Code, recreate.Body.String())
	}
	var recreated struct {
		Data struct {
			Device Device `json:"device"`
		} `json:"data"`
	}
	_ = json.Unmarshal(recreate.Body.Bytes(), &recreated)
	recreateID := recreated.Data.Device.ID

	_, err = pool.Exec(ctx, `UPDATE devices SET status = 'connected' WHERE id = $1::uuid`, recreateID)
	if err != nil {
		t.Fatal(err)
	}
	already := do(handler, http.MethodPost, "/api/v1/devices/"+recreateID+"/connect", "", cookieA, csrfA, origins[0])
	if already.Code != http.StatusUnprocessableEntity || !bytes.Contains(already.Body.Bytes(), []byte("DEVICE_ALREADY_CONNECTED")) {
		t.Fatalf("already connected status=%d body=%s", already.Code, already.Body.String())
	}

	createB := do(handler, http.MethodPost, "/api/v1/devices", `{"name":"Device B"}`, cookieB, csrfB, origins[0])
	if createB.Code != http.StatusCreated {
		t.Fatalf("create B status=%d body=%s", createB.Code, createB.Body.String())
	}
	var createdB struct {
		Data struct {
			Device Device `json:"device"`
		} `json:"data"`
	}
	_ = json.Unmarshal(createB.Body.Bytes(), &createdB)

	_, err = pool.Exec(ctx, `UPDATE users SET email_verified_at = NULL, status = 'unverified' WHERE id = $1::uuid`, verifiedB.User.ID)
	if err != nil {
		t.Fatal(err)
	}
	unverified := do(handler, http.MethodPost, "/api/v1/devices", `{"name":"Unverified"}`, cookieB, csrfB, origins[0])
	if unverified.Code != http.StatusForbidden || !bytes.Contains(unverified.Body.Bytes(), []byte("EMAIL_NOT_VERIFIED")) {
		t.Fatalf("unverified create status=%d body=%s", unverified.Code, unverified.Body.String())
	}
	unverifiedList := do(handler, http.MethodGet, "/api/v1/devices", "", cookieB, "", "")
	if unverifiedList.Code != http.StatusForbidden || !bytes.Contains(unverifiedList.Body.Bytes(), []byte("EMAIL_NOT_VERIFIED")) {
		t.Fatalf("unverified list status=%d body=%s", unverifiedList.Code, unverifiedList.Body.String())
	}
	unverifiedConn := do(handler, http.MethodPost, "/api/v1/devices/"+createdB.Data.Device.ID+"/connect", "", cookieB, csrfB, origins[0])
	if unverifiedConn.Code != http.StatusForbidden || !bytes.Contains(unverifiedConn.Body.Bytes(), []byte("EMAIL_NOT_VERIFIED")) {
		t.Fatalf("unverified connect status=%d body=%s", unverifiedConn.Code, unverifiedConn.Body.String())
	}

	var createCount, deleteCount int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM audit_logs WHERE tenant_id = $1::uuid AND action = 'device.create'`, userA.TenantID).Scan(&createCount)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM audit_logs WHERE tenant_id = $1::uuid AND action = 'device.delete'`, userA.TenantID).Scan(&deleteCount)
	if createCount < 2 || deleteCount < 1 {
		t.Fatalf("audit create=%d delete=%d", createCount, deleteCount)
	}
}

func sessionCookies(tokens auth.Tokens) (csrf, cookieHeader string) {
	return tokens.CSRF, auth.AccessCookie + "=" + tokens.Access + "; " + auth.CSRFCookie + "=" + tokens.CSRF
}

func do(h http.Handler, method, path, body, cookie, csrf, origin string) *httptest.ResponseRecorder {
	var rdr io.Reader
	if body != "" {
		rdr = bytes.NewBufferString(body)
	}
	req := httptest.NewRequest(method, path, rdr)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	if csrf != "" {
		req.Header.Set("X-CSRF-Token", csrf)
	}
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func cleanupTenant(pool *pgxpool.Pool, tenantID string) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	_, _ = pool.Exec(ctx, `DELETE FROM audit_logs WHERE tenant_id = $1::uuid`, tenantID)
	_, _ = pool.Exec(ctx, `DELETE FROM devices WHERE tenant_id = $1::uuid`, tenantID)
	_, _ = pool.Exec(ctx, `
		DELETE FROM auth_tokens WHERE user_id IN (SELECT id FROM users WHERE tenant_id = $1::uuid)`, tenantID)
	_, _ = pool.Exec(ctx, `
		DELETE FROM auth_sessions WHERE user_id IN (SELECT id FROM users WHERE tenant_id = $1::uuid)`, tenantID)
	_, _ = pool.Exec(ctx, `DELETE FROM users WHERE tenant_id = $1::uuid`, tenantID)
	_, _ = pool.Exec(ctx, `DELETE FROM tenants WHERE id = $1::uuid`, tenantID)
}
