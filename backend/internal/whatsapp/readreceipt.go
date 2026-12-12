package whatsapp

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"go.mau.fi/whatsmeow/types"
)

type markReadCmd struct {
	Op             string   `json:"op"`
	TenantID       string   `json:"tenant_id"`
	ConversationID string   `json:"conversation_id"`
	ChatJID        string   `json:"chat_jid"`
	MessageIDs     []string `json:"message_ids"`
	Timestamp      string   `json:"timestamp"`
}

func parseMarkReadCmd(payload string) (markReadCmd, bool) {
	var cmd markReadCmd
	if err := json.Unmarshal([]byte(strings.TrimSpace(payload)), &cmd); err != nil {
		return cmd, false
	}
	if cmd.Op != "mark_read" || !isUUID(cmd.TenantID) || !isUUID(cmd.ConversationID) ||
		len(cmd.MessageIDs) == 0 || len(cmd.MessageIDs) > 1000 {
		return cmd, false
	}
	if jid, err := types.ParseJID(cmd.ChatJID); err != nil || jid.User == "" || jid.Server == "" {
		return cmd, false
	}
	return cmd, true
}

func (e *Engine) handleMarkRead(ctx context.Context, deviceID string, cmd markReadCmd) {
	var held bool
	err := e.pool.QueryRow(ctx, `
		SELECT true FROM devices
		WHERE id = $1::uuid AND engine_instance_id = $2 AND lease_expires_at > now()`,
		deviceID, e.opts.InstanceID).Scan(&held)
	if err != nil || !held {
		return
	}
	chat, err := types.ParseJID(cmd.ChatJID)
	if err != nil {
		return
	}
	cli, err := e.clients.Ensure(ctx, deviceID)
	if err != nil {
		e.log.Warn("mark read: client tidak tersedia", "device_id", deviceID, "error", err)
		return
	}
	if !cli.IsConnected() || !cli.IsLoggedIn() {
		e.log.Warn("mark read: device tidak terhubung", "device_id", deviceID)
		return
	}
	at, err := time.Parse(time.RFC3339Nano, cmd.Timestamp)
	if err != nil || at.IsZero() {
		at = time.Now().UTC()
	}
	ids := make([]types.MessageID, 0, len(cmd.MessageIDs))
	for _, id := range cmd.MessageIDs {
		if id != "" {
			ids = append(ids, types.MessageID(id))
		}
	}
	if len(ids) == 0 {
		return
	}
	if err := cli.MarkRead(ctx, ids, at, chat, chat); err != nil {
		e.log.Warn("mark read: receipt gagal", "device_id", deviceID, "error", err)
		return
	}
	if _, err := e.pool.Exec(ctx, `
		UPDATE messages SET read_at = $3
		WHERE tenant_id = $1::uuid AND device_id = $2::uuid
			AND direction = 'inbound' AND provider_message_id = ANY($4::text[])`,
		cmd.TenantID, deviceID, at, cmd.MessageIDs); err != nil {
		e.log.Warn("mark read: simpan read_at gagal", "device_id", deviceID, "error", err)
	}
}
