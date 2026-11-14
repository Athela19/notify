package whatsapp

import (
	"testing"
	"time"
)

func TestReconnBackoffGrowsAndCaps(t *testing.T) {
	t.Parallel()
	prev := time.Duration(0)
	for fails := 1; fails <= 12; fails++ {
		d := reconnBackoff(fails)
		if d < time.Second {
			t.Fatalf("fails=%d backoff=%s too small", fails, d)
		}
		if d > 5*time.Minute+time.Second {
			t.Fatalf("fails=%d backoff=%s exceeds cap+jitter", fails, d)
		}
		if fails > 1 && fails <= 8 && d+time.Second < prev {
			// jitter can make occasional dips; allow 1s slack
			t.Fatalf("fails=%d backoff=%s shrank vs prev=%s", fails, d, prev)
		}
		prev = d
	}
}

func TestReconnDueAndSchedule(t *testing.T) {
	t.Parallel()
	e := &Engine{reconn: map[string]*reconnState{}}
	id := "00000000-0000-0000-0000-000000000001"
	if !e.reconnDue(id) {
		t.Fatal("expected due when empty")
	}
	e.scheduleReconn(id)
	if e.reconnDue(id) {
		t.Fatal("expected not due immediately after schedule")
	}
	e.reconnMu.Lock()
	e.reconn[id].next = time.Now().Add(-time.Second)
	e.reconnMu.Unlock()
	if !e.reconnDue(id) {
		t.Fatal("expected due after next in past")
	}
	e.clearReconn(id)
	if !e.reconnDue(id) {
		t.Fatal("expected due after clear")
	}
}
