package whatsapp

import "testing"

func TestSuspendableStatus(t *testing.T) {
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
		{"connecting", false},
		{"qr_pending", false},
		{"", false},
	}
	for _, tc := range cases {
		if got := suspendableStatus(tc.status); got != tc.ok {
			t.Fatalf("%s: suspendableStatus=%v want %v", tc.status, got, tc.ok)
		}
	}
	// Daftar yang dipakai SQL suspendIfActive harus persis sama dengan
	// predikat kanonis: tidak boleh ada status di daftar yang predikatnya
	// false, dan tidak boleh ada duplikat.
	seen := map[string]bool{}
	for _, status := range suspendableStatuses {
		if !suspendableStatus(status) {
			t.Fatalf("status %q ada di suspendableStatuses tetapi suspendableStatus=false", status)
		}
		if seen[status] {
			t.Fatalf("status %q duplikat di suspendableStatuses", status)
		}
		seen[status] = true
	}
	if len(seen) != len(suspendableStatuses) {
		t.Fatalf("suspendableStatuses=%v tidak konsisten", suspendableStatuses)
	}
}
