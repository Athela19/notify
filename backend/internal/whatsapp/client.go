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
	store   *Store
	log     *slog.Logger
	onEvent func(deviceID string, evt any)
	mu      sync.Mutex
	byID    map[string]*whatsmeow.Client
	closing map[string]struct{}
}

func newClients(store *Store, log *slog.Logger, onEvent func(deviceID string, evt any)) *Clients {
	return &Clients{
		store:   store,
		log:     log,
		onEvent: onEvent,
		byID:    map[string]*whatsmeow.Client{},
		closing: map[string]struct{}{},
	}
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
	if c.onEvent != nil {
		id := deviceID
		cli.AddEventHandler(func(evt any) {
			c.onEvent(id, evt)
		})
	}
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

func (c *Clients) IsClosing(deviceID string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, ok := c.closing[deviceID]
	return ok
}

func (c *Clients) Drop(deviceID string) {
	c.mu.Lock()
	cli, ok := c.byID[deviceID]
	if ok {
		c.closing[deviceID] = struct{}{}
		delete(c.byID, deviceID)
	}
	c.mu.Unlock()
	if !ok {
		return
	}
	cli.Disconnect()
	c.mu.Lock()
	delete(c.closing, deviceID)
	c.mu.Unlock()
	c.log.Info("whatsapp client dropped", "device_id", deviceID)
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
	var dropIDs []string
	var dropCLIs []*whatsmeow.Client
	for id, cli := range c.byID {
		if _, ok := keep[id]; ok {
			continue
		}
		c.closing[id] = struct{}{}
		delete(c.byID, id)
		dropIDs = append(dropIDs, id)
		dropCLIs = append(dropCLIs, cli)
	}
	c.mu.Unlock()

	for i, cli := range dropCLIs {
		cli.Disconnect()
		c.mu.Lock()
		delete(c.closing, dropIDs[i])
		c.mu.Unlock()
		c.log.Info("whatsapp client dropped", "device_id", dropIDs[i])
	}
}

func (c *Clients) Close() {
	c.DropExcept(nil)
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
