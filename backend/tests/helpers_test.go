package tests

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/auth"
	"notifwa/internal/auth/mailer"
	"notifwa/internal/platform/realtime"
)

var (
	dotenvOnce sync.Once
	dotenvVals map[string]string
)

func loadDotenv() map[string]string {
	dotenvOnce.Do(func() {
		dotenvVals = map[string]string{}
		dir, err := os.Getwd()
		if err != nil {
			return
		}
		for i := 0; i < 4; i++ {
			data, err := os.ReadFile(filepath.Join(dir, ".env"))
			if err == nil {
				for _, line := range strings.Split(string(data), "\n") {
					line = strings.TrimSpace(line)
					if line == "" || strings.HasPrefix(line, "#") {
						continue
					}
					key, val, ok := strings.Cut(line, "=")
					if !ok {
						continue
					}
					dotenvVals[strings.TrimSpace(key)] = strings.Trim(strings.TrimSpace(val), `"'`)
				}
				return
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				return
			}
			dir = parent
		}
	})
	return dotenvVals
}

func testDSN(t *testing.T) string {
	t.Helper()
	keys := []string{"TEST_DATABASE_URL", "DATABASE_URL"}
	for _, key := range keys {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			return v
		}
	}
	vals := loadDotenv()
	for _, key := range keys {
		if v := strings.TrimSpace(vals[key]); v != "" {
			return v
		}
	}
	t.Skip("TEST_DATABASE_URL / DATABASE_URL tidak diisi")
	return ""
}

type captureMailer struct {
	mu    sync.Mutex
	codes map[string]string
	kinds map[string]mailer.Kind
}

func newCaptureMailer() *captureMailer {
	return &captureMailer{codes: map[string]string{}, kinds: map[string]mailer.Kind{}}
}

func (m *captureMailer) SendOTP(_ context.Context, to, code string, kind mailer.Kind, _ time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.codes[to] = code
	m.kinds[to] = kind
	return nil
}

func (m *captureMailer) code(to string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.codes[to]
}

func (m *captureMailer) kind(to string) mailer.Kind {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.kinds[to]
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func sessionCookies(tokens auth.Tokens) (csrf, cookie string) {
	return tokens.CSRF, auth.AccessCookie + "=" + tokens.Access + "; " + auth.CSRFCookie + "=" + tokens.CSRF
}

func do(h http.Handler, method, path string, body io.Reader, contentType, cookie, csrf, origin string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, body)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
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

func doJSON(h http.Handler, method, path, body, cookie, csrf, origin string) *httptest.ResponseRecorder {
	var reader io.Reader
	contentType := ""
	if body != "" {
		reader = strings.NewReader(body)
		contentType = "application/json"
	}
	return do(h, method, path, reader, contentType, cookie, csrf, origin)
}

func multipartBody(t *testing.T, fields map[string]string, filename string, content []byte) (*bytes.Buffer, string) {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for key, value := range fields {
		if err := w.WriteField(key, value); err != nil {
			t.Fatal(err)
		}
	}
	header := make(textproto.MIMEHeader)
	switch filepath.Ext(filename) {
	case ".png":
		header.Set("Content-Type", "image/png")
	case ".pdf":
		header.Set("Content-Type", "application/pdf")
	default:
		header.Set("Content-Type", "application/octet-stream")
	}
	header.Set("Content-Disposition", `form-data; name="file"; filename="`+filename+`"`)
	part, err := w.CreatePart(header)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return &buf, w.FormDataContentType()
}

func cleanupTenant(pool *pgxpool.Pool, tenantID string) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	if err := realtime.Ensure(ctx, pool); err != nil {
		panic(fmt.Sprintf("cleanupTenant: realtime.Ensure: %v", err))
	}

	statements := []string{
		`DELETE FROM rate_limit_counters c WHERE EXISTS (SELECT 1 FROM api_keys k WHERE k.tenant_id = $1::uuid AND (c.bucket = 'apikey:' || k.id::text OR c.bucket = 'apikey:' || k.id::text || ':read'))`,
		`DELETE FROM device_bus_events WHERE tenant_id = $1::uuid`,
		`DELETE FROM webhook_deliveries WHERE tenant_id = $1::uuid`,
		`DELETE FROM webhook_endpoints WHERE tenant_id = $1::uuid`,
		`DELETE FROM webhook_events WHERE tenant_id = $1::uuid`,
		`DELETE FROM audit_logs WHERE tenant_id = $1::uuid`,
		`DELETE FROM broadcast_recipients WHERE tenant_id = $1::uuid`,
		`DELETE FROM broadcasts WHERE tenant_id = $1::uuid`,
		`DELETE FROM api_keys WHERE tenant_id = $1::uuid`,
		`DELETE FROM jobs WHERE tenant_id = $1::uuid`,
		`DELETE FROM idempotency_keys WHERE tenant_id = $1::uuid`,
		`DELETE FROM message_status_events WHERE message_id IN (SELECT id FROM messages WHERE tenant_id = $1::uuid)`,
		`DELETE FROM messages WHERE tenant_id = $1::uuid`,
		`DELETE FROM conversations WHERE tenant_id = $1::uuid`,
		`DELETE FROM contact_avatars WHERE tenant_id = $1::uuid`,
		`DELETE FROM contacts WHERE tenant_id = $1::uuid`,
		`DELETE FROM usage_counters WHERE tenant_id = $1::uuid`,
		`DELETE FROM tenant_settings WHERE tenant_id = $1::uuid`,
		`DELETE FROM devices WHERE tenant_id = $1::uuid`,
		`DELETE FROM auth_tokens WHERE user_id IN (SELECT id FROM users WHERE tenant_id = $1::uuid)`,
		`DELETE FROM auth_sessions WHERE user_id IN (SELECT id FROM users WHERE tenant_id = $1::uuid)`,
		`DELETE FROM users WHERE tenant_id = $1::uuid`,
		`DELETE FROM tenants WHERE id = $1::uuid`,
	}
	for _, stmt := range statements {
		if _, err := pool.Exec(ctx, stmt, tenantID); err != nil {
			panic(fmt.Sprintf("cleanupTenant: gagal menjalankan %q untuk tenant %s: %v", stmt, tenantID, err))
		}
	}
}
