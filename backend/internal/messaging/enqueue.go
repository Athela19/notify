package messaging

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"

	"notifwa/internal/media"
)

// EnqueueInTx inserts outbound message + job inside an existing transaction.
func (s *Service) EnqueueInTx(ctx context.Context, tx pgx.Tx, tenantID, country string, in SendInput) (Message, error) {
	hasMedia := strings.TrimSpace(in.MediaPath) != ""
	text := strings.TrimSpace(in.Text)
	if !hasMedia {
		var err error
		text, err = normalizeText(in.Text, maxTextLen)
		if err != nil {
			return Message{}, err
		}
	} else if len([]rune(text)) > maxTextLen {
		return Message{}, ErrMessageTooLong
	}

	phone, err := normalizePhone(in.To, country)
	if err != nil {
		return Message{}, err
	}

	depth, err := s.store.QueueDepth(ctx, tx, tenantID)
	if err != nil {
		return Message{}, err
	}
	if depth >= queueLimit {
		return Message{}, ErrQueueLimit
	}

	jid := phoneJID(phone)
	phoneCopy := phone
	contact, err := s.store.UpsertContact(ctx, tx, tenantID, in.DeviceID, jid, &phoneCopy, nil, nil)
	if err != nil {
		return Message{}, err
	}
	conv, err := s.store.UpsertConversation(ctx, tx, tenantID, in.DeviceID, contact.ID)
	if err != nil {
		return Message{}, err
	}

	var ref *string
	if strings.TrimSpace(in.ClientReference) != "" {
		v := strings.TrimSpace(in.ClientReference)
		ref = &v
	}
	msgType := "text"
	content := textContent(text)
	if hasMedia {
		msgType = mediaType(in.MsgType, in.MediaMIME)
		content = mediaContent(text, in.MediaPath, in.MediaMIME, in.MediaName)
	}
	msg, err := s.store.InsertMessage(ctx, tx, Message{
		TenantID:        tenantID,
		DeviceID:        in.DeviceID,
		ConversationID:  conv.ID,
		Direction:       "outbound",
		Type:            msgType,
		Content:         content,
		Status:          "queued",
		ClientReference: ref,
		Source:          "platform",
	})
	if err != nil {
		return Message{}, err
	}
	if err := s.store.BumpUsage(ctx, tx, tenantID, "outbound"); err != nil {
		return Message{}, err
	}
	now := msg.CreatedAt
	if err := s.store.AppendStatus(ctx, tx, msg.ID, "queued", now, nil); err != nil {
		return Message{}, err
	}
	if err := s.store.TouchConversation(ctx, tx, conv.ID, msg.ID, now, 0); err != nil {
		return Message{}, err
	}
	jobPayload := map[string]string{
		"message_id": msg.ID,
		"device_id":  in.DeviceID,
		"to":         phone,
		"text":       text,
		"msg_type":   msgType,
	}
	if hasMedia {
		jobPayload["media_path"] = media.Abs(in.MediaPath)
		jobPayload["media_mime"] = in.MediaMIME
		jobPayload["media_name"] = in.MediaName
	}
	if _, err := s.store.InsertJob(ctx, tx, tenantID, "send_message", jobPayload); err != nil {
		return Message{}, err
	}
	msg.To = &phone
	return msg, nil
}

// NormalizePhone exports E.164 normalization for other modules.
func NormalizePhone(raw, country string) (string, error) {
	return normalizePhone(raw, country)
}

func (s *Service) DeviceCountry(ctx context.Context, tenantID, deviceID string) (status, country string, err error) {
	return s.store.DeviceMeta(ctx, tenantID, deviceID)
}
