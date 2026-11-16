package tenant

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DBTX interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

const columns = `id::text, name, status, timezone, default_country_code, created_at, updated_at`

func scan(row pgx.Row) (Tenant, error) {
	var t Tenant
	err := row.Scan(&t.ID, &t.Name, &t.Status, &t.Timezone, &t.DefaultCountryCode, &t.CreatedAt, &t.UpdatedAt)
	return t, err
}

func (r *Repo) Get(ctx context.Context, tenantID string) (Tenant, error) {
	return scan(r.pool.QueryRow(ctx, `SELECT `+columns+` FROM tenants WHERE id = $1::uuid`, tenantID))
}

func (r *Repo) Update(ctx context.Context, tenantID, name, timezone, country string) (Tenant, error) {
	return scan(r.pool.QueryRow(ctx, `
		UPDATE tenants
		SET name = $2, timezone = $3, default_country_code = $4, updated_at = now()
		WHERE id = $1::uuid
		RETURNING `+columns, tenantID, name, timezone, country))
}
