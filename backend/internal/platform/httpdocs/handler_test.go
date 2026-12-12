package httpdocs

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSwaggerServesUIAndEmbeddedSpec(t *testing.T) {
	t.Parallel()

	handler := New()

	tests := []struct {
		path        string
		status      int
		contains    string
		contentType string
	}{
		{path: "/swagger/", status: http.StatusOK, contains: "SwaggerUIBundle", contentType: "text/html"},
		{path: "/swagger/csrf-interceptor.js", status: http.StatusOK, contains: "notify_csrf", contentType: "text/javascript"},
		{path: "/swagger/openapi/openapi.yaml", status: http.StatusOK, contains: "openapi: 3.1.0", contentType: "application/yaml"},
		{path: "/swagger/openapi/paths/auth.yaml", status: http.StatusOK, contains: "verifyEmail", contentType: "application/yaml"},
		{path: "/swagger/openapi/components/schemas.yaml", status: http.StatusOK, contains: "SuccessResponse", contentType: "application/yaml"},
	}
	for _, tt := range tests {
		req := httptest.NewRequest(http.MethodGet, tt.path, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != tt.status {
			t.Fatalf("%s status=%d want=%d body=%s", tt.path, rec.Code, tt.status, rec.Body.String())
		}
		body, _ := io.ReadAll(rec.Result().Body)
		if !strings.Contains(string(body), tt.contains) {
			t.Fatalf("%s tidak memuat %q", tt.path, tt.contains)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, tt.contentType) {
			t.Fatalf("%s content-type=%q want %q", tt.path, ct, tt.contentType)
		}
	}
}

func TestSwaggerBundlesIntact(t *testing.T) {
	t.Parallel()

	want := map[string]string{
		"assets/swagger-ui-bundle.js":            "5c0c73d2bf8c38016aa15903abd4e275586d479a68082a0ded7c84eca01b7fbb",
		"assets/swagger-ui-standalone-preset.js": "cc6afcc01c7b96be2dc8bfa4336fbc6919c198e0892ac7abcc5fdb872e8cfc1d",
		"assets/csrf-interceptor.js":             "26ee53f8768e18e175305420245f4d88d01114d872f6869ff902ac27104faca1",
	}
	for name, hash := range want {
		body, err := assetsFS.ReadFile(name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		sum := sha256.Sum256(body)
		if got := hex.EncodeToString(sum[:]); got != hash {
			t.Fatalf("%s sha256=%s want %s (aset vendored berubah; perbarui hash bila disengaja)", name, got, hash)
		}
	}
}

func TestSwaggerRejectsNonGet(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodPost, "/swagger/", nil)
	rec := httptest.NewRecorder()
	New().ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status=%d want=%d", rec.Code, http.StatusMethodNotAllowed)
	}
}
