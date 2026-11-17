package retention

import (
	"context"
	"time"
)

func (r *Runner) cleanupSessions(ctx context.Context, now time.Time) (Result, error) {
	cutoff := r.cutoff(now, r.opts.SessionsDays)
	return r.sweep(ctx, "auth_sessions",
		`SELECT COUNT(*) FROM auth_sessions
		 WHERE refresh_expires_at < $1 OR revoked_at < $1`,
		`WITH doomed AS (
			SELECT id FROM auth_sessions
			WHERE refresh_expires_at < $1 OR revoked_at < $1
			ORDER BY created_at, id
			LIMIT $2
		), cleared AS (
			UPDATE auth_sessions
			SET replaced_by = NULL
			WHERE replaced_by IN (SELECT id FROM doomed)
		)
		DELETE FROM auth_sessions s USING doomed x WHERE s.id = x.id`,
		cutoff)
}

func (r *Runner) cleanupTokens(ctx context.Context, now time.Time) (Result, error) {
	cutoff := r.cutoff(now, r.opts.TokensDays)
	return r.sweep(ctx, "auth_tokens",
		`SELECT COUNT(*) FROM auth_tokens
		 WHERE (used_at IS NOT NULL AND used_at < $1)
		    OR (used_at IS NULL AND expires_at < $1)`,
		`WITH doomed AS (
			SELECT id FROM auth_tokens
			WHERE (used_at IS NOT NULL AND used_at < $1)
			   OR (used_at IS NULL AND expires_at < $1)
			ORDER BY created_at, id
			LIMIT $2
		)
		DELETE FROM auth_tokens t USING doomed x WHERE t.id = x.id`,
		cutoff)
}
