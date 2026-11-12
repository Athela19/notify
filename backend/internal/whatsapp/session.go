package whatsapp

import (
	"context"

	"go.mau.fi/whatsmeow/types/events"
)

func (e *Engine) onClientEvent(deviceID string, evt any) {
	switch evt.(type) {
	case *events.LoggedOut:
		e.handleLoggedOut(deviceID)
	case *events.StreamReplaced:
		e.handleStreamReplaced(deviceID)
	case *events.Disconnected:
		e.handleDisconnected(deviceID)
	case *events.Connected:
		e.handleConnected(deviceID)
	}
}

func (e *Engine) handleLoggedOut(deviceID string) {
	ctx := context.Background()
	e.log.Info("whatsapp logged out", "device_id", deviceID)

	if cli, ok := e.clients.Get(deviceID); ok && cli.Store != nil {
		if err := cli.Store.Delete(ctx); err != nil {
			e.log.Warn("delete whatsapp store failed", "device_id", deviceID, "error", err)
		}
	}
	if err := e.store.Unlink(ctx, deviceID); err != nil {
		e.log.Warn("unlink device failed", "device_id", deviceID, "error", err)
	}
	if err := setLoggedOut(ctx, e.pool, deviceID); err != nil {
		e.log.Error("set logged_out failed", "device_id", deviceID, "error", err)
		return
	}
	publishStatus(ctx, e.pool, deviceID, "logged_out")
	e.clients.Drop(deviceID)
}

func (e *Engine) handleStreamReplaced(deviceID string) {
	if e.clients.IsClosing(deviceID) {
		return
	}
	ctx := context.Background()
	e.log.Warn("whatsapp stream replaced", "device_id", deviceID)
	if err := setDisconnected(ctx, e.pool, deviceID); err != nil {
		e.log.Error("set disconnected failed", "device_id", deviceID, "error", err)
		return
	}
	publishStatus(ctx, e.pool, deviceID, "disconnected")
	e.clients.Drop(deviceID)
}

func (e *Engine) handleDisconnected(deviceID string) {
	if e.clients.IsClosing(deviceID) {
		return
	}
	ctx := context.Background()
	changed, err := setDisconnectedIfConnected(ctx, e.pool, deviceID)
	if err != nil {
		e.log.Error("set disconnected failed", "device_id", deviceID, "error", err)
		return
	}
	if !changed {
		return
	}
	e.log.Info("whatsapp disconnected", "device_id", deviceID)
	publishStatus(ctx, e.pool, deviceID, "disconnected")
}

func (e *Engine) handleConnected(deviceID string) {
	ctx := context.Background()
	changed, err := setConnectedIfDisconnected(ctx, e.pool, deviceID)
	if err != nil {
		e.log.Error("restore connected failed", "device_id", deviceID, "error", err)
		return
	}
	if !changed {
		return
	}
	e.log.Info("whatsapp reconnected", "device_id", deviceID)
	publishStatus(ctx, e.pool, deviceID, "connected")
}

func (e *Engine) keepAlive(ctx context.Context, d Dev) {
	cli, err := e.clients.Ensure(ctx, d.ID)
	if err != nil {
		e.log.Error("ensure client failed", "device_id", d.ID, "error", err)
		return
	}
	if d.Status != "connected" && d.Status != "disconnected" {
		return
	}
	if cli.IsConnected() {
		return
	}
	if !cli.IsLoggedIn() {
		e.handleLoggedOut(d.ID)
		return
	}
	if err := cli.Connect(); err != nil {
		e.log.Error("reconnect failed", "device_id", d.ID, "error", err)
		if setErr := setDisconnected(ctx, e.pool, d.ID); setErr != nil {
			e.log.Error("set disconnected failed", "device_id", d.ID, "error", setErr)
			return
		}
		publishStatus(ctx, e.pool, d.ID, "disconnected")
	}
}
