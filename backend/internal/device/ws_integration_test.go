package device

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/auth"
	"notifwa/internal/platform/httpapi"
	"notifwa/internal/platform/realtime"
)

func TestDeviceWSIsolation(t *testing.T) {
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
	hub := realtime.NewHub(pool, log)
	go func() { _ = hub.Run(ctx) }()
	handler := httpapi.New(httpapi.Deps{
		Log:     log,
		DB:      pool,
		Origins: origins,
		Auth:    auth.NewHandler(authSvc, auth.HTTPConfig{Origins: origins, AccessTTL: 15 * time.Minute, RefreshTTL: time.Hour}, log),
		Devices: NewHTTP(New(pool, log), guard, hub, origins, log),
	})
	srv := httptest.NewServer(handler)
	defer srv.Close()

	meta := auth.Meta{IP: "198.51.100.30", UserAgent: "ws-integration"}
	emailA := fmt.Sprintf("device.ws.a.%d@example.com", time.Now().UnixNano())
	emailB := fmt.Sprintf("device.ws.b.%d@example.com", time.Now().UnixNano())
	password := "Sinyal2026ku"

	userA, err := authSvc.Register(ctx, auth.RegisterInput{Name: "WS A", Email: emailA, Password: password}, meta)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanupTenant(pool, userA.TenantID)
	userB, err := authSvc.Register(ctx, auth.RegisterInput{Name: "WS B", Email: emailB, Password: password}, meta)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanupTenant(pool, userB.TenantID)

	verifiedA, err := authSvc.VerifyEmail(ctx, auth.VerifyInput{Email: emailA, Code: mail.codes[emailA]}, meta)
	if err != nil {
		t.Fatal(err)
	}
	verifiedB, err := authSvc.VerifyEmail(ctx, auth.VerifyInput{Email: emailB, Code: mail.codes[emailB]}, meta)
	if err != nil {
		t.Fatal(err)
	}
	_, cookieA := sessionCookies(verifiedA.Tokens)
	_, cookieB := sessionCookies(verifiedB.Tokens)

	var deviceID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO devices (tenant_id, name, status)
		VALUES ($1::uuid, $2, 'pending')
		RETURNING id::text`, userA.TenantID, fmt.Sprintf("ws-%d", time.Now().UnixNano())).Scan(&deviceID); err != nil {
		t.Fatal(err)
	}

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/api/v1/devices/" + deviceID + "/ws"

	_, _, err = websocket.Dial(ctx, wsURL, &websocket.DialOptions{
		HTTPHeader: http.Header{
			"Cookie": {cookieA},
			"Origin": {"http://evil.example"},
		},
	})
	if err == nil {
		t.Fatal("expected origin rejection")
	}

	_, _, err = websocket.Dial(ctx, wsURL, &websocket.DialOptions{
		HTTPHeader: http.Header{
			"Cookie": {cookieB},
			"Origin": {origins[0]},
		},
	})
	if err == nil {
		t.Fatal("expected cross-tenant rejection")
	}

	conn, _, err := websocket.Dial(ctx, wsURL, &websocket.DialOptions{
		HTTPHeader: http.Header{
			"Cookie": {cookieA},
			"Origin": {origins[0]},
		},
	})
	if err != nil {
		t.Fatalf("owner dial: %v", err)
	}
	_ = conn.Close(websocket.StatusNormalClosure, "")
}
