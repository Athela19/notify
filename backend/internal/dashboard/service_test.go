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
