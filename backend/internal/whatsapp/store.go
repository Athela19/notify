package whatsapp

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/url"
	"strings"

	_ "github.com/lib/pq"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
)

const schema = "wa_store"

type Store struct {
	c  *sqlstore.Container
	db *sql.DB
}

func Open(ctx context.Context, dsn string, log *slog.Logger) (*Store, error) {
	if strings.TrimSpace(dsn) == "" {
		return nil, fmt.Errorf("WA_STORE_DSN / DATABASE_URL kosong")
	}

	adminDSN, err := dsnSchema(dsn, "public")
	if err != nil {
		return nil, err
	}
	admin, err := sql.Open("postgres", adminDSN)
	if err != nil {
		return nil, fmt.Errorf("buka db store: %w", err)
	}
	defer admin.Close()
	if _, err := admin.ExecContext(ctx, `CREATE SCHEMA IF NOT EXISTS `+schema); err != nil {
		return nil, fmt.Errorf("buat skema %s: %w", schema, err)
	}

	storeDSN, err := dsnSchema(dsn, schema)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("postgres", storeDSN)
	if err != nil {
		return nil, fmt.Errorf("buka db store (schema): %w", err)
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(2)

	c := sqlstore.NewWithDB(db, "postgres", toLog(log))
	if err := c.Upgrade(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("upgrade whatsmeow store: %w", err)
	}

	s := &Store{c: c, db: db}
	if err := s.ensureLink(ctx); err != nil {
		_ = s.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Container() *sqlstore.Container { return s.c }

func (s *Store) Close() error {
	if s == nil {
		return nil
	}
	if s.c != nil {
		return s.c.Close()
	}
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

func (s *Store) ensureLink(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `
		DO $$
		BEGIN
			-- Nama tabel lama sebelum rebranding; dipertahankan agar data link tidak hilang.
			IF to_regclass('public.wanot_device_link') IS NOT NULL
				AND to_regclass('public.notify_device_link') IS NULL THEN
				ALTER TABLE wanot_device_link RENAME TO notify_device_link;
			END IF;
		END $$;

		CREATE TABLE IF NOT EXISTS notify_device_link (
			business_device_id uuid PRIMARY KEY,
			jid text NOT NULL UNIQUE,
			updated_at timestamptz NOT NULL DEFAULT now()
		)`)
	if err != nil {
		return fmt.Errorf("buat notify_device_link: %w", err)
	}
	return nil
}

func (s *Store) JID(ctx context.Context, deviceID string) (string, error) {
	var jid string
	err := s.db.QueryRowContext(ctx, `
		SELECT jid FROM notify_device_link WHERE business_device_id = $1::uuid`, deviceID).Scan(&jid)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return jid, err
}

func (s *Store) Link(ctx context.Context, deviceID, jid string) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO notify_device_link (business_device_id, jid)
		VALUES ($1::uuid, $2)
		ON CONFLICT (business_device_id) DO UPDATE
		SET jid = EXCLUDED.jid, updated_at = now()`, deviceID, jid)
	return err
}

func (s *Store) Unlink(ctx context.Context, deviceID string) error {
	_, err := s.db.ExecContext(ctx, `
		DELETE FROM notify_device_link WHERE business_device_id = $1::uuid`, deviceID)
	return err
}

func (s *Store) LinkedIDs(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT business_device_id::text FROM notify_device_link`)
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

func (s *Store) DeleteDevice(ctx context.Context, deviceID string) error {
	jidStr, err := s.JID(ctx, deviceID)
	if err != nil {
		return err
	}
	if jidStr != "" {
		jid, err := types.ParseJID(jidStr)
		if err == nil {
			if dev, err := s.c.GetDevice(ctx, jid); err == nil && dev != nil {
				_ = dev.Delete(ctx)
			}
		}
	}
	return s.Unlink(ctx, deviceID)
}

func dsnSchema(raw, schemaName string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("parse DSN: %w", err)
	}
	q := u.Query()
	q.Set("search_path", schemaName)
	q.Set("binary_parameters", "yes")
	u.RawQuery = q.Encode()
	return u.String(), nil
}
