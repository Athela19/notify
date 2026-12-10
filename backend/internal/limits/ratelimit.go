package limits

import (
	"context"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Result struct {
	Allowed   bool
	Limit     int
	Remaining int
	Reset     time.Duration
	ResetAt   time.Time
}

func FixedWindowStart(now time.Time, window time.Duration) time.Time {
	if window <= 0 {
		window = time.Minute
	}
	return now.UTC().Truncate(window)
}

type RateLimiter struct {
	pool *pgxpool.Pool
	log  *slog.Logger
	now  func() time.Time

	mu      sync.Mutex
	entries map[string]*memEntry
}

type memEntry struct {
	windowStart time.Time
	count       int
}

func NewRateLimiter(pool *pgxpool.Pool, log *slog.Logger) *RateLimiter {
	if log == nil {
		log = slog.Default()
	}
	return &RateLimiter{
		pool:    pool,
		log:     log,
		now:     time.Now,
		entries: make(map[string]*memEntry),
	}
}

func makeResult(count, limit int, reset time.Duration, resetAt time.Time) Result {
	remaining := limit - count
	if remaining < 0 {
		remaining = 0
	}
	return Result{
		Allowed:   count <= limit,
		Limit:     limit,
		Remaining: remaining,
		Reset:     reset,
		ResetAt:   resetAt,
	}
}

func (l *RateLimiter) Take(ctx context.Context, bucket string, limit int, window time.Duration) (Result, error) {
	if limit <= 0 {
		limit = 1
	}
	now := l.now()
	windowStart := FixedWindowStart(now, window)
	resetAt := windowStart.Add(window)
	reset := resetAt.Sub(now)
	if reset < 0 {
		reset = 0
	}

	if l.pool == nil {
		return l.takeMemory(bucket, limit, windowStart, reset, resetAt), nil
	}

	var count int
	err := l.pool.QueryRow(ctx, `
		INSERT INTO rate_limit_counters (bucket, window_start, count) VALUES ($1, $2, 1)
		ON CONFLICT (bucket, window_start) DO UPDATE
			SET count = rate_limit_counters.count + 1
		RETURNING count`, bucket, windowStart).Scan(&count)
	if err != nil {
		return Result{}, err
	}
	return makeResult(count, limit, reset, resetAt), nil
}

func (l *RateLimiter) takeMemory(bucket string, limit int, windowStart time.Time, reset time.Duration, resetAt time.Time) Result {
	l.mu.Lock()
	defer l.mu.Unlock()
	entry, ok := l.entries[bucket]
	if !ok || !entry.windowStart.Equal(windowStart) {
		entry = &memEntry{windowStart: windowStart}
		l.entries[bucket] = entry
	}
	entry.count++
	return makeResult(entry.count, limit, reset, resetAt)
}

func (l *RateLimiter) Count(ctx context.Context, bucket string, window time.Duration) (int, error) {
	windowStart := FixedWindowStart(l.now(), window)
	if l.pool == nil {
		l.mu.Lock()
		defer l.mu.Unlock()
		entry, ok := l.entries[bucket]
		if !ok || !entry.windowStart.Equal(windowStart) {
			return 0, nil
		}
		return entry.count, nil
	}
	var count int
	err := l.pool.QueryRow(ctx, `
		SELECT count FROM rate_limit_counters WHERE bucket = $1 AND window_start = $2`,
		bucket, windowStart).Scan(&count)
	if err != nil {
		if err == pgx.ErrNoRows {
			return 0, nil
		}
		return 0, err
	}
	return count, nil
}

func (l *RateLimiter) ResetBucket(ctx context.Context, bucket string) error {
	if l.pool == nil {
		l.mu.Lock()
		defer l.mu.Unlock()
		prefix := bucket + "#"
		for k := range l.entries {
			if k == bucket || strings.HasPrefix(k, prefix) {
				delete(l.entries, k)
			}
		}
		return nil
	}
	_, err := l.pool.Exec(ctx, `
		DELETE FROM rate_limit_counters
		WHERE bucket = $1 OR (bucket >= $2 AND bucket < $3)`,
		bucket, bucket+"#", bucket+"#:")
	return err
}

const slidingSubwindow = time.Minute

func (l *RateLimiter) RecordHit(ctx context.Context, bucket string) error {
	_, err := l.Take(ctx, slidingBucket(bucket, FixedWindowStart(l.now(), slidingSubwindow)), 1<<30, slidingSubwindow)
	return err
}

func slidingBucket(bucket string, windowStart time.Time) string {
	return bucket + "#" + strconv.FormatInt(windowStart.Unix(), 10)
}

func (l *RateLimiter) SlidingCount(ctx context.Context, bucket string, window time.Duration) (int, error) {
	now := l.now()
	current := FixedWindowStart(now, slidingSubwindow)
	from := now.Add(-window)

	if l.pool == nil {
		l.mu.Lock()
		defer l.mu.Unlock()
		total := 0
		for key, entry := range l.entries {
			if !strings.HasPrefix(key, bucket+"#") {
				continue
			}
			if entry.windowStart.After(from) && !entry.windowStart.After(current) {
				total += entry.count
			}
		}
		return total, nil
	}

	// Hits are stored under per-minute sub-buckets; sum the ones whose
	// window starts inside (from, current].
	var total int
	err := l.pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(count),0)::int FROM rate_limit_counters
		WHERE bucket >= $1 AND bucket < $4 AND window_start > $2 AND window_start <= $3`,
		bucket+"#", from, current, bucket+"#:").Scan(&total)
	if err != nil {
		return 0, err
	}
	return total, nil
}

func (l *RateLimiter) SetNowFunc(now func() time.Time) { l.now = now }
