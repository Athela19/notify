package whatsapp

import (
	"sync"
	"time"

	"go.mau.fi/whatsmeow"
)

type uploadKey struct {
	deviceID  string
	path      string
	size      int64
	mtimeNano int64
}

type uploadEntry struct {
	up      whatsmeow.UploadResponse
	expires time.Time
	seq     uint64
}

type uploadCache struct {
	mu      sync.Mutex
	ttl     time.Duration
	max     int
	seq     uint64
	entries map[uploadKey]uploadEntry
}

const (
	defaultUploadTTL = time.Hour
	defaultUploadMax = 128
)

func newUploadCache() *uploadCache {
	return &uploadCache{
		ttl:     defaultUploadTTL,
		max:     defaultUploadMax,
		entries: map[uploadKey]uploadEntry{},
	}
}

func (c *uploadCache) get(key uploadKey) (whatsmeow.UploadResponse, bool) {
	if c == nil {
		return whatsmeow.UploadResponse{}, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[key]
	if !ok {
		return whatsmeow.UploadResponse{}, false
	}
	if time.Now().After(entry.expires) {
		delete(c.entries, key)
		return whatsmeow.UploadResponse{}, false
	}
	return entry.up, true
}

func (c *uploadCache) put(key uploadKey, up whatsmeow.UploadResponse) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, exists := c.entries[key]; !exists && len(c.entries) >= c.max {
		c.evictLocked()
	}
	c.seq++
	c.entries[key] = uploadEntry{up: up, expires: time.Now().Add(c.ttl), seq: c.seq}
}

func (c *uploadCache) evictLocked() {
	now := time.Now()
	for key, entry := range c.entries {
		if now.After(entry.expires) {
			delete(c.entries, key)
		}
	}
	for len(c.entries) >= c.max {
		var oldest uploadKey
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

func (c *uploadCache) dropDevice(deviceID string) {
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

func (c *uploadCache) lenEntries() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.entries)
}
