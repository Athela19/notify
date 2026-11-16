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

	in := extractContent(evt)
	if in.Type == "" {
		return
	}
	if in.Media != nil {
		e.attachInboundMedia(ctx, deviceID, tenantID, evt, &in)
	}
	content, _ := json.Marshal(in.Content)
	_ = e.msg.SaveInbound(ctx, tenantID, deviceID, jid, phone, lid, name, string(info.ID), in.Type, content, info.IsFromMe, info.Timestamp.UTC())
}

type inboundContent struct {
	Type    string
	Content map[string]any
	Media   *mediaHint
}

func (e *Engine) attachInboundMedia(ctx context.Context, deviceID, tenantID string, evt *events.Message, in *inboundContent) {
	cli, ok := e.clients.Get(deviceID)
	if !ok {
		in.Content["media_error"] = "unavailable"
		return
	}
	ref, err := e.downloadInbound(ctx, cli, evt, tenantID, in.Media)
	if err != nil {
		code := mediaErrorCode(err)
		e.log.Warn("inbound media unavailable", "device_id", deviceID, "kind", in.Media.Kind, "code", code)
		in.Content["media_error"] = code
		return
	}
	in.Content["media_path"] = ref.Path
	in.Content["media_mime"] = ref.Mime
	in.Content["media_name"] = ref.Name
	in.Content["media_size"] = ref.Size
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

func extractContent(evt *events.Message) inboundContent {
	msg := evt.Message
	if msg == nil {
		return inboundContent{}
	}
	if t := msg.GetConversation(); t != "" {
		return inboundContent{Type: "text", Content: map[string]any{"text": t}}
	}
	if ext := msg.GetExtendedTextMessage(); ext != nil && ext.GetText() != "" {
		return inboundContent{Type: "text", Content: map[string]any{"text": ext.GetText()}}
	}
	switch {
	case msg.GetImageMessage() != nil:
		return mediaContent("image", map[string]any{
			"note": "image",
			"text": msg.GetImageMessage().GetCaption(),
		}, evt)
	case msg.GetDocumentMessage() != nil:
		return mediaContent("document", map[string]any{
			"note": "document",
			"text": msg.GetDocumentMessage().GetCaption(),
		}, evt)
	case msg.GetVideoMessage() != nil:
		return mediaContent("video", map[string]any{
			"note": "video",
			"text": msg.GetVideoMessage().GetCaption(),
		}, evt)
	case msg.GetAudioMessage() != nil:
		return mediaContent("audio", map[string]any{"note": "audio"}, evt)
	case msg.GetLocationMessage() != nil || msg.GetLiveLocationMessage() != nil:
		return inboundContent{Type: "location", Content: map[string]any{"note": "location"}}
	case msg.GetStickerMessage() != nil:
		return inboundContent{Type: "unsupported", Content: map[string]any{"note": "sticker"}}
	default:
		return inboundContent{}
	}
}

func mediaContent(kind string, content map[string]any, evt *events.Message) inboundContent {
	return inboundContent{Type: kind, Content: content, Media: mediaHintOf(evt.Message)}
}
