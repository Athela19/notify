package queue

import (
	"testing"
	"time"
)

func TestPaceDueByDevice(t *testing.T) {
	w := NewWorker(nil, nil)
	now := time.Now()
	w.nextSendByDevice["device-a"] = now.Add(time.Second)
	if _, ok := w.nextSendByDevice["device-b"]; ok {
		t.Fatal("device-b tidak boleh ikut pace device-a")
	}
	if !w.nextSendByDevice["device-a"].After(now) {
		t.Fatal("device-a masih dalam masa pace")
	}
}

func TestJitterDurationBounds(t *testing.T) {
	for range 200 {
		got := jitterDuration(4 * time.Second)
		if got < 0 || got > 4*time.Second {
			t.Fatalf("jitter di luar batas: %v", got)
		}
	}
	if got := jitterDuration(0); got != 0 {
		t.Fatalf("jitter nol harus 0, got %v", got)
	}
}

func TestBreakerTripsAfterConsecutiveDeviceFailures(t *testing.T) {
	w := NewWorker(nil, nil)
	w.pauseFails = 3
	for i := 0; i < 2; i++ {
		if w.noteDeviceResult("device-a", "PROVIDER_ERROR") {
			t.Fatal("breaker tidak boleh trip sebelum ambang")
		}
	}
	if !w.noteDeviceResult("device-a", "DEVICE_UNAVAILABLE") {
		t.Fatal("breaker harus trip pada kegagalan ke-3")
	}
	if got := w.consecFails["device-a"]; got != 0 {
		t.Fatalf("counter harus reset setelah trip, got %d", got)
	}
}

func TestBreakerResetsOnSuccessAndNonDeviceFailure(t *testing.T) {
	w := NewWorker(nil, nil)
	w.pauseFails = 3
	w.noteDeviceResult("device-a", "PROVIDER_ERROR")
	w.noteDeviceResult("device-a", "")
	w.noteDeviceResult("device-a", "PROVIDER_ERROR")
	w.noteDeviceResult("device-a", "RECIPIENT_NOT_ON_WHATSAPP")
	for i := 0; i < 2; i++ {
		if w.noteDeviceResult("device-a", "PROVIDER_ERROR") {
			t.Fatal("breaker tidak boleh trip: streak sudah reset")
		}
	}
	if !w.noteDeviceResult("device-a", "PROVIDER_ERROR") {
		t.Fatal("breaker harus trip setelah 3 kegagalan beruntun baru")
	}
}
