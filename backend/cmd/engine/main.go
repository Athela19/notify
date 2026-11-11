package main

import (
	"context"
	"log/slog"
	"time"

	"notifwa/internal/platform/app"
	"notifwa/internal/platform/config"
)

func main() {
	app.Main("engine", run)
}

func run(ctx context.Context, log *slog.Logger, _ config.Config) error {
	log.Info("engine ready")
	tick := time.NewTicker(30 * time.Second)
	defer tick.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Info("engine closing connections")
			return nil
		case <-tick.C:
			log.Debug("engine heartbeat")
		}
	}
}
