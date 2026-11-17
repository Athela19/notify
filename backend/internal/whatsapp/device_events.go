package whatsapp

import (
	"context"
	"time"
)

func (e *Engine) emitDeviceEvent(ctx context.Context, tenantID, deviceID, eventType, status string) {
	if e.events == nil {
		return
	}
	e.events.EmitBestEffort(ctx, tenantID, eventType, map[string]any{
		"device_id":   deviceID,
		"status":      status,
		"occurred_at": time.Now().UTC(),
	})
}

func (e *Engine) emitDeviceEventByID(ctx context.Context, deviceID, eventType, status string) {
	if e.events == nil {
		return
	}
	var tenantID string
	if err := e.pool.QueryRow(ctx, `
		SELECT tenant_id::text FROM devices WHERE id = $1::uuid`, deviceID).Scan(&tenantID); err != nil {
		e.log.Warn("webhook device tenant lookup failed", "device_id", deviceID, "event", eventType, "error", err)
		return
	}
	e.emitDeviceEvent(ctx, tenantID, deviceID, eventType, status)
}
