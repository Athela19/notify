package whatsapp

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestSensitiveKeywords(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"QR code ready", true},
		{"pair-success for device", true},
		{"noise key exchanged", true},
		{"identity key bundle", true},
		{"Signed PreKey uploaded", true},
		{"session established", true},
		{"adv secret rotated", true},
		{"sender key distribution", true},
		{"ciphertext frame", true},
		{"connected to whatsapp", false},
		{"heartbeat ok", false},
	}
	for _, tc := range cases {
		if got := sensitive(tc.in); got != tc.want {
			t.Fatalf("sensitive(%q)=%v want %v", tc.in, got, tc.want)
		}
	}
}

func TestSensitiveLongTokens(t *testing.T) {
	hex := "deadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeef"
	if !sensitive("token=" + hex) {
		t.Fatal("long hex should be sensitive")
	}
	b64 := "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	if !sensitive("blob " + b64) {
		t.Fatal("long base64 should be sensitive")
	}
}

func TestDebugfNeverEmitsRaw(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	l := &slogWA{log: log}
	l.Debugf("noise key %s", "super-secret-material-value-here")
	out := buf.String()
	if strings.Contains(out, "super-secret-material-value-here") {
		t.Fatalf("debug leaked raw args: %s", out)
	}
	if !strings.Contains(out, "[redacted]") {
		t.Fatalf("expected redacted debug log, got %s", out)
	}
}

func TestInfofRedactsKeywords(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo}))
	l := &slogWA{log: log}
	l.Infof("got QR payload %s", "abc")
	out := buf.String()
	if strings.Contains(out, "abc") || strings.Contains(out, "QR payload") {
		t.Fatalf("info should redact QR content: %s", out)
	}
	if !strings.Contains(out, "[redacted]") {
		t.Fatalf("expected redacted info log, got %s", out)
	}
}
