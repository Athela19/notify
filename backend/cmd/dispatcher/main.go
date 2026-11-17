package main

import (
	"context"
	"log/slog"

	"notifwa/internal/platform/app"
	"notifwa/internal/platform/config"
	"notifwa/internal/platform/db"
	"notifwa/internal/webhook"
)

func main() {
	app.Main("dispatcher", run)
}

func run(ctx context.Context, log *slog.Logger, cfg config.Config) error {
	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	webhookSvc, err := webhook.New(pool, log, webhook.Options{
		SecretKey: cfg.WebhookSecretKey,
		AllowHTTP: cfg.Env != "production",
	})
	if err != nil {
		return err
	}
	return webhook.NewDispatcher(webhookSvc, log).Run(ctx)
}
