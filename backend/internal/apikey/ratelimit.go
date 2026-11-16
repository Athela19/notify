package apikey

import (
	"sync"
	"time"
)

type windowEntry struct {
	start time.Time
	count int
}

type keyLimiter struct {
	mu      sync.Mutex
	entries map[string]*windowEntry
	limit   int
	window  time.Duration
	maxKeys int
}

func newKeyLimiter(limit int, window time.Duration) *keyLimiter {
	return &keyLimiter{
		entries: make(map[string]*windowEntry),
		limit:   limit,
		window:  window,
		maxKeys: 10_000,
	}
}

func (l *keyLimiter) take(key string) (allowed bool, limit, remaining int, reset time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	entry, ok := l.entries[key]
	if !ok || now.Sub(entry.start) >= l.window {
		entry = &windowEntry{start: now}
		l.entries[key] = entry
	}
	untilReset := l.window - now.Sub(entry.start)
	if untilReset < 0 {
		untilReset = 0
	}

	if entry.count >= l.limit {
		return false, l.limit, 0, untilReset
	}
	entry.count++

	if len(l.entries) > l.maxKeys {
		for k, v := range l.entries {
			if now.Sub(v.start) >= l.window {
				delete(l.entries, k)
			}
		}
	}
	return true, l.limit, l.limit - entry.count, untilReset
}
