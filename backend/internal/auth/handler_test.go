package auth

import (
	"bytes"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFailHidesEmailErrorAndLogsCause(t *testing.T) {
	var logs bytes.Buffer
	h := &Handler{log: slog.New(slog.NewJSONHandler(&logs, nil))}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", nil)

	cause := errors.New("dial tcp 127.0.0.1:587: connect: connection refused")
	h.fail(rec, req, emailError("register", cause))

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
	body := rec.Body.String()
	if !strings.Contains(body, genericFailure) {
		t.Fatalf("response body does not contain generic failure: %s", body)
	}
	if strings.Contains(body, cause.Error()) {
		t.Fatalf("response body leaks internal cause: %s", body)
	}

	entry := logs.String()
	for _, want := range []string{"EMAIL_UNAVAILABLE", "register", cause.Error()} {
		if !strings.Contains(entry, want) {
			t.Fatalf("log entry missing %q: %s", want, entry)
		}
	}
}
