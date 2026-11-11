package auth

import (
	"testing"
	"time"
)

func TestLimiter(t *testing.T) {
	l := newLimiter()

	for i := 0; i < 3; i++ {
		ok, remaining, _ := l.hit("key", 3, time.Minute)
		if !ok {
			t.Fatalf("hit %d ditolak", i+1)
		}
		if remaining != 2-i {
			t.Fatalf("remaining=%d want=%d", remaining, 2-i)
		}
	}

	ok, _, retry := l.hit("key", 3, time.Minute)
	if ok {
		t.Fatal("hit melebihi limit diterima")
	}
	if retry <= 0 || retry > time.Minute {
		t.Fatalf("retry=%v tidak valid", retry)
	}

	l.reset("key")
	if count := l.count("key", time.Minute); count != 0 {
		t.Fatalf("count=%d setelah reset", count)
	}
}
