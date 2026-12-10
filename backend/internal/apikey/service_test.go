package apikey

import (
	"context"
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

func TestKeyLimiterDelegatesToLimits(t *testing.T) {
	t.Parallel()
	svc := New(nil, nil)
	ctx := context.Background()
	allowed, limit, remaining, _, err := svc.TakeAPIKeyLimit(ctx, "tenant", "key", false)
	if err != nil || !allowed || limit != 120 || remaining != 119 {
		t.Fatalf("write take allowed=%v limit=%d remaining=%d err=%v", allowed, limit, remaining, err)
	}
	allowed, limit, remaining, _, err = svc.TakeAPIKeyLimit(ctx, "tenant", "key", true)
	if err != nil || !allowed || limit != 300 || remaining != 299 {
		t.Fatalf("read take allowed=%v limit=%d remaining=%d err=%v", allowed, limit, remaining, err)
	}
}
