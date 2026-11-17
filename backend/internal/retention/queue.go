package retention

import (
	"context"
	"time"
)

func (r *Runner) cleanupJobs(ctx context.Context, now time.Time) (Result, error) {
	cutoff := r.cutoff(now, r.opts.JobsDays)
	return r.sweep(ctx, "jobs",
		`SELECT COUNT(*) FROM jobs
		 WHERE status IN ('done', 'failed', 'cancelled') AND updated_at < $1`,
		`WITH doomed AS (
			SELECT id FROM jobs
			WHERE status IN ('done', 'failed', 'cancelled') AND updated_at < $1
			ORDER BY updated_at, id
			LIMIT $2
		)
		DELETE FROM jobs j USING doomed x WHERE j.id = x.id`,
		cutoff)
}

func (r *Runner) cleanupIdempotencyKeys(ctx context.Context, now time.Time) (Result, error) {
	return r.sweep(ctx, "idempotency_keys",
		`SELECT COUNT(*) FROM idempotency_keys WHERE expires_at < $1`,
		`WITH doomed AS (
			SELECT tenant_id, key FROM idempotency_keys
			WHERE expires_at < $1
			ORDER BY expires_at
			LIMIT $2
		)
		DELETE FROM idempotency_keys k
		USING doomed x
		WHERE k.tenant_id = x.tenant_id AND k.key = x.key`,
		now)
}
