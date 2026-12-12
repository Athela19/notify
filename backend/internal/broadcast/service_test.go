package broadcast

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestValidateRecipientStatus(t *testing.T) {
	t.Parallel()
	for _, status := range []string{"", "pending", "queued", "sent", "failed", "skipped"} {
		if err := validateRecipientStatus(status); err != nil {
			t.Fatalf("status=%q err=%v", status, err)
		}
	}
	var validation ValidationError
	if err := validateRecipientStatus("unknown"); !errors.As(err, &validation) {
		t.Fatalf("err=%v, want ValidationError", err)
	}
}

func TestValidateScheduleTime(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	for _, at := range []time.Time{
		now.Add(2 * time.Minute),
		now.AddDate(1, 0, 0),
	} {
		if err := validateScheduleTime(at, now); err != nil {
			t.Fatalf("at=%s err=%v", at, err)
		}
	}
	for _, at := range []time.Time{
		now,
		now.Add(30 * time.Second),
		now.Add(-time.Hour),
		now.AddDate(1, 0, 1),
		now.AddDate(2, 0, 0),
	} {
		var validation ValidationError
		if err := validateScheduleTime(at, now); !errors.As(err, &validation) {
			t.Fatalf("at=%s err=%v, want ValidationError", at, err)
		}
	}
}

func TestValidateQueryLength(t *testing.T) {
	t.Parallel()
	if err := validateQuery(strings.Repeat("a", 100)); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var validation ValidationError
	if err := validateQuery(strings.Repeat("a", 101)); !errors.As(err, &validation) {
		t.Fatalf("err=%v, want ValidationError", err)
	}
}
