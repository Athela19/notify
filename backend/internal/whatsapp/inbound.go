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
	evt = evt.UnwrapRaw()
	info := evt.Info
	chat := info.Chat
	if chat.Server != types.DefaultUserServer && chat.Server != types.LegacyUserServer && chat.Server != types.HiddenUserServer {
		return
	}
	if chat.User == "status" || chat.Server == types.NewsletterServer || chat.Server == types.BroadcastServer {
		return
	}
	if skipInbound(evt) {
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
	if msgType == "" {
		return
	}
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

func skipInbound(evt *events.Message) bool {
	msg := evt.Message
	if msg == nil {
		return true
	}
	switch {
	case msg.GetProtocolMessage() != nil,
		msg.GetReactionMessage() != nil,
		msg.GetSenderKeyDistributionMessage() != nil,
		msg.GetKeepInChatMessage() != nil,
		msg.GetStickerSyncRmrMessage() != nil:
		return true
	}
	return false
}

func extractContent(evt *events.Message) (string, json.RawMessage) {
	msg := evt.Message
	if msg == nil {
		return "", nil
	}
	if t := msg.GetConversation(); t != "" {
		b, _ := json.Marshal(map[string]string{"text": t})
		return "text", b
	}
	if ext := msg.GetExtendedTextMessage(); ext != nil && ext.GetText() != "" {
		b, _ := json.Marshal(map[string]string{"text": ext.GetText()})
		return "text", b
	}
	switch {
	case msg.GetImageMessage() != nil:
		caption := msg.GetImageMessage().GetCaption()
		b, _ := json.Marshal(map[string]string{"note": "image", "text": caption})
		return "image", b
	case msg.GetDocumentMessage() != nil:
		caption := msg.GetDocumentMessage().GetCaption()
		b, _ := json.Marshal(map[string]string{"note": "document", "text": caption})
		return "document", b
	case msg.GetVideoMessage() != nil:
		caption := msg.GetVideoMessage().GetCaption()
		b, _ := json.Marshal(map[string]string{"note": "video", "text": caption})
		return "video", b
	case msg.GetAudioMessage() != nil:
		b, _ := json.Marshal(map[string]string{"note": "audio"})
		return "audio", b
	case msg.GetLocationMessage() != nil || msg.GetLiveLocationMessage() != nil:
		b, _ := json.Marshal(map[string]string{"note": "location"})
		return "location", b
	case msg.GetStickerMessage() != nil:
		b, _ := json.Marshal(map[string]string{"note": "sticker"})
		return "unsupported", b
	default:
		return "", nil
	}
}
