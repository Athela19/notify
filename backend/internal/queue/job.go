package queue

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Job struct {
	ID        string
	TenantID  string
	Type      string
	Payload   json.RawMessage
	Status    string
	Stage     *string
	Attempts  int
	CreatedAt time.Time
}

type SendPayload struct {
	MessageID string `json:"message_id"`
	DeviceID  string `json:"device_id"`
	To        string `json:"to"`
	Text      string `json:"text"`
	MsgType   string `json:"msg_type"`
	MediaPath string `json:"media_path"`
	MediaMIME string `json:"media_mime"`
	MediaName string `json:"media_name"`
	RequestID string `json:"request_id"`
}

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

func (r *Repo) Claim(ctx context.Context, workerID string, lease time.Duration) (Job, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Job{}, err
	}
	defer tx.Rollback(ctx)

	var j Job
	err = tx.QueryRow(ctx, `
		SELECT id::text, tenant_id::text, type, payload, status, stage, attempts, created_at
		FROM jobs
		WHERE status = 'queued'
		  AND type = 'send_message'
		  AND run_at <= now()
		  AND NOT EXISTS (
			SELECT 1 FROM jobs x
			WHERE x.status = 'processing'
			  AND x.payload->>'device_id' = jobs.payload->>'device_id'
		  )
		  AND NOT EXISTS (
			SELECT 1 FROM devices d
			WHERE d.id::text = jobs.payload->>'device_id'
			  AND d.send_paused_until > now()
		  )
		ORDER BY run_at ASC, created_at ASC
		FOR UPDATE SKIP LOCKED
		LIMIT 1`).Scan(&j.ID, &j.TenantID, &j.Type, &j.Payload, &j.Status, &j.Stage, &j.Attempts, &j.CreatedAt)
	if err != nil {
		return Job{}, err
	}

	until := time.Now().UTC().Add(lease)
	stage := "claimed"
	_, err = tx.Exec(ctx, `
		UPDATE jobs
		SET status = 'processing',
		    stage = $2,
		    attempts = attempts + 1,
		    locked_by = $3,
		    locked_until = $4,
		    updated_at = now()
		WHERE id = $1::uuid`, j.ID, stage, workerID, until)
	if err != nil {
		return Job{}, err
	}
	j.Status = "processing"
	j.Stage = &stage
	j.Attempts++
	if err := tx.Commit(ctx); err != nil {
		return Job{}, err
	}
	return j, nil
}

func (r *Repo) SetStage(ctx context.Context, id, stage string, lease time.Duration) error {
	until := time.Now().UTC().Add(lease)
	_, err := r.pool.Exec(ctx, `
		UPDATE jobs
		SET stage = $2, locked_until = $3, updated_at = now()
		WHERE id = $1::uuid AND status = 'processing'`, id, stage, until)
	return err
}

func (r *Repo) Delay(ctx context.Context, id string, until time.Time, reason string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE jobs
		SET status = 'queued',
		    stage = NULL,
		    run_at = $2,
		    locked_by = NULL,
		    locked_until = NULL,
		    last_error = $3,
		    updated_at = now()
		WHERE id = $1::uuid`, id, until, reason)
	return err
}

func (r *Repo) Fail(ctx context.Context, id, reason string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE jobs
		SET status = 'failed',
		    stage = 'done',
		    locked_by = NULL,
		    locked_until = NULL,
		    last_error = $2,
		    updated_at = now()
		WHERE id = $1::uuid`, id, reason)
	return err
}

func (r *Repo) Status(ctx context.Context, id string) (string, error) {
	var status string
	err := r.pool.QueryRow(ctx, `SELECT status FROM jobs WHERE id = $1::uuid`, id).Scan(&status)
	return status, err
}

func (r *Repo) DeviceStatus(ctx context.Context, deviceID string) (string, error) {
	var status string
	err := r.pool.QueryRow(ctx, `
		SELECT status FROM devices WHERE id = $1::uuid AND deleted_at IS NULL`, deviceID).Scan(&status)
	if err == pgx.ErrNoRows {
		return "", err
	}
	return status, err
}

func (r *Repo) Reap(ctx context.Context) (int64, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE jobs
		SET status = 'queued',
		    stage = NULL,
		    locked_by = NULL,
		    locked_until = NULL,
		    updated_at = now()
		WHERE status = 'processing'
		  AND locked_until < now()
		  AND (stage IS NULL OR stage = 'claimed')`)
	if err != nil {
		return 0, err
	}
	n := tag.RowsAffected()

	tag2, err := r.pool.Exec(ctx, `
		UPDATE jobs j
		SET status = 'failed',
		    stage = 'done',
		    locked_by = NULL,
		    locked_until = NULL,
		    last_error = 'OUTCOME_UNKNOWN',
		    updated_at = now()
		FROM messages m
		WHERE j.status = 'processing'
		  AND j.locked_until < now()
		  AND j.stage = 'dispatching'
		  AND m.id = (j.payload->>'message_id')::uuid
		  AND m.status IN ('queued', 'processing')`)
	if err != nil {
		return n, err
	}
	if tag2.RowsAffected() > 0 {
		_, _ = r.pool.Exec(ctx, `
			UPDATE messages m
			SET status = 'failed',
			    failure_code = 'OUTCOME_UNKNOWN',
			    failure_reason = 'Hasil pengiriman tidak diketahui. Silakan kirim ulang.'
			FROM jobs j
			WHERE j.status = 'failed'
			  AND j.last_error = 'OUTCOME_UNKNOWN'
			  AND j.updated_at > now() - interval '1 minute'
			  AND m.id = (j.payload->>'message_id')::uuid
			  AND m.status IN ('queued', 'processing')`)
	}
	return n + tag2.RowsAffected(), nil
}

func (r *Repo) MessageFailureCode(ctx context.Context, messageID string) (string, error) {
	var code string
	err := r.pool.QueryRow(ctx, `
		SELECT COALESCE(failure_code, '') FROM messages WHERE id = $1::uuid`, messageID).Scan(&code)
	return code, err
}

func (r *Repo) PauseDevice(ctx context.Context, deviceID string, until time.Time) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE devices
		SET send_paused_until = $2, updated_at = now()
		WHERE id = $1::uuid AND deleted_at IS NULL`, deviceID, until)
	return err
}

func (r *Repo) TenantStatus(ctx context.Context, tenantID string) (string, error) {
	var status string
	err := r.pool.QueryRow(ctx, `SELECT status FROM tenants WHERE id = $1::uuid`, tenantID).Scan(&status)
	return status, err
}

const (
	maxSuspendWait  = 24 * time.Hour
	suspendDelayTTL = 5 * time.Minute
)

func suspendDecision(createdAt time.Time, now time.Time) (delay bool, fail bool) {
	elapsed := now.Sub(createdAt)
	if elapsed >= maxSuspendWait {
		return false, true
	}
	return true, false
}

func ParseSend(payload json.RawMessage) (SendPayload, error) {
	var p SendPayload
	err := json.Unmarshal(payload, &p)
	return p, err
}
