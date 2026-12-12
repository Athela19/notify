package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/auth"
	"notifwa/internal/device"
	"notifwa/internal/platform/httpapi"
	"notifwa/internal/platform/realtime"
)

func TestDeviceHTTPIntegration(t *testing.T) {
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

	origins := []string{"http://localhost:5173"}
	guard := auth.NewGuard(authSvc, log, origins)
	deviceSvc := device.New(pool, log)
	hub := realtime.NewHub(pool, log)
	go func() { _ = hub.Run(ctx) }()
	handler := httpapi.New(httpapi.Deps{
		Log:     log,
		DB:      pool,
		Origins: origins,
		Auth:    auth.NewHandler(authSvc, auth.HTTPConfig{Origins: origins, AccessTTL: 15 * time.Minute, RefreshTTL: time.Hour}, log),
		Devices: device.NewHTTP(deviceSvc, guard, hub, origins, log),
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

	verifiedA, err := authSvc.VerifyEmail(ctx, auth.VerifyInput{Email: emailA, Code: mail.code(emailA)}, meta)
	if err != nil {
		t.Fatalf("verify A: %v", err)
	}
	verifiedB, err := authSvc.VerifyEmail(ctx, auth.VerifyInput{Email: emailB, Code: mail.code(emailB)}, meta)
	if err != nil {
		t.Fatalf("verify B: %v", err)
	}

	csrfA, cookieA := sessionCookies(verifiedA.Tokens)
	csrfB, cookieB := sessionCookies(verifiedB.Tokens)

	createRec := doJSON(handler, http.MethodPost, "/api/v1/devices", `{"name":"Nomor Utama"}`, cookieA, csrfA, origins[0])
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", createRec.Code, createRec.Body.String())
	}
	if createRec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("missing no-store on create")
	}
	var created struct {
		Data struct {
			Device device.Device `json:"device"`
		} `json:"data"`
	}
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.Data.Device.Status != "pending" || created.Data.Device.Name != "Nomor Utama" {
		t.Fatalf("created=%+v", created.Data.Device)
	}
	if got := created.Data.Device.AllowedActions; len(got) != 2 || got[0] != "connect" || got[1] != "delete" {
		t.Fatalf("allowed_actions pending=%v want [connect delete]", got)
	}
	deviceID := created.Data.Device.ID

	dup := doJSON(handler, http.MethodPost, "/api/v1/devices", `{"name":"nomor utama"}`, cookieA, csrfA, origins[0])
	if dup.Code != http.StatusUnprocessableEntity || !bytes.Contains(dup.Body.Bytes(), []byte("VALIDATION_ERROR")) {
		t.Fatalf("dup status=%d body=%s", dup.Code, dup.Body.String())
	}

	badBody := doJSON(handler, http.MethodPost, "/api/v1/devices", `{"name":"X","extra":true}`, cookieA, csrfA, origins[0])
	if badBody.Code != http.StatusBadRequest {
		t.Fatalf("unknown field status=%d", badBody.Code)
	}

	noCSRF := doJSON(handler, http.MethodPost, "/api/v1/devices", `{"name":"Tanpa CSRF"}`, cookieA, "", origins[0])
	if noCSRF.Code != http.StatusForbidden {
		t.Fatalf("csrf status=%d", noCSRF.Code)
	}

	listRec := doJSON(handler, http.MethodGet, "/api/v1/devices", "", cookieA, "", "")
	if listRec.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", listRec.Code, listRec.Body.String())
	}
	if listRec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("list missing no-store")
	}
	var listed struct {
		Data struct {
			Devices []device.Device `json:"devices"`
		} `json:"data"`
		Meta device.ListMeta `json:"meta"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &listed); err != nil {
		t.Fatal(err)
	}
	if len(listed.Data.Devices) != 1 || listed.Meta.Page != 1 || listed.Meta.Total != 1 {
		t.Fatalf("list=%+v meta=%+v", listed.Data.Devices, listed.Meta)
	}

	getRec := doJSON(handler, http.MethodGet, "/api/v1/devices/"+deviceID, "", cookieA, "", "")
	if getRec.Code != http.StatusOK {
		t.Fatalf("get status=%d", getRec.Code)
	}

	cross := doJSON(handler, http.MethodGet, "/api/v1/devices/"+deviceID, "", cookieB, "", "")
	if cross.Code != http.StatusNotFound {
		t.Fatalf("cross tenant get status=%d", cross.Code)
	}
	crossDel := doJSON(handler, http.MethodDelete, "/api/v1/devices/"+deviceID, "", cookieB, csrfB, origins[0])
	if crossDel.Code != http.StatusNotFound {
		t.Fatalf("cross tenant delete status=%d", crossDel.Code)
	}

	noOrigin := doJSON(handler, http.MethodPost, "/api/v1/devices", `{"name":"Tanpa Origin"}`, cookieA, csrfA, "")
	if noOrigin.Code != http.StatusForbidden {
		t.Fatalf("empty origin status=%d body=%s", noOrigin.Code, noOrigin.Body.String())
	}

	badID := doJSON(handler, http.MethodGet, "/api/v1/devices/bukan-uuid", "", cookieA, "", "")
	if badID.Code != http.StatusNotFound {
		t.Fatalf("bad uuid status=%d", badID.Code)
	}

	conn := doJSON(handler, http.MethodPost, "/api/v1/devices/"+deviceID+"/connect", "", cookieA, csrfA, origins[0])
	if conn.Code != http.StatusAccepted {
		t.Fatalf("connect status=%d body=%s", conn.Code, conn.Body.String())
	}
	var connectedBody struct {
		Data struct {
			Device device.Device `json:"device"`
		} `json:"data"`
	}
	_ = json.Unmarshal(conn.Body.Bytes(), &connectedBody)
	if connectedBody.Data.Device.Status != "connecting" {
		t.Fatalf("connect status field=%q", connectedBody.Data.Device.Status)
	}
	conn2 := doJSON(handler, http.MethodPost, "/api/v1/devices/"+deviceID+"/connect", "", cookieA, csrfA, origins[0])
	if conn2.Code != http.StatusAccepted {
		t.Fatalf("connect idempotent status=%d", conn2.Code)
	}
	crossConn := doJSON(handler, http.MethodPost, "/api/v1/devices/"+deviceID+"/connect", "", cookieB, csrfB, origins[0])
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

	del := doJSON(handler, http.MethodDelete, "/api/v1/devices/"+deviceID, "", cookieA, csrfA, origins[0])
	if del.Code != http.StatusNoContent {
		t.Fatalf("delete status=%d body=%s", del.Code, del.Body.String())
	}
	listAfter := doJSON(handler, http.MethodGet, "/api/v1/devices", "", cookieA, "", "")
	var listedAfter struct {
		Data struct {
			Devices []device.Device `json:"devices"`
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

	recreate := doJSON(handler, http.MethodPost, "/api/v1/devices", `{"name":"Nomor Utama"}`, cookieA, csrfA, origins[0])
	if recreate.Code != http.StatusCreated {
		t.Fatalf("recreate status=%d body=%s", recreate.Code, recreate.Body.String())
	}
	var recreated struct {
		Data struct {
			Device device.Device `json:"device"`
		} `json:"data"`
	}
	_ = json.Unmarshal(recreate.Body.Bytes(), &recreated)
	recreateID := recreated.Data.Device.ID

	_, err = pool.Exec(ctx, `UPDATE devices SET status = 'connected' WHERE id = $1::uuid`, recreateID)
	if err != nil {
		t.Fatal(err)
	}
	already := doJSON(handler, http.MethodPost, "/api/v1/devices/"+recreateID+"/connect", "", cookieA, csrfA, origins[0])
	if already.Code != http.StatusUnprocessableEntity || !bytes.Contains(already.Body.Bytes(), []byte("DEVICE_ALREADY_CONNECTED")) {
		t.Fatalf("already connected status=%d body=%s", already.Code, already.Body.String())
	}

	createB := doJSON(handler, http.MethodPost, "/api/v1/devices", `{"name":"Device B"}`, cookieB, csrfB, origins[0])
	if createB.Code != http.StatusCreated {
		t.Fatalf("create B status=%d body=%s", createB.Code, createB.Body.String())
	}
	var createdB struct {
		Data struct {
			Device device.Device `json:"device"`
		} `json:"data"`
	}
	_ = json.Unmarshal(createB.Body.Bytes(), &createdB)

	_, err = pool.Exec(ctx, `UPDATE users SET email_verified_at = NULL, status = 'unverified' WHERE id = $1::uuid`, verifiedB.User.ID)
	if err != nil {
		t.Fatal(err)
	}
	unverified := doJSON(handler, http.MethodPost, "/api/v1/devices", `{"name":"Unverified"}`, cookieB, csrfB, origins[0])
	if unverified.Code != http.StatusForbidden || !bytes.Contains(unverified.Body.Bytes(), []byte("EMAIL_NOT_VERIFIED")) {
		t.Fatalf("unverified create status=%d body=%s", unverified.Code, unverified.Body.String())
	}
	unverifiedList := doJSON(handler, http.MethodGet, "/api/v1/devices", "", cookieB, "", "")
	if unverifiedList.Code != http.StatusForbidden || !bytes.Contains(unverifiedList.Body.Bytes(), []byte("EMAIL_NOT_VERIFIED")) {
		t.Fatalf("unverified list status=%d body=%s", unverifiedList.Code, unverifiedList.Body.String())
	}
	unverifiedConn := doJSON(handler, http.MethodPost, "/api/v1/devices/"+createdB.Data.Device.ID+"/connect", "", cookieB, csrfB, origins[0])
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
