package device

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/audit"
)

type DBTX interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

func (r *Repo) Count(ctx context.Context, tenantID string, f ListFilter) (int, error) {
	var total int
	err := r.pool.QueryRow(ctx, `
		SELECT count(*)::int
		FROM devices
		WHERE tenant_id = $1::uuid
		  AND deleted_at IS NULL
		  AND ($2 = '' OR name ILIKE '%' || $2 || '%' OR coalesce(phone_number, '') ILIKE '%' || $2 || '%')
		  AND ($3 = '' OR status = $3)`,
		tenantID, f.Query, f.Status).Scan(&total)
	return total, err
}

func (r *Repo) List(ctx context.Context, tenantID string, f ListFilter) ([]Device, error) {
	offset := (f.Page - 1) * f.PerPage
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, name, phone_number, status, last_connected_at, created_at, updated_at, send_paused_until
		FROM devices
		WHERE tenant_id = $1::uuid
		  AND deleted_at IS NULL
		  AND ($2 = '' OR name ILIKE '%' || $2 || '%' OR coalesce(phone_number, '') ILIKE '%' || $2 || '%')
		  AND ($3 = '' OR status = $3)
		ORDER BY created_at DESC
		LIMIT $4 OFFSET $5`,
		tenantID, f.Query, f.Status, f.PerPage, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Device, 0)
	for rows.Next() {
		d, err := scanDevice(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *Repo) Find(ctx context.Context, tenantID, id string) (Device, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id::text, name, phone_number, status, last_connected_at, created_at, updated_at, send_paused_until
		FROM devices
		WHERE tenant_id = $1::uuid AND id = $2::uuid AND deleted_at IS NULL`, tenantID, id)
	return scanDevice(row)
}

func (r *Repo) CountActive(ctx context.Context, db DBTX, tenantID string) (int, error) {
	var n int
	err := db.QueryRow(ctx, `
		SELECT COUNT(*)::int FROM devices WHERE tenant_id = $1::uuid AND deleted_at IS NULL`, tenantID).Scan(&n)
	return n, err
}

func (r *Repo) Create(ctx context.Context, db DBTX, tenantID, name string) (Device, error) {
	row := db.QueryRow(ctx, `
		INSERT INTO devices (tenant_id, name, status)
		VALUES ($1::uuid, $2, 'pending')
		RETURNING id::text, name, phone_number, status, last_connected_at, created_at, updated_at, send_paused_until`,
		tenantID, name)
	return scanDevice(row)
}

func (r *Repo) SoftDelete(ctx context.Context, db DBTX, tenantID, id string) (string, error) {
	var deletedID string
	err := db.QueryRow(ctx, `
		UPDATE devices
		SET deleted_at = now(),
		    updated_at = now(),
		    engine_instance_id = NULL,
		    lease_expires_at = NULL
		WHERE tenant_id = $1::uuid AND id = $2::uuid AND deleted_at IS NULL
		RETURNING id::text`, tenantID, id).Scan(&deletedID)
	return deletedID, err
}

func (r *Repo) CancelPendingForDevice(ctx context.Context, db DBTX, tenantID, deviceID string) error {
	if _, err := db.Exec(ctx, `
		UPDATE jobs
		SET status = 'cancelled',
		    stage = 'done',
		    locked_by = NULL,
		    locked_until = NULL,
		    last_error = 'DEVICE_DELETED',
		    updated_at = now()
		WHERE tenant_id = $1::uuid
		  AND status IN ('queued', 'processing')
		  AND payload->>'device_id' = $2`, tenantID, deviceID); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `
		UPDATE messages
		SET status = 'cancelled',
		    failure_code = 'DEVICE_DELETED',
		    failure_reason = 'Device sudah dihapus.'
		WHERE tenant_id = $1::uuid
		  AND device_id = $2::uuid
		  AND status IN ('queued', 'processing')`, tenantID, deviceID); err != nil {
		return err
	}

	rows, err := db.Query(ctx, `
		SELECT id::text FROM broadcasts
		WHERE tenant_id = $1::uuid AND device_id = $2::uuid
		  AND status IN ('queued', 'running')`, tenantID, deviceID)
	if err != nil {
		return err
	}
	var broadcastIDs []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		broadcastIDs = append(broadcastIDs, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	for _, bid := range broadcastIDs {
		tag, err := db.Exec(ctx, `
			UPDATE broadcast_recipients
			SET status = 'skipped',
			    failure_code = 'DEVICE_DELETED',
			    failure_reason = 'Device sudah dihapus.',
			    updated_at = now()
			WHERE tenant_id = $1::uuid AND broadcast_id = $2::uuid
			  AND status IN ('pending', 'queued')`, tenantID, bid)
		if err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `
			UPDATE broadcasts
			SET status = 'cancelled',
			    queued = 0,
			    skipped = skipped + $3,
			    finished_at = now()
			WHERE tenant_id = $1::uuid AND id = $2::uuid
			  AND status IN ('queued', 'running')`, tenantID, bid, tag.RowsAffected()); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repo) MarkConnecting(ctx context.Context, tenantID, id string) (Device, error) {
	row := r.pool.QueryRow(ctx, `
		UPDATE devices
		SET status = 'connecting',
			engine_instance_id = NULL,
			lease_expires_at = NULL,
			updated_at = now()
		WHERE tenant_id = $1::uuid AND id = $2::uuid AND deleted_at IS NULL
		  AND (
			status IN ('pending', 'logged_out', 'error', 'disconnected', 'suspended')
			OR (
				status IN ('connecting', 'qr_pending')
				AND (lease_expires_at IS NULL OR lease_expires_at < now())
			)
		  )
		RETURNING id::text, name, phone_number, status, last_connected_at, created_at, updated_at, send_paused_until`,
		tenantID, id)
	return scanDevice(row)
}

const userPausedInstance = "user-paused"

func (r *Repo) MarkDisconnected(ctx context.Context, tenantID, id string) (Device, error) {
	row := r.pool.QueryRow(ctx, `
		UPDATE devices
		SET status = 'disconnected',
		    engine_instance_id = $3,
		    lease_expires_at = now() + interval '100 years',
		    updated_at = now()
		WHERE tenant_id = $1::uuid AND id = $2::uuid AND deleted_at IS NULL
		  AND status IN ('connected', 'disconnected')
		RETURNING id::text, name, phone_number, status, last_connected_at, created_at, updated_at, send_paused_until`,
		tenantID, id, userPausedInstance)
	return scanDevice(row)
}

func (r *Repo) MarkLoggedOut(ctx context.Context, tenantID, id string) (Device, error) {
	row := r.pool.QueryRow(ctx, `
		UPDATE devices
		SET status = 'logged_out',
		    phone_number = NULL,
		    engine_instance_id = NULL,
		    lease_expires_at = NULL,
		    updated_at = now()
		WHERE tenant_id = $1::uuid AND id = $2::uuid AND deleted_at IS NULL
		  AND status IN ('connected', 'disconnected')
		RETURNING id::text, name, phone_number, status, last_connected_at, created_at, updated_at, send_paused_until`,
		tenantID, id)
	return scanDevice(row)
}

func (r *Repo) MarkSuspended(ctx context.Context, tenantID, id string) (Device, error) {
	row := r.pool.QueryRow(ctx, `
		UPDATE devices
		SET status = 'suspended',
		    engine_instance_id = NULL,
		    lease_expires_at = NULL,
		    updated_at = now()
		WHERE tenant_id = $1::uuid AND id = $2::uuid AND deleted_at IS NULL
		  AND status IN ('connected', 'disconnected', 'suspended')
		RETURNING id::text, name, phone_number, status, last_connected_at, created_at, updated_at, send_paused_until`,
		tenantID, id)
	return scanDevice(row)
}

func (r *Repo) InsertAudit(ctx context.Context, db DBTX, tenantID, actorID, action, resourceID, ip, requestID string) error {
	return audit.Insert(ctx, db, audit.Entry{
		TenantID:     tenantID,
		ActorType:    "user",
		ActorID:      actorID,
		Action:       action,
		ResourceType: "device",
		ResourceID:   resourceID,
		IP:           ip,
		RequestID:    requestID,
	})
}

type scannable interface {
	Scan(dest ...any) error
}

func scanDevice(row scannable) (Device, error) {
	var d Device
	var phone *string
	var last *time.Time
	var paused *time.Time
	err := row.Scan(&d.ID, &d.Name, &phone, &d.Status, &last, &d.CreatedAt, &d.UpdatedAt, &paused)
	if err != nil {
		return Device{}, err
	}
	d.PhoneNumber = phone
	d.LastConnectedAt = last
	d.SendPausedUntil = paused
	d.AllowedActions = AllowedActionsFor(d.Status)
	return d, nil
}

func isUniqueViolation(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		return false
	}
	return constraint == "" || pgErr.ConstraintName == constraint
}
