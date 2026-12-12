package whatsapp

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/messaging"
)

type Options struct {
	DSN              string
	AppName          string
	InstanceID       string
	LeaseTTL         time.Duration
	PollEvery        time.Duration
	CommandPollEvery time.Duration
	PairingTimeout   time.Duration
	SmokeIDs         []string
	Events           EventSink
}

type EventSink interface {
	messaging.EventSink
	EmitBestEffort(ctx context.Context, tenantID, eventType string, data any)
}

type Engine struct {
	log        *slog.Logger
	opts       Options
	pool       *pgxpool.Pool
	store      *Store
	msg        *messaging.Store
	lease      *Lease
	clients    *Clients
	events     EventSink
	waCheck    *waCheckCache
	mediaCache *uploadCache

	sendMu  sync.Mutex
	sending map[string]int

	pairMu    sync.Mutex
	pairing   map[string]*pairJob
	failMu    sync.Mutex
	fails     map[string]int
	reconnMu  sync.Mutex
	reconn    map[string]*reconnState
	cmdCursor int64
	mediaSem  chan struct{}
}

type reconnState struct {
	fails int
	next  time.Time
}

type pairJob struct {
	cancel context.CancelFunc
}

func New(ctx context.Context, pool *pgxpool.Pool, opts Options, log *slog.Logger) (*Engine, error) {
	if opts.InstanceID == "" {
		host, _ := os.Hostname()
		opts.InstanceID = fmt.Sprintf("%s-%d", host, os.Getpid())
	}
	if opts.LeaseTTL <= 0 {
		opts.LeaseTTL = 60 * time.Second
	}
	if opts.PollEvery <= 0 {
		opts.PollEvery = 5 * time.Second
	}
	if opts.CommandPollEvery <= 0 {
		opts.CommandPollEvery = 200 * time.Millisecond
	}
	if opts.PairingTimeout <= 0 {
		opts.PairingTimeout = 5 * time.Minute
	}
	opts.SmokeIDs = filterUUID(opts.SmokeIDs)
	configureCompanion(opts.AppName)

	store, err := Open(ctx, opts.DSN, log)
	if err != nil {
		return nil, err
	}
	eng := &Engine{
		log:        log,
		opts:       opts,
		pool:       pool,
		store:      store,
		msg:        messaging.NewStore(pool),
		lease:      NewLease(pool, opts.InstanceID, opts.LeaseTTL),
		pairing:    map[string]*pairJob{},
		fails:      map[string]int{},
		reconn:     map[string]*reconnState{},
		events:     opts.Events,
		waCheck:    newWACheckCache(),
		mediaCache: newUploadCache(),
		sending:    map[string]int{},
		mediaSem:   make(chan struct{}, 4),
	}
	if opts.Events != nil {
		eng.msg.SetEventSink(opts.Events)
	}
	eng.clients = newClients(store, log, eng.onClientEvent, func(deviceID string) {
		eng.waCheck.dropDevice(deviceID)
		eng.mediaCache.dropDevice(deviceID)
	})
	eng.initCommandCursor(ctx)
	return eng, nil
}

func (e *Engine) Close() error {
	e.pairMu.Lock()
	for id, job := range e.pairing {
		job.cancel()
		delete(e.pairing, id)
	}
	e.pairMu.Unlock()
	e.clients.Close()
	return e.store.Close()
}

func (e *Engine) Run(ctx context.Context) error {
	e.log.Info("engine ready",
		"instance_id", e.opts.InstanceID,
		"lease_ttl", e.opts.LeaseTTL.String(),
		"pairing_timeout", e.opts.PairingTimeout.String(),
		"command_poll", e.opts.CommandPollEvery.String(),
		"maintenance_poll", e.opts.PollEvery.String(),
		"smoke", len(e.opts.SmokeIDs),
	)
	e.healLoggedOutDevices(ctx)

	cmdDone := make(chan struct{})
	go func() {
		defer close(cmdDone)
		e.commandLoop(ctx)
	}()

	tick := time.NewTicker(e.opts.PollEvery)
	defer tick.Stop()

	if err := e.step(ctx); err != nil {
		e.log.Error("engine step failed", "error", err)
	}

	for {
		select {
		case <-ctx.Done():
			e.log.Info("engine closing")
			select {
			case <-cmdDone:
			case <-time.After(15 * time.Second):
				e.log.Warn("command loop did not stop within grace period")
			}
			stop, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			_ = e.lease.FreeAll(stop)
			return nil
		case <-tick.C:
			if err := e.step(ctx); err != nil {
				e.log.Error("engine step failed", "error", err)
			}
		}
	}
}

func (e *Engine) commandLoop(ctx context.Context) {
	e.processCommands(ctx)
	tick := time.NewTicker(e.opts.CommandPollEvery)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			e.processCommands(ctx)
		}
	}
}

func (e *Engine) beginSend(deviceID string) {
	e.sendMu.Lock()
	defer e.sendMu.Unlock()
	if e.sending == nil {
		e.sending = map[string]int{}
	}
	e.sending[deviceID]++
}

func (e *Engine) endSend(deviceID string) {
	e.sendMu.Lock()
	defer e.sendMu.Unlock()
	if e.sending[deviceID] <= 1 {
		delete(e.sending, deviceID)
		return
	}
	e.sending[deviceID]--
}

func (e *Engine) sendActive(deviceID string) bool {
	e.sendMu.Lock()
	defer e.sendMu.Unlock()
	return e.sending[deviceID] > 0
}

func (e *Engine) sendingSnapshot() map[string]struct{} {
	e.sendMu.Lock()
	defer e.sendMu.Unlock()
	out := make(map[string]struct{}, len(e.sending))
	for deviceID := range e.sending {
		out[deviceID] = struct{}{}
	}
	return out
}

func (e *Engine) waitSendIdle(ctx context.Context, deviceID string) bool {
	timer := time.NewTimer(30 * time.Second)
	defer timer.Stop()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		if !e.sendActive(deviceID) {
			return true
		}
		select {
		case <-ctx.Done():
			return false
		case <-timer.C:
			return false
		case <-ticker.C:
		}
	}
}

func (e *Engine) step(ctx context.Context) error {
	e.purgeOrphans(ctx)

	if _, err := e.lease.Renew(ctx); err != nil {
		return err
	}

	held, err := e.lease.Held(ctx)
	if err != nil {
		return err
	}
	for _, d := range held {
		if d.TenantStatus == "suspended" {
			if e.sendActive(d.ID) {
				e.log.Info("defer releasing held device while send in flight", "device_id", d.ID)
				continue
			}
			e.log.Info("releasing held device for suspended tenant", "device_id", d.ID)
			e.clearReconn(d.ID)
			if cli, ok := e.clients.Get(d.ID); ok {
				cli.Disconnect()
			}
			_ = e.lease.Free(ctx, d.ID)
			continue
		}
		switch d.Status {
		case "connecting", "qr_pending":
			e.startPairing(ctx, d)
		case "connected":
			e.keepAlive(ctx, d)
		case "disconnected":
			e.autoReconnect(ctx, d)
		case "suspended", "logged_out":
			if e.sendActive(d.ID) {
				e.log.Info("defer freeing lease while send in flight", "device_id", d.ID)
				break
			}
			e.clearReconn(d.ID)
			_ = e.lease.Free(ctx, d.ID)
		default:
			if _, err := e.clients.Ensure(ctx, d.ID); err != nil {
				e.log.Error("ensure client failed", "device_id", d.ID, "error", err)
			}
		}
	}

	for i := 0; i < 20; i++ {
		claimed, ok, err := e.lease.Claim(ctx, e.opts.SmokeIDs)
		if err != nil {
			return err
		}
		if !ok {
			break
		}
		e.log.Info("lease claimed", "device_id", claimed.ID, "status", claimed.Status)
		held = append(held, claimed)
		switch claimed.Status {
		case "connecting", "qr_pending", "pending":
			e.startPairing(ctx, claimed)
		case "connected":
			e.keepAlive(ctx, claimed)
		case "disconnected":
			e.autoReconnect(ctx, claimed)
		default:
			if _, err := e.clients.Ensure(ctx, claimed.ID); err != nil {
				e.log.Error("ensure client failed", "device_id", claimed.ID, "error", err)
			}
		}
	}

	keep := make(map[string]struct{}, len(held))
	for _, d := range held {
		switch d.Status {
		case "connecting", "qr_pending", "connected", "pending", "disconnected":
			keep[d.ID] = struct{}{}
		}
	}
	for deviceID := range e.sendingSnapshot() {
		keep[deviceID] = struct{}{}
	}
	e.stopPairingExcept(keep)
	e.clients.DropExcept(keep)

	e.log.Debug("engine heartbeat", "held", len(held))
	return nil
}

func filterUUID(ids []string) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if isUUID(id) {
			out = append(out, id)
		}
	}
	return out
}

func isUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, c := range s {
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		default:
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
				return false
			}
		}
	}
	return true
}
