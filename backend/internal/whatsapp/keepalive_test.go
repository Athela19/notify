package whatsapp

import (
	"log/slog"
	"testing"
)

func TestFailCounter(t *testing.T) {
	t.Parallel()
	e := &Engine{fails: map[string]int{}, log: slog.Default()}
	if e.bumpFails("a") != 1 || e.bumpFails("a") != 2 {
		t.Fatal("bump")
	}
	e.clearFails("a")
	if e.bumpFails("a") != 1 {
		t.Fatal("clear")
	}
}
