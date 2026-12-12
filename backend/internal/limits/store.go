package limits

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func parseSettingValue(raw []byte) (int64, error) {
	var n int64
	if err := json.Unmarshal(raw, &n); err == nil {
		return n, nil
	}
	var f float64
	if err := json.Unmarshal(raw, &f); err != nil {
		return 0, fmt.Errorf("nilai pengaturan bukan angka: %s", string(raw))
	}
	return int64(f), nil
}

func scanSettings(rows interface {
	Next() bool
	Scan(...any) error
	Err() error
	Close()
}) (map[Key]int64, error) {
	out := make(map[Key]int64)
	for rows.Next() {
		var key string
		var raw []byte
		if err := rows.Scan(&key, &raw); err != nil {
			return nil, err
		}
		v, err := parseSettingValue(raw)
		if err != nil {
			continue
		}
		out[Key(key)] = v
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) GlobalSettings(ctx context.Context) (map[Key]int64, error) {
	if s.pool == nil {
		return map[Key]int64{}, nil
	}
	rows, err := s.pool.Query(ctx, `SELECT key, value FROM system_settings`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanSettings(rows)
}

func (s *Store) TenantSettings(ctx context.Context, tenantID string) (map[Key]int64, error) {
	if s.pool == nil || tenantID == "" {
		return map[Key]int64{}, nil
	}
	rows, err := s.pool.Query(ctx,
		`SELECT key, value FROM tenant_settings WHERE tenant_id = $1::uuid`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanSettings(rows)
}

func (s *Store) SetGlobal(ctx context.Context, values map[Key]int64) error {
	return s.set(ctx, values, "")
}

func (s *Store) SetTenant(ctx context.Context, tenantID string, values map[Key]int64) error {
	return s.set(ctx, values, tenantID)
}

func (s *Store) set(ctx context.Context, values map[Key]int64, tenantID string) error {
	if s.pool == nil {
		return fmt.Errorf("database konfigurasi tidak tersedia")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := s.setInTx(ctx, tx, values, tenantID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) setInTx(ctx context.Context, tx pgx.Tx, values map[Key]int64, tenantID string) error {
	for k, v := range values {
		raw, err := json.Marshal(v)
		if err != nil {
			return err
		}
		if tenantID == "" {
			_, err = tx.Exec(ctx, `
				INSERT INTO system_settings (key, value, updated_at) VALUES ($1, $2::jsonb, now())
				ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = now()`,
				string(k), string(raw))
		} else {
			_, err = tx.Exec(ctx, `
				INSERT INTO tenant_settings (tenant_id, key, value, updated_at) VALUES ($1::uuid, $2, $3::jsonb, now())
				ON CONFLICT (tenant_id, key) DO UPDATE SET value = EXCLUDED.value, updated_at = now()`,
				tenantID, string(k), string(raw))
		}
		if err != nil {
			return err
		}
	}
	return nil
}
