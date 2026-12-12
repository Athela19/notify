package admin

import (
	"strings"
	"testing"
)

func TestValidateReason(t *testing.T) {
	for _, tc := range []struct {
		reason string
		ok     bool
	}{
		{"123456789", false},
		{"1234567890", true},
		{strings.Repeat("a", 500), true},
		{strings.Repeat("a", 501), false},
		{"   alasan cukup panjang ini   ", true},
		{"pendek", false},
		{"", false},
	} {
		trimmed, err := ValidateReason(tc.reason)
		if tc.ok && err != nil {
			t.Fatalf("reason %q: unexpected err %v", tc.reason, err)
		}
		if !tc.ok && err == nil {
			t.Fatalf("reason %q: expected error, got %q", tc.reason, trimmed)
		}
	}
	if trimmed, _ := ValidateReason("   alasan cukup panjang ini   "); trimmed != "alasan cukup panjang ini" {
		t.Fatalf("trimmed=%q", trimmed)
	}
}

func TestValidateTenantStatus(t *testing.T) {
	for _, status := range []string{"active", "suspended"} {
		if _, err := ValidateTenantStatus(status); err != nil {
			t.Fatalf("status %s: %v", status, err)
		}
	}
	for _, status := range []string{"", "pending", "deleted", "ACTIVE"} {
		if _, err := ValidateTenantStatus(status); err == nil {
			t.Fatalf("status %q: expected error", status)
		}
	}
}

func TestClampPage(t *testing.T) {
	tests := []struct {
		inPage, inPerPage int
		wantPage, wantPer int
	}{
		{0, 0, 1, 10},
		{1, 10, 1, 10},
		{3, 1000, 3, 100},
		{-2, -5, 1, 10},
	}
	for _, tc := range tests {
		page, per := clampPage(tc.inPage, tc.inPerPage)
		if page != tc.wantPage || per != tc.wantPer {
			t.Fatalf("clampPage(%d,%d)=%d,%d want %d,%d", tc.inPage, tc.inPerPage, page, per, tc.wantPage, tc.wantPer)
		}
	}
}
