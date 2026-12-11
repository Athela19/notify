package dashboard

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

func (r *Repo) TenantTimezone(ctx context.Context, tenantID string) (string, error) {
	var tz string
	err := r.pool.QueryRow(ctx, `
		SELECT timezone FROM tenants WHERE id = $1::uuid`, tenantID).Scan(&tz)
	return tz, err
}

func (r *Repo) Overview(ctx context.Context, tenantID string) (Overview, error) {
	var o Overview
	err := r.pool.QueryRow(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE deleted_at IS NULL),
			COUNT(*) FILTER (WHERE deleted_at IS NULL AND status = 'connected'),
			COUNT(*) FILTER (WHERE deleted_at IS NULL AND status = 'disconnected')
		FROM devices
		WHERE tenant_id = $1::uuid`, tenantID).Scan(
		&o.TotalDevices, &o.ConnectedDevices, &o.DisconnectedDevices,
	)
	if err != nil {
		return Overview{}, err
	}
	err = r.pool.QueryRow(ctx, `
		SELECT
			COUNT(*),
			COUNT(*) FILTER (
				WHERE direction = 'outbound' AND status IN ('sent', 'delivered', 'read')
			),
			COUNT(*) FILTER (WHERE status = 'failed'),
			COUNT(*) FILTER (WHERE direction = 'inbound')
		FROM messages
		WHERE tenant_id = $1::uuid`, tenantID).Scan(
		&o.TotalMessages, &o.SentMessages, &o.FailedMessages, &o.ReceivedMessages,
	)
	return o, err
}

type dayAgg struct {
	Day      time.Time
	Sent     int64
	Failed   int64
	Received int64
}

func (r *Repo) MessageDayStats(ctx context.Context, tenantID, tz string, from, to time.Time) ([]dayAgg, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT
			date_trunc('day', created_at AT TIME ZONE $2)::date AS day,
			COUNT(*) FILTER (
				WHERE direction = 'outbound' AND status IN ('sent', 'delivered', 'read')
			),
			COUNT(*) FILTER (WHERE status = 'failed'),
			COUNT(*) FILTER (WHERE direction = 'inbound')
		FROM messages
		WHERE tenant_id = $1::uuid
		  AND created_at >= $3
		  AND created_at < $4
		GROUP BY 1
		ORDER BY 1`, tenantID, tz, from.UTC(), to.UTC())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []dayAgg
	for rows.Next() {
		var d dayAgg
		if err := rows.Scan(&d.Day, &d.Sent, &d.Failed, &d.Received); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

type auditRow struct {
	ID         string
	Action     string
	ResourceID *string
	CreatedAt  time.Time
}

func (r *Repo) RecentDeviceAudits(ctx context.Context, tenantID string, limit int) ([]auditRow, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, action, resource_id::text, created_at
		FROM audit_logs
		WHERE tenant_id = $1::uuid
		  AND action IN ('device.connect', 'device.disconnect', 'device.connected')
		ORDER BY created_at DESC, id DESC
		LIMIT $2`, tenantID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []auditRow
	for rows.Next() {
		var row auditRow
		if err := rows.Scan(&row.ID, &row.Action, &row.ResourceID, &row.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

type msgActivityRow struct {
	ID        string
	Direction string
	Status    string
	CreatedAt time.Time
}

func (r *Repo) RecentMessageActivities(ctx context.Context, tenantID string, limit int) ([]msgActivityRow, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, direction, status, created_at
		FROM messages
		WHERE tenant_id = $1::uuid
		  AND (
			(direction = 'outbound' AND status IN ('sent', 'delivered', 'read', 'failed'))
			OR (direction = 'inbound')
			OR status = 'failed'
		  )
		ORDER BY created_at DESC, id DESC
		LIMIT $2`, tenantID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []msgActivityRow
	for rows.Next() {
		var row msgActivityRow
		if err := rows.Scan(&row.ID, &row.Direction, &row.Status, &row.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func (r *Repo) SuccessfulOutboundMonthCount(ctx context.Context, tenantID string, from, to time.Time) (int64, error) {
	var total int64
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM messages
		WHERE tenant_id = $1::uuid
		  AND direction = 'outbound'
		  AND status IN ('sent', 'delivered', 'read')
		  AND created_at >= $2
		  AND created_at < $3`,
		tenantID, from.UTC(), to.UTC(),
	).Scan(&total)
	return total, err
}

func (r *Repo) Usage(ctx context.Context, tenantID string, day time.Time) (outbound, inbound int64, err error) {
	err = r.pool.QueryRow(ctx, `
		SELECT outbound_count, inbound_count
		FROM usage_counters
		WHERE tenant_id = $1::uuid AND date = $2::date`,
		tenantID, day.Format("2006-01-02"),
	).Scan(&outbound, &inbound)
	if err != nil {
		return 0, 0, err
	}
	return outbound, inbound, nil
}
