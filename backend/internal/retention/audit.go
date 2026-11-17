package retention

import (
	"context"
	"time"
)

func (r *Runner) cleanupAudit(ctx context.Context, now time.Time) (Result, error) {
	cutoff := r.cutoff(now, r.opts.AuditDays)
	return r.sweep(ctx, "audit_logs",
		`SELECT COUNT(*) FROM audit_logs WHERE created_at < $1`,
		`WITH doomed AS (
			SELECT id FROM audit_logs
			WHERE created_at < $1
			ORDER BY created_at, id
			LIMIT $2
		)
		DELETE FROM audit_logs a USING doomed x WHERE a.id = x.id`,
		cutoff)
}
