package messaging

import (
	"testing"
	"time"
)

func TestStaggeredRunAtBounds(t *testing.T) {
	base := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	minPace := 4 * time.Second
	jitter := 4 * time.Second
	for i := 0; i < 50; i++ {
		for _, rnd := range []float64{0, 0.5, 1} {
			got := staggeredRunAt(base, i, minPace, jitter, rnd)
			lo := base.Add(time.Duration(i) * minPace)
			hi := lo.Add(jitter)
			if got.Before(lo) || got.After(hi) {
				t.Fatalf("i=%d rnd=%v: got %v, ingin dalam [%v, %v]", i, rnd, got, lo, hi)
			}
		}
	}
}

func TestStaggeredRunAtFirstRecipient(t *testing.T) {
	base := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	if got := staggeredRunAt(base, 0, 4*time.Second, 4*time.Second, 0); !got.Equal(base) {
		t.Fatalf("penerima pertama dengan jitter 0 harus tepat di base, got %v", got)
	}
}

func TestEffectiveQueueLimitDefault(t *testing.T) {
	s := New(nil, nil)
	if got := s.effectiveQueueLimit(); got != defaultQueueLimit {
		t.Fatalf("default queue limit = %d, ingin %d", got, defaultQueueLimit)
	}
	s.SetQueueLimit(2500)
	if got := s.effectiveQueueLimit(); got != 2500 {
		t.Fatalf("queue limit override = %d, ingin 2500", got)
	}
	s.SetQueueLimit(0)
	if got := s.effectiveQueueLimit(); got != 2500 {
		t.Fatalf("queue limit 0 tidak boleh menimpa override, got %d", got)
	}
}
