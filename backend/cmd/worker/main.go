package main

import (
	"context"
	"log/slog"

	"notifwa/internal/platform/app"
	"notifwa/internal/platform/config"
	"notifwa/internal/platform/db"
	"notifwa/internal/platform/realtime"
	"notifwa/internal/queue"
)

func main() {
	app.Main("worker", run)
}

func run(ctx context.Context, log *slog.Logger, cfg config.Config) error {
	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := realtime.Ensure(ctx, pool); err != nil {
		return err
	}
	return queue.NewWorker(pool, log).Run(ctx)
}
