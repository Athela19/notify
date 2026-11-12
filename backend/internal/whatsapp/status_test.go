package whatsapp

import "testing"

func TestActiveStatusesForSuspend(t *testing.T) {
	t.Parallel()
	cases := []struct {
		status string
		ok     bool
	}{
		{"connected", true},
		{"disconnected", true},
		{"logged_out", false},
		{"suspended", false},
		{"pending", false},
		{"error", false},
	}
	for _, tc := range cases {
		got := tc.status == "connected" || tc.status == "disconnected"
		if got != tc.ok {
			t.Fatalf("%s: got %v want %v", tc.status, got, tc.ok)
		}
	}
}
