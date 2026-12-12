package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/auth"
	metapkg "notifwa/internal/meta"
	"notifwa/internal/platform/httpapi"
	"notifwa/internal/webhook"
)

func TestMetaIntegration(t *testing.T) {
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
	handler := httpapi.New(httpapi.Deps{
		Log:     log,
		DB:      pool,
		Origins: origins,
		Meta:    metapkg.NewHTTP(guard, log),
	})

	meta := auth.Meta{IP: "198.51.100.20", UserAgent: "meta-integration"}
	email := fmt.Sprintf("meta.%d@example.com", time.Now().UnixNano())
	password := "Sinyal2026ku"
	user, err := authSvc.Register(ctx, auth.RegisterInput{Name: "Meta Uji", Email: email, Password: password}, meta)
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	defer cleanupTenant(pool, user.TenantID)
	verified, err := authSvc.VerifyEmail(ctx, auth.VerifyInput{Email: email, Code: mail.code(email)}, meta)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	_, cookie := sessionCookies(verified.Tokens)

	if rec := doJSON(handler, http.MethodGet, "/api/v1/meta", "", "", "", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status=%d want 401 body=%s", rec.Code, rec.Body.String())
	}

	rec := doJSON(handler, http.MethodGet, "/api/v1/meta", "", cookie, "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("meta status=%d body=%s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Data metapkg.Meta `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Data.WebhookEvents) != len(webhook.SupportedEvents()) {
		t.Fatalf("webhook_events=%v want %d event", resp.Data.WebhookEvents, len(webhook.SupportedEvents()))
	}
	for _, want := range []string{"device.connected", "message.failed"} {
		found := false
		for _, ev := range resp.Data.WebhookEvents {
			if ev == want {
				found = true
			}
		}
		if !found {
			t.Fatalf("webhook_events tidak memuat %s: %v", want, resp.Data.WebhookEvents)
		}
	}
	if len(resp.Data.DeviceStatuses) == 0 || resp.Data.DeviceStatuses[0] != "connected" {
		t.Fatalf("device_statuses=%v", resp.Data.DeviceStatuses)
	}
	if len(resp.Data.BroadcastStatuses) == 0 || len(resp.Data.MessageStatuses) == 0 || len(resp.Data.APIKeyStatuses) != 2 {
		t.Fatalf("statuses broadcast=%v message=%v apikey=%v",
			resp.Data.BroadcastStatuses, resp.Data.MessageStatuses, resp.Data.APIKeyStatuses)
	}
}
