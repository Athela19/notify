package messaging

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/platform/realtime"
)

func publishMessageCreated(ctx context.Context, pool *pgxpool.Pool, msg Message) {
	if pool == nil || msg.ID == "" || msg.TenantID == "" {
		return
	}
	body, _ := json.Marshal(map[string]any{
		"message_id":      msg.ID,
		"conversation_id": msg.ConversationID,
		"device_id":       msg.DeviceID,
		"direction":       msg.Direction,
		"msg_type":        msg.Type,
		"status":          msg.Status,
		"content":         json.RawMessage(msg.Content),
		"created_at":      msg.CreatedAt.UTC().Format(time.RFC3339Nano),
		"to":              msg.To,
	})
	_ = realtime.Publish(ctx, pool, realtime.Event{
		TenantID: msg.TenantID,
		DeviceID: msg.DeviceID,
		Type:     "message.created",
		Payload:  string(body),
	})
}

func publishMessageStatus(ctx context.Context, pool *pgxpool.Pool, tenantID, deviceID, messageID, conversationID, status string, failureCode, failureReason *string) {
	if pool == nil || messageID == "" || tenantID == "" {
		return
	}
	payload := map[string]any{
		"message_id":      messageID,
		"conversation_id": conversationID,
		"device_id":       deviceID,
		"status":          status,
	}
	if failureCode != nil {
		payload["failure_code"] = *failureCode
	}
	if failureReason != nil {
		payload["failure_reason"] = *failureReason
	}
	body, _ := json.Marshal(payload)
	_ = realtime.Publish(ctx, pool, realtime.Event{
		TenantID: tenantID,
		DeviceID: deviceID,
		Type:     "message.status",
		Payload:  string(body),
	})
}

func publishConversationUpdated(ctx context.Context, pool *pgxpool.Pool, tenantID, deviceID, conversationID string, unread int, preview string, at time.Time) {
	if pool == nil || conversationID == "" || tenantID == "" {
		return
	}
	body, _ := json.Marshal(map[string]any{
		"conversation_id": conversationID,
		"device_id":       deviceID,
		"unread_count":    unread,
		"preview":         preview,
		"last_message_at": at.UTC().Format(time.RFC3339Nano),
	})
	_ = realtime.Publish(ctx, pool, realtime.Event{
		TenantID: tenantID,
		DeviceID: deviceID,
		Type:     "conversation.updated",
		Payload:  string(body),
	})
}

func (s *Store) publishStatusByID(ctx context.Context, messageID string) {
	var tenantID, deviceID, convID, status string
	var failCode, failReason *string
	err := s.pool.QueryRow(ctx, `
		SELECT tenant_id::text, device_id::text, conversation_id::text, status, failure_code, failure_reason
		FROM messages WHERE id = $1::uuid`, messageID).Scan(
		&tenantID, &deviceID, &convID, &status, &failCode, &failReason,
	)
	if err != nil {
		return
	}
	publishMessageStatus(ctx, s.pool, tenantID, deviceID, messageID, convID, status, failCode, failReason)
}

func previewFromContent(content json.RawMessage, msgType string) string {
	var body struct {
		Text      string `json:"text"`
		MediaName string `json:"media_name"`
		Note      string `json:"note"`
	}
	_ = json.Unmarshal(content, &body)
	if body.Text != "" {
		return body.Text
	}
	if body.MediaName != "" {
		return body.MediaName
	}
	switch msgType {
	case "image":
		return "Gambar"
	case "document":
		return "Dokumen"
	case "video":
		return "Video"
	case "audio":
		return "Audio"
	case "location":
		return "Lokasi"
	default:
		if body.Note != "" {
			return body.Note
		}
		return "—"
	}
}
