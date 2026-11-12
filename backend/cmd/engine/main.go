package main

import (
	"context"
	"log/slog"
	"time"

	"notifwa/internal/platform/app"
	"notifwa/internal/platform/config"
	"notifwa/internal/platform/db"
	"notifwa/internal/platform/realtime"
	"notifwa/internal/whatsapp"
)

func main() {
	app.Main("engine", run)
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

	dsn := cfg.WAStoreDSN
	if dsn == "" {
		dsn = cfg.DatabaseURL
	}
	ttl := cfg.EngineLeaseTTL
	if ttl <= 0 {
		ttl = 60 * time.Second
	}
	pairTimeout := cfg.PairingTimeout
	if pairTimeout <= 0 {
		pairTimeout = 5 * time.Minute
	}

	eng, err := whatsapp.New(ctx, pool, whatsapp.Options{
		DSN:            dsn,
		AppName:        cfg.AppName,
		InstanceID:     cfg.EngineInstanceID,
		LeaseTTL:       ttl,
		PollEvery:      5 * time.Second,
		PairingTimeout: pairTimeout,
		SmokeIDs:       cfg.EngineSmokeDevices,
	}, log)
	if err != nil {
		return err
	}
	defer eng.Close()

	return eng.Run(ctx)
}
