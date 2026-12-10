package whatsapp

import (
	"sync"
	"time"
)

type waCheckEntry struct {
	expires time.Time
	seq     uint64
}

type waCheckCache struct {
	mu      sync.Mutex
	ttl     time.Duration
	max     int
	seq     uint64
	entries map[waCheckKey]waCheckEntry
}

type waCheckKey struct {
	deviceID string
	phone    string
}

const (
	defaultWACheckTTL = time.Hour
	defaultWACheckMax = 4096
)

func newWACheckCache() *waCheckCache {
	return &waCheckCache{
		ttl:     defaultWACheckTTL,
		max:     defaultWACheckMax,
		entries: map[waCheckKey]waCheckEntry{},
	}
}

func (c *waCheckCache) get(deviceID, phone string) bool {
	if c == nil {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	key := waCheckKey{deviceID: deviceID, phone: phone}
	entry, ok := c.entries[key]
	if !ok {
		return false
	}
	if time.Now().After(entry.expires) {
		delete(c.entries, key)
		return false
	}
	return true
}

func (c *waCheckCache) put(deviceID, phone string) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	key := waCheckKey{deviceID: deviceID, phone: phone}
	if _, exists := c.entries[key]; !exists && len(c.entries) >= c.max {
		c.evictLocked()
	}
	c.seq++
	c.entries[key] = waCheckEntry{expires: time.Now().Add(c.ttl), seq: c.seq}
}

func (c *waCheckCache) evictLocked() {
	now := time.Now()
	for key, entry := range c.entries {
		if now.After(entry.expires) {
			delete(c.entries, key)
		}
	}
	for len(c.entries) >= c.max {
		var oldest waCheckKey
		var oldestSeq uint64
		first := true
		for key, entry := range c.entries {
			if first || entry.seq < oldestSeq {
				oldest, oldestSeq, first = key, entry.seq, false
			}
		}
		if first {
			return
		}
		delete(c.entries, oldest)
	}
}

func (c *waCheckCache) dropDevice(deviceID string) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for key := range c.entries {
		if key.deviceID == deviceID {
			delete(c.entries, key)
		}
	}
}

func (c *waCheckCache) lenEntries() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.entries)
}
