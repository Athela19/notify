package whatsapp

import (
	"context"
	"encoding/json"
	"time"

	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

func (e *Engine) handleMessage(deviceID string, evt *events.Message) {
	if evt == nil {
		return
	}
	info := evt.Info
	chat := info.Chat
	if chat.Server != types.DefaultUserServer && chat.Server != types.LegacyUserServer && chat.Server != types.HiddenUserServer {
		return
	}
	if chat.User == "status" || chat.Server == types.NewsletterServer || chat.Server == types.BroadcastServer {
		return
	}

	ctx := context.Background()
	tenantID, err := e.msg.TenantDevice(ctx, deviceID)
	if err != nil {
		return
	}

	jid := chat.String()
	var phone, lid, name *string
	if chat.Server == types.HiddenUserServer {
		v := chat.String()
		lid = &v
		if !info.SenderAlt.IsEmpty() && info.SenderAlt.User != "" {
			p := info.SenderAlt.User
			phone = &p
			jid = types.NewJID(p, types.DefaultUserServer).String()
		}
	} else if chat.User != "" {
		p := chat.User
		phone = &p
	}
	if info.PushName != "" {
		n := info.PushName
		name = &n
	}

	msgType, content := extractContent(evt)
	_ = e.msg.SaveInbound(ctx, tenantID, deviceID, jid, phone, lid, name, string(info.ID), msgType, content, info.IsFromMe, info.Timestamp.UTC())
}

func (e *Engine) handleReceipt(deviceID string, evt *events.Receipt) {
	if evt == nil || len(evt.MessageIDs) == 0 {
		return
	}
	status := ""
	switch evt.Type {
	case types.ReceiptTypeDelivered:
		status = "delivered"
	case types.ReceiptTypeRead, types.ReceiptTypeReadSelf:
		status = "read"
	default:
		return
	}
	ctx := context.Background()
	at := evt.Timestamp.UTC()
	if at.IsZero() {
		at = time.Now().UTC()
	}
	for _, id := range evt.MessageIDs {
		if err := e.msg.AdvanceByProvider(ctx, deviceID, string(id), status, at); err != nil {
			e.log.Warn("advance status failed", "device_id", deviceID, "error", err)
		}
	}
}

func extractContent(evt *events.Message) (string, json.RawMessage) {
	msg := evt.Message
	if msg == nil {
		return "unsupported", json.RawMessage(`{}`)
	}
	if t := msg.GetConversation(); t != "" {
		b, _ := json.Marshal(map[string]string{"text": t})
		return "text", b
	}
	if ext := msg.GetExtendedTextMessage(); ext != nil && ext.GetText() != "" {
		b, _ := json.Marshal(map[string]string{"text": ext.GetText()})
		return "text", b
	}
	kind := "unsupported"
	switch {
	case msg.GetImageMessage() != nil:
		kind = "image"
	case msg.GetDocumentMessage() != nil:
		kind = "document"
	case msg.GetVideoMessage() != nil:
		kind = "video"
	case msg.GetAudioMessage() != nil:
		kind = "audio"
	case msg.GetLocationMessage() != nil || msg.GetLiveLocationMessage() != nil:
		kind = "location"
	}
	b, _ := json.Marshal(map[string]string{"note": kind})
	return kind, b
}
