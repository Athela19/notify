// Package retention deletes data older than the tenant retention policy.
package retention

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Options struct {
	Enabled        bool
	DryRun         bool
	Interval       time.Duration
	Batch          int
	MessagesDays   int
	JobsDays       int
	DeliveriesDays int
	AuditDays      int
	SessionsDays   int
	TokensDays     int
}

type Result struct {
	Table        string
	Candidates   int64
	Deleted      int64
	MediaDeleted int64
	MediaFailed  int64
	Duration     time.Duration
}

type Runner struct {
	pool *pgxpool.Pool
	log  *slog.Logger
	opts Options
	now  func() time.Time
}

func New(pool *pgxpool.Pool, log *slog.Logger, opts Options) *Runner {
	return &Runner{pool: pool, log: log, opts: normalize(opts), now: time.Now}
}

func normalize(opts Options) Options {
	defaults := Options{
		Enabled: true, Interval: 6 * time.Hour, Batch: 1000,
		MessagesDays: 30, JobsDays: 7, DeliveriesDays: 30,
		AuditDays: 365, SessionsDays: 7, TokensDays: 7,
	}
	if opts.Interval <= 0 {
		opts.Interval = defaults.Interval
	}
	if opts.Batch <= 0 {
		opts.Batch = defaults.Batch
	}
	if opts.Batch > 10000 {
		opts.Batch = 10000
	}
	if opts.MessagesDays < 1 {
		opts.MessagesDays = defaults.MessagesDays
	}
	if opts.JobsDays < 1 {
		opts.JobsDays = defaults.JobsDays
	}
	if opts.DeliveriesDays < 1 {
		opts.DeliveriesDays = defaults.DeliveriesDays
	}
	if opts.AuditDays < 1 {
		opts.AuditDays = defaults.AuditDays
	}
	if opts.SessionsDays < 1 {
		opts.SessionsDays = defaults.SessionsDays
	}
	if opts.TokensDays < 1 {
		opts.TokensDays = defaults.TokensDays
	}
	return opts
}

func (r *Runner) Options() Options {
	return r.opts
}

// Run waits for the first interval, then runs a cleanup cycle forever.
func (r *Runner) Run(ctx context.Context) error {
	if !r.opts.Enabled {
		r.log.Info("retention job disabled")
		return nil
	}
	r.log.Info("retention job started", "interval", r.opts.Interval, "batch", r.opts.Batch, "dry_run", r.opts.DryRun)
	tick := time.NewTicker(r.opts.Interval)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			r.log.Info("retention job stopped")
			return nil
		case <-tick.C:
			if err := r.RunOnce(ctx); err != nil && ctx.Err() == nil {
				r.log.Error("retention cycle failed", "error", err)
			}
		}
	}
}

// RunOnce executes every retention cleanup once.
func (r *Runner) RunOnce(ctx context.Context) error {
	started := time.Now()
	now := r.now().UTC()
	r.log.Info("retention cycle started", "dry_run", r.opts.DryRun, "batch", r.opts.Batch)

	steps := []struct {
		name string
		run  func(context.Context, time.Time) (Result, error)
	}{
		{"messages", r.cleanupMessages},
		{"webhook_deliveries", r.cleanupWebhookDeliveries},
		{"webhook_events", r.cleanupWebhookEvents},
		{"jobs", r.cleanupJobs},
		{"idempotency_keys", r.cleanupIdempotencyKeys},
		{"audit_logs", r.cleanupAudit},
		{"auth_sessions", r.cleanupSessions},
		{"auth_tokens", r.cleanupTokens},
	}
	for _, step := range steps {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		result, err := step.run(ctx, now)
		if err != nil {
			return err
		}
		r.log.Info("retention table completed",
			"table", result.Table,
			"candidates", result.Candidates,
			"deleted", result.Deleted,
			"media_deleted", result.MediaDeleted,
			"media_failed", result.MediaFailed,
			"duration_ms", result.Duration.Milliseconds(),
			"dry_run", r.opts.DryRun,
		)
	}
	r.log.Info("retention cycle completed", "duration_ms", time.Since(started).Milliseconds())
	return nil
}

func (r *Runner) cutoff(now time.Time, days int) time.Time {
	return now.Add(-time.Duration(days) * 24 * time.Hour)
}

func (r *Runner) dryCount(ctx context.Context, query string, args ...any) (int64, error) {
	var count int64
	if err := r.pool.QueryRow(ctx, query, args...).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func (r *Runner) sweep(ctx context.Context, table, countQuery, deleteQuery string, cutoff time.Time) (Result, error) {
	started := time.Now()
	result := Result{Table: table}
	if r.opts.DryRun {
		count, err := r.dryCount(ctx, countQuery, cutoff)
		result.Candidates = count
		result.Duration = time.Since(started)
		return result, err
	}
	for {
		tag, err := r.pool.Exec(ctx, deleteQuery, cutoff, r.opts.Batch)
		if err != nil {
			return result, err
		}
		deleted := tag.RowsAffected()
		if deleted == 0 {
			break
		}
		result.Deleted += deleted
		result.Candidates += deleted
	}
	result.Duration = time.Since(started)
	return result, nil
}
