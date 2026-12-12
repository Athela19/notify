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
	"notifwa/internal/messaging"
	"notifwa/internal/platform/httpapi"
	"notifwa/internal/platform/realtime"
)

func TestMarkReadPublishesConversationUpdatedIntegration(t *testing.T) {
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
	if err := realtime.Ensure(ctx, pool); err != nil {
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
	msgSvc := messaging.New(pool, log)
	msgHTTP := messaging.NewHTTP(msgSvc, guard, log)
	handler := httpapi.New(httpapi.Deps{
		Log:           log,
		DB:            pool,
		Origins:       origins,
		Auth:          auth.NewHandler(authSvc, auth.HTTPConfig{Origins: origins, AccessTTL: 15 * time.Minute, RefreshTTL: time.Hour}, log),
		Messages:      msgHTTP,
		Conversations: msgHTTP,
	})

	meta := auth.Meta{IP: "198.51.100.31", UserAgent: "markread-integration"}
	email := fmt.Sprintf("markread.%d@example.com", time.Now().UnixNano())
	user, err := authSvc.Register(ctx, auth.RegisterInput{Name: "Pemilik MarkRead", Email: email, Password: "Sinyal2026ku"}, meta)
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	defer cleanupTenant(pool, user.TenantID)

	verified, err := authSvc.VerifyEmail(ctx, auth.VerifyInput{Email: email, Code: mail.code(email)}, meta)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	csrf, cookie := sessionCookies(verified.Tokens)

	var deviceID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO devices (tenant_id, name, status, engine_instance_id)
		VALUES ($1::uuid, 'Device MarkRead', 'connected', 'user-paused')
		RETURNING id::text`, user.TenantID).Scan(&deviceID); err != nil {
		t.Fatal(err)
	}

	phone := "081200000001"
	providerID := fmt.Sprintf("markread-test-%d", time.Now().UnixNano())
	if err := msgSvc.Store().SaveInbound(ctx, user.TenantID, deviceID,
		phone+"@s.whatsapp.net", &phone, nil, nil,
		providerID, "text", json.RawMessage(`{"text":"halo"}`), false, time.Now().UTC()); err != nil {
		t.Fatalf("save inbound: %v", err)
	}

	var convID string
	var unread int
	if err := pool.QueryRow(ctx, `
		SELECT id::text, unread_count FROM conversations WHERE tenant_id = $1::uuid`, user.TenantID).
		Scan(&convID, &unread); err != nil {
		t.Fatal(err)
	}
	if unread != 1 {
		t.Fatalf("unread setelah inbound = %d, want 1", unread)
	}

	countUpdates := func() int {
		var n int
		if err := pool.QueryRow(ctx, `
			SELECT COUNT(*) FROM device_bus_events
			WHERE tenant_id = $1::uuid AND type = 'conversation.updated'`, user.TenantID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	before := countUpdates()

	rec := do(handler, http.MethodPost, "/api/v1/conversations/"+convID+"/read", nil, "", cookie, csrf, origins[0])
	if rec.Code != http.StatusNoContent {
		t.Fatalf("mark read status=%d body=%s", rec.Code, rec.Body.String())
	}
	if err := pool.QueryRow(ctx, `SELECT unread_count FROM conversations WHERE id = $1::uuid`, convID).Scan(&unread); err != nil {
		t.Fatal(err)
	}
	if unread != 0 {
		t.Fatalf("unread setelah mark read = %d, want 0", unread)
	}
	if got := countUpdates(); got != before+1 {
		t.Fatalf("conversation.updated events = %d, want %d", got, before+1)
	}

	var payload string
	if err := pool.QueryRow(ctx, `
		SELECT payload FROM device_bus_events
		WHERE tenant_id = $1::uuid AND type = 'conversation.updated'
		ORDER BY id DESC LIMIT 1`, user.TenantID).Scan(&payload); err != nil {
		t.Fatal(err)
	}
	var body struct {
		ConversationID string `json:"conversation_id"`
		UnreadCount    int    `json:"unread_count"`
		Preview        string `json:"preview"`
	}
	if err := json.Unmarshal([]byte(payload), &body); err != nil {
		t.Fatalf("payload bukan JSON: %v (%s)", err, payload)
	}
	if body.ConversationID != convID || body.UnreadCount != 0 || body.Preview != "halo" {
		t.Fatalf("payload = %+v, want conv %s unread 0 preview halo", body, convID)
	}

	countCommands := func() int {
		var n int
		if err := pool.QueryRow(ctx, `
			SELECT COUNT(*) FROM device_bus_events
			WHERE tenant_id = $1::uuid AND type = 'command' AND payload LIKE '%"mark_read"%'`, user.TenantID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if got := countCommands(); got != 1 {
		t.Fatalf("mark_read commands = %d, want 1", got)
	}
	var cmdPayload string
	if err := pool.QueryRow(ctx, `
		SELECT payload FROM device_bus_events
		WHERE tenant_id = $1::uuid AND type = 'command' AND payload LIKE '%"mark_read"%'
		ORDER BY id DESC LIMIT 1`, user.TenantID).Scan(&cmdPayload); err != nil {
		t.Fatal(err)
	}
	var cmd struct {
		Op         string   `json:"op"`
		ChatJID    string   `json:"chat_jid"`
		MessageIDs []string `json:"message_ids"`
	}
	if err := json.Unmarshal([]byte(cmdPayload), &cmd); err != nil {
		t.Fatalf("payload command bukan JSON: %v (%s)", err, cmdPayload)
	}
	if cmd.Op != "mark_read" || cmd.ChatJID != phone+"@s.whatsapp.net" ||
		len(cmd.MessageIDs) != 1 || cmd.MessageIDs[0] != providerID {
		t.Fatalf("payload command = %+v, want op mark_read chat %s ids [%s]", cmd, phone+"@s.whatsapp.net", providerID)
	}

	if _, err := pool.Exec(ctx, `UPDATE messages SET read_at = now() WHERE tenant_id = $1::uuid`, user.TenantID); err != nil {
		t.Fatal(err)
	}
	rec = do(handler, http.MethodPost, "/api/v1/conversations/"+convID+"/read", nil, "", cookie, csrf, origins[0])
	if rec.Code != http.StatusNoContent {
		t.Fatalf("mark read kedua status=%d body=%s", rec.Code, rec.Body.String())
	}
	if got := countUpdates(); got != before+1 {
		t.Fatalf("conversation.updated events setelah mark read kedua = %d, want %d", got, before+1)
	}
	if got := countCommands(); got != 1 {
		t.Fatalf("mark_read commands setelah receipt tercatat = %d, want 1", got)
	}
}
