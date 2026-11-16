package broadcast

import (
	"errors"
	"strings"
	"testing"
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
