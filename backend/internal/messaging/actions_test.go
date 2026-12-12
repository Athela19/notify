package messaging

import (
	"reflect"
	"testing"
)

func TestAllowedActionsFor(t *testing.T) {
	t.Parallel()
	if got := AllowedActionsFor("failed", "outbound"); !reflect.DeepEqual(got, []string{"resend", "hide"}) {
		t.Fatalf("failed outbound: got %v", got)
	}
	for _, tc := range [][2]string{
		{"failed", "inbound"},
		{"sent", "outbound"},
		{"queued", "outbound"},
		{"received", "inbound"},
	} {
		if got := AllowedActionsFor(tc[0], tc[1]); !reflect.DeepEqual(got, []string{"hide"}) {
			t.Fatalf("%s %s: got %v", tc[0], tc[1], got)
		}
	}
}
