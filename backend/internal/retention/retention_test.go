package retention

import (
	"testing"
	"time"
)

func TestNormalizeOptions(t *testing.T) {
	t.Parallel()
	opts := normalize(Options{Enabled: true})
	if opts.Interval != 6*time.Hour || opts.Batch != 1000 {
		t.Fatalf("defaults=%+v", opts)
	}
	if opts.MessagesDays != 30 || opts.JobsDays != 7 || opts.AuditDays != 365 {
		t.Fatalf("default days=%+v", opts)
	}
	if !opts.Enabled {
		t.Fatal("enabled should stay true")
	}

	opts = normalize(Options{
		Interval: -time.Second, Batch: 50000, MessagesDays: -1,
		JobsDays: 0, DeliveriesDays: 0, AuditDays: 0, SessionsDays: 0, TokensDays: 0,
	})
	if opts.Interval != 6*time.Hour || opts.Batch != 10000 {
		t.Fatalf("clamped=%+v", opts)
	}
	if opts.MessagesDays != 30 || opts.JobsDays != 7 || opts.AuditDays != 365 {
		t.Fatalf("day fallback=%+v", opts)
	}

	opts = normalize(Options{Enabled: false, MessagesDays: 1, Batch: 2})
	if opts.Enabled || opts.MessagesDays != 1 || opts.Batch != 2 {
		t.Fatalf("explicit=%+v", opts)
	}
}

func TestCutoffUsesUTCDays(t *testing.T) {
	t.Parallel()
	runner := &Runner{opts: normalize(Options{MessagesDays: 30})}
	now := time.Date(2026, 11, 17, 12, 0, 0, 0, time.UTC)
	want := time.Date(2026, 10, 18, 12, 0, 0, 0, time.UTC)
	if got := runner.cutoff(now, runner.opts.MessagesDays); !got.Equal(want) {
		t.Fatalf("cutoff=%v want %v", got, want)
	}
}
