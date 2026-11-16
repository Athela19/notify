package queue

import (
	"testing"
	"time"
)

func TestParseSend(t *testing.T) {
	t.Parallel()
	p, err := ParseSend([]byte(`{"message_id":"a","device_id":"b","to":"62","text":"hi"}`))
	if err != nil {
		t.Fatal(err)
	}
	if p.MessageID != "a" || p.DeviceID != "b" || p.To != "62" || p.Text != "hi" {
		t.Fatalf("%+v", p)
	}
}

func TestSuspendDecision(t *testing.T) {
	t.Parallel()
	base := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		created   time.Time
		now       time.Time
		wantDelay bool
		wantFail  bool
	}{
		{
			name:      "under_24h_returns_delay",
			created:   base,
			now:       base.Add(12 * time.Hour),
			wantDelay: true,
			wantFail:  false,
		},
		{
			name:      "exactly_24h_returns_fail",
			created:   base,
			now:       base.Add(24 * time.Hour),
			wantDelay: false,
			wantFail:  true,
		},
		{
			name:      "over_24h_returns_fail",
			created:   base,
			now:       base.Add(25 * time.Hour),
			wantDelay: false,
			wantFail:  true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			delay, fail := suspendDecision(tc.created, tc.now)
			if delay != tc.wantDelay {
				t.Errorf("delay = %v, want %v", delay, tc.wantDelay)
			}
			if fail != tc.wantFail {
				t.Errorf("fail = %v, want %v", fail, tc.wantFail)
			}
		})
	}
}
