package webhook

import (
	"encoding/hex"
	"strings"
	"testing"
	"time"
)

func testKey(t *testing.T) []byte {
	t.Helper()
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i + 1)
	}
	return key
}

func TestEncryptDecryptSecret(t *testing.T) {
	t.Parallel()
	key := testKey(t)
	encrypted, err := encryptSecret(key, []byte("super-secret"))
	if err != nil {
		t.Fatal(err)
	}
	plain, err := decryptSecret(key, encrypted)
	if err != nil {
		t.Fatal(err)
	}
	if string(plain) != "super-secret" {
		t.Fatalf("plain=%q", plain)
	}
	encrypted[len(encrypted)-1] ^= 0xff
	if _, err := decryptSecret(key, encrypted); err == nil {
		t.Fatal("tampered ciphertext decrypted")
	}
}

func TestGenerateSecret(t *testing.T) {
	t.Parallel()
	secret, err := generateSecret()
	if err != nil {
		t.Fatal(err)
	}
	if len(secret) != 64 {
		t.Fatalf("secret length=%d", len(secret))
	}
	if _, err := hex.DecodeString(secret); err != nil {
		t.Fatalf("secret is not hex: %v", err)
	}
	other, err := generateSecret()
	if err != nil {
		t.Fatal(err)
	}
	if secret == other {
		t.Fatal("generated duplicate secrets")
	}
}

func TestDecodeKey(t *testing.T) {
	t.Parallel()
	valid := strings.Repeat("ab", 32)
	key, err := decodeKey(valid)
	if err != nil {
		t.Fatal(err)
	}
	if len(key) != 32 {
		t.Fatalf("key length=%d", len(key))
	}
	for _, input := range []string{"", "abcd", strings.Repeat("zz", 32), strings.Repeat("ab", 31)} {
		if _, err := decodeKey(input); err == nil {
			t.Fatalf("decodeKey(%q) succeeded", input)
		}
	}
}

func TestSignatureValues(t *testing.T) {
	t.Parallel()
	body := []byte(`{"ok":true}`)
	values := signatureValues("secret", nil, nil, "1700000000", body)
	if len(values) != 1 {
		t.Fatalf("values=%v", values)
	}
	if !strings.HasPrefix(values[0], "v1=") {
		t.Fatalf("signature=%q", values[0])
	}
	if values[0] == signatureValues("secret2", nil, nil, "1700000000", body)[0] {
		t.Fatal("different secrets produced the same signature")
	}

	rotated := time.Now().Add(-time.Hour)
	values = signatureValues("new", []byte("old"), &rotated, "1700000000", body)
	if len(values) != 2 {
		t.Fatalf("rotation signatures=%v", values)
	}
	old := time.Now().Add(-25 * time.Hour)
	values = signatureValues("new", []byte("old"), &old, "1700000000", body)
	if len(values) != 1 {
		t.Fatalf("expired previous secret still signed: %v", values)
	}
}

func TestNormalizeEvents(t *testing.T) {
	t.Parallel()
	events, err := normalizeEvents([]string{"message.read", "device.connected", "message.read"})
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 || events[0] != "device.connected" || events[1] != "message.read" {
		t.Fatalf("events=%v", events)
	}
	for _, input := range [][]string{nil, {}, {"unknown.event"}, {EventTest}} {
		if _, err := normalizeEvents(input); err == nil {
			t.Fatalf("normalizeEvents(%v) succeeded", input)
		}
	}
}

func TestRetryDelay(t *testing.T) {
	t.Parallel()
	tests := map[int]time.Duration{
		1: 30 * time.Second,
		2: 2 * time.Minute,
		3: 10 * time.Minute,
		4: time.Hour,
		5: 6 * time.Hour,
	}
	for attempt, want := range tests {
		if got := retryDelay(attempt); got != want {
			t.Fatalf("retryDelay(%d)=%v want %v", attempt, got, want)
		}
	}
}

func TestSanitizeSnippet(t *testing.T) {
	t.Parallel()
	if got := sanitizeSnippet("  hello  "); got != "hello" {
		t.Fatalf("snippet=%q", got)
	}
	got := sanitizeSnippet(strings.Repeat("a", maxResponseSnippet+100))
	if len(got) != maxResponseSnippet {
		t.Fatalf("snippet length=%d", len(got))
	}
}
