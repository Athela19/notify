package dashboard

import (
	"testing"
	"time"
)

func TestPeriodRange(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 3, 15, 14, 30, 0, 0, loc)

	from, to, err := periodRange(PeriodToday, loc, now)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := from.Format(time.RFC3339), "2026-03-15T00:00:00+07:00"; got != want {
		t.Fatalf("today from=%s want %s", got, want)
	}
	if got, want := to.Format(time.RFC3339), "2026-03-16T00:00:00+07:00"; got != want {
		t.Fatalf("today to=%s want %s", got, want)
	}

	from, to, err = periodRange(Period7d, loc, now)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := from.Format("2006-01-02"), "2026-03-09"; got != want {
		t.Fatalf("7d from=%s want %s", got, want)
	}
	if got, want := to.Format("2006-01-02"), "2026-03-16"; got != want {
		t.Fatalf("7d to=%s want %s", got, want)
	}

	from, _, err = periodRange(Period30d, loc, now)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := from.Format("2006-01-02"), "2026-02-14"; got != want {
		t.Fatalf("30d from=%s want %s", got, want)
	}

	if _, _, err := periodRange("year", loc, now); err != ErrInvalidPeriod {
		t.Fatalf("want ErrInvalidPeriod, got %v", err)
	}
}

func TestMonthRangeTenantTimezone(t *testing.T) {
	jakarta, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatal(err)
	}
	// 2026-03-01 00:30 di Jakarta masih 2026-02-28 di UTC; bulan mengikuti tenant.
	now := time.Date(2026, 3, 1, 0, 30, 0, 0, jakarta)
	start, next := monthRange(now)
	if got, want := start.Format("2006-01-02"), "2026-03-01"; got != want {
		t.Fatalf("start=%s want %s", got, want)
	}
	if got, want := next.Format("2006-01-02"), "2026-04-01"; got != want {
		t.Fatalf("next=%s want %s", got, want)
	}
	if start.Location() != jakarta {
		t.Fatalf("location=%v want Asia/Jakarta", start.Location())
	}

	dec := time.Date(2026, 12, 15, 12, 0, 0, 0, jakarta)
	start, next = monthRange(dec)
	if got, want := start.Format("2006-01-02"), "2026-12-01"; got != want {
		t.Fatalf("dec start=%s want %s", got, want)
	}
	if got, want := next.Format("2006-01-02"), "2027-01-01"; got != want {
		t.Fatalf("dec next=%s want %s", got, want)
	}
}

func TestCostCurrentMonth(t *testing.T) {
	tests := []struct {
		outbound int64
		price    int64
		want     int64
	}{
		{100, 500, 50000},
		{1234, 500, 617000},
		{0, 500, 0},
		{10, 0, 0},
		{10, -1, 0},
		{-5, 500, 0},
	}
	for _, tc := range tests {
		if got := costCurrentMonth(tc.outbound, tc.price); got != tc.want {
			t.Fatalf("costCurrentMonth(%d, %d)=%d want %d", tc.outbound, tc.price, got, tc.want)
		}
	}
}

func TestMessageActivity(t *testing.T) {
	title, typ, ok := messageActivity("outbound", "sent")
	if !ok || typ != "message.sent" || title == "" {
		t.Fatalf("sent: ok=%v typ=%s title=%s", ok, typ, title)
	}
	title, typ, ok = messageActivity("inbound", "received")
	if !ok || typ != "message.received" {
		t.Fatalf("received: ok=%v typ=%s title=%s", ok, typ, title)
	}
	title, typ, ok = messageActivity("outbound", "failed")
	if !ok || typ != "message.failed" {
		t.Fatalf("failed: ok=%v typ=%s title=%s", ok, typ, title)
	}
	if _, _, ok := messageActivity("outbound", "queued"); ok {
		t.Fatal("queued should be skipped")
	}
}
