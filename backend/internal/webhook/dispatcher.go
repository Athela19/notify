package webhook

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"notifwa/internal/platform/metrics"
)

const maxResponseSnippet = 2048

type Dispatcher struct {
	repo        *Repo
	log         *slog.Logger
	key         []byte
	client      *http.Client
	concurrency int
	batch       int
}

func NewDispatcher(svc *Service, log *slog.Logger) *Dispatcher {
	return &Dispatcher{
		repo:        svc.repo,
		log:         log,
		key:         svc.key,
		client:      safeHTTPClient(10 * time.Second),
		concurrency: 4,
		batch:       16,
	}
}

func (d *Dispatcher) Run(ctx context.Context) error {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	d.log.Info("webhook dispatcher started")
	for {
		select {
		case <-ctx.Done():
			d.log.Info("webhook dispatcher draining")
			return nil
		case <-tick.C:
			if _, err := d.RunOnce(ctx); err != nil && ctx.Err() == nil {
				d.log.Error("webhook dispatch failed", "error", err)
			}
		}
	}
}

func (d *Dispatcher) RunOnce(ctx context.Context) (int, error) {
	claimed, err := d.repo.Claim(ctx, d.batch)
	if err != nil {
		return 0, err
	}
	if len(claimed) == 0 {
		return 0, nil
	}
	sem := make(chan struct{}, d.concurrency)
	var wg sync.WaitGroup
	for _, delivery := range claimed {
		delivery := delivery
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			d.deliver(ctx, delivery)
		}()
	}
	wg.Wait()
	return len(claimed), nil
}

func (d *Dispatcher) deliver(ctx context.Context, delivery Claimed) {
	secret, err := decryptSecret(d.key, delivery.SecretEncrypted)
	if err != nil {
		snippet := "secret endpoint tidak dapat dibaca"
		d.recordFailure(ctx, delivery, nil, 0, snippet, false)
		return
	}
	var previous []byte
	if len(delivery.SecretPrevEncrypted) > 0 {
		if prev, err := decryptSecret(d.key, delivery.SecretPrevEncrypted); err == nil {
			previous = prev
		}
	}

	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, delivery.URL, strings.NewReader(string(delivery.Payload)))
	if err != nil {
		d.recordFailure(ctx, delivery, nil, 0, "URL endpoint tidak valid", false)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "notify-webhook/1.0")
	req.Header.Set("X-Notify-Event", delivery.EventType)
	req.Header.Set("X-Notify-Delivery", delivery.ID)
	req.Header.Set("X-Notify-Timestamp", timestamp)
	for _, signature := range signatureValues(string(secret), previous, delivery.SecretRotatedAt, timestamp, delivery.Payload) {
		req.Header.Add("X-Notify-Signature", signature)
	}

	started := time.Now()
	resp, sendErr := d.client.Do(req)
	elapsed := int(time.Since(started).Milliseconds())
	metrics.Observe("notify_delivery_latency_ms", float64(elapsed), map[string]string{"event": delivery.EventType})
	if sendErr != nil {
		snippet := sanitizeSnippet(sendErr.Error())
		d.log.Warn("webhook delivery failed", "delivery_id", delivery.ID, "endpoint_id", delivery.EndpointID, "error", sendErr)
		d.recordFailure(ctx, delivery, nil, elapsed, snippet, false)
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxResponseSnippet))
	snippet := sanitizeSnippet(string(body))

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		metrics.Inc("notify_webhook_deliveries_total", map[string]string{"status": "success"})
		if err := d.repo.MarkSuccess(ctx, delivery.ID, delivery.EndpointID, resp.StatusCode, elapsed, snippet); err != nil {
			d.log.Error("webhook delivery success update failed", "delivery_id", delivery.ID, "error", err)
		}
		return
	}
	gone := resp.StatusCode == http.StatusGone
	if gone {
		d.log.Warn("webhook endpoint disabled after 410", "endpoint_id", delivery.EndpointID, "delivery_id", delivery.ID)
	}
	d.log.Warn("webhook delivery returned non-2xx", "delivery_id", delivery.ID, "endpoint_id", delivery.EndpointID, "status", resp.StatusCode)
	d.recordFailure(ctx, delivery, &resp.StatusCode, elapsed, snippet, gone)
}

func (d *Dispatcher) recordFailure(ctx context.Context, delivery Claimed, httpStatus *int, elapsed int, snippet string, gone bool) {
	nextAttemptNumber := delivery.Attempt + 1
	exhausted := gone || nextAttemptNumber >= 5
	status := "failed"
	if gone {
		status = "disabled"
	} else if exhausted {
		status = "exhausted"
	}
	metrics.Inc("notify_webhook_deliveries_total", map[string]string{"status": status})
	var next *time.Time
	if !exhausted {
		at := time.Now().UTC().Add(retryDelay(nextAttemptNumber))
		next = &at
	}
	paused, err := d.repo.MarkFailure(ctx, delivery.ID, delivery.EndpointID, httpStatus, elapsed, snippet, exhausted, next, gone)
	if err != nil {
		d.log.Error("webhook delivery failure update failed", "delivery_id", delivery.ID, "error", err)
		return
	}
	if paused {
		d.log.Warn("webhook endpoint auto-paused", "endpoint_id", delivery.EndpointID, "consecutive_failures", 50)
	}
	if exhausted && !gone {
		d.log.Warn("webhook delivery exhausted", "delivery_id", delivery.ID, "endpoint_id", delivery.EndpointID)
	}
}

func retryDelay(attempt int) time.Duration {
	switch attempt {
	case 1:
		return 30 * time.Second
	case 2:
		return 2 * time.Minute
	case 3:
		return 10 * time.Minute
	case 4:
		return time.Hour
	default:
		return 6 * time.Hour
	}
}

func sanitizeSnippet(value string) string {
	if len(value) > maxResponseSnippet {
		value = value[:maxResponseSnippet]
	}
	value = strings.ToValidUTF8(value, "?")
	return strings.TrimSpace(value)
}

func (d *Dispatcher) String() string {
	return fmt.Sprintf("webhook dispatcher (concurrency=%d, batch=%d)", d.concurrency, d.batch)
}
