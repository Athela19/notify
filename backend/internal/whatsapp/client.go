package whatsapp

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"unicode"

	"go.mau.fi/whatsmeow"
	waStore "go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/types"
)

type Clients struct {
	store *Store
	log   *slog.Logger
	mu    sync.Mutex
	byID  map[string]*whatsmeow.Client
}

func newClients(store *Store, log *slog.Logger) *Clients {
	return &Clients{store: store, log: log, byID: map[string]*whatsmeow.Client{}}
}

func (c *Clients) Ensure(ctx context.Context, deviceID string) (*whatsmeow.Client, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if cli, ok := c.byID[deviceID]; ok {
		return cli, nil
	}

	dev, err := c.device(ctx, deviceID)
	if err != nil {
		return nil, err
	}

	cli := whatsmeow.NewClient(dev, toLog(c.log.With("device_id", deviceID)))
	cli.EnableAutoReconnect = false
	c.byID[deviceID] = cli
	c.log.Info("whatsapp client ready", "device_id", deviceID, "paired", cli.IsLoggedIn())
	return cli, nil
}

func (c *Clients) Get(deviceID string) (*whatsmeow.Client, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cli, ok := c.byID[deviceID]
	return cli, ok
}

func (c *Clients) device(ctx context.Context, deviceID string) (*waStore.Device, error) {
	jidStr, err := c.store.JID(ctx, deviceID)
	if err != nil {
		return nil, err
	}
	if jidStr != "" {
		jid, err := types.ParseJID(jidStr)
		if err != nil {
			return nil, fmt.Errorf("parse jid: %w", err)
		}
		dev, err := c.store.Container().GetDevice(ctx, jid)
		if err != nil {
			return nil, err
		}
		if dev != nil {
			return dev, nil
		}
		_ = c.store.Unlink(ctx, deviceID)
	}
	return c.store.Container().NewDevice(), nil
}

func (c *Clients) DropExcept(keep map[string]struct{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for id, cli := range c.byID {
		if _, ok := keep[id]; ok {
			continue
		}
		cli.Disconnect()
		delete(c.byID, id)
		c.log.Info("whatsapp client dropped", "device_id", id)
	}
}

func (c *Clients) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for id, cli := range c.byID {
		cli.Disconnect()
		delete(c.byID, id)
	}
}

func phoneDigits(s string) string {
	var b []rune
	for _, r := range s {
		if unicode.IsDigit(r) {
			b = append(b, r)
		}
	}
	return string(b)
}
