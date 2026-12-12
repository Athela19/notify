package queue

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"os"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/audit"
	"notifwa/internal/messaging"
	"notifwa/internal/platform/metrics"
	"notifwa/internal/platform/realtime"
)

type Worker struct {
	repo          *Repo
	store         *messaging.Store
	pool          *pgxpool.Pool
	log           *slog.Logger
	id            string
	lease         time.Duration
	wait          time.Duration
	paceMin       time.Duration
	paceJitter    time.Duration
	pauseFails    int
	pauseDuration time.Duration
	poll          time.Duration

	failMu           sync.Mutex
	failures         []time.Time
	lastFailWarn     time.Time
	lastJob          time.Time
	lastQueueCheck   time.Time
	nextSendByDevice map[string]time.Time
	consecMu         sync.Mutex
	consecFails      map[string]int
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
		paceMin:          4 * time.Second,
		paceJitter:       4 * time.Second,
		pauseFails:       5,
		pauseDuration:    15 * time.Minute,
		poll:             100 * time.Millisecond,
		lastJob:          time.Now(),
		nextSendByDevice: map[string]time.Time{},
		consecFails:      map[string]int{},
	}
}

func (w *Worker) SetPacing(min, jitter time.Duration) {
	if min >= 0 {
		w.paceMin = min
	}
	if jitter >= 0 {
		w.paceJitter = jitter
	}
}

func (w *Worker) SetCircuitBreaker(fails int, duration time.Duration) {
	if fails > 0 {
		w.pauseFails = fails
	}
	if duration > 0 {
		w.pauseDuration = duration
	}
}

// paceUntil melaporkan sampai kapan device masih dalam masa pacing kirim.
// Nilai kedua false bila device tidak punya jadwal pace atau jadwalnya sudah lewat.
func (w *Worker) paceUntil(deviceID string) (time.Time, bool) {
	until, ok := w.nextSendByDevice[deviceID]
	if !ok || !time.Now().Before(until) {
		return time.Time{}, false
	}
	return until, true
}

func jitterDuration(max time.Duration) time.Duration {
	if max <= 0 {
		return 0
	}
	return time.Duration(rand.Float64() * float64(max))
}

func (w *Worker) noteDeviceResult(deviceID, failureCode string) bool {
	if deviceID == "" {
		return false
	}
	w.consecMu.Lock()
	defer w.consecMu.Unlock()
	if failureCode != "PROVIDER_ERROR" && failureCode != "DEVICE_UNAVAILABLE" {
		delete(w.consecFails, deviceID)
		return false
	}
	if w.consecFails == nil {
		w.consecFails = map[string]int{}
	}
	w.consecFails[deviceID]++
	if w.pauseFails > 0 && w.consecFails[deviceID] >= w.pauseFails {
		delete(w.consecFails, deviceID)
		return true
	}
	return false
}

func (w *Worker) pauseDevice(ctx context.Context, tenantID, deviceID, code string) {
	until := time.Now().UTC().Add(w.pauseDuration)
	if err := w.repo.PauseDevice(ctx, deviceID, until); err != nil {
		w.log.Warn("pause device failed", "device_id", deviceID, "error", err)
		return
	}
	metrics.Inc("notify_device_paused_total", nil)
	metrics.Inc("notify_circuit_breaker_total", map[string]string{"reason": code})
	audit.BestEffort(ctx, w.log, w.pool, audit.Entry{
		TenantID: tenantID, ActorType: "system", Action: "device.send_paused",
		ResourceType: "device", ResourceID: deviceID, Reason: code,
	})
	payload, _ := json.Marshal(map[string]string{
		"device_id":         deviceID,
		"send_paused_until": until.Format(time.RFC3339),
	})
	_ = realtime.Publish(ctx, w.pool, realtime.Event{
		TenantID: tenantID, DeviceID: deviceID, Type: "device.send_paused", Payload: string(payload),
	})
	w.log.Warn("device send paused", "device_id", deviceID, "reason", code, "paused_until", until)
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
			if w.noteDeviceResult(p.DeviceID, "DEVICE_UNAVAILABLE") {
				w.pauseDevice(ctx, job.TenantID, p.DeviceID, "DEVICE_UNAVAILABLE")
			}
			return nil
		}
		return w.repo.Delay(ctx, job.ID, until, "device not connected")
	}

	if until, paced := w.paceUntil(p.DeviceID); paced {
		metrics.Inc("notify_send_paced_total", nil)
		return w.repo.Delay(ctx, job.ID, until, "device pace")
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
			code := ""
			if st == "failed" {
				w.noteJobFailure("JOB_FAILED")
				if fc, ferr := w.repo.MessageFailureCode(ctx, p.MessageID); ferr == nil {
					code = fc
				}
			}
			if w.noteDeviceResult(p.DeviceID, code) {
				w.pauseDevice(ctx, job.TenantID, p.DeviceID, code)
			}
			if w.nextSendByDevice == nil {
				w.nextSendByDevice = map[string]time.Time{}
			}
			w.nextSendByDevice[p.DeviceID] = time.Now().Add(w.paceMin).Add(jitterDuration(w.paceJitter))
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
