package queue

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/messaging"
	"notifwa/internal/platform/realtime"
)

type Worker struct {
	repo  *Repo
	store *messaging.Store
	pool  *pgxpool.Pool
	log   *slog.Logger
	id    string
	lease time.Duration
	wait  time.Duration
	pace  time.Duration
	poll  time.Duration
}

func NewWorker(pool *pgxpool.Pool, log *slog.Logger) *Worker {
	host, _ := os.Hostname()
	return &Worker{
		repo:  NewRepo(pool),
		store: messaging.NewStore(pool),
		pool:  pool,
		log:   log,
		id:    fmt.Sprintf("%s-%d", host, os.Getpid()),
		lease: 2 * time.Minute,
		wait:  60 * time.Second,
		pace:  1500 * time.Millisecond,
		poll:  500 * time.Millisecond,
	}
}

func (w *Worker) SetEventSink(events messaging.EventSink) {
	w.store.SetEventSink(events)
}

func (w *Worker) Run(ctx context.Context) error {
	tick := time.NewTicker(500 * time.Millisecond)
	defer tick.Stop()
	reap := time.NewTicker(15 * time.Second)
	defer reap.Stop()

	w.log.Info("worker started", "id", w.id)
	for {
		select {
		case <-ctx.Done():
			w.log.Info("worker draining")
			return nil
		case <-reap.C:
			if n, err := w.repo.Reap(ctx); err != nil {
				w.log.Warn("reaper failed", "error", err)
			} else if n > 0 {
				w.log.Info("reaper recovered", "count", n)
			}
		case <-tick.C:
			if err := w.step(ctx); err != nil && !errors.Is(err, pgx.ErrNoRows) {
				w.log.Warn("worker step failed", "error", err)
			}
		}
	}
}

func (w *Worker) step(ctx context.Context) error {
	job, err := w.repo.Claim(ctx, w.id, w.lease)
	if errors.Is(err, pgx.ErrNoRows) {
		return pgx.ErrNoRows
	}
	if err != nil {
		return err
	}
	return w.handle(ctx, job)
}

func (w *Worker) handle(ctx context.Context, job Job) error {
	p, err := ParseSend(job.Payload)
	if err != nil || p.MessageID == "" || p.DeviceID == "" {
		_ = w.repo.Fail(ctx, job.ID, "payload invalid")
		if p.MessageID != "" {
			_ = w.store.FailSend(ctx, p.MessageID, job.ID, "PROVIDER_ERROR", "Payload job tidak valid.")
		}
		return nil
	}

	tenantStatus, err := w.repo.TenantStatus(ctx, job.TenantID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			_ = w.store.FailSend(ctx, p.MessageID, job.ID, "TENANT_DELETED", "Tenant tidak ditemukan.")
			return nil
		}
		return err
	}
	if tenantStatus == "suspended" {
		delay, fail := suspendDecision(job.CreatedAt, time.Now().UTC())
		if fail {
			_ = w.repo.Fail(ctx, job.ID, "Akun sedang ditangguhkan.")
			_ = w.store.FailSend(ctx, p.MessageID, job.ID, "ACCOUNT_SUSPENDED", "Akun sedang ditangguhkan.")
			return nil
		}
		if delay {
			until := time.Now().UTC().Add(suspendDelayTTL)
			return w.repo.Delay(ctx, job.ID, until, "tenant suspended")
		}
	}

	status, err := w.repo.DeviceStatus(ctx, p.DeviceID)
	if errors.Is(err, pgx.ErrNoRows) {
		_ = w.store.FailSend(ctx, p.MessageID, job.ID, "DEVICE_DELETED", "Device sudah dihapus.")
		return nil
	}
	if err != nil {
		return err
	}

	switch status {
	case "logged_out":
		_ = w.store.FailSend(ctx, p.MessageID, job.ID, "DEVICE_LOGGED_OUT", "Device sudah logout dari WhatsApp.")
		return nil
	case "suspended":
		_ = w.store.FailSend(ctx, p.MessageID, job.ID, "ACCOUNT_SUSPENDED", "Device sedang ditangguhkan.")
		return nil
	case "connected":
		// ok
	default:
		until := time.Now().UTC().Add(30 * time.Second)
		if job.Attempts >= 30 {
			_ = w.store.FailSend(ctx, p.MessageID, job.ID, "DEVICE_UNAVAILABLE", "Device tidak tersedia terlalu lama.")
			return nil
		}
		return w.repo.Delay(ctx, job.ID, until, "device not connected")
	}

	if err := w.store.MarkProcessing(ctx, p.MessageID); err != nil {
		w.log.Warn("mark processing failed", "job_id", job.ID, "error", err)
	}
	if err := w.repo.SetStage(ctx, job.ID, "dispatching", w.lease); err != nil {
		return err
	}

	cmd, _ := json.Marshal(map[string]string{
		"op":         "send",
		"job_id":     job.ID,
		"message_id": p.MessageID,
		"to":         p.To,
		"text":       p.Text,
		"msg_type":   p.MsgType,
		"media_path": p.MediaPath,
		"media_mime": p.MediaMIME,
		"media_name": p.MediaName,
	})
	if err := realtime.Publish(ctx, w.pool, realtime.Event{
		DeviceID: p.DeviceID,
		Type:     "command",
		Payload:  string(cmd),
	}); err != nil {
		_ = w.repo.Delay(ctx, job.ID, time.Now().UTC().Add(5*time.Second), "publish failed")
		return err
	}

	deadline := time.Now().Add(w.wait)
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.poll):
		}
		st, err := w.repo.Status(ctx, job.ID)
		if err != nil {
			continue
		}
		if st == "done" || st == "failed" || st == "cancelled" {
			time.Sleep(w.pace)
			return nil
		}
	}

	_ = w.store.FailSend(ctx, p.MessageID, job.ID, "OUTCOME_UNKNOWN", "Hasil pengiriman tidak diketahui. Silakan kirim ulang.")
	return nil
}
