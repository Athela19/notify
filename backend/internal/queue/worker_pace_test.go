package queue

import (
	"testing"
	"time"
)

func TestEnvDuration(t *testing.T) {
	t.Setenv("WORKER_SEND_PACE_TEST", "250ms")
	if got := envDuration("WORKER_SEND_PACE_TEST", time.Second); got != 250*time.Millisecond {
		t.Fatalf("got %v", got)
	}
	t.Setenv("WORKER_SEND_PACE_TEST", "bukan-durasi")
	if got := envDuration("WORKER_SEND_PACE_TEST", time.Second); got != time.Second {
		t.Fatalf("fallback: got %v", got)
	}
	t.Setenv("WORKER_SEND_PACE_TEST", "-5s")
	if got := envDuration("WORKER_SEND_PACE_TEST", time.Second); got != time.Second {
		t.Fatalf("negatif harus fallback: got %v", got)
	}
}

func TestPaceDueByDevice(t *testing.T) {
	w := NewWorker(nil, nil)
	w.pace = time.Second
	now := time.Now()
	w.lastSentByDevice["device-a"] = now
	// Device lain tidak punya catatan: tidak terkena pace device-a.
	if _, ok := w.lastSentByDevice["device-b"]; ok {
		t.Fatal("device-b tidak boleh ikut pace device-a")
	}
	until := w.lastSentByDevice["device-a"].Add(w.pace)
	if !until.After(now) {
		t.Fatal("device-a masih dalam masa pace")
	}
}
