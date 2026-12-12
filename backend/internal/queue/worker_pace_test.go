package queue

import (
	"testing"
	"time"
)

func TestPaceUntilByDevice(t *testing.T) {
	w := NewWorker(nil, nil)
	now := time.Now()

	// Device yang belum pernah dijadwalkan tidak dalam masa pace.
	if until, paced := w.paceUntil("device-a"); paced || !until.IsZero() {
		t.Fatalf("device tanpa jadwal: until=%v paced=%v, want zero/false", until, paced)
	}

	// Device dengan jadwal masa depan masih dalam masa pace.
	future := now.Add(time.Second)
	w.nextSendByDevice["device-a"] = future
	until, paced := w.paceUntil("device-a")
	if !paced || !until.Equal(future) {
		t.Fatalf("device-a: until=%v paced=%v, want %v/true", until, paced, future)
	}

	// Jadwal device lain tidak memengaruhi device yang tidak dijadwalkan.
	if _, paced := w.paceUntil("device-b"); paced {
		t.Fatal("device-b tidak boleh ikut pace device-a")
	}

	// Jadwal yang sudah lewat bukan lagi masa pace.
	w.nextSendByDevice["device-a"] = now.Add(-time.Second)
	if until, paced := w.paceUntil("device-a"); paced || !until.IsZero() {
		t.Fatalf("jadwal lampau: until=%v paced=%v, want zero/false", until, paced)
	}

	// Worker dengan map pace nil (tanpa NewWorker) juga tidak paced.
	bare := &Worker{}
	if _, paced := bare.paceUntil("device-a"); paced {
		t.Fatal("worker tanpa map pace tidak boleh menahan kirim")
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
