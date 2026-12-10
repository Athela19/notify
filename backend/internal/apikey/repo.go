package apikey

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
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

const keyColumns = `id::text, tenant_id::text, name, key_prefix, key_hash, scopes, status,
	last_used_at, expires_at, revoked_at, created_at`

func scanKey(row pgx.Row) (Key, error) {
	var k Key
	err := row.Scan(
		&k.ID, &k.TenantID, &k.Name, &k.KeyPrefix, &k.KeyHash, &k.Scopes, &k.Status,
		&k.LastUsedAt, &k.ExpiresAt, &k.RevokedAt, &k.CreatedAt,
	)
	return k, err
}

func (r *Repo) Create(ctx context.Context, k Key) (Key, error) {
	return r.CreateTx(ctx, r.pool, k)
}

func (r *Repo) CreateTx(ctx context.Context, db DBTX, k Key) (Key, error) {
	return scanKey(db.QueryRow(ctx, `
		INSERT INTO api_keys (tenant_id, name, key_prefix, key_hash, scopes, expires_at)
		VALUES ($1::uuid, $2, $3, $4, $5, $6)
		RETURNING `+keyColumns,
		k.TenantID, k.Name, k.KeyPrefix, k.KeyHash, k.Scopes, k.ExpiresAt))
}

func (r *Repo) CountActive(ctx context.Context, db DBTX, tenantID string) (int, error) {
	var n int
	err := db.QueryRow(ctx, `
		SELECT COUNT(*)::int FROM api_keys WHERE tenant_id = $1::uuid AND status = 'active'`, tenantID).Scan(&n)
	return n, err
}

func (r *Repo) List(ctx context.Context, tenantID string, f ListFilter) ([]Key, error) {
	where := []string{"tenant_id = $1::uuid"}
	args := []any{tenantID}
	n := 2
	if f.Status != "" {
		where = append(where, fmt.Sprintf("status = $%d", n))
		args = append(args, f.Status)
		n++
	}
	if f.Q != "" {
		where = append(where, fmt.Sprintf("(name ILIKE '%%' || $%d || '%%' OR key_prefix ILIKE '%%' || $%d || '%%')", n, n))
		args = append(args, f.Q)
		n++
	}
	args = append(args, f.PerPage, (f.Page-1)*f.PerPage)
	rows, err := r.pool.Query(ctx, `
		SELECT `+keyColumns+`
		FROM api_keys
		WHERE `+strings.Join(where, " AND ")+`
		ORDER BY created_at DESC, id DESC
		LIMIT $`+fmt.Sprint(n)+` OFFSET $`+fmt.Sprint(n+1), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Key, 0)
	for rows.Next() {
		k, err := scanKey(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, k)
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
		where = append(where, fmt.Sprintf("(name ILIKE '%%' || $%d || '%%' OR key_prefix ILIKE '%%' || $%d || '%%')", n, n))
		args = append(args, f.Q)
	}
	var total int
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM api_keys
		WHERE `+strings.Join(where, " AND "), args...).Scan(&total)
	return total, err
}

func (r *Repo) Revoke(ctx context.Context, tenantID, id string) (Key, error) {
	return scanKey(r.pool.QueryRow(ctx, `
		UPDATE api_keys
		SET status = 'revoked', revoked_at = now()
		WHERE tenant_id = $1::uuid AND id = $2::uuid AND status = 'active'
		RETURNING `+keyColumns, tenantID, id))
}

func (r *Repo) FindByPrefix(ctx context.Context, prefix string) (FoundKey, error) {
	var found FoundKey
	err := r.pool.QueryRow(ctx, `
		SELECT k.id::text, k.tenant_id::text, k.name, k.key_prefix, k.key_hash, k.scopes, k.status,
			k.last_used_at, k.expires_at, k.revoked_at, k.created_at,
			t.name, t.status, t.timezone
		FROM api_keys k
		JOIN tenants t ON t.id = k.tenant_id
		WHERE k.key_prefix = $1`, prefix).Scan(
		&found.Key.ID, &found.Key.TenantID, &found.Key.Name, &found.Key.KeyPrefix,
		&found.Key.KeyHash, &found.Key.Scopes, &found.Key.Status, &found.Key.LastUsedAt,
		&found.Key.ExpiresAt, &found.Key.RevokedAt, &found.Key.CreatedAt,
		&found.Tenant.Name, &found.Tenant.Status, &found.Tenant.Timezone,
	)
	found.Tenant.ID = found.Key.TenantID
	return found, err
}

func (r *Repo) TouchLastUsed(ctx context.Context, id string) {
	_, _ = r.pool.Exec(ctx, `
		UPDATE api_keys
		SET last_used_at = now()
		WHERE id = $1::uuid
			AND (last_used_at IS NULL OR last_used_at < now() - interval '1 minute')`, id)
}
