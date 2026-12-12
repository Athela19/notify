package whatsapp

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/audit"
	"notifwa/internal/platform/realtime"
)

func setStatus(ctx context.Context, pool *pgxpool.Pool, deviceID, status string) error {
	_, err := pool.Exec(ctx, `
		UPDATE devices
		SET status = $2, updated_at = now()
		WHERE id = $1::uuid AND deleted_at IS NULL`, deviceID, status)
	return err
}

func setConnected(ctx context.Context, pool *pgxpool.Pool, deviceID, phone string) error {
	_, err := pool.Exec(ctx, `
		UPDATE devices
		SET status = 'connected',
		    phone_number = NULLIF($2, ''),
		    last_connected_at = now(),
		    updated_at = now()
		WHERE id = $1::uuid AND deleted_at IS NULL`, deviceID, phone)
	if err != nil && isUniqueViolation(err, "devices_phone_uq") {
		return errPhoneTaken
	}
	return err
}

func setPending(ctx context.Context, pool *pgxpool.Pool, deviceID string) error {
	_, err := pool.Exec(ctx, `
		UPDATE devices
		SET status = 'pending',
		    engine_instance_id = NULL,
		    lease_expires_at = NULL,
		    updated_at = now()
		WHERE id = $1::uuid AND deleted_at IS NULL`, deviceID)
	return err
}

func setError(ctx context.Context, pool *pgxpool.Pool, deviceID string) error {
	return setStatus(ctx, pool, deviceID, "error")
}

func setLoggedOut(ctx context.Context, pool *pgxpool.Pool, deviceID string) error {
	_, err := pool.Exec(ctx, `
		UPDATE devices
		SET status = 'logged_out',
		    phone_number = NULL,
		    engine_instance_id = NULL,
		    lease_expires_at = NULL,
		    updated_at = now()
		WHERE id = $1::uuid AND deleted_at IS NULL`, deviceID)
	return err
}

func markLoggedOutIfActive(ctx context.Context, pool *pgxpool.Pool, deviceID string) (bool, error) {
	tag, err := pool.Exec(ctx, `
		UPDATE devices
		SET status = 'logged_out',
		    engine_instance_id = NULL,
		    lease_expires_at = NULL,
		    updated_at = now()
		WHERE id = $1::uuid AND deleted_at IS NULL AND status <> 'logged_out'`, deviceID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

// suspendableStatuses adalah status device yang boleh bertransisi ke
// 'suspended' lewat suspendIfActive. suspendableStatus adalah predikat
// kanonisnya; keduanya wajib konsisten (diuji di status_test.go).
var suspendableStatuses = []string{"connected", "disconnected"}

func suspendableStatus(status string) bool {
	for _, s := range suspendableStatuses {
		if s == status {
			return true
		}
	}
	return false
}

func suspendIfActive(ctx context.Context, pool *pgxpool.Pool, deviceID string) (bool, error) {
	tag, err := pool.Exec(ctx, `
		UPDATE devices
		SET status = 'suspended',
		    engine_instance_id = NULL,
		    lease_expires_at = NULL,
		    updated_at = now()
		WHERE id = $1::uuid
		  AND deleted_at IS NULL
		  AND status = ANY($2::text[])`, deviceID, suspendableStatuses)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func disconnectIfConnected(ctx context.Context, pool *pgxpool.Pool, deviceID string) (bool, error) {
	tag, err := pool.Exec(ctx, `
		UPDATE devices
		SET status = 'disconnected',
		    updated_at = now()
		WHERE id = $1::uuid
		  AND deleted_at IS NULL
		  AND status = 'connected'`, deviceID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func connectIfDisconnected(ctx context.Context, pool *pgxpool.Pool, deviceID string) (bool, error) {
	tag, err := pool.Exec(ctx, `
		UPDATE devices
		SET status = 'connected',
		    last_connected_at = now(),
		    updated_at = now()
		WHERE id = $1::uuid
		  AND deleted_at IS NULL
		  AND status = 'disconnected'`, deviceID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func deviceTenantID(ctx context.Context, pool *pgxpool.Pool, deviceID string) string {
	var tenantID string
	_ = pool.QueryRow(ctx, `
		SELECT tenant_id::text FROM devices WHERE id = $1::uuid AND deleted_at IS NULL`, deviceID).Scan(&tenantID)
	return tenantID
}

func publishStatus(ctx context.Context, pool *pgxpool.Pool, deviceID, status string) {
	now := time.Now().UTC()
	_ = realtime.Publish(ctx, pool, realtime.Event{
		TenantID:   deviceTenantID(ctx, pool, deviceID),
		DeviceID:   deviceID,
		Type:       "status",
		Status:     status,
		OccurredAt: &now,
	})
}

func publishQR(ctx context.Context, pool *pgxpool.Pool, deviceID, code string, expires time.Time) {
	_ = realtime.Publish(ctx, pool, realtime.Event{
		TenantID:  deviceTenantID(ctx, pool, deviceID),
		DeviceID:  deviceID,
		Type:      "qr",
		Payload:   code,
		ExpiresAt: &expires,
	})
}

func publishError(ctx context.Context, pool *pgxpool.Pool, deviceID, code, message string) {
	_ = realtime.Publish(ctx, pool, realtime.Event{
		TenantID: deviceTenantID(ctx, pool, deviceID),
		DeviceID: deviceID,
		Type:     "error",
		Code:     code,
		Message:  message,
	})
}

var errPhoneTaken = errors.New("phone already linked")

func isUniqueViolation(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		return false
	}
	return constraint == "" || pgErr.ConstraintName == constraint
}

func auditConnected(ctx context.Context, pool *pgxpool.Pool, tenantID, deviceID string) error {
	return audit.Insert(ctx, pool, audit.Entry{
		TenantID:     tenantID,
		ActorType:    "system",
		Action:       "device.connected",
		ResourceType: "device",
		ResourceID:   deviceID,
	})
}
