package httpdocs

import (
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

func TestSwaggerRejectsNonGet(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodPost, "/swagger/", nil)
	rec := httptest.NewRecorder()
	New().ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status=%d want=%d", rec.Code, http.StatusMethodNotAllowed)
	}
}
