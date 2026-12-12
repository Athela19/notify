package queue

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sync"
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

	failMu           sync.Mutex
	failures         []time.Time
	lastFailWarn     time.Time
	lastJob          time.Time
	lastQueueCheck   time.Time
	lastSentByDevice map[string]time.Time
}

func envDuration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d >= 0 {
			return d
		}
	}
	return fallback
}

func NewWorker(pool *pgxpool.Pool, log *slog.Logger) *Worker {
	host, _ := os.Hostname()
	return &Worker{
		repo:             NewRepo(pool),
		store:            messaging.NewStore(pool),
		pool:             pool,
		log:              log,
		id:               fmt.Sprintf("%s-%d", host, os.Getpid()),
		lease:            2 * time.Minute,
		wait:             90 * time.Second,
		pace:             envDuration("WORKER_SEND_PACE", 500*time.Millisecond),
		poll:             100 * time.Millisecond,
		lastJob:          time.Now(),
		lastSentByDevice: map[string]time.Time{},
	}
}

func (w *Worker) SetEventSink(events messaging.EventSink) {
	w.store.SetEventSink(events)
}

func (w *Worker) Run(ctx context.Context) error {
	tick := time.NewTicker(w.poll)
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
			err := w.step(ctx)
			switch {
			case errors.Is(err, pgx.ErrNoRows):
				w.checkStuckQueue(ctx)
			case err != nil:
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
	w.lastJob = time.Now()
	return w.handle(ctx, job)
}

func (w *Worker) handle(ctx context.Context, job Job) error {
	p, err := ParseSend(job.Payload)
	log := w.log.With("job_id", job.ID, "message_id", p.MessageID, "request_id", p.RequestID)
	if err != nil || p.MessageID == "" || p.DeviceID == "" {
		log.Warn("job payload invalid", "error", err)
		_ = w.repo.Fail(ctx, job.ID, "payload invalid")
		if p.MessageID != "" {
			w.failSend(ctx, p.MessageID, job.ID, "PROVIDER_ERROR", "Payload job tidak valid.")
		} else {
			w.noteJobFailure("INVALID_PAYLOAD")
		}
		return nil
	}

	tenantStatus, err := w.repo.TenantStatus(ctx, job.TenantID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			w.failSend(ctx, p.MessageID, job.ID, "TENANT_DELETED", "Tenant tidak ditemukan.")
			return nil
		}
		return err
	}
	if tenantStatus == "suspended" {
		delay, fail := suspendDecision(job.CreatedAt, time.Now().UTC())
		if fail {
			_ = w.repo.Fail(ctx, job.ID, "Akun sedang ditangguhkan.")
			w.failSend(ctx, p.MessageID, job.ID, "ACCOUNT_SUSPENDED", "Akun sedang ditangguhkan.")
			return nil
		}
		if delay {
			until := time.Now().UTC().Add(suspendDelayTTL)
			return w.repo.Delay(ctx, job.ID, until, "tenant suspended")
		}
	}

	status, err := w.repo.DeviceStatus(ctx, p.DeviceID)
	if errors.Is(err, pgx.ErrNoRows) {
		w.failSend(ctx, p.MessageID, job.ID, "DEVICE_DELETED", "Device sudah dihapus.")
		return nil
	}
	if err != nil {
		return err
	}

	switch status {
	case "logged_out":
		log.Warn("device logged out", "device_id", p.DeviceID)
		w.failSend(ctx, p.MessageID, job.ID, "DEVICE_LOGGED_OUT", "Device sudah logout dari WhatsApp.")
		return nil
	case "suspended":
		log.Warn("device suspended", "device_id", p.DeviceID)
		w.failSend(ctx, p.MessageID, job.ID, "ACCOUNT_SUSPENDED", "Device sedang ditangguhkan.")
		return nil
	case "connected":

	default:
		until := time.Now().UTC().Add(30 * time.Second)
		if job.Attempts >= 30 {
			w.failSend(ctx, p.MessageID, job.ID, "DEVICE_UNAVAILABLE", "Device tidak tersedia terlalu lama.")
			return nil
		}
		return w.repo.Delay(ctx, job.ID, until, "device not connected")
	}

	if w.pace > 0 {
		if last, ok := w.lastSentByDevice[p.DeviceID]; ok {
			if until := last.Add(w.pace); time.Now().Before(until) {
				return w.repo.Delay(ctx, job.ID, until, "device pace")
			}
		}
	}

	if err := w.store.MarkProcessing(ctx, p.MessageID); err != nil {
		log.Warn("mark processing failed", "error", err)
	}
	if err := w.repo.SetStage(ctx, job.ID, "dispatching", w.lease); err != nil {
		return err
	}

	cmd := map[string]string{
		"op":         "send",
		"job_id":     job.ID,
		"message_id": p.MessageID,
		"to":         p.To,
		"text":       p.Text,
		"msg_type":   p.MsgType,
		"media_path": p.MediaPath,
		"media_mime": p.MediaMIME,
		"media_name": p.MediaName,
	}
	if p.RequestID != "" {
		cmd["request_id"] = p.RequestID
	}
	payload, _ := json.Marshal(cmd)
	if err := realtime.Publish(ctx, w.pool, realtime.Event{
		DeviceID: p.DeviceID,
		Type:     "command",
		Payload:  string(payload),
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
			if st == "failed" {
				w.noteJobFailure("JOB_FAILED")
			}
			if w.lastSentByDevice == nil {
				w.lastSentByDevice = map[string]time.Time{}
			}
			w.lastSentByDevice[p.DeviceID] = time.Now()
			return nil
		}
	}

	w.failSend(ctx, p.MessageID, job.ID, "OUTCOME_UNKNOWN", "Hasil pengiriman tidak diketahui. Silakan kirim ulang.")
	return nil
}

func (w *Worker) failSend(ctx context.Context, messageID, jobID, code, reason string) {
	if err := w.store.FailSend(ctx, messageID, jobID, code, reason); err != nil {
		w.log.Warn("mark message failed", "job_id", jobID, "message_id", messageID, "reason", code, "error", err)
	}
	w.noteJobFailure(code)
}

func (w *Worker) noteJobFailure(reason string) {
	now := time.Now()
	cutoff := now.Add(-5 * time.Minute)
	w.failMu.Lock()
	kept := w.failures[:0]
	for _, at := range w.failures {
		if at.After(cutoff) {
			kept = append(kept, at)
		}
	}
	w.failures = append(kept, now)
	count := len(w.failures)
	shouldWarn := count > 10 && now.Sub(w.lastFailWarn) > 5*time.Minute
	if shouldWarn {
		w.lastFailWarn = now
	}
	w.failMu.Unlock()
	if shouldWarn {
		w.log.Warn("job failure threshold exceeded", "count", count, "window", "5m", "reason", reason)
	}
}

func (w *Worker) checkStuckQueue(ctx context.Context) {
	now := time.Now()
	if !w.lastQueueCheck.IsZero() && now.Sub(w.lastQueueCheck) < time.Minute {
		return
	}
	w.lastQueueCheck = now
	var depth int
	if err := w.pool.QueryRow(ctx, `SELECT COUNT(*) FROM jobs WHERE status = 'queued'`).Scan(&depth); err != nil {
		w.log.Warn("queue depth check failed", "error", err)
		return
	}
	if depth > 0 && now.Sub(w.lastJob) > 10*time.Minute {
		w.log.Warn("worker idle with queued jobs", "queued", depth, "idle_seconds", int(now.Sub(w.lastJob).Seconds()))
	}
}
