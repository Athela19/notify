package broadcast

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

func (r *Repo) Insert(ctx context.Context, tx pgx.Tx, b Broadcast) (Broadcast, error) {
	if b.Content == nil {
		b.Content = json.RawMessage(`{}`)
	}
	err := tx.QueryRow(ctx, `
		INSERT INTO broadcasts (
			tenant_id, device_id, name, type, content, status,
			total, queued, sent, failed, skipped, scheduled_at
		) VALUES (
			$1::uuid, $2::uuid, $3, $4, $5::jsonb, $6,
			$7, $8, $9, $10, $11, $12
		)
		RETURNING id::text, tenant_id::text, device_id::text, name, type, content, status,
			total, queued, sent, failed, skipped, created_at, started_at, finished_at, scheduled_at`,
		b.TenantID, b.DeviceID, b.Name, b.Type, string(b.Content), b.Status,
		b.Total, b.Queued, b.Sent, b.Failed, b.Skipped, b.ScheduledAt,
	).Scan(
		&b.ID, &b.TenantID, &b.DeviceID, &b.Name, &b.Type, &b.Content, &b.Status,
		&b.Total, &b.Queued, &b.Sent, &b.Failed, &b.Skipped, &b.CreatedAt, &b.StartedAt, &b.FinishedAt, &b.ScheduledAt,
	)
	annotate(&b)
	return b, err
}

func (r *Repo) InsertRecipient(ctx context.Context, tx pgx.Tx, rec Recipient) (Recipient, error) {
	err := tx.QueryRow(ctx, `
		INSERT INTO broadcast_recipients (
			broadcast_id, tenant_id, phone_number, message_id, status, failure_code, failure_reason
		) VALUES (
			$1::uuid, $2::uuid, $3, $4::uuid, $5, $6, $7
		)
		RETURNING id::text, broadcast_id::text, phone_number, message_id::text, status,
			failure_code, failure_reason, created_at, updated_at`,
		rec.BroadcastID, rec.TenantID, rec.PhoneNumber, rec.MessageID, rec.Status,
		rec.FailureCode, rec.FailureReason,
	).Scan(
		&rec.ID, &rec.BroadcastID, &rec.PhoneNumber, &rec.MessageID, &rec.Status,
		&rec.FailureCode, &rec.FailureReason, &rec.CreatedAt, &rec.UpdatedAt,
	)
	return rec, err
}

func (r *Repo) InsertRecipients(ctx context.Context, tx pgx.Tx, recs []Recipient) error {
	if len(recs) == 0 {
		return nil
	}
	const chunk = 100
	for start := 0; start < len(recs); start += chunk {
		end := start + chunk
		if end > len(recs) {
			end = len(recs)
		}
		batch := recs[start:end]
		b := &pgx.Batch{}
		for _, rec := range batch {
			b.Queue(`
				INSERT INTO broadcast_recipients (
					broadcast_id, tenant_id, phone_number, message_id, status, failure_code, failure_reason
				) VALUES ($1::uuid, $2::uuid, $3, $4::uuid, $5, $6, $7)`,
				rec.BroadcastID, rec.TenantID, rec.PhoneNumber, rec.MessageID, rec.Status,
				rec.FailureCode, rec.FailureReason,
			)
		}
		br := tx.SendBatch(ctx, b)
		for range batch {
			if _, err := br.Exec(); err != nil {
				_ = br.Close()
				return err
			}
		}
		if err := br.Close(); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repo) UpdateCounts(ctx context.Context, tx pgx.Tx, id string, total, queued, sent, failed, skipped int, status string) error {
	_, err := tx.Exec(ctx, `
		UPDATE broadcasts
		SET total = $2, queued = $3, sent = $4, failed = $5, skipped = $6, status = $7,
		    started_at = CASE WHEN $7 IN ('queued', 'running') THEN COALESCE(started_at, now()) ELSE started_at END,
		    finished_at = CASE WHEN $7 IN ('completed', 'cancelled', 'failed') THEN now() ELSE finished_at END
		WHERE id = $1::uuid`, id, total, queued, sent, failed, skipped, status)
	return err
}

func (r *Repo) Get(ctx context.Context, tenantID, id string) (Broadcast, error) {
	var b Broadcast
	err := r.pool.QueryRow(ctx, `
		SELECT b.id::text, b.tenant_id::text, b.device_id::text, b.name, b.type, b.content, b.status,
			b.total, b.queued, b.sent, b.failed, b.skipped, b.created_at, b.started_at, b.finished_at, b.scheduled_at,
			d.name,
			(SELECT MAX(j.run_at) FROM jobs j
				JOIN broadcast_recipients br ON br.message_id = (j.payload->>'message_id')::uuid
				WHERE br.broadcast_id = b.id AND br.tenant_id = b.tenant_id AND j.status = 'queued')
		FROM broadcasts b
		JOIN devices d ON d.id = b.device_id AND d.tenant_id = b.tenant_id
		WHERE b.tenant_id = $1::uuid AND b.id = $2::uuid`, tenantID, id,
	).Scan(
		&b.ID, &b.TenantID, &b.DeviceID, &b.Name, &b.Type, &b.Content, &b.Status,
		&b.Total, &b.Queued, &b.Sent, &b.Failed, &b.Skipped, &b.CreatedAt, &b.StartedAt, &b.FinishedAt, &b.ScheduledAt,
		&b.DeviceName, &b.EstimatedFinishAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Broadcast{}, ErrNotFound
	}
	annotate(&b)
	return b, err
}

func (r *Repo) Count(ctx context.Context, tenantID string, f ListFilter) (int, error) {
	args := []any{tenantID}
	where := []string{"b.tenant_id = $1::uuid"}
	n := 2
	if f.DeviceID != "" {
		where = append(where, fmt.Sprintf("b.device_id = $%d::uuid", n))
		args = append(args, f.DeviceID)
		n++
	}
	if f.Status != "" {
		where = append(where, fmt.Sprintf("b.status = $%d", n))
		args = append(args, f.Status)
		n++
	}
	if f.Q != "" {
		where = append(where, fmt.Sprintf(
			"(COALESCE(NULLIF(b.name, ''), 'Siaran') ILIKE '%%' || $%d || '%%' OR d.name ILIKE '%%' || $%d || '%%')",
			n, n,
		))
		args = append(args, f.Q)
		n++
	}
	var total int
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM broadcasts b
		JOIN devices d ON d.id = b.device_id AND d.tenant_id = b.tenant_id
		WHERE `+strings.Join(where, " AND "), args...).Scan(&total)
	return total, err
}

func (r *Repo) List(ctx context.Context, tenantID string, f ListFilter) ([]Broadcast, error) {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PerPage < 1 || f.PerPage > 50 {
		f.PerPage = 10
	}
	args := []any{tenantID}
	where := []string{"b.tenant_id = $1::uuid"}
	n := 2
	if f.DeviceID != "" {
		where = append(where, fmt.Sprintf("b.device_id = $%d::uuid", n))
		args = append(args, f.DeviceID)
		n++
	}
	if f.Status != "" {
		where = append(where, fmt.Sprintf("b.status = $%d", n))
		args = append(args, f.Status)
		n++
	}
	if f.Q != "" {
		where = append(where, fmt.Sprintf(
			"(COALESCE(NULLIF(b.name, ''), 'Siaran') ILIKE '%%' || $%d || '%%' OR d.name ILIKE '%%' || $%d || '%%')",
			n, n,
		))
		args = append(args, f.Q)
		n++
	}
	args = append(args, f.PerPage, (f.Page-1)*f.PerPage)
	rows, err := r.pool.Query(ctx, `
		SELECT b.id::text, b.tenant_id::text, b.device_id::text, b.name, b.type, b.content, b.status,
			b.total, b.queued, b.sent, b.failed, b.skipped, b.created_at, b.started_at, b.finished_at, b.scheduled_at,
			d.name
		FROM broadcasts b
		JOIN devices d ON d.id = b.device_id AND d.tenant_id = b.tenant_id
		WHERE `+strings.Join(where, " AND ")+`
		ORDER BY b.created_at DESC
		LIMIT $`+fmt.Sprint(n)+` OFFSET $`+fmt.Sprint(n+1), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Broadcast, 0)
	for rows.Next() {
		var b Broadcast
		if err := rows.Scan(
			&b.ID, &b.TenantID, &b.DeviceID, &b.Name, &b.Type, &b.Content, &b.Status,
			&b.Total, &b.Queued, &b.Sent, &b.Failed, &b.Skipped, &b.CreatedAt, &b.StartedAt, &b.FinishedAt, &b.ScheduledAt,
			&b.DeviceName,
		); err != nil {
			return nil, err
		}
		annotate(&b)
		out = append(out, b)
	}
	return out, rows.Err()
}

func (r *Repo) ListRecipients(ctx context.Context, tenantID, broadcastID string, f RecipientFilter) ([]Recipient, error) {
	if f.Limit <= 0 || f.Limit > 100 {
		f.Limit = 50
	}
	if f.Offset < 0 {
		f.Offset = 0
	}
	where, args := recipientWhere(tenantID, broadcastID, f)
	n := len(args) + 1
	args = append(args, f.Limit, f.Offset)
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, broadcast_id::text, phone_number, message_id::text, status,
			failure_code, failure_reason, created_at, updated_at
		FROM broadcast_recipients
		WHERE `+strings.Join(where, " AND ")+`
		ORDER BY created_at ASC, id ASC
		LIMIT $`+fmt.Sprint(n)+` OFFSET $`+fmt.Sprint(n+1), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Recipient, 0)
	for rows.Next() {
		var rec Recipient
		if err := rows.Scan(
			&rec.ID, &rec.BroadcastID, &rec.PhoneNumber, &rec.MessageID, &rec.Status,
			&rec.FailureCode, &rec.FailureReason, &rec.CreatedAt, &rec.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (r *Repo) CountRecipients(ctx context.Context, tenantID, broadcastID string, f RecipientFilter) (int, error) {
	where, args := recipientWhere(tenantID, broadcastID, f)
	var total int
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM broadcast_recipients
		WHERE `+strings.Join(where, " AND "), args...).Scan(&total)
	return total, err
}

func recipientWhere(tenantID, broadcastID string, f RecipientFilter) ([]string, []any) {
	where := []string{"tenant_id = $1::uuid", "broadcast_id = $2::uuid"}
	args := []any{tenantID, broadcastID}
	n := 3
	if f.Status != "" {
		where = append(where, fmt.Sprintf("status = $%d", n))
		args = append(args, f.Status)
		n++
	}
	if f.Q != "" {
		where = append(where, fmt.Sprintf("phone_number ILIKE '%%' || $%d || '%%'", n))
		args = append(args, f.Q)
	}
	return where, args
}

func (r *Repo) CancelOpen(ctx context.Context, tenantID, broadcastID string) (int64, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, `
		SELECT message_id::text FROM broadcast_recipients
		WHERE tenant_id = $1::uuid AND broadcast_id = $2::uuid
		  AND status = 'queued' AND message_id IS NOT NULL`, tenantID, broadcastID)
	if err != nil {
		return 0, err
	}
	var msgIDs []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return 0, err
		}
		msgIDs = append(msgIDs, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}

	for _, id := range msgIDs {
		_, _ = tx.Exec(ctx, `
			UPDATE messages SET status = 'cancelled'
			WHERE id = $1::uuid AND status IN ('queued', 'processing')`, id)
		_, _ = tx.Exec(ctx, `
			UPDATE jobs SET status = 'cancelled', stage = 'done',
				locked_by = NULL, locked_until = NULL, updated_at = now()
			WHERE status IN ('queued', 'processing')
			  AND payload->>'message_id' = $1`, id)
	}

	tag, err := tx.Exec(ctx, `
		UPDATE broadcast_recipients
		SET status = 'skipped',
		    failure_code = 'CANCELLED',
		    failure_reason = 'Siaran dibatalkan.',
		    updated_at = now()
		WHERE tenant_id = $1::uuid AND broadcast_id = $2::uuid
		  AND status IN ('pending', 'queued')`, tenantID, broadcastID)
	if err != nil {
		return 0, err
	}

	_, err = tx.Exec(ctx, `
		UPDATE broadcasts
		SET status = 'cancelled',
		    queued = 0,
		    skipped = skipped + $2,
		    finished_at = now()
		WHERE tenant_id = $1::uuid AND id = $3::uuid
		  AND status IN ('scheduled', 'queued', 'running')`, tenantID, tag.RowsAffected(), broadcastID)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

func (r *Repo) ClaimDueTx(ctx context.Context, tx pgx.Tx, now time.Time) (Broadcast, bool, error) {
	var b Broadcast
	err := tx.QueryRow(ctx, `
		SELECT id::text, tenant_id::text, device_id::text, name, type, content, status,
			total, queued, sent, failed, skipped, created_at, started_at, finished_at, scheduled_at
		FROM broadcasts
		WHERE status = 'scheduled' AND scheduled_at <= $1
		ORDER BY scheduled_at, created_at
		LIMIT 1
		FOR UPDATE SKIP LOCKED`, now).Scan(
		&b.ID, &b.TenantID, &b.DeviceID, &b.Name, &b.Type, &b.Content, &b.Status,
		&b.Total, &b.Queued, &b.Sent, &b.Failed, &b.Skipped, &b.CreatedAt, &b.StartedAt, &b.FinishedAt, &b.ScheduledAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Broadcast{}, false, nil
	}
	annotate(&b)
	return b, true, err
}

func (r *Repo) PendingRecipients(ctx context.Context, tx pgx.Tx, broadcastID string) ([]Recipient, error) {
	rows, err := tx.Query(ctx, `
		SELECT id::text, broadcast_id::text, phone_number, status, created_at, updated_at
		FROM broadcast_recipients
		WHERE broadcast_id = $1::uuid AND status = 'pending'
		ORDER BY created_at ASC, id ASC`, broadcastID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Recipient{}
	for rows.Next() {
		var rec Recipient
		if err := rows.Scan(&rec.ID, &rec.BroadcastID, &rec.PhoneNumber, &rec.Status, &rec.CreatedAt, &rec.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (r *Repo) UpdateRecipientExpanded(ctx context.Context, tx pgx.Tx, tenantID, broadcastID string, rec Recipient) error {
	_, err := tx.Exec(ctx, `
		UPDATE broadcast_recipients
		SET phone_number = $4, status = $5, message_id = $6::uuid,
		    failure_code = $7, failure_reason = $8, updated_at = now()
		WHERE id = $1::uuid AND tenant_id = $2::uuid AND broadcast_id = $3::uuid AND status = 'pending'`,
		rec.ID, tenantID, broadcastID, rec.PhoneNumber, rec.Status, rec.MessageID, rec.FailureCode, rec.FailureReason)
	return err
}

func (r *Repo) MarkPendingFailed(ctx context.Context, tx pgx.Tx, tenantID, broadcastID, code, reason string) (int64, error) {
	tag, err := tx.Exec(ctx, `
		UPDATE broadcast_recipients
		SET status = 'failed', failure_code = $3, failure_reason = $4, updated_at = now()
		WHERE tenant_id = $1::uuid AND broadcast_id = $2::uuid AND status = 'pending'`,
		tenantID, broadcastID, code, reason)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

func (r *Repo) UpdateSchedule(ctx context.Context, tenantID string, b Broadcast) (Broadcast, error) {
	var out Broadcast
	err := r.pool.QueryRow(ctx, `
		UPDATE broadcasts
		SET name = $3, type = $4, content = $5::jsonb, scheduled_at = $6
		WHERE tenant_id = $1::uuid AND id = $2::uuid AND status = 'scheduled'
		RETURNING id::text, tenant_id::text, device_id::text, name, type, content, status,
			total, queued, sent, failed, skipped, created_at, started_at, finished_at, scheduled_at`,
		tenantID, b.ID, b.Name, b.Type, string(b.Content), b.ScheduledAt,
	).Scan(
		&out.ID, &out.TenantID, &out.DeviceID, &out.Name, &out.Type, &out.Content, &out.Status,
		&out.Total, &out.Queued, &out.Sent, &out.Failed, &out.Skipped, &out.CreatedAt, &out.StartedAt, &out.FinishedAt, &out.ScheduledAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Broadcast{}, ErrInvalidState
	}
	annotate(&out)
	return out, err
}
