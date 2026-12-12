package whatsapp

import (
	"context"
	"math/rand"
	"time"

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
	if !e.waitSendIdle(ctx, deviceID) {
		e.log.Warn("purge session deferred: send still in flight", "device_id", deviceID)
		return
	}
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
	e.log.Warn("whatsapp logged out", "device_id", deviceID, "event", "device.logged_out")
	e.purgeSession(ctx, deviceID)
	if err := setLoggedOut(ctx, e.pool, deviceID); err != nil {
		e.log.Error("set logged_out failed", "device_id", deviceID, "error", err)
		return
	}
	publishStatus(ctx, e.pool, deviceID, "logged_out")
	e.emitDeviceEventByID(ctx, deviceID, "device.logged_out", "logged_out")
}

func (e *Engine) healLoggedOutDevices(ctx context.Context) {
	rows, err := e.pool.Query(ctx, `
		SELECT id::text
		FROM devices
		WHERE deleted_at IS NULL AND status = 'logged_out'`)
	if err != nil {
		e.log.Warn("list logged-out devices failed", "error", err)
		return
	}
	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			continue
		}
		ids = append(ids, id)
	}
	rows.Close()
	for _, id := range ids {
		e.healLoggedOutDevice(ctx, id)
	}
}

func (e *Engine) healLoggedOutDevice(ctx context.Context, deviceID string) {
	cli, err := e.clients.Ensure(ctx, deviceID)
	if err != nil || !cli.IsLoggedIn() {
		e.clients.Drop(deviceID)
		return
	}
	if err := cli.Connect(); err != nil {
		e.log.Warn("heal re-connect failed", "device_id", deviceID, "error", err)
		e.clients.Drop(deviceID)
		return
	}
	if cli.Store == nil || cli.Store.ID == nil {
		e.clients.Drop(deviceID)
		return
	}
	phone := resolvePhone(ctx, cli, *cli.Store.ID)
	if err := setConnected(ctx, e.pool, deviceID, phone); err != nil {
		e.log.Error("heal set connected failed", "device_id", deviceID, "error", err)
		return
	}
	e.clearFails(deviceID)
	e.log.Info("device session restored", "device_id", deviceID)
	publishStatus(ctx, e.pool, deviceID, "connected")
	e.emitDeviceEventByID(ctx, deviceID, "device.connected", "connected")
}

func (e *Engine) markUnpaired(ctx context.Context, deviceID string) {
	e.clearFails(deviceID)
	changed, err := markLoggedOutIfActive(ctx, e.pool, deviceID)
	if err != nil {
		e.log.Error("mark unpaired failed", "device_id", deviceID, "error", err)
		return
	}
	if !changed {
		return
	}
	e.log.Warn("whatsapp device unpaired, needs re-pairing", "device_id", deviceID)
	publishStatus(ctx, e.pool, deviceID, "logged_out")
	e.emitDeviceEventByID(ctx, deviceID, "device.logged_out", "logged_out")
}

func (e *Engine) handleTemporaryBan(deviceID string, ban *events.TemporaryBan) {
	if e.clients.IsClosing(deviceID) {
		return
	}
	ctx := context.Background()
	e.log.Warn("whatsapp temporary ban", "device_id", deviceID, "code", ban.Code, "event", "device.temporary_ban")
	changed, err := suspendIfActive(ctx, e.pool, deviceID)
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
	changed, err := disconnectIfConnected(ctx, e.pool, deviceID)
	if err != nil {
		e.log.Error("set disconnected failed", "device_id", deviceID, "error", err)
		return
	}
	if !changed {
		return
	}
	publishStatus(ctx, e.pool, deviceID, "disconnected")
	e.emitDeviceEventByID(ctx, deviceID, "device.disconnected", "disconnected")
	e.clients.Drop(deviceID)
}

func (e *Engine) handleDisconnected(deviceID string) {
	if e.clients.IsClosing(deviceID) {
		return
	}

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
		e.markUnpaired(ctx, d.ID)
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

func (e *Engine) autoReconnect(ctx context.Context, d Dev) {
	if d.Status != "disconnected" {
		return
	}
	if !e.reconnDue(d.ID) {
		return
	}

	cli, err := e.clients.Ensure(ctx, d.ID)
	if err != nil {
		e.log.Error("auto-reconnect ensure failed", "device_id", d.ID, "error", err)
		e.scheduleReconn(d.ID)
		return
	}
	if !cli.IsLoggedIn() {
		e.clearReconn(d.ID)
		e.markUnpaired(ctx, d.ID)
		return
	}
	if cli.IsConnected() {
		e.finishAutoReconnect(ctx, d.ID)
		return
	}
	if err := cli.Connect(); err != nil {
		e.log.Warn("auto-reconnect connect failed", "device_id", d.ID, "error", err)
		e.scheduleReconn(d.ID)
		return
	}
	e.finishAutoReconnect(ctx, d.ID)
}

func (e *Engine) finishAutoReconnect(ctx context.Context, deviceID string) {
	e.clearReconn(deviceID)
	e.clearFails(deviceID)
	changed, err := connectIfDisconnected(ctx, e.pool, deviceID)
	if err != nil {
		e.log.Error("auto-reconnect set connected failed", "device_id", deviceID, "error", err)
		return
	}
	if !changed {
		return
	}
	e.log.Info("whatsapp auto-reconnected", "device_id", deviceID)
	publishStatus(ctx, e.pool, deviceID, "connected")
	e.emitDeviceEventByID(ctx, deviceID, "device.connected", "connected")
}

func (e *Engine) reconnDue(deviceID string) bool {
	e.reconnMu.Lock()
	defer e.reconnMu.Unlock()
	st := e.reconn[deviceID]
	if st == nil {
		return true
	}
	return !time.Now().Before(st.next)
}

func (e *Engine) scheduleReconn(deviceID string) {
	e.reconnMu.Lock()
	defer e.reconnMu.Unlock()
	st := e.reconn[deviceID]
	if st == nil {
		st = &reconnState{}
		e.reconn[deviceID] = st
	}
	st.fails++
	st.next = time.Now().Add(reconnBackoff(st.fails))
}

func (e *Engine) clearReconn(deviceID string) {
	e.reconnMu.Lock()
	delete(e.reconn, deviceID)
	e.reconnMu.Unlock()
}

func reconnBackoff(fails int) time.Duration {
	shift := fails
	if shift < 1 {
		shift = 1
	}
	if shift > 8 {
		shift = 8
	}
	base := time.Second * time.Duration(1<<uint(shift-1))
	if base > 5*time.Minute {
		base = 5 * time.Minute
	}
	return base + time.Duration(rand.Intn(1000))*time.Millisecond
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
	changed, err := disconnectIfConnected(ctx, e.pool, deviceID)
	if err != nil {
		e.log.Error("set disconnected failed", "device_id", deviceID, "error", err)
		return
	}
	if !changed {
		return
	}
	e.log.Info("device marked disconnected", "device_id", deviceID, "reason", reason)
	publishStatus(ctx, e.pool, deviceID, "disconnected")
	e.emitDeviceEventByID(ctx, deviceID, "device.disconnected", "disconnected")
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
		if deleted {
			e.purgeSession(ctx, id)
		}
	}
}

func (e *Engine) processCommands(ctx context.Context) {
	rows, err := e.pool.Query(ctx, `
		SELECT id, device_id::text, payload, occurred_at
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
		var occurredAt time.Time
		if err := rows.Scan(&id, &deviceID, &payload, &occurredAt); err != nil {
			e.log.Warn("scan device command failed", "error", err)
			continue
		}
		e.cmdCursor = id
		if cmd, ok := parseSendCmd(payload); ok {
			e.handleSend(ctx, deviceID, cmd, occurredAt)
			continue
		}
		if cmd, ok := parseAvatarCmd(payload); ok {
			e.handleFetchAvatar(ctx, deviceID, cmd)
			continue
		}
		if cmd, ok := parseMarkReadCmd(payload); ok {
			e.handleMarkRead(ctx, deviceID, cmd)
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
