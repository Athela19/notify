package main

import (
	"context"
	"log/slog"
	"time"

	"notifwa/internal/platform/app"
	"notifwa/internal/platform/config"
)

func main() {
	app.Main("dispatcher", run)
}

func run(ctx context.Context, log *slog.Logger, _ config.Config) error {
	log.Info("dispatcher ready")
	tick := time.NewTicker(30 * time.Second)
	defer tick.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Info("dispatcher draining")
			return nil
		case <-tick.C:
			log.Debug("dispatcher heartbeat")
		}
	}
}
