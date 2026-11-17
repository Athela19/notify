package retention

import (
	"context"
	"time"
)

func (r *Runner) cleanupWebhookDeliveries(ctx context.Context, now time.Time) (Result, error) {
	cutoff := r.cutoff(now, r.opts.DeliveriesDays)
	return r.sweep(ctx, "webhook_deliveries",
		`SELECT COUNT(*) FROM webhook_deliveries WHERE created_at < $1`,
		`WITH doomed AS (
			SELECT id FROM webhook_deliveries
			WHERE created_at < $1
			ORDER BY created_at, id
			LIMIT $2
		)
		DELETE FROM webhook_deliveries d USING doomed x WHERE d.id = x.id`,
		cutoff)
}

func (r *Runner) cleanupWebhookEvents(ctx context.Context, now time.Time) (Result, error) {
	cutoff := r.cutoff(now, r.opts.DeliveriesDays)
	return r.sweep(ctx, "webhook_events",
		`SELECT COUNT(*) FROM webhook_events e
		 WHERE e.created_at < $1
		   AND NOT EXISTS (SELECT 1 FROM webhook_deliveries d WHERE d.event_id = e.id)`,
		`WITH doomed AS (
			SELECT e.id FROM webhook_events e
			WHERE e.created_at < $1
			  AND NOT EXISTS (SELECT 1 FROM webhook_deliveries d WHERE d.event_id = e.id)
			ORDER BY e.created_at, e.id
			LIMIT $2
		)
		DELETE FROM webhook_events e USING doomed x WHERE e.id = x.id`,
		cutoff)
}
