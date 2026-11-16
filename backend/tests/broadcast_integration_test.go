package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/auth"
	"notifwa/internal/broadcast"
	"notifwa/internal/messaging"
	"notifwa/internal/platform/httpapi"
)

type broadcastListEnvelope struct {
	Data struct {
		Broadcasts []broadcast.Broadcast `json:"broadcasts"`
	} `json:"data"`
	Meta broadcast.ListMeta `json:"meta"`
}

type recipientListEnvelope struct {
	Data struct {
		Recipients []broadcast.Recipient `json:"recipients"`
	} `json:"data"`
	Meta broadcast.ListMeta `json:"meta"`
}

func TestBroadcastRecipientFiltersIntegration(t *testing.T) {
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
		Log:        log,
		DB:         pool,
		Origins:    origins,
		Auth:       auth.NewHandler(authSvc, auth.HTTPConfig{Origins: origins, AccessTTL: 15 * time.Minute, RefreshTTL: time.Hour}, log),
		Broadcasts: broadcast.NewHTTP(broadcast.New(pool, messaging.New(pool, log)), guard, log),
	})

	meta := auth.Meta{IP: "198.51.100.40", UserAgent: "broadcast-integration"}
	password := "Sinyal2026ku"
	emailA := fmt.Sprintf("broadcast.a.%d@example.com", time.Now().UnixNano())
	emailB := fmt.Sprintf("broadcast.b.%d@example.com", time.Now().UnixNano())

	userA, err := authSvc.Register(ctx, auth.RegisterInput{Name: "Broadcast A", Email: emailA, Password: password}, meta)
	if err != nil {
		t.Fatalf("register A: %v", err)
	}
	defer cleanupTenant(pool, userA.TenantID)
	userB, err := authSvc.Register(ctx, auth.RegisterInput{Name: "Broadcast B", Email: emailB, Password: password}, meta)
	if err != nil {
		t.Fatalf("register B: %v", err)
	}
	defer cleanupTenant(pool, userB.TenantID)

	verifiedA, err := authSvc.VerifyEmail(ctx, auth.VerifyInput{Email: emailA, Code: mail.code(emailA)}, meta)
	if err != nil {
		t.Fatalf("verify A: %v", err)
	}
	if _, err := authSvc.VerifyEmail(ctx, auth.VerifyInput{Email: emailB, Code: mail.code(emailB)}, meta); err != nil {
		t.Fatalf("verify B: %v", err)
	}
	csrfA, cookieA := sessionCookies(verifiedA.Tokens)

	deviceA := insertTestDevice(t, ctx, pool, userA.TenantID, "Device Alpha")
	deviceB := insertTestDevice(t, ctx, pool, userB.TenantID, "Device Beta")

	broadcastA := insertTestBroadcast(t, ctx, pool, userA.TenantID, deviceA, "Promo Akhir Tahun")
	insertTestBroadcast(t, ctx, pool, userA.TenantID, deviceA, "Pengumuman Biasa")
	broadcastB := insertTestBroadcast(t, ctx, pool, userB.TenantID, deviceB, "Promo Tenant Lain")

	recipients := []struct {
		phone  string
		status string
	}{
		{"081200000001", "sent"},
		{"081200000002", "sent"},
		{"081200000003", "failed"},
		{"081200000004", "failed"},
		{"089900000005", "skipped"},
		{"089900000006", "pending"},
		{"089900000007", "queued"},
	}
	for _, item := range recipients {
		if _, err := pool.Exec(ctx, `
			INSERT INTO broadcast_recipients (broadcast_id, tenant_id, phone_number, status)
			VALUES ($1::uuid, $2::uuid, $3, $4)`,
			broadcastA, userA.TenantID, item.phone, item.status); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO broadcast_recipients (broadcast_id, tenant_id, phone_number, status)
		VALUES ($1::uuid, $2::uuid, '081200000099', 'sent')`,
		broadcastB, userB.TenantID); err != nil {
		t.Fatal(err)
	}

	search := doJSON(handler, "GET", "/api/v1/broadcasts?q=Tahun", "", cookieA, csrfA, "")
	if search.Code != http.StatusOK {
		t.Fatalf("search status=%d body=%s", search.Code, search.Body.String())
	}
	var list broadcastListEnvelope
	if err := json.Unmarshal(search.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Data.Broadcasts) != 1 || list.Data.Broadcasts[0].ID != broadcastA || list.Meta.Total != 1 {
		t.Fatalf("search result=%+v meta=%+v", list.Data.Broadcasts, list.Meta)
	}

	failed := doJSON(handler, "GET", "/api/v1/broadcasts/"+broadcastA+"/recipients?status=failed&page=1&per_page=1", "", cookieA, csrfA, "")
	if failed.Code != http.StatusOK {
		t.Fatalf("status filter status=%d body=%s", failed.Code, failed.Body.String())
	}
	var filtered recipientListEnvelope
	if err := json.Unmarshal(failed.Body.Bytes(), &filtered); err != nil {
		t.Fatal(err)
	}
	if len(filtered.Data.Recipients) != 1 || filtered.Meta.Total != 2 || filtered.Meta.TotalPages != 2 {
		t.Fatalf("filtered=%+v meta=%+v", filtered.Data.Recipients, filtered.Meta)
	}

	searched := doJSON(handler, "GET", "/api/v1/broadcasts/"+broadcastA+"/recipients?q=0812&per_page=50", "", cookieA, csrfA, "")
	if searched.Code != http.StatusOK {
		t.Fatalf("recipient search status=%d body=%s", searched.Code, searched.Body.String())
	}
	var searchedList recipientListEnvelope
	if err := json.Unmarshal(searched.Body.Bytes(), &searchedList); err != nil {
		t.Fatal(err)
	}
	if searchedList.Meta.Total != 4 || len(searchedList.Data.Recipients) != 4 {
		t.Fatalf("recipient search meta=%+v len=%d", searchedList.Meta, len(searchedList.Data.Recipients))
	}

	paged := doJSON(handler, "GET", "/api/v1/broadcasts/"+broadcastA+"/recipients?page=2&per_page=3", "", cookieA, csrfA, "")
	if paged.Code != http.StatusOK {
		t.Fatalf("paged status=%d body=%s", paged.Code, paged.Body.String())
	}
	var pagedList recipientListEnvelope
	if err := json.Unmarshal(paged.Body.Bytes(), &pagedList); err != nil {
		t.Fatal(err)
	}
	if len(pagedList.Data.Recipients) != 3 || pagedList.Meta.Page != 2 || pagedList.Meta.Total != 7 || pagedList.Meta.TotalPages != 3 {
		t.Fatalf("paged meta=%+v len=%d", pagedList.Meta, len(pagedList.Data.Recipients))
	}

	invalid := doJSON(handler, "GET", "/api/v1/broadcasts/"+broadcastA+"/recipients?status=unknown", "", cookieA, csrfA, "")
	if invalid.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid status=%d body=%s", invalid.Code, invalid.Body.String())
	}

	crossTenant := doJSON(handler, "GET", "/api/v1/broadcasts/"+broadcastB+"/recipients", "", cookieA, csrfA, "")
	if crossTenant.Code != http.StatusNotFound {
		t.Fatalf("cross tenant status=%d body=%s", crossTenant.Code, crossTenant.Body.String())
	}
}

func insertTestDevice(t *testing.T, ctx context.Context, pool *pgxpool.Pool, tenantID, name string) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(ctx, `
		INSERT INTO devices (tenant_id, name, status)
		VALUES ($1::uuid, $2, 'connected')
		RETURNING id::text`, tenantID, name).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func insertTestBroadcast(t *testing.T, ctx context.Context, pool *pgxpool.Pool, tenantID, deviceID, name string) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(ctx, `
		INSERT INTO broadcasts (tenant_id, device_id, name, type, content, status, total, queued, sent, failed, skipped)
		VALUES ($1::uuid, $2::uuid, $3, 'text', '{"text":"halo"}'::jsonb, 'completed', 0, 0, 0, 0, 0)
		RETURNING id::text`, tenantID, deviceID, name).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}
