package auth

import (
	"sync"
	"time"
)

type limiter struct {
	mu      sync.Mutex
	hits    map[string][]time.Time
	maxKeys int
}

func newLimiter() *limiter {
	return &limiter{hits: map[string][]time.Time{}, maxKeys: 20_000}
}

// hit mencatat percobaan bila masih di bawah limit. Mengembalikan sisa kuota
// dan waktu tunggu ketika limit tercapai.
func (l *limiter) hit(key string, limit int, window time.Duration) (bool, int, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	entries := prune(l.hits[key], now, window)
	if len(entries) >= limit {
		retry := window - now.Sub(entries[0])
		if retry < 0 {
			retry = 0
		}
		l.hits[key] = entries
		return false, 0, retry
	}

	entries = append(entries, now)
	l.hits[key] = entries
	l.sweep(now, window)
	return true, limit - len(entries), 0
}

func (l *limiter) count(key string, window time.Duration) int {
	l.mu.Lock()
	defer l.mu.Unlock()

	entries := prune(l.hits[key], time.Now(), window)
	l.hits[key] = entries
	return len(entries)
}

func (l *limiter) reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.hits, key)
}

func (l *limiter) sweep(now time.Time, window time.Duration) {
	if len(l.hits) < l.maxKeys {
		return
	}
	for k, entries := range l.hits {
		if len(prune(entries, now, window)) == 0 {
			delete(l.hits, k)
		}
	}
}

func prune(entries []time.Time, now time.Time, window time.Duration) []time.Time {
	cut := now.Add(-window)
	i := 0
	for i < len(entries) && entries[i].Before(cut) {
		i++
	}
	return entries[i:]
}
