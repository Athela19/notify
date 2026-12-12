package broadcast

import (
	"reflect"
	"testing"
)

func TestAllowedActionsFor(t *testing.T) {
	t.Parallel()
	cases := map[string][]string{
		"scheduled": {"edit_schedule", "cancel"},
		"queued":    {"cancel"},
		"running":   {"cancel"},
		"completed": {},
		"cancelled": {},
		"failed":    {},
		"draft":     {},
	}
	for status, want := range cases {
		if got := AllowedActionsFor(status); !reflect.DeepEqual(got, want) {
			t.Fatalf("status %s: got %v want %v", status, got, want)
		}
	}
}
