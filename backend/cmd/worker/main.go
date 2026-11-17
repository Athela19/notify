package main

import (
	"context"
	"log/slog"

	"notifwa/internal/platform/app"
	"notifwa/internal/platform/config"
	"notifwa/internal/platform/db"
	"notifwa/internal/platform/realtime"
	"notifwa/internal/queue"
	"notifwa/internal/webhook"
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
	webhookSvc, err := webhook.New(pool, log, webhook.Options{
		SecretKey: cfg.WebhookSecretKey,
		AllowHTTP: cfg.Env != "production",
	})
	if err != nil {
		return err
	}
	worker := queue.NewWorker(pool, log)
	worker.SetEventSink(webhookSvc)
	return worker.Run(ctx)
}
