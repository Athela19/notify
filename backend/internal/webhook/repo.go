package webhook

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DBTX interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

const endpointColumns = `id::text, tenant_id::text, url, events, status, consecutive_failures,
	secret_rotated_at, created_at, updated_at,
	(SELECT max(d.created_at) FROM webhook_deliveries d WHERE d.endpoint_id = id) AS last_delivery_at,
	COALESCE((SELECT ROUND(100.0 * COUNT(*) FILTER (WHERE d.status = 'success') / NULLIF(COUNT(*), 0), 2)
		FROM webhook_deliveries d WHERE d.endpoint_id = id), 0)::float8 AS success_rate,
	(octet_length(secret_encrypted) > 0) AS has_secret`

func scanEndpoint(row pgx.Row) (Endpoint, error) {
	var e Endpoint
	err := row.Scan(
		&e.ID, &e.TenantID, &e.URL, &e.Events, &e.Status, &e.ConsecutiveFailures,
		&e.SecretRotatedAt, &e.CreatedAt, &e.UpdatedAt, &e.LastDeliveryAt, &e.SuccessRate, &e.HasSecret,
	)
	if e.Events == nil {
		e.Events = []string{}
	}
	return e, err
}

func (r *Repo) List(ctx context.Context, tenantID string, f ListFilter) ([]Endpoint, error) {
	where := []string{"tenant_id = $1::uuid"}
	args := []any{tenantID}
	n := 2
	if f.Status != "" {
		where = append(where, fmt.Sprintf("status = $%d", n))
		args = append(args, f.Status)
		n++
	}
	if f.Q != "" {
		where = append(where, fmt.Sprintf("(url ILIKE '%%' || $%d || '%%' OR array_to_string(events, ' ') ILIKE '%%' || $%d || '%%')", n, n))
		args = append(args, f.Q)
		n++
	}
	args = append(args, f.PerPage, (f.Page-1)*f.PerPage)
	rows, err := r.pool.Query(ctx, `
		SELECT `+endpointColumns+`
		FROM webhook_endpoints
		WHERE `+strings.Join(where, " AND ")+`
		ORDER BY created_at DESC, id DESC
		LIMIT $`+fmt.Sprint(n)+` OFFSET $`+fmt.Sprint(n+1), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Endpoint, 0)
	for rows.Next() {
		e, err := scanEndpoint(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *Repo) Count(ctx context.Context, tenantID string, f ListFilter) (int, error) {
	where := []string{"tenant_id = $1::uuid"}
	args := []any{tenantID}
	n := 2
	if f.Status != "" {
		where = append(where, fmt.Sprintf("status = $%d", n))
		args = append(args, f.Status)
		n++
	}
	if f.Q != "" {
		where = append(where, fmt.Sprintf("(url ILIKE '%%' || $%d || '%%' OR array_to_string(events, ' ') ILIKE '%%' || $%d || '%%')", n, n))
		args = append(args, f.Q)
	}
	var total int
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM webhook_endpoints
		WHERE `+strings.Join(where, " AND "), args...).Scan(&total)
	return total, err
}

func (r *Repo) Get(ctx context.Context, tenantID, id string) (Endpoint, error) {
	return scanEndpoint(r.pool.QueryRow(ctx, `
		SELECT `+endpointColumns+`
		FROM webhook_endpoints
		WHERE tenant_id = $1::uuid AND id = $2::uuid`, tenantID, id))
}

func (r *Repo) GetForDelivery(ctx context.Context, tenantID, id string) (Endpoint, []byte, []byte, error) {
	var e Endpoint
	var secret, prev []byte
	err := r.pool.QueryRow(ctx, `
		SELECT id::text, tenant_id::text, url, events, status, consecutive_failures,
			secret_rotated_at, created_at, updated_at, secret_encrypted, secret_prev_encrypted
		FROM webhook_endpoints
		WHERE tenant_id = $1::uuid AND id = $2::uuid`, tenantID, id).Scan(
		&e.ID, &e.TenantID, &e.URL, &e.Events, &e.Status, &e.ConsecutiveFailures,
		&e.SecretRotatedAt, &e.CreatedAt, &e.UpdatedAt, &secret, &prev,
	)
	e.HasSecret = len(secret) > 0
	return e, secret, prev, err
}

func (r *Repo) Create(ctx context.Context, e Endpoint, secret []byte) (Endpoint, error) {
	return scanEndpoint(r.pool.QueryRow(ctx, `
		INSERT INTO webhook_endpoints (tenant_id, url, events, status, secret_encrypted)
		VALUES ($1::uuid, $2, $3, $4, $5)
		RETURNING `+endpointColumns,
		e.TenantID, e.URL, e.Events, e.Status, secret))
}

func (r *Repo) Update(ctx context.Context, tenantID, id, url string, events []string, status string) (Endpoint, error) {
	return scanEndpoint(r.pool.QueryRow(ctx, `
		WITH updated AS (
			UPDATE webhook_endpoints
			SET url = $3,
			    events = $4,
			    status = $5,
			    consecutive_failures = CASE WHEN $5 = 'active' THEN 0 ELSE consecutive_failures END,
			    updated_at = now()
			WHERE tenant_id = $1::uuid AND id = $2::uuid
			RETURNING *
		)
		SELECT `+endpointColumns+` FROM updated`, tenantID, id, url, events, status))
}

func (r *Repo) Delete(ctx context.Context, tenantID, id string) error {
	tag, err := r.pool.Exec(ctx, `
		DELETE FROM webhook_endpoints
		WHERE tenant_id = $1::uuid AND id = $2::uuid`, tenantID, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *Repo) Rotate(ctx context.Context, tenantID, id string, secret []byte) (Endpoint, error) {
	return scanEndpoint(r.pool.QueryRow(ctx, `
		WITH updated AS (
			UPDATE webhook_endpoints
			SET secret_prev_encrypted = secret_encrypted,
			    secret_encrypted = $3,
			    secret_rotated_at = now(),
			    updated_at = now()
			WHERE tenant_id = $1::uuid AND id = $2::uuid
			RETURNING *
		)
		SELECT `+endpointColumns+` FROM updated`, tenantID, id, secret))
}

func (r *Repo) ActiveEndpointsForEvent(ctx context.Context, q DBTX, tenantID, eventType string) ([]string, error) {
	rows, err := q.Query(ctx, `
		SELECT id::text FROM webhook_endpoints
		WHERE tenant_id = $1::uuid AND status = 'active' AND $2 = ANY(events)`, tenantID, eventType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func (r *Repo) InsertEvent(ctx context.Context, q DBTX, e Event) error {
	_, err := q.Exec(ctx, `
		INSERT INTO webhook_events (id, tenant_id, type, payload, created_at)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5)`,
		e.ID, e.TenantID, e.Type, e.Payload, e.OccurredAt)
	return err
}

func (r *Repo) InsertDelivery(ctx context.Context, q DBTX, tenantID, endpointID, eventID string, nextAttempt time.Time) (string, error) {
	id, err := newID()
	if err != nil {
		return "", err
	}
	_, err = q.Exec(ctx, `
		INSERT INTO webhook_deliveries (id, tenant_id, endpoint_id, event_id, status, next_attempt_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, 'pending', $5)`,
		id, tenantID, endpointID, eventID, nextAttempt)
	return id, err
}

func (r *Repo) ListDeliveries(ctx context.Context, tenantID, endpointID string, f DeliveryFilter) ([]Delivery, error) {
	where := []string{"d.tenant_id = $1::uuid", "d.endpoint_id = $2::uuid"}
	args := []any{tenantID, endpointID}
	n := 3
	if f.Status != "" {
		where = append(where, fmt.Sprintf("d.status = $%d", n))
		args = append(args, f.Status)
		n++
	}
	if f.EventType != "" {
		where = append(where, fmt.Sprintf("e.type = $%d", n))
		args = append(args, f.EventType)
		n++
	}
	args = append(args, f.PerPage, (f.Page-1)*f.PerPage)
	rows, err := r.pool.Query(ctx, `
		SELECT d.id::text, d.tenant_id::text, d.endpoint_id::text, d.event_id::text, e.type,
			d.attempt, d.http_status, d.response_ms, COALESCE(d.response_snippet, ''),
			d.status, d.next_attempt_at, d.created_at
		FROM webhook_deliveries d
		JOIN webhook_events e ON e.id = d.event_id
		WHERE `+strings.Join(where, " AND ")+`
		ORDER BY d.created_at DESC, d.id DESC
		LIMIT $`+fmt.Sprint(n)+` OFFSET $`+fmt.Sprint(n+1), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Delivery, 0)
	for rows.Next() {
		d, err := scanDelivery(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *Repo) CountDeliveries(ctx context.Context, tenantID, endpointID string, f DeliveryFilter) (int, error) {
	where := []string{"d.tenant_id = $1::uuid", "d.endpoint_id = $2::uuid"}
	args := []any{tenantID, endpointID}
	n := 3
	if f.Status != "" {
		where = append(where, fmt.Sprintf("d.status = $%d", n))
		args = append(args, f.Status)
		n++
	}
	if f.EventType != "" {
		where = append(where, fmt.Sprintf("e.type = $%d", n))
		args = append(args, f.EventType)
	}
	var total int
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM webhook_deliveries d
		JOIN webhook_events e ON e.id = d.event_id
		WHERE `+strings.Join(where, " AND "), args...).Scan(&total)
	return total, err
}

func scanDelivery(row pgx.Row) (Delivery, error) {
	var d Delivery
	err := row.Scan(
		&d.ID, &d.TenantID, &d.EndpointID, &d.EventID, &d.EventType,
		&d.Attempt, &d.HTTPStatus, &d.ResponseMS, &d.ResponseSnippet,
		&d.Status, &d.NextAttemptAt, &d.CreatedAt,
	)
	return d, err
}

func (r *Repo) GetDelivery(ctx context.Context, tenantID, id string) (Delivery, error) {
	return scanDelivery(r.pool.QueryRow(ctx, `
		SELECT d.id::text, d.tenant_id::text, d.endpoint_id::text, d.event_id::text, e.type,
			d.attempt, d.http_status, d.response_ms, COALESCE(d.response_snippet, ''),
			d.status, d.next_attempt_at, d.created_at
		FROM webhook_deliveries d
		JOIN webhook_events e ON e.id = d.event_id
		WHERE d.tenant_id = $1::uuid AND d.id = $2::uuid`, tenantID, id))
}

type Claimed struct {
	Delivery
	URL                 string
	SecretEncrypted     []byte
	SecretPrevEncrypted []byte
	SecretRotatedAt     *time.Time
	Payload             json.RawMessage
}

func (r *Repo) Claim(ctx context.Context, limit int) ([]Claimed, error) {
	rows, err := r.pool.Query(ctx, `
		WITH picked AS (
			SELECT d.id
			FROM webhook_deliveries d
			JOIN webhook_endpoints e ON e.id = d.endpoint_id
			WHERE d.status IN ('pending', 'failed')
			  AND d.next_attempt_at <= now()
			  AND e.status = 'active'
			ORDER BY d.next_attempt_at ASC, d.created_at ASC
			LIMIT $1
			FOR UPDATE OF d SKIP LOCKED
		), moved AS (
			UPDATE webhook_deliveries d
			SET next_attempt_at = now() + interval '60 seconds', updated_at = now()
			FROM picked p
			WHERE d.id = p.id
			RETURNING d.id
		)
		SELECT d.id::text, d.tenant_id::text, d.endpoint_id::text, d.event_id::text, ev.type,
			d.attempt, d.http_status, d.response_ms, COALESCE(d.response_snippet, ''),
			d.status, d.next_attempt_at, d.created_at,
			e.url, e.secret_encrypted, e.secret_prev_encrypted, e.secret_rotated_at, ev.payload
		FROM moved m
		JOIN webhook_deliveries d ON d.id = m.id
		JOIN webhook_endpoints e ON e.id = d.endpoint_id
		JOIN webhook_events ev ON ev.id = d.event_id`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Claimed, 0)
	for rows.Next() {
		var c Claimed
		err := rows.Scan(
			&c.ID, &c.TenantID, &c.EndpointID, &c.EventID, &c.EventType,
			&c.Attempt, &c.HTTPStatus, &c.ResponseMS, &c.ResponseSnippet,
			&c.Status, &c.NextAttemptAt, &c.CreatedAt,
			&c.URL, &c.SecretEncrypted, &c.SecretPrevEncrypted, &c.SecretRotatedAt, &c.Payload,
		)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *Repo) MarkSuccess(ctx context.Context, deliveryID, endpointID string, httpStatus, responseMS int, snippet string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `
		UPDATE webhook_deliveries
		SET status = 'success', attempt = attempt + 1, http_status = $2, response_ms = $3,
		    response_snippet = $4, next_attempt_at = NULL, updated_at = now()
		WHERE id = $1::uuid`, deliveryID, httpStatus, responseMS, snippet); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE webhook_endpoints
		SET consecutive_failures = 0, updated_at = now()
		WHERE id = $1::uuid`, endpointID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *Repo) MarkFailure(ctx context.Context, deliveryID, endpointID string, httpStatus *int, responseMS int, snippet string, exhausted bool, nextAttempt *time.Time, disable bool) (bool, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	status := "failed"
	if exhausted {
		status = "exhausted"
		nextAttempt = nil
	}
	if _, err := tx.Exec(ctx, `
		UPDATE webhook_deliveries
		SET status = $2, attempt = attempt + 1, http_status = $3, response_ms = $4,
		    response_snippet = $5, next_attempt_at = $6, updated_at = now()
		WHERE id = $1::uuid`,
		deliveryID, status, httpStatus, responseMS, snippet, nextAttempt); err != nil {
		return false, err
	}
	var endpointStatus string
	err = tx.QueryRow(ctx, `
		UPDATE webhook_endpoints
		SET consecutive_failures = consecutive_failures + 1,
		    status = CASE
		        WHEN $2 THEN 'disabled'
		        WHEN consecutive_failures + 1 >= 50 THEN 'paused'
		        ELSE status
		    END,
		    updated_at = now()
		WHERE id = $1::uuid
		RETURNING status`, endpointID, disable).Scan(&endpointStatus)
	if err != nil {
		return false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return false, err
	}
	return endpointStatus == "paused", nil
}
