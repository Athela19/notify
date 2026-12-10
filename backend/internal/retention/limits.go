package retention

import (
	"context"
	"time"
)

func (r *Runner) cleanupRateLimitCounters(ctx context.Context, now time.Time) (Result, error) {
	cutoff := now.Add(-24 * time.Hour)
	return r.sweep(ctx, "rate_limit_counters",
		`SELECT COUNT(*) FROM rate_limit_counters WHERE window_start < $1`,
		`DELETE FROM rate_limit_counters WHERE ctid IN (
			SELECT ctid FROM rate_limit_counters WHERE window_start < $1 ORDER BY window_start LIMIT $2
		)`,
		cutoff)
}
