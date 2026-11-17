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
	DSN            string
	AppName        string
	InstanceID     string
	LeaseTTL       time.Duration
	PollEvery      time.Duration
	PairingTimeout time.Duration
	SmokeIDs       []string
	Events         EventSink
}

// EventSink receives message and device lifecycle events.
type EventSink interface {
	messaging.EventSink
	EmitBestEffort(ctx context.Context, tenantID, eventType string, data any)
}

type Engine struct {
	log     *slog.Logger
	opts    Options
	pool    *pgxpool.Pool
	store   *Store
	msg     *messaging.Store
	lease   *Lease
	clients *Clients
	events  EventSink

	pairMu    sync.Mutex
	pairing   map[string]*pairJob
	failMu    sync.Mutex
	fails     map[string]int
	reconnMu  sync.Mutex
	reconn    map[string]*reconnState
	cmdCursor int64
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
		log:     log,
		opts:    opts,
		pool:    pool,
		store:   store,
		msg:     messaging.NewStore(pool),
		lease:   NewLease(pool, opts.InstanceID, opts.LeaseTTL),
		pairing: map[string]*pairJob{},
		fails:   map[string]int{},
		reconn:  map[string]*reconnState{},
		events:  opts.Events,
	}
	if opts.Events != nil {
		eng.msg.SetEventSink(opts.Events)
	}
	eng.clients = newClients(store, log, eng.onClientEvent)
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
	// Drop marks clients closing first so Disconnected events stay non-terminal.
	e.clients.Close()
	return e.store.Close()
}

func (e *Engine) Run(ctx context.Context) error {
	e.log.Info("engine ready",
		"instance_id", e.opts.InstanceID,
		"lease_ttl", e.opts.LeaseTTL.String(),
		"pairing_timeout", e.opts.PairingTimeout.String(),
		"smoke", len(e.opts.SmokeIDs),
	)

	tick := time.NewTicker(e.opts.PollEvery)
	defer tick.Stop()

	if err := e.step(ctx); err != nil {
		e.log.Error("engine step failed", "error", err)
	}

	for {
		select {
		case <-ctx.Done():
			e.log.Info("engine closing")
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

func (e *Engine) step(ctx context.Context) error {
	e.processCommands(ctx)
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
