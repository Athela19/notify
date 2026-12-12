package whatsapp

import (
	"context"
	"encoding/json"
	"time"

	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"

	appmedia "notifwa/internal/media"
)

func (e *Engine) handleMessage(deviceID string, evt *events.Message) {
	if evt == nil {
		return
	}
	evt = evt.UnwrapRaw()
	info := evt.Info
	chat := info.Chat
	if chat.Server != types.DefaultUserServer && chat.Server != types.LegacyUserServer && chat.Server != types.HiddenUserServer && chat.Server != types.HostedServer && chat.Server != types.HostedLIDServer {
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

	alt := info.SenderAlt
	if info.IsFromMe {
		alt = info.RecipientAlt
	}
	var pnForLID *types.JID
	if (chat.Server == types.HiddenUserServer || chat.Server == types.HostedLIDServer) && !isPNJID(alt.ToNonAD()) {
		pnForLID = e.lookupPNForLID(ctx, deviceID, chat)
	}
	jid, phone, lid := canonicalIdentity(chat, info.MessageSource, pnForLID)
	var name *string
	if info.PushName != "" {
		n := info.PushName
		name = &n
	}

	in := extractContent(evt)
	if in.Type == "" {
		return
	}
	hasMedia := in.Media != nil
	if hasMedia && in.Media.Size > appmedia.MaxBytes {
		in.Content["media_error"] = "too_large"
		hasMedia = false
		in.Media = nil
	}
	if hasMedia {
		in.Content["media_pending"] = true
	}
	content, _ := json.Marshal(in.Content)
	providerID := string(info.ID)
	if err := e.msg.SaveInbound(ctx, tenantID, deviceID, jid, phone, lid, name, providerID, in.Type, content, info.IsFromMe, info.Timestamp.UTC()); err != nil {
		e.log.Warn("save inbound failed", "device_id", deviceID, "provider_id", providerID, "error", err)
		return
	}
	if hasMedia {
		e.attachInboundMediaAsync(deviceID, tenantID, evt, in, providerID)
	}
}

func isPNJID(j types.JID) bool {
	return j.User != "" && (j.Server == types.DefaultUserServer || j.Server == types.LegacyUserServer || j.Server == types.HostedServer)
}

// IsFromMe memakai RecipientAlt (peer_recipient_pn), bukan SenderAlt.
func canonicalIdentity(chat types.JID, info types.MessageSource, pnForLID *types.JID) (string, *string, *string) {
	chat = chat.ToNonAD()
	alt := info.SenderAlt
	if info.IsFromMe {
		alt = info.RecipientAlt
	}
	alt = alt.ToNonAD()
	if chat.Server == types.HiddenUserServer || chat.Server == types.HostedLIDServer {
		lidStr := chat.String()
		lid := &lidStr
		pn := alt
		if !isPNJID(pn) && pnForLID != nil {
			pn = pnForLID.ToNonAD()
		}
		if isPNJID(pn) {
			phone := pn.User
			return types.NewJID(phone, types.DefaultUserServer).String(), &phone, lid
		}
		return lidStr, nil, lid
	}
	if chat.User == "" {
		return chat.String(), nil, nil
	}
	phone := chat.User
	var lid *string
	if alt.Server == types.HiddenUserServer || alt.Server == types.HostedLIDServer {
		if alt.User != "" {
			v := alt.String()
			lid = &v
		}
	}
	return types.NewJID(phone, types.DefaultUserServer).String(), &phone, lid
}

func (e *Engine) lookupPNForLID(ctx context.Context, deviceID string, lid types.JID) *types.JID {
	if e.clients == nil {
		return nil
	}
	cli, ok := e.clients.Get(deviceID)
	if !ok || cli == nil || cli.Store == nil || cli.Store.LIDs == nil {
		return nil
	}
	lookupCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	pn, err := cli.Store.LIDs.GetPNForLID(lookupCtx, lid.ToNonAD())
	if err != nil || pn.IsEmpty() {
		return nil
	}
	return &pn
}

func (e *Engine) attachInboundMediaAsync(deviceID, tenantID string, evt *events.Message, in inboundContent, providerID string) {
	go func() {
		if e.mediaSem != nil {
			e.mediaSem <- struct{}{}
			defer func() { <-e.mediaSem }()
		}
		work := in
		e.attachInboundMedia(context.Background(), deviceID, tenantID, evt, &work)
		delete(work.Content, "media_pending")
		content, err := json.Marshal(work.Content)
		if err != nil {
			return
		}
		if err := e.msg.AttachInboundMedia(context.Background(), deviceID, providerID, content); err != nil {
			e.log.Warn("attach inbound media failed", "device_id", deviceID, "provider_id", providerID, "error", err)
		}
	}()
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
