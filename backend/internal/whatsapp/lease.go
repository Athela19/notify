package whatsapp

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Dev struct {
	ID           string
	TenantID     string
	Name         string
	Status       string
	TenantStatus string
}

type Lease struct {
	pool *pgxpool.Pool
	id   string
	ttl  time.Duration
}

func NewLease(pool *pgxpool.Pool, instanceID string, ttl time.Duration) *Lease {
	if ttl <= 0 {
		ttl = 60 * time.Second
	}
	return &Lease{pool: pool, id: instanceID, ttl: ttl}
}

func (l *Lease) secs() int {
	n := int(l.ttl.Seconds())
	if n < 15 {
		return 15
	}
	return n
}

func (l *Lease) Claim(ctx context.Context, smokeIDs []string) (Dev, bool, error) {
	row := l.pool.QueryRow(ctx, `
		WITH candidate AS (
			SELECT d.id, t.status AS tenant_status
			FROM devices d
			JOIN tenants t ON t.id = d.tenant_id
			WHERE d.deleted_at IS NULL
			  AND t.status = 'active'
			  AND (d.status IN ('connecting', 'qr_pending', 'connected', 'disconnected') OR d.id = ANY($3::uuid[]))
			  AND coalesce(d.engine_instance_id, '') <> 'user-paused'
			  AND (
					d.lease_expires_at IS NULL
					OR d.lease_expires_at < now()
			  )
			ORDER BY d.updated_at ASC
			FOR UPDATE SKIP LOCKED
			LIMIT 1
		)
		UPDATE devices d
		SET engine_instance_id = $1,
			lease_expires_at = now() + make_interval(secs => $2),
			updated_at = now()
		FROM candidate c
		WHERE d.id = c.id
		RETURNING d.id::text, d.tenant_id::text, d.name, d.status, c.tenant_status`,
		l.id, l.secs(), smokeIDs)

	var d Dev
	err := row.Scan(&d.ID, &d.TenantID, &d.Name, &d.Status, &d.TenantStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return Dev{}, false, nil
	}
	if err != nil {
		return Dev{}, false, fmt.Errorf("claim lease: %w", err)
	}
	return d, true, nil
}

func (l *Lease) Renew(ctx context.Context) (int64, error) {
	tag, err := l.pool.Exec(ctx, `
		UPDATE devices
		SET lease_expires_at = now() + make_interval(secs => $2),
			updated_at = now()
		WHERE deleted_at IS NULL
		  AND engine_instance_id = $1
		  AND lease_expires_at IS NOT NULL`,
		l.id, l.secs())
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

func (l *Lease) Free(ctx context.Context, deviceID string) error {
	_, err := l.pool.Exec(ctx, `
		UPDATE devices
		SET engine_instance_id = NULL,
			lease_expires_at = NULL,
			updated_at = now()
		WHERE id = $1::uuid AND engine_instance_id = $2`,
		deviceID, l.id)
	return err
}

func (l *Lease) FreeAll(ctx context.Context) error {
	_, err := l.pool.Exec(ctx, `
		UPDATE devices
		SET engine_instance_id = NULL,
			lease_expires_at = NULL,
			updated_at = now()
		WHERE engine_instance_id = $1`, l.id)
	return err
}

func (l *Lease) Held(ctx context.Context) ([]Dev, error) {
	rows, err := l.pool.Query(ctx, `
		SELECT d.id::text, d.tenant_id::text, d.name, d.status, t.status
		FROM devices d
		JOIN tenants t ON t.id = d.tenant_id
		WHERE d.deleted_at IS NULL AND d.engine_instance_id = $1
		ORDER BY d.updated_at`, l.id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Dev, 0)
	for rows.Next() {
		var d Dev
		if err := rows.Scan(&d.ID, &d.TenantID, &d.Name, &d.Status, &d.TenantStatus); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}
