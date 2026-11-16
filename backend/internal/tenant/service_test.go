package tenant

import (
	"errors"
	"strings"
	"testing"
)

func TestNormalizeName(t *testing.T) {
	t.Parallel()
	if got := normalizeName("  Toko   Sumber   Rejeki  "); got != "Toko Sumber Rejeki" {
		t.Fatalf("normalizeName=%q", got)
	}
}

func TestValidateName(t *testing.T) {
	t.Parallel()
	if err := validateName("Toko"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, value := range []string{"", strings.Repeat("a", 81)} {
		var validation ValidationError
		if err := validateName(value); !errors.As(err, &validation) {
			t.Fatalf("value=%q err=%v, want ValidationError", value, err)
		}
	}
}

func TestValidateTimezone(t *testing.T) {
	t.Parallel()
	if err := validateTimezone("Asia/Jakarta"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, value := range []string{"", "Mars/Olympus"} {
		var validation ValidationError
		if err := validateTimezone(value); !errors.As(err, &validation) {
			t.Fatalf("value=%q err=%v, want ValidationError", value, err)
		}
	}
}

func TestValidateCountryCode(t *testing.T) {
	t.Parallel()
	for _, value := range []string{"62", "1", "1234"} {
		if err := validateCountryCode(value); err != nil {
			t.Fatalf("value=%q unexpected error: %v", value, err)
		}
	}
	for _, value := range []string{"", "12345", "+62", "ab"} {
		var validation ValidationError
		if err := validateCountryCode(value); !errors.As(err, &validation) {
			t.Fatalf("value=%q err=%v, want ValidationError", value, err)
		}
	}
}
