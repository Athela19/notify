package realtime

import (
	"log/slog"
	"testing"
	"time"
)

func TestHubReplayLastEvent(t *testing.T) {
	t.Parallel()
	h := NewHub(nil, slog.Default())
	h.fanout(Event{DeviceID: "d1", Type: "qr", Payload: "CODE"})

	ch, unsub := h.Subscribe("d1")
	defer unsub()

	select {
	case ev := <-ch:
		if ev.Type != "qr" || ev.Payload != "CODE" {
			t.Fatalf("replay=%+v", ev)
		}
	case <-time.After(time.Second):
		t.Fatal("expected replay")
	}
}

func TestTrySendPrefersLatest(t *testing.T) {
	t.Parallel()
	ch := make(chan Event, 1)
	ch <- Event{DeviceID: "d", Type: "status", Status: "old"}
	ok := trySend(ch, Event{DeviceID: "d", Type: "qr", Payload: "new"})
	if !ok {
		t.Fatal("expected send ok")
	}
	ev := <-ch
	if ev.Type != "qr" || ev.Payload != "new" {
		t.Fatalf("got=%+v", ev)
	}
}
