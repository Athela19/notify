package device

import (
	"errors"
	"testing"
)

func TestConnectAction(t *testing.T) {
	t.Parallel()
	cases := []struct {
		status      string
		idempotent  bool
		wantErr     error
	}{
		{"pending", false, nil},
		{"logged_out", false, nil},
		{"error", false, nil},
		{"disconnected", false, nil},
		{"connecting", false, nil},
		{"qr_pending", false, nil},
		{"connected", false, ErrAlreadyConnected},
		{"suspended", false, ErrInvalidState},
		{"weird", false, ErrInvalidState},
	}
	for _, tc := range cases {
		gotID, err := connectAction(tc.status)
		if gotID != tc.idempotent || !errors.Is(err, tc.wantErr) {
			t.Fatalf("%s: idempotent=%v err=%v want (%v, %v)", tc.status, gotID, err, tc.idempotent, tc.wantErr)
		}
	}
}
