package main

import (
	"context"
	"log/slog"
	"time"

	"notifwa/internal/platform/app"
	"notifwa/internal/platform/config"
	"notifwa/internal/platform/db"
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

	log.Info("worker ready")
	tick := time.NewTicker(30 * time.Second)
	defer tick.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Info("worker draining")
			return nil
		case <-tick.C:
			pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
			if err := pool.Ping(pingCtx); err != nil {
				log.Warn("db ping failed", "error", err)
			}
			cancel()
		}
	}
}
