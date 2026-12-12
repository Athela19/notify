package device

import (
	"reflect"
	"testing"
)

func TestAllowedActionsFor(t *testing.T) {
	t.Parallel()
	cases := map[string][]string{
		"connected":    {"disconnect", "logout", "deactivate", "delete"},
		"disconnected": {"connect", "reconnect", "logout", "deactivate", "delete"},
		"suspended":    {"activate", "delete"},
		"pending":      {"connect", "delete"},
		"logged_out":   {"connect", "delete"},
		"error":        {"connect", "delete"},
		"connecting":   {"connect", "delete"},
		"qr_pending":   {"connect", "delete"},
		"unknown":      {"delete"},
	}
	for status, want := range cases {
		if got := AllowedActionsFor(status); !reflect.DeepEqual(got, want) {
			t.Fatalf("status %s: got %v want %v", status, got, want)
		}
	}
}
