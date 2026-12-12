package messaging

import "testing"

func TestNormalizePhone(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in, cc, want string
	}{
		{"081200000001", "62", "6281200000001"},
		{"+62 812-0000-0001", "62", "6281200000001"},
		{"6281200000001", "62", "6281200000001"},
	}
	for _, tc := range cases {
		got, err := normalizePhone(tc.in, tc.cc)
		if err != nil {
			t.Fatalf("%q: %v", tc.in, err)
		}
		if got != tc.want {
			t.Fatalf("%q: got %s want %s", tc.in, got, tc.want)
		}
	}
}

func TestCanAdvance(t *testing.T) {
	t.Parallel()
	if !canAdvance("sent", "delivered") {
		t.Fatal("sent→delivered")
	}
	if !canAdvance("sent", "read") {
		t.Fatal("sent→read skip")
	}
	if canAdvance("read", "delivered") {
		t.Fatal("read→delivered should fail")
	}
	if canAdvance("failed", "sent") {
		t.Fatal("failed→sent should fail")
	}
}
