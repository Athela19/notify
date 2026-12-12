package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/auth"
	"notifwa/internal/messaging"
	"notifwa/internal/platform/httpapi"
)

type messageEnvelope struct {
	Data struct {
		Message messaging.Message `json:"message"`
	} `json:"data"`
}

type mediaContent struct {
	Text      string `json:"text"`
	MediaPath string `json:"media_path"`
	MediaMIME string `json:"media_mime"`
	MediaName string `json:"media_name"`
}

func TestMessagingMediaHTTPIntegration(t *testing.T) {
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

	mediaDir := t.TempDir()
	t.Setenv("MEDIA_DIR", mediaDir)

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

	meta := auth.Meta{IP: "198.51.100.30", UserAgent: "messaging-integration"}
	password := "Sinyal2026ku"
	emailA := fmt.Sprintf("msg.a.%d@example.com", time.Now().UnixNano())
	emailB := fmt.Sprintf("msg.b.%d@example.com", time.Now().UnixNano())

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
	_, cookieB := sessionCookies(verifiedB.Tokens)

	var deviceID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO devices (tenant_id, name, status, engine_instance_id)
		VALUES ($1::uuid, 'Device Media', 'connected', 'user-paused')
		RETURNING id::text`, userA.TenantID).Scan(&deviceID); err != nil {
		t.Fatal(err)
	}

	mediaBytes := []byte("media-bytes-for-integration")
	body, contentType := multipartBody(t, map[string]string{
		"device_id": deviceID,
		"to":        "081200000001",
		"text":      "Lampiran uji",
	}, "foto.png", mediaBytes)

	rec := do(handler, http.MethodPost, "/api/v1/messages", body, contentType, cookieA, csrfA, origins[0])
	if rec.Code != http.StatusAccepted {
		t.Fatalf("send media status=%d body=%s", rec.Code, rec.Body.String())
	}
	var sent messageEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &sent); err != nil {
		t.Fatal(err)
	}
	msg := sent.Data.Message
	if msg.ID == "" || msg.ConversationID == "" {
		t.Fatalf("response pesan tidak lengkap: %+v", msg)
	}

	var content mediaContent
	if err := json.Unmarshal(msg.Content, &content); err != nil {
		t.Fatal(err)
	}
	if filepath.IsAbs(content.MediaPath) {
		t.Fatalf("media_path harus relatif, dapat %q", content.MediaPath)
	}
	if !strings.HasPrefix(content.MediaPath, userA.TenantID+"/") {
		t.Fatalf("media_path di luar tenant: %q", content.MediaPath)
	}
	if content.MediaName != "foto.png" || content.MediaMIME != "image/png" {
		t.Fatalf("metadata media tidak sesuai: %+v", content)
	}
	if _, err := os.Stat(filepath.Join(mediaDir, filepath.FromSlash(content.MediaPath))); err != nil {
		t.Fatalf("file media tidak tersimpan: %v", err)
	}

	var jobPath string
	if err := pool.QueryRow(ctx, `
		SELECT payload->>'media_path' FROM jobs
		WHERE tenant_id = $1::uuid AND payload->>'message_id' = $2
		ORDER BY created_at DESC LIMIT 1`, userA.TenantID, msg.ID).Scan(&jobPath); err != nil {
		t.Fatalf("job media_path: %v", err)
	}
	if !filepath.IsAbs(jobPath) {
		t.Fatalf("payload job harus absolut, dapat %q", jobPath)
	}

	rec = do(handler, http.MethodGet, "/api/v1/messages/"+msg.ID+"/media", nil, "", cookieA, "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get media status=%d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.EqualFold(rec.Header().Get("X-Content-Type-Options"), "nosniff") {
		t.Fatal("header nosniff tidak ada")
	}
	if !strings.Contains(rec.Header().Get("Content-Disposition"), "inline") {
		t.Fatalf("disposition=%q", rec.Header().Get("Content-Disposition"))
	}
	if !strings.Contains(rec.Header().Get("Cache-Control"), "private") {
		t.Fatalf("cache-control=%q", rec.Header().Get("Cache-Control"))
	}
	if string(rec.Body.Bytes()) != string(mediaBytes) {
		t.Fatalf("isi media berbeda: %q", rec.Body.String())
	}

	rec = do(handler, http.MethodGet, "/api/v1/messages/"+msg.ID+"/media", nil, "", cookieB, "", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("media tenant lain status=%d", rec.Code)
	}

	_, err = pool.Exec(ctx, `
		UPDATE messages SET content = jsonb_set(content, '{media_path}', to_jsonb($2::text))
		WHERE id = $1::uuid`, msg.ID, "../"+userB.TenantID+"/x")
	if err != nil {
		t.Fatal(err)
	}
	rec = do(handler, http.MethodGet, "/api/v1/messages/"+msg.ID+"/media", nil, "", cookieA, "", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("path traversal status=%d", rec.Code)
	}

	_, err = pool.Exec(ctx, `
		UPDATE messages SET content = jsonb_set(content, '{media_path}', to_jsonb($2::text))
		WHERE id = $1::uuid`, msg.ID, userA.TenantID+"/missing.png")
	if err != nil {
		t.Fatal(err)
	}
	rec = do(handler, http.MethodGet, "/api/v1/messages/"+msg.ID+"/media", nil, "", cookieA, "", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("file hilang status=%d", rec.Code)
	}

	_, err = pool.Exec(ctx, `
		UPDATE messages SET content = jsonb_set(content, '{media_path}', to_jsonb($2::text))
		WHERE id = $1::uuid`, msg.ID, content.MediaPath)
	if err != nil {
		t.Fatal(err)
	}

	rec = do(handler, http.MethodGet, "/api/v1/messages/"+msg.ID, nil, "", cookieA, "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("detail status=%d body=%s", rec.Code, rec.Body.String())
	}
	var detail struct {
		Data struct {
			Message      messaging.Message       `json:"message"`
			StatusEvents []messaging.StatusEvent `json:"status_events"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &detail); err != nil {
		t.Fatal(err)
	}
	if len(detail.Data.StatusEvents) == 0 {
		t.Fatal("status_events kosong")
	}

	historyPath := "/api/v1/messages?status=queued&direction=outbound&device_id=" + deviceID
	rec = do(handler, http.MethodGet, historyPath, nil, "", cookieA, "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("history status=%d body=%s", rec.Code, rec.Body.String())
	}
	var history struct {
		Data struct {
			Messages []messaging.Message `json:"messages"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &history); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, item := range history.Data.Messages {
		if item.ID == msg.ID {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("pesan tidak ada di riwayat terfilter")
	}

	rec = do(handler, http.MethodGet, "/api/v1/messages", nil, "", cookieB, "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("history tenant B status=%d", rec.Code)
	}
	var historyB struct {
		Data struct {
			Messages []messaging.Message `json:"messages"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &historyB); err != nil {
		t.Fatal(err)
	}
	if len(historyB.Data.Messages) != 0 {
		t.Fatalf("tenant B melihat %d pesan tenant A", len(historyB.Data.Messages))
	}

	pagedPath := "/api/v1/messages/page?status=queued&direction=outbound&device_id=" + deviceID + "&page=1&per_page=1&q=Lampiran"
	rec = do(handler, http.MethodGet, pagedPath, nil, "", cookieA, "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("history page status=%d body=%s", rec.Code, rec.Body.String())
	}
	var paged struct {
		Data struct {
			Messages []messaging.Message `json:"messages"`
		} `json:"data"`
		Meta messaging.PageMeta `json:"meta"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &paged); err != nil {
		t.Fatal(err)
	}
	if paged.Meta.Page != 1 || paged.Meta.PerPage != 1 || paged.Meta.Total == 0 || paged.Meta.TotalPages == 0 {
		t.Fatalf("meta page tidak valid: %+v", paged.Meta)
	}
	if len(paged.Data.Messages) != 1 || paged.Data.Messages[0].ID != msg.ID {
		t.Fatalf("hasil page tidak sesuai: %+v", paged.Data.Messages)
	}

	rec = do(handler, http.MethodGet, "/api/v1/messages/page?device_id="+deviceID+"&page=1&per_page=10&q=081200000001", nil, "", cookieA, "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("history page phone status=%d body=%s", rec.Code, rec.Body.String())
	}
	var pagedPhone struct {
		Data struct {
			Messages []messaging.Message `json:"messages"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &pagedPhone); err != nil {
		t.Fatal(err)
	}
	if len(pagedPhone.Data.Messages) == 0 {
		t.Fatal("pencarian nomor format lokal tidak menemukan pesan")
	}
	if got := pagedPhone.Data.Messages[0].AllowedActions; len(got) != 1 || got[0] != "hide" {
		t.Fatalf("allowed_actions queued=%v want [hide]", got)
	}

	rec = do(handler, http.MethodGet, "/api/v1/conversations?device_id="+deviceID+"&q=081200000001", nil, "", cookieA, "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("conversations cursor status=%d body=%s", rec.Code, rec.Body.String())
	}
	var convCursor struct {
		Data struct {
			Conversations []messaging.Conversation `json:"conversations"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &convCursor); err != nil {
		t.Fatal(err)
	}
	if len(convCursor.Data.Conversations) == 0 {
		t.Fatal("pencarian conversations (cursor) format lokal tidak menemukan percakapan")
	}

	rec = do(handler, http.MethodGet, pagedPath, nil, "", cookieB, "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("history page tenant B status=%d", rec.Code)
	}
	var pagedB struct {
		Data struct {
			Messages []messaging.Message `json:"messages"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &pagedB); err != nil {
		t.Fatal(err)
	}
	if len(pagedB.Data.Messages) != 0 {
		t.Fatalf("tenant B melihat %d pesan tenant A via page", len(pagedB.Data.Messages))
	}

	rec = do(handler, http.MethodGet, "/api/v1/conversations/page?device_id="+deviceID+"&q=081200000001&page=1&per_page=10", nil, "", cookieA, "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("conversations page status=%d body=%s", rec.Code, rec.Body.String())
	}
	var convPage struct {
		Data struct {
			Conversations []messaging.Conversation `json:"conversations"`
		} `json:"data"`
		Meta messaging.PageMeta `json:"meta"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &convPage); err != nil {
		t.Fatal(err)
	}
	if convPage.Meta.Total == 0 || len(convPage.Data.Conversations) == 0 {
		t.Fatalf("conversations page kosong: %+v", convPage.Meta)
	}
	if convPage.Data.Conversations[0].ID != msg.ConversationID {
		t.Fatalf("conversation page tidak sesuai: %+v", convPage.Data.Conversations[0])
	}

	rec = do(handler, http.MethodPost, "/api/v1/messages/"+msg.ID+"/resend", nil, "", cookieA, csrfA, origins[0])
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("resend non-failed status=%d body=%s", rec.Code, rec.Body.String())
	}

	replyBody, replyType := multipartBody(t, map[string]string{"text": "Balasan lampiran"}, "balasan.txt", []byte("reply-bytes"))
	rec = do(handler, http.MethodPost, "/api/v1/conversations/"+msg.ConversationID+"/messages", replyBody, replyType, cookieA, csrfA, origins[0])
	if rec.Code != http.StatusAccepted {
		t.Fatalf("reply media status=%d body=%s", rec.Code, rec.Body.String())
	}
	var reply messageEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &reply); err != nil {
		t.Fatal(err)
	}
	var replyContent mediaContent
	if err := json.Unmarshal(reply.Data.Message.Content, &replyContent); err != nil {
		t.Fatal(err)
	}
	if replyContent.MediaName != "balasan.txt" || filepath.IsAbs(replyContent.MediaPath) {
		t.Fatalf("reply media tidak valid: %+v", replyContent)
	}

	_, err = pool.Exec(ctx, `
		UPDATE messages SET status = 'failed', failure_code = 'TEST', failure_reason = 'uji resend'
		WHERE id = $1::uuid`, msg.ID)
	if err != nil {
		t.Fatal(err)
	}
	rec = do(handler, http.MethodGet, "/api/v1/messages/"+msg.ID, nil, "", cookieA, "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("detail failed status=%d body=%s", rec.Code, rec.Body.String())
	}
	var failedDetail struct {
		Data struct {
			Message messaging.Message `json:"message"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &failedDetail); err != nil {
		t.Fatal(err)
	}
	if got := failedDetail.Data.Message.AllowedActions; len(got) != 2 || got[0] != "resend" || got[1] != "hide" {
		t.Fatalf("allowed_actions failed outbound=%v want [resend hide]", got)
	}
	rec = do(handler, http.MethodPost, "/api/v1/messages/"+msg.ID+"/resend", nil, "", cookieA, csrfA, origins[0])
	if rec.Code != http.StatusAccepted {
		t.Fatalf("resend media status=%d body=%s", rec.Code, rec.Body.String())
	}
	var resent messageEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &resent); err != nil {
		t.Fatal(err)
	}
	if resent.Data.Message.ID == msg.ID {
		t.Fatal("resend harus membuat pesan baru")
	}
	var resentContent mediaContent
	if err := json.Unmarshal(resent.Data.Message.Content, &resentContent); err != nil {
		t.Fatal(err)
	}
	if resentContent.MediaPath != content.MediaPath || resentContent.MediaName != content.MediaName {
		t.Fatalf("media tidak terbawa saat resend: %+v", resentContent)
	}
}
