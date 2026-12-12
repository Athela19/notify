package main

import (
	"context"
	"log/slog"
	"sync"

	"notifwa/internal/broadcast"
	"notifwa/internal/messaging"
	"notifwa/internal/platform/app"
	"notifwa/internal/platform/config"
	"notifwa/internal/platform/db"
	"notifwa/internal/platform/realtime"
	"notifwa/internal/queue"
	"notifwa/internal/retention"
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
	worker.SetPacing(cfg.SendPaceMin(), cfg.SendPaceJitter())
	worker.SetCircuitBreaker(cfg.SendPauseFails, cfg.SendPauseDuration())
	worker.SetEventSink(webhookSvc)

	retentionRunner := retention.New(pool, log, retention.Options{
		Enabled:        cfg.Retention.Enabled,
		DryRun:         cfg.Retention.DryRun,
		Interval:       cfg.Retention.Interval,
		Batch:          cfg.Retention.Batch,
		MessagesDays:   cfg.Retention.MessagesDays,
		JobsDays:       cfg.Retention.JobsDays,
		DeliveriesDays: cfg.Retention.DeliveriesDays,
		AuditDays:      cfg.Retention.AuditDays,
		SessionsDays:   cfg.Retention.SessionsDays,
		TokensDays:     cfg.Retention.TokensDays,
	})
	retentionCtx, stopRetention := context.WithCancel(ctx)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := retentionRunner.Run(retentionCtx); err != nil && retentionCtx.Err() == nil {
			log.Error("retention job stopped", "error", err)
		}
	}()

	msgSvc := messaging.New(pool, log)
	msgSvc.SetQueueLimit(cfg.QueueLimit)
	msgSvc.SetSendPace(cfg.SendPaceMin(), cfg.SendPaceJitter())
	broadcastSvc := broadcast.New(pool, msgSvc)
	broadcastSvc.SetMaxRecipients(cfg.BroadcastMaxRecipients)
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := broadcastSvc.RunScheduler(retentionCtx); err != nil && retentionCtx.Err() == nil {
			log.Error("broadcast scheduler stopped", "error", err)
		}
	}()

	runErr := worker.Run(ctx)
	stopRetention()
	wg.Wait()
	return runErr
}
