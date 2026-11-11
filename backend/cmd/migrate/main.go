package main

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/migrations"
)

func main() {
	command := "up"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		fmt.Fprintln(os.Stderr, "DATABASE_URL wajib diisi")
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		fail(err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		fail(err)
	}

	conn, err := pool.Acquire(ctx)
	if err != nil {
		fail(err)
	}
	defer conn.Release()

	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock(hashtext('notifwa_migrations'))"); err != nil {
		fail(err)
	}
	defer conn.Exec(context.Background(), "SELECT pg_advisory_unlock(hashtext('notifwa_migrations'))")

	if _, err := conn.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version text PRIMARY KEY,
		applied_at timestamptz NOT NULL DEFAULT now()
	)`); err != nil {
		fail(err)
	}

	applied, err := appliedVersions(ctx, conn.Conn())
	if err != nil {
		fail(err)
	}

	files, err := migrations.FS.ReadDir(".")
	if err != nil {
		fail(err)
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Name() < files[j].Name() })

	switch command {
	case "up":
		runUp(ctx, conn.Conn(), files, applied)
	case "status":
		runStatus(files, applied)
	default:
		fmt.Fprintf(os.Stderr, "perintah tidak dikenal: %s (gunakan up/status)\n", command)
		os.Exit(1)
	}
}

func appliedVersions(ctx context.Context, conn *pgx.Conn) (map[string]bool, error) {
	rows, err := conn.Query(ctx, "SELECT version FROM schema_migrations")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := map[string]bool{}
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		out[v] = true
	}
	return out, rows.Err()
}

func runUp(ctx context.Context, conn *pgx.Conn, files []os.DirEntry, applied map[string]bool) {
	count := 0
	for _, f := range files {
		name := f.Name()
		if !strings.HasSuffix(name, ".sql") || applied[name] {
			continue
		}
		body, err := migrations.FS.ReadFile(name)
		if err != nil {
			fail(err)
		}

		tx, err := conn.Begin(ctx)
		if err != nil {
			fail(err)
		}
		if _, err := tx.Exec(ctx, string(body)); err != nil {
			_ = tx.Rollback(ctx)
			fail(fmt.Errorf("%s: %w", name, err))
		}
		if _, err := tx.Exec(ctx, "INSERT INTO schema_migrations (version) VALUES ($1)", name); err != nil {
			_ = tx.Rollback(ctx)
			fail(err)
		}
		if err := tx.Commit(ctx); err != nil {
			fail(err)
		}
		fmt.Println("applied", name)
		count++
	}
	if count == 0 {
		fmt.Println("tidak ada migrasi baru")
	}
}

func runStatus(files []os.DirEntry, applied map[string]bool) {
	for _, f := range files {
		if !strings.HasSuffix(f.Name(), ".sql") {
			continue
		}
		state := "pending"
		if applied[f.Name()] {
			state = "applied"
		}
		fmt.Printf("%-12s %s\n", state, f.Name())
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "migrate:", err)
	os.Exit(1)
}
