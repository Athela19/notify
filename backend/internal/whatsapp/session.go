package whatsapp

import (
	"context"

	"go.mau.fi/whatsmeow/types/events"
)

func (e *Engine) onClientEvent(deviceID string, evt any) {
	switch v := evt.(type) {
	case *events.LoggedOut:
		e.handleLoggedOut(deviceID)
	case *events.TemporaryBan:
		e.handleTemporaryBan(deviceID, v)
	case *events.StreamReplaced:
		e.handleStreamReplaced(deviceID)
	case *events.Disconnected:
		e.handleDisconnected(deviceID)
	case *events.Connected:
		e.clearFails(deviceID)
	case *events.Message:
		e.handleMessage(deviceID, v)
	case *events.Receipt:
		e.handleReceipt(deviceID, v)
	}
}

func (e *Engine) purgeSession(ctx context.Context, deviceID string) {
	if cli, ok := e.clients.Get(deviceID); ok {
		if cli.IsLoggedIn() {
			_ = cli.Logout(ctx)
		}
		if cli.Store != nil {
			_ = cli.Store.Delete(ctx)
		}
	}
	if err := e.store.DeleteDevice(ctx, deviceID); err != nil {
		e.log.Warn("purge session failed", "device_id", deviceID, "error", err)
	}
	e.clients.Drop(deviceID)
}

func (e *Engine) handleLoggedOut(deviceID string) {
	ctx := context.Background()
	e.clearFails(deviceID)
	e.log.Info("whatsapp logged out", "device_id", deviceID)
	e.purgeSession(ctx, deviceID)
	if err := setLoggedOut(ctx, e.pool, deviceID); err != nil {
		e.log.Error("set logged_out failed", "device_id", deviceID, "error", err)
		return
	}
	publishStatus(ctx, e.pool, deviceID, "logged_out")
}

func (e *Engine) handleTemporaryBan(deviceID string, ban *events.TemporaryBan) {
	if e.clients.IsClosing(deviceID) {
		return
	}
	ctx := context.Background()
	e.log.Warn("whatsapp temporary ban", "device_id", deviceID, "code", ban.Code)
	changed, err := setSuspendedIfActive(ctx, e.pool, deviceID)
	if err != nil {
		e.log.Error("set suspended failed", "device_id", deviceID, "error", err)
		return
	}
	if !changed {
		return
	}
	publishError(ctx, e.pool, deviceID, "DEVICE_SUSPENDED", "Akun WhatsApp sedang ditangguhkan sementara. Coba aktifkan lagi nanti.")
	publishStatus(ctx, e.pool, deviceID, "suspended")
	e.clients.Drop(deviceID)
}

func (e *Engine) handleStreamReplaced(deviceID string) {
	if e.clients.IsClosing(deviceID) {
		return
	}
	ctx := context.Background()
	e.log.Warn("whatsapp stream replaced", "device_id", deviceID)
	changed, err := setDisconnectedIfConnected(ctx, e.pool, deviceID)
	if err != nil {
		e.log.Error("set disconnected failed", "device_id", deviceID, "error", err)
		return
	}
	if !changed {
		return
	}
	publishStatus(ctx, e.pool, deviceID, "disconnected")
	e.clients.Drop(deviceID)
}

func (e *Engine) handleDisconnected(deviceID string) {
	if e.clients.IsClosing(deviceID) {
		return
	}
	// Transient socket drops are common; keep DB status and let keepAlive reconnect.
	e.log.Info("whatsapp socket dropped", "device_id", deviceID)
}

func (e *Engine) keepAlive(ctx context.Context, d Dev) {
	if d.Status != "connected" {
		return
	}
	cli, err := e.clients.Ensure(ctx, d.ID)
	if err != nil {
		e.log.Error("ensure client failed", "device_id", d.ID, "error", err)
		if e.bumpFails(d.ID) >= 10 {
			e.markDead(ctx, d.ID, "ensure failed")
		}
		return
	}
	if cli.IsConnected() {
		e.clearFails(d.ID)
		return
	}
	if !cli.IsLoggedIn() {
		e.handleLoggedOut(d.ID)
		return
	}
	if err := cli.Connect(); err != nil {
		e.log.Warn("reconnect failed", "device_id", d.ID, "error", err)
		if e.bumpFails(d.ID) >= 10 {
			e.markDead(ctx, d.ID, "reconnect exhausted")
		}
		return
	}
	e.clearFails(d.ID)
	e.log.Info("whatsapp reconnected", "device_id", d.ID)
}

func (e *Engine) bumpFails(deviceID string) int {
	e.failMu.Lock()
	defer e.failMu.Unlock()
	e.fails[deviceID]++
	return e.fails[deviceID]
}

func (e *Engine) clearFails(deviceID string) {
	e.failMu.Lock()
	delete(e.fails, deviceID)
	e.failMu.Unlock()
}

func (e *Engine) markDead(ctx context.Context, deviceID, reason string) {
	e.clearFails(deviceID)
	changed, err := setDisconnectedIfConnected(ctx, e.pool, deviceID)
	if err != nil {
		e.log.Error("set disconnected failed", "device_id", deviceID, "error", err)
		return
	}
	if !changed {
		return
	}
	e.log.Info("device marked disconnected", "device_id", deviceID, "reason", reason)
	publishStatus(ctx, e.pool, deviceID, "disconnected")
	e.clients.Drop(deviceID)
}

func (e *Engine) hasPhone(ctx context.Context, deviceID string) bool {
	var phone *string
	err := e.pool.QueryRow(ctx, `
		SELECT phone_number FROM devices WHERE id = $1::uuid AND deleted_at IS NULL`, deviceID).Scan(&phone)
	return err == nil && phone != nil && *phone != ""
}

func (e *Engine) purgeOrphans(ctx context.Context) {
	ids, err := e.store.LinkedIDs(ctx)
	if err != nil {
		e.log.Warn("list linked devices failed", "error", err)
		return
	}
	for _, id := range ids {
		var status string
		var deleted bool
		err := e.pool.QueryRow(ctx, `
			SELECT status, deleted_at IS NOT NULL
			FROM devices WHERE id = $1::uuid`, id).Scan(&status, &deleted)
		if err != nil {
			continue
		}
		if deleted || status == "logged_out" {
			e.purgeSession(ctx, id)
		}
	}
}

func (e *Engine) processCommands(ctx context.Context) {
	rows, err := e.pool.Query(ctx, `
		SELECT id, device_id::text, payload
		FROM device_bus_events
		WHERE type = 'command' AND id > $1
		ORDER BY id ASC
		LIMIT 100`, e.cmdCursor)
	if err != nil {
		e.log.Warn("load device commands failed", "error", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var id int64
		var deviceID, payload string
		if err := rows.Scan(&id, &deviceID, &payload); err != nil {
			e.log.Warn("scan device command failed", "error", err)
			continue
		}
		e.cmdCursor = id
		if cmd, ok := parseSendCmd(payload); ok {
			e.handleSend(ctx, deviceID, cmd)
			continue
		}
		switch payload {
		case "disconnect", "deactivate":
			e.clients.Drop(deviceID)
		case "logout":
			e.purgeSession(ctx, deviceID)
		}
	}
}

func (e *Engine) initCommandCursor(ctx context.Context) {
	_ = e.pool.QueryRow(ctx, `SELECT COALESCE(MAX(id), 0) FROM device_bus_events`).Scan(&e.cmdCursor)
}
