package realtime

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Publisher is implemented by *pgxpool.Pool and pgx.Tx.
type Publisher interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
}

type Event struct {
	TenantID   string     `json:"tenant_id,omitempty"`
	DeviceID   string     `json:"device_id,omitempty"`
	Type       string     `json:"type"`
	Payload    string     `json:"payload,omitempty"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	Status     string     `json:"status,omitempty"`
	OccurredAt *time.Time `json:"occurred_at,omitempty"`
	Code       string     `json:"code,omitempty"`
	Message    string     `json:"message,omitempty"`
}

func Ensure(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS device_bus_events (
			id bigserial PRIMARY KEY,
			device_id uuid NOT NULL,
			type text NOT NULL,
			payload text NOT NULL DEFAULT '',
			expires_at timestamptz,
			status text NOT NULL DEFAULT '',
			code text NOT NULL DEFAULT '',
			message text NOT NULL DEFAULT '',
			occurred_at timestamptz NOT NULL DEFAULT now()
		)`)
	if err != nil {
		return fmt.Errorf("buat device_bus_events: %w", err)
	}
	_, err = pool.Exec(ctx, `
		ALTER TABLE device_bus_events ADD COLUMN IF NOT EXISTS tenant_id uuid`)
	if err != nil {
		return fmt.Errorf("tambah tenant_id device_bus_events: %w", err)
	}
	_, err = pool.Exec(ctx, `
		CREATE INDEX IF NOT EXISTS device_bus_events_id_idx ON device_bus_events (id)`)
	if err != nil {
		return err
	}
	_, err = pool.Exec(ctx, `
		CREATE INDEX IF NOT EXISTS device_bus_events_tenant_id_idx ON device_bus_events (tenant_id, id)`)
	return err
}

func Publish(ctx context.Context, pool Publisher, ev Event) error {
	if pool == nil {
		return fmt.Errorf("realtime pool nil")
	}
	if ev.DeviceID == "" {
		return fmt.Errorf("realtime device_id wajib")
	}
	var tenant any
	if ev.TenantID != "" {
		tenant = ev.TenantID
	}
	_, err := pool.Exec(ctx, `
		INSERT INTO device_bus_events (device_id, tenant_id, type, payload, expires_at, status, code, message, occurred_at)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8, COALESCE($9, now()))`,
		ev.DeviceID, tenant, ev.Type, ev.Payload, ev.ExpiresAt, ev.Status, ev.Code, ev.Message, ev.OccurredAt)
	return err
}

type Hub struct {
	pool *pgxpool.Pool
	log  *slog.Logger

	mu         sync.Mutex
	subs       map[string]map[chan Event]struct{}
	tenantSubs map[string]map[chan Event]struct{}
	last       map[string]Event
}

func NewHub(pool *pgxpool.Pool, log *slog.Logger) *Hub {
	return &Hub{
		pool:       pool,
		log:        log,
		subs:       map[string]map[chan Event]struct{}{},
		tenantSubs: map[string]map[chan Event]struct{}{},
		last:       map[string]Event{},
	}
}

func (h *Hub) Subscribe(deviceID string) (<-chan Event, func()) {
	ch := make(chan Event, 16)
	h.mu.Lock()
	if h.subs[deviceID] == nil {
		h.subs[deviceID] = map[chan Event]struct{}{}
	}
	h.subs[deviceID][ch] = struct{}{}
	last, hasLast := h.last[deviceID]
	h.mu.Unlock()

	if hasLast {
		select {
		case ch <- last:
		default:
		}
	}

	unsub := func() {
		h.mu.Lock()
		if set, ok := h.subs[deviceID]; ok {
			delete(set, ch)
			if len(set) == 0 {
				delete(h.subs, deviceID)
			}
		}
		h.mu.Unlock()
		close(ch)
	}
	return ch, unsub
}

func (h *Hub) SubscribeTenant(tenantID string) (<-chan Event, func()) {
	ch := make(chan Event, 32)
	h.mu.Lock()
	if h.tenantSubs[tenantID] == nil {
		h.tenantSubs[tenantID] = map[chan Event]struct{}{}
	}
	h.tenantSubs[tenantID][ch] = struct{}{}
	h.mu.Unlock()

	unsub := func() {
		h.mu.Lock()
		if set, ok := h.tenantSubs[tenantID]; ok {
			delete(set, ch)
			if len(set) == 0 {
				delete(h.tenantSubs, tenantID)
			}
		}
		h.mu.Unlock()
		close(ch)
	}
	return ch, unsub
}

func (h *Hub) Run(ctx context.Context) error {
	if err := Ensure(ctx, h.pool); err != nil {
		return err
	}

	var cursor int64
	if err := h.pool.QueryRow(ctx, `SELECT COALESCE(MAX(id), 0) FROM device_bus_events`).Scan(&cursor); err != nil {
		return err
	}

	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	cleanup := time.NewTicker(2 * time.Minute)
	defer cleanup.Stop()

	h.log.Info("realtime polling", "cursor", cursor)

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-cleanup.C:
			_, _ = h.pool.Exec(ctx, `DELETE FROM device_bus_events WHERE occurred_at < now() - interval '15 minutes'`)
		case <-tick.C:
			next, err := h.poll(ctx, cursor)
			if err != nil {
				h.log.Error("realtime poll failed", "error", err)
				continue
			}
			cursor = next
		}
	}
}

func (h *Hub) poll(ctx context.Context, after int64) (int64, error) {
	rows, err := h.pool.Query(ctx, `
		SELECT id, device_id::text, COALESCE(tenant_id::text, ''), type, payload, expires_at, status, code, message, occurred_at
		FROM device_bus_events
		WHERE id > $1
		ORDER BY id ASC
		LIMIT 200`, after)
	if err != nil {
		return after, err
	}
	defer rows.Close()

	cursor := after
	for rows.Next() {
		var (
			id  int64
			ev  Event
			exp *time.Time
			at  time.Time
		)
		if err := rows.Scan(&id, &ev.DeviceID, &ev.TenantID, &ev.Type, &ev.Payload, &exp, &ev.Status, &ev.Code, &ev.Message, &at); err != nil {
			return cursor, err
		}
		ev.ExpiresAt = exp
		ev.OccurredAt = &at
		h.fanout(ev)
		cursor = id
	}
	return cursor, rows.Err()
}

func tenantVisible(ev Event) bool {
	switch ev.Type {
	case "status", "error", "broadcast.updated", "message.created", "message.updated", "message.status", "conversation.updated", "device.send_paused":
		return ev.TenantID != ""
	default:
		return false
	}
}

func (h *Hub) fanout(ev Event) {
	h.mu.Lock()
	if ev.DeviceID != "" {
		h.last[ev.DeviceID] = ev
	}
	deviceSubs := make([]chan Event, 0, len(h.subs[ev.DeviceID]))
	for ch := range h.subs[ev.DeviceID] {
		deviceSubs = append(deviceSubs, ch)
	}
	tenantSubs := make([]chan Event, 0)
	if tenantVisible(ev) {
		for ch := range h.tenantSubs[ev.TenantID] {
			tenantSubs = append(tenantSubs, ch)
		}
	}
	h.mu.Unlock()

	for _, ch := range deviceSubs {
		if !trySend(ch, ev) {
			h.log.Warn("realtime subscriber slow", "device_id", ev.DeviceID, "type", ev.Type)
		}
	}
	for _, ch := range tenantSubs {
		if !trySend(ch, ev) {
			h.log.Warn("realtime tenant subscriber slow", "tenant_id", ev.TenantID, "type", ev.Type)
		}
	}
}

func trySend(ch chan Event, ev Event) bool {
	select {
	case ch <- ev:
		return true
	default:
	}
	select {
	case <-ch:
	default:
	}
	select {
	case ch <- ev:
		return true
	default:
		return false
	}
}
