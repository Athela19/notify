package admin

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/audit"
)

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo { return &Repo{pool: pool} }

const tenantColumns = `
	t.id::text, t.name, t.status, t.timezone, t.default_country_code, t.created_at, t.updated_at,
	(SELECT COUNT(*) FROM devices d WHERE d.tenant_id = t.id AND d.deleted_at IS NULL),
	(SELECT COUNT(*) FROM users u WHERE u.tenant_id = t.id AND u.deleted_at IS NULL)`

func scanTenant(row pgx.Row, out *TenantSummary) error {
	return row.Scan(&out.ID, &out.Name, &out.Status, &out.Timezone, &out.DefaultCountryCode,
		&out.CreatedAt, &out.UpdatedAt, &out.DeviceCount, &out.UserCount)
}

func (r *Repo) ListTenants(ctx context.Context, f TenantFilter) ([]TenantSummary, int64, error) {
	where := []string{"($1 = '' OR t.name ILIKE '%' || $1 || '%')", "($2 = '' OR t.status = $2)"}
	args := []any{f.Query, f.Status}
	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM tenants t WHERE `+strings.Join(where, " AND "), args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, f.PerPage, (f.Page-1)*f.PerPage)
	rows, err := r.pool.Query(ctx, `
		SELECT `+tenantColumns+`
		FROM tenants t
		WHERE `+strings.Join(where, " AND ")+`
		ORDER BY t.created_at DESC
		LIMIT $3 OFFSET $4`, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []TenantSummary{}
	for rows.Next() {
		var t TenantSummary
		if err := scanTenant(rows, &t); err != nil {
			return nil, 0, err
		}
		out = append(out, t)
	}
	return out, total, rows.Err()
}

func (r *Repo) GetTenant(ctx context.Context, tenantID string) (TenantSummary, error) {
	var t TenantSummary
	err := scanTenant(r.pool.QueryRow(ctx, `SELECT `+tenantColumns+` FROM tenants t WHERE t.id = $1::uuid`, tenantID), &t)
	return t, err
}

func (r *Repo) TodayUsage(ctx context.Context, tenantID string, today time.Time) (outbound, inbound int64, err error) {
	err = r.pool.QueryRow(ctx, `
		SELECT outbound_count, inbound_count FROM usage_counters
		WHERE tenant_id = $1::uuid AND date = $2::date`,
		tenantID, today.Format("2006-01-02")).Scan(&outbound, &inbound)
	if err != nil {
		return 0, 0, err
	}
	return outbound, inbound, nil
}

func (r *Repo) SuccessfulOutboundMonth(ctx context.Context, tenantID string, from, to time.Time) (int64, error) {
	var n int64
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM messages
		WHERE tenant_id = $1::uuid AND direction = 'outbound'
		  AND status IN ('sent', 'delivered', 'read')
		  AND created_at >= $2 AND created_at < $3`, tenantID, from.UTC(), to.UTC()).Scan(&n)
	return n, err
}

func (r *Repo) SetTenantStatus(ctx context.Context, entry audit.Entry, tenantID, status string) (TenantSummary, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return TenantSummary{}, err
	}
	defer tx.Rollback(ctx)
	var t TenantSummary
	if err := scanTenant(tx.QueryRow(ctx, `
		UPDATE tenants t SET status = $2, updated_at = now()
		WHERE id = $1::uuid
		RETURNING `+tenantColumns, tenantID, status), &t); err != nil {
		return TenantSummary{}, err
	}
	if err := audit.Insert(ctx, tx, entry); err != nil {
		return TenantSummary{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return TenantSummary{}, err
	}
	return t, nil
}

func (r *Repo) ListDevices(ctx context.Context, f DeviceFilter) ([]DeviceSummary, int64, error) {
	where := []string{
		"($1 = '' OR t.name ILIKE '%' || $1 || '%' OR d.name ILIKE '%' || $1 || '%' OR coalesce(d.phone_number, '') ILIKE '%' || $1 || '%')",
		"($2 = '' OR d.status = $2)",
		"($3 = '' OR d.tenant_id = $3::uuid)",
		"d.deleted_at IS NULL",
	}
	args := []any{f.Query, f.Status, f.TenantID}
	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM devices d JOIN tenants t ON t.id = d.tenant_id WHERE `+strings.Join(where, " AND "), args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, f.PerPage, (f.Page-1)*f.PerPage)
	rows, err := r.pool.Query(ctx, `
		SELECT d.id::text, d.tenant_id::text, t.name, d.name, coalesce(d.phone_number, ''), d.status, d.last_connected_at, d.created_at
		FROM devices d JOIN tenants t ON t.id = d.tenant_id
		WHERE `+strings.Join(where, " AND ")+`
		ORDER BY d.created_at DESC
		LIMIT $4 OFFSET $5`, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []DeviceSummary{}
	for rows.Next() {
		var d DeviceSummary
		if err := rows.Scan(&d.ID, &d.TenantID, &d.TenantName, &d.Name, &d.PhoneNumber, &d.Status, &d.LastConnectedAt, &d.CreatedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, d)
	}
	return out, total, rows.Err()
}

func (r *Repo) ListWebhookFailures(ctx context.Context, f WebhookFilter) ([]WebhookFailure, int64, error) {
	where := []string{"d.status IN ('failed', 'exhausted')"}
	args := []any{}
	n := 1
	if f.Query != "" {
		where = append(where, fmt.Sprintf("($%d = '' OR coalesce(ev.type, '') ILIKE '%%' || $%d || '%%' OR coalesce(t.name, '') ILIKE '%%' || $%d || '%%')", n, n, n))
		args = append(args, f.Query)
		n++
	}
	if f.Status != "" {
		where = append(where, fmt.Sprintf("d.status = $%d", n))
		args = append(args, f.Status)
		n++
	}
	if f.TenantID != "" {
		where = append(where, fmt.Sprintf("d.tenant_id = $%d::uuid", n))
		args = append(args, f.TenantID)
		n++
	}
	whereClause := strings.Join(where, " AND ")
	from := `
		FROM webhook_deliveries d
		LEFT JOIN tenants t ON t.id = d.tenant_id
		LEFT JOIN webhook_events ev ON ev.id = d.event_id AND ev.tenant_id = d.tenant_id
		WHERE ` + whereClause
	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*)`+from, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, f.PerPage, (f.Page-1)*f.PerPage)
	rows, err := r.pool.Query(ctx, `
		SELECT d.id::text, d.tenant_id::text, coalesce(t.name, ''), d.endpoint_id::text, coalesce(ev.type, ''), d.status, d.attempt, d.http_status, d.created_at, d.next_attempt_at`+from+fmt.Sprintf(`
		ORDER BY d.created_at DESC
		LIMIT $%d OFFSET $%d`, n, n+1), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []WebhookFailure{}
	for rows.Next() {
		var w WebhookFailure
		if err := rows.Scan(&w.ID, &w.TenantID, &w.TenantName, &w.EndpointID, &w.EventType, &w.Status, &w.Attempt, &w.HTTPStatus, &w.CreatedAt, &w.NextAttemptAt); err != nil {
			return nil, 0, err
		}
		out = append(out, w)
	}
	return out, total, rows.Err()
}

func (r *Repo) ListAudit(ctx context.Context, f AuditFilter) ([]AuditEntry, int64, error) {
	where := []string{}
	args := []any{}
	n := 1
	add := func(cond string, val any) {
		where = append(where, fmt.Sprintf(cond, n))
		args = append(args, val)
		n++
	}
	if f.TenantID != "" {
		add("tenant_id = $%d::uuid", f.TenantID)
	}
	if f.Action != "" {
		add("action = $%d", f.Action)
	}
	if f.ResourceType != "" {
		add("resource_type = $%d", f.ResourceType)
	}
	if f.ActorType != "" {
		add("actor_type = $%d", f.ActorType)
	}
	if f.ActorID != "" {
		add("actor_id = $%d::uuid", f.ActorID)
	}
	if f.From != nil {
		add("created_at >= $%d", *f.From)
	}
	if f.To != nil {
		add("created_at <= $%d", *f.To)
	}
	whereClause := ""
	if len(where) > 0 {
		whereClause = " WHERE " + strings.Join(where, " AND ")
	}
	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM audit_logs`+whereClause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, f.PerPage, (f.Page-1)*f.PerPage)
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, coalesce(tenant_id::text, ''), actor_type, coalesce(actor_id::text, ''), action,
			coalesce(resource_type, ''), coalesce(resource_id::text, ''), coalesce(host(ip), ''),
			coalesce(request_id, ''), coalesce(reason, ''), created_at
		FROM audit_logs`+whereClause+fmt.Sprintf(`
		ORDER BY created_at DESC, id DESC
		LIMIT $%d OFFSET $%d`, n, n+1), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []AuditEntry{}
	for rows.Next() {
		var e AuditEntry
		if err := rows.Scan(&e.ID, &e.TenantID, &e.ActorType, &e.ActorID, &e.Action, &e.ResourceType, &e.ResourceID, &e.IP, &e.RequestID, &e.Reason, &e.CreatedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, e)
	}
	return out, total, rows.Err()
}
