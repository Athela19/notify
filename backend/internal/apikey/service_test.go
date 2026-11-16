package apikey

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestGenerateAndParseKey(t *testing.T) {
	t.Parallel()

	prefix, secret, hash, err := generateKey()
	if err != nil {
		t.Fatal(err)
	}
	if len(prefix) != prefixLen {
		t.Fatalf("prefix len=%d", len(prefix))
	}
	if len(secret) != 43 {
		t.Fatalf("secret len=%d", len(secret))
	}
	if !verifySecret(hash, secret) {
		t.Fatal("generated hash does not verify")
	}
	if verifySecret(hash, secret+"x") {
		t.Fatal("wrong secret verified")
	}

	raw := keyScheme + prefix + "_" + secret
	gotPrefix, gotSecret, err := parseKey(raw)
	if err != nil {
		t.Fatal(err)
	}
	if gotPrefix != prefix || gotSecret != secret {
		t.Fatalf("parsed %q/%q, want %q/%q", gotPrefix, gotSecret, prefix, secret)
	}

	for _, input := range []string{
		"",
		"sk_test_" + prefix + "_" + secret,
		"sk_live_" + prefix,
		"sk_live_short_" + secret,
		"sk_live_" + prefix + "_",
	} {
		if _, _, err := parseKey(input); err == nil {
			t.Fatalf("parseKey(%q) succeeded", input)
		}
	}
}

func TestHashSecretDeterministic(t *testing.T) {
	t.Parallel()
	if hashSecret("secret") != hashSecret("secret") {
		t.Fatal("hash is not deterministic")
	}
	if hashSecret("secret") == hashSecret("secret2") {
		t.Fatal("different secrets produced the same hash")
	}
}

func TestValidateName(t *testing.T) {
	t.Parallel()
	if err := validateName("Integrasi Kasir"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"", strings.Repeat("a", 65)} {
		var validation ValidationError
		if err := validateName(name); !errors.As(err, &validation) {
			t.Fatalf("validateName(%q) err=%v", name, err)
		}
	}
}

func TestKeyExpired(t *testing.T) {
	t.Parallel()
	now := time.Now()
	if keyExpired(Key{}, now) {
		t.Fatal("nil expiry should not be expired")
	}
	past := now.Add(-time.Minute)
	if !keyExpired(Key{ExpiresAt: &past}, now) {
		t.Fatal("past expiry should be expired")
	}
	future := now.Add(time.Minute)
	if keyExpired(Key{ExpiresAt: &future}, now) {
		t.Fatal("future expiry should not be expired")
	}
}

func TestKeyLimiter(t *testing.T) {
	t.Parallel()
	limiter := newKeyLimiter(2, time.Minute)

	allowed, limit, remaining, _ := limiter.take("key")
	if !allowed || limit != 2 || remaining != 1 {
		t.Fatalf("first take allowed=%v limit=%d remaining=%d", allowed, limit, remaining)
	}
	allowed, _, remaining, _ = limiter.take("key")
	if !allowed || remaining != 0 {
		t.Fatalf("second take allowed=%v remaining=%d", allowed, remaining)
	}
	allowed, _, remaining, reset := limiter.take("key")
	if allowed || remaining != 0 || reset <= 0 {
		t.Fatalf("third take allowed=%v remaining=%d reset=%v", allowed, remaining, reset)
	}

	limiter.entries["key"].start = time.Now().Add(-2 * time.Minute)
	allowed, _, remaining, _ = limiter.take("key")
	if !allowed || remaining != 1 {
		t.Fatalf("reset window allowed=%v remaining=%d", allowed, remaining)
	}
}
