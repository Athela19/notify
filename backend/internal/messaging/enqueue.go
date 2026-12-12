package messaging

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"notifwa/internal/media"
	"notifwa/internal/platform/metrics"
)

func (s *Service) EnqueueInTx(ctx context.Context, tx pgx.Tx, tenantID, country string, in SendInput) (Message, error) {
	msgs, err := s.EnqueueManyInTx(ctx, tx, tenantID, country, in, []string{in.To})
	if err != nil {
		return Message{}, err
	}
	if len(msgs) == 0 {
		return Message{}, invalid("to", "Nomor tujuan wajib diisi.")
	}
	return msgs[0], nil
}

func (s *Service) EnqueueManyInTx(ctx context.Context, tx pgx.Tx, tenantID, country string, in SendInput, phones []string) ([]Message, error) {
	hasMedia := strings.TrimSpace(in.MediaPath) != ""
	text := strings.TrimSpace(in.Text)
	if !hasMedia {
		var err error
		text, err = normalizeText(in.Text, maxTextLen)
		if err != nil {
			return nil, err
		}
	} else if len([]rune(text)) > maxTextLen {
		return nil, ErrMessageTooLong
	}

	normalized := make([]string, 0, len(phones))
	seen := map[string]struct{}{}
	for _, raw := range phones {
		phone, err := normalizePhone(raw, country)
		if err != nil {
			return nil, err
		}
		if _, ok := seen[phone]; ok {
			continue
		}
		seen[phone] = struct{}{}
		normalized = append(normalized, phone)
	}
	if len(normalized) == 0 {
		return nil, invalid("to", "Nomor tujuan wajib diisi.")
	}

	depth, err := s.store.QueueDepth(ctx, tx, tenantID)
	if err != nil {
		return nil, err
	}
	if depth+len(normalized) > s.effectiveQueueLimit() {
		return nil, ErrQueueLimit
	}

	msgType := "text"
	content := textContent(text)
	if hasMedia {
		msgType = mediaType(in.MsgType, in.MediaMIME)
		content = mediaContent(text, in.MediaPath, in.MediaMIME, in.MediaName)
	}
	contentStr := string(content)

	base := in.RunAtBase
	if base.IsZero() {
		base = time.Now().UTC()
	}
	out := make([]Message, 0, len(normalized))
	for i, phone := range normalized {
		runAt := time.Time{}
		if in.Spread {
			runAt = staggeredRunAt(base, i, s.paceMin, s.paceJitter, rand.Float64())
		}
		msg, err := s.enqueueOneCTE(ctx, tx, tenantID, phone, text, msgType, contentStr, in, runAt)
		if err != nil {
			return nil, err
		}
		out = append(out, msg)
	}

	if err := s.store.BumpUsageN(ctx, tx, tenantID, "outbound", len(out)); err != nil {
		return nil, err
	}
	for range out {
		metrics.Inc("notify_messages_enqueued_total", map[string]string{"type": msgType})
	}
	return out, nil
}

func staggeredRunAt(base time.Time, i int, paceMin, paceJitter time.Duration, rnd float64) time.Time {
	if rnd < 0 {
		rnd = 0
	}
	if rnd > 1 {
		rnd = 1
	}
	return base.Add(time.Duration(i)*paceMin + time.Duration(rnd*float64(paceJitter)))
}

func (s *Service) enqueueOneCTE(ctx context.Context, tx pgx.Tx, tenantID, phone, text, msgType, content string, in SendInput, runAt time.Time) (Message, error) {
	if runAt.IsZero() {
		runAt = time.Now().UTC()
	}
	jid := phoneJID(phone)
	mediaPath := ""
	mediaMIME := ""
	mediaName := ""
	if hasMediaPath(in.MediaPath) {
		mediaPath = media.Abs(in.MediaPath)
		mediaMIME = in.MediaMIME
		mediaName = in.MediaName
	}

	var msg Message
	err := tx.QueryRow(ctx, `
		WITH contact AS (
			INSERT INTO contacts (tenant_id, device_id, jid, lid, phone_number, display_name)
			VALUES ($1::uuid, $2::uuid, $3, NULL, $4, NULL)
			ON CONFLICT (device_id, jid) DO UPDATE SET
				phone_number = COALESCE(EXCLUDED.phone_number, contacts.phone_number),
				updated_at = now()
			RETURNING id
		),
		conv AS (
			INSERT INTO conversations (tenant_id, device_id, contact_id)
			SELECT $1::uuid, $2::uuid, id FROM contact
			ON CONFLICT (tenant_id, device_id, contact_id) DO UPDATE
				SET updated_at = conversations.updated_at
			RETURNING id
		),
		msg AS (
			INSERT INTO messages (
				tenant_id, device_id, conversation_id, direction, type, content, status, source
			)
			SELECT $1::uuid, $2::uuid, id, 'outbound', $5, $6::jsonb, 'queued', 'platform'
			FROM conv
			RETURNING id, conversation_id, created_at
		),
		status_ins AS (
			INSERT INTO message_status_events (message_id, status, occurred_at)
			SELECT id, 'queued', created_at FROM msg
		),
		touch AS (
			UPDATE conversations c
			SET last_message_id = m.id,
			    last_message_at = m.created_at,
			    updated_at = now()
			FROM msg m
			WHERE c.id = m.conversation_id
		),
		job AS (
			INSERT INTO jobs (tenant_id, type, payload, run_at)
			SELECT $1::uuid, 'send_message', jsonb_strip_nulls(jsonb_build_object(
				'message_id', m.id::text,
				'device_id', $2::text,
				'to', $4::text,
				'text', $7::text,
				'msg_type', $5::text,
				'request_id', NULLIF($8::text, ''),
				'media_path', NULLIF($9::text, ''),
				'media_mime', NULLIF($10::text, ''),
				'media_name', NULLIF($11::text, '')
			)), $12::timestamptz
			FROM msg m
		)
		SELECT id::text, conversation_id::text, created_at FROM msg`,
		tenantID, in.DeviceID, jid, phone, msgType, content, text, in.RequestID, mediaPath, mediaMIME, mediaName, runAt,
	).Scan(&msg.ID, &msg.ConversationID, &msg.CreatedAt)
	if err != nil {
		return Message{}, err
	}
	msg.TenantID = tenantID
	msg.DeviceID = in.DeviceID
	msg.Direction = "outbound"
	msg.Type = msgType
	msg.Content = json.RawMessage(content)
	msg.Status = "queued"
	msg.Source = "platform"
	phoneCopy := phone
	msg.To = &phoneCopy
	annotateMessage(&msg)
	return msg, nil
}

func sendJobPayload(messageID, phone, text, msgType string, in SendInput) map[string]string {
	payload := map[string]string{
		"message_id": messageID,
		"device_id":  in.DeviceID,
		"to":         phone,
		"text":       text,
		"msg_type":   msgType,
	}
	if in.RequestID != "" {
		payload["request_id"] = in.RequestID
	}
	if hasMediaPath(in.MediaPath) {
		payload["media_path"] = media.Abs(in.MediaPath)
		payload["media_mime"] = in.MediaMIME
		payload["media_name"] = in.MediaName
	}
	return payload
}

func hasMediaPath(path string) bool {
	return strings.TrimSpace(path) != ""
}

func NormalizePhone(raw, country string) (string, error) {
	return normalizePhone(raw, country)
}

func (s *Service) DeviceCountry(ctx context.Context, tenantID, deviceID string) (status, country string, err error) {
	return s.store.DeviceMeta(ctx, tenantID, deviceID)
}
