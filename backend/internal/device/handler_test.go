package device

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"notifwa/internal/auth"
	"notifwa/internal/platform/httpapi"
)

func TestNormalizeName(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"  Nomor   Utama  ", "Nomor Utama", false},
		{"A", "A", false},
		{"", "", true},
		{"   ", "", true},
		{strings.Repeat("a", 65), "", true},
		{strings.Repeat("あ", 64), strings.Repeat("あ", 64), false},
	}
	for _, tc := range cases {
		got, err := normalizeName(tc.in)
		if tc.wantErr {
			if err == nil {
				t.Fatalf("normalizeName(%q) expected error", tc.in)
			}
			continue
		}
		if err != nil {
			t.Fatalf("normalizeName(%q): %v", tc.in, err)
		}
		if got != tc.want {
			t.Fatalf("normalizeName(%q)=%q want %q", tc.in, got, tc.want)
		}
	}
}

func TestValidUUID(t *testing.T) {
	t.Parallel()
	if !validUUID("550e8400-e29b-41d4-a716-446655440000") {
		t.Fatal("valid uuid rejected")
	}
	if validUUID("not-a-uuid") {
		t.Fatal("invalid uuid accepted")
	}
	if validUUID("550e8400e29b41d4a716446655440000") {
		t.Fatal("uuid without dashes accepted")
	}
}

func TestFailMapsErrors(t *testing.T) {
	t.Parallel()
	h := &Handler{log: slog.New(slog.NewTextHandler(io.Discard, nil))}

	cases := []struct {
		err    error
		status int
		code   string
		msg    string
	}{
		{invalid("name", "Nama device sudah dipakai."), http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Periksa kembali data Anda."},
		{ErrEmailNotVerified, http.StatusForbidden, "EMAIL_NOT_VERIFIED", "Email belum diverifikasi. Verifikasi email terlebih dahulu."},
		{ErrAlreadyConnected, http.StatusUnprocessableEntity, "DEVICE_ALREADY_CONNECTED", "Device sudah terhubung. Putuskan dulu bila ingin pairing ulang."},
		{ErrInvalidState, http.StatusUnprocessableEntity, "DEVICE_INVALID_STATE", "Status device tidak memungkinkan Connect saat ini."},
		{ErrNotFound, http.StatusNotFound, "NOT_FOUND", "Data tidak ditemukan."},
		{errors.New("boom"), http.StatusInternalServerError, "INTERNAL_ERROR", httpapi.GenericFailure},
	}

	for _, tc := range cases {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/devices", nil)
		h.fail(rec, req, tc.err)
		if rec.Code != tc.status {
			t.Fatalf("%v status=%d want %d", tc.err, rec.Code, tc.status)
		}
		var body httpapi.ErrorResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if body.Error.Code != tc.code || body.Error.Message != tc.msg {
			t.Fatalf("%v body=%+v", tc.err, body.Error)
		}
		if strings.Contains(rec.Body.String(), "boom") {
			t.Fatal("internal error leaked")
		}
	}
}

func TestDecodeRejectsUnknownFields(t *testing.T) {
	t.Parallel()
	h := &Handler{log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/devices", bytes.NewBufferString(`{"name":"A","extra":1}`))
	var body createRequest
	if h.decode(rec, req, &body) {
		t.Fatal("expected decode failure")
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "INVALID_BODY") {
		t.Fatalf("body=%s", rec.Body.String())
	}
}

func TestRequiresVerifiedEmail(t *testing.T) {
	t.Parallel()
	svc := &Service{log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	unverified := auth.User{ID: "u", EmailVerifiedAt: nil}
	tenant := auth.Tenant{ID: "t"}

	if _, err := svc.Create(t.Context(), unverified, tenant, CreateInput{Name: "A"}, Meta{}); !errors.Is(err, ErrEmailNotVerified) {
		t.Fatalf("create err=%v", err)
	}
	if _, err := svc.List(t.Context(), unverified, tenant.ID, ListFilter{}); !errors.Is(err, ErrEmailNotVerified) {
		t.Fatalf("list err=%v", err)
	}
	if err := svc.Delete(t.Context(), unverified, tenant, "550e8400-e29b-41d4-a716-446655440000", Meta{}); !errors.Is(err, ErrEmailNotVerified) {
		t.Fatalf("delete err=%v", err)
	}
	if _, err := svc.Connect(t.Context(), unverified, tenant, "550e8400-e29b-41d4-a716-446655440000", Meta{}); !errors.Is(err, ErrEmailNotVerified) {
		t.Fatalf("connect err=%v", err)
	}

	now := time.Now()
	_, err := svc.Create(t.Context(), auth.User{ID: "u", EmailVerifiedAt: &now}, tenant, CreateInput{Name: ""}, Meta{})
	var ve ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("err=%v", err)
	}
}
