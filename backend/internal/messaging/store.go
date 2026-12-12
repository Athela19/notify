package messaging

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/platform/metrics"
	"notifwa/internal/platform/realtime"
)

type Store struct {
	pool   *pgxpool.Pool
	events EventSink
}

type EventSink interface {
	Emit(ctx context.Context, tx pgx.Tx, tenantID, eventType string, data any) error
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) SetEventSink(events EventSink) {
	s.events = events
}

type txish interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	QueryRow(context.Context, string, ...any) pgx.Row
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

const contactCols = `id::text, tenant_id::text, device_id::text, jid, lid, phone_number, display_name, created_at, updated_at`

func scanContact(row pgx.Row) (Contact, error) {
	var c Contact
	err := row.Scan(&c.ID, &c.TenantID, &c.DeviceID, &c.JID, &c.LID, &c.PhoneNumber, &c.DisplayName, &c.CreatedAt, &c.UpdatedAt)
	return c, err
}

// Resolve prioritas jid > lid > phone_number dalam satu UPDATE, agar
// identitas PN dan LID orang yang sama tidak menjadi dua kontak.
func (s *Store) UpsertContact(ctx context.Context, tx txish, tenantID, deviceID, jid string, phone, lid, name *string) (Contact, error) {
	if c, err := scanContact(tx.QueryRow(ctx, `
		UPDATE contacts SET
			lid = COALESCE(NULLIF($4, ''), lid),
			phone_number = COALESCE(NULLIF($5, ''), phone_number),
			display_name = COALESCE($6, display_name),
			updated_at = now()
		WHERE id = (
			SELECT c.id FROM contacts c
			WHERE c.tenant_id = $1::uuid AND c.device_id = $2::uuid AND (
				c.jid = $3
				OR (NULLIF($4, '') IS NOT NULL AND (c.lid = $4 OR c.lid = split_part($4, '@', 1) OR c.jid = $4))
				OR (NULLIF($5, '') IS NOT NULL AND c.phone_number = $5)
			)
			ORDER BY CASE
				WHEN c.jid = $3 THEN 0
				WHEN NULLIF($4, '') IS NOT NULL AND (c.lid = $4 OR c.lid = split_part($4, '@', 1) OR c.jid = $4) THEN 1
				ELSE 2 END, c.created_at ASC, c.id ASC
			LIMIT 1)
		RETURNING `+contactCols, tenantID, deviceID, jid, lid, phone, name)); err == nil {
		return c, nil
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return Contact{}, err
	}
	c, err := scanContact(tx.QueryRow(ctx, `
		INSERT INTO contacts (tenant_id, device_id, jid, lid, phone_number, display_name)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6)
		ON CONFLICT (device_id, jid) DO UPDATE SET
			lid = COALESCE(EXCLUDED.lid, contacts.lid),
			phone_number = COALESCE(EXCLUDED.phone_number, contacts.phone_number),
			display_name = COALESCE(EXCLUDED.display_name, contacts.display_name),
			updated_at = now()
		RETURNING `+contactCols,
		tenantID, deviceID, jid, lid, phone, name))
	return c, err
}

func (s *Store) UpsertConversation(ctx context.Context, tx txish, tenantID, deviceID, contactID string) (Conversation, error) {
	var c Conversation
	err := tx.QueryRow(ctx, `
		INSERT INTO conversations (tenant_id, device_id, contact_id)
		VALUES ($1::uuid, $2::uuid, $3::uuid)
		ON CONFLICT (tenant_id, device_id, contact_id) DO UPDATE SET updated_at = conversations.updated_at
		RETURNING id::text, tenant_id::text, device_id::text, contact_id::text,
			last_message_id::text, last_message_at, unread_count, created_at, updated_at`,
		tenantID, deviceID, contactID,
	).Scan(&c.ID, &c.TenantID, &c.DeviceID, &c.ContactID, &c.LastMessageID, &c.LastMessageAt, &c.UnreadCount, &c.CreatedAt, &c.UpdatedAt)
	return c, err
}

func (s *Store) InsertMessage(ctx context.Context, tx txish, m Message) (Message, error) {
	if m.Content == nil {
		m.Content = json.RawMessage(`{}`)
	}
	err := tx.QueryRow(ctx, `
		INSERT INTO messages (
			tenant_id, device_id, conversation_id, direction, type, content, status,
			provider_message_id, client_reference, source, failure_code, failure_reason
		) VALUES (
			$1::uuid, $2::uuid, $3::uuid, $4, $5, $6::jsonb, $7,
			$8, $9, $10, $11, $12
		)
		RETURNING id::text, tenant_id::text, device_id::text, conversation_id::text,
			direction, type, content, status, provider_message_id, client_reference, source,
			failure_code, failure_reason, created_at, sent_at, delivered_at, read_at`,
		m.TenantID, m.DeviceID, m.ConversationID, m.Direction, m.Type, string(m.Content), m.Status,
		m.ProviderMessageID, m.ClientReference, m.Source, m.FailureCode, m.FailureReason,
	).Scan(
		&m.ID, &m.TenantID, &m.DeviceID, &m.ConversationID, &m.Direction, &m.Type, &m.Content, &m.Status,
		&m.ProviderMessageID, &m.ClientReference, &m.Source, &m.FailureCode, &m.FailureReason,
		&m.CreatedAt, &m.SentAt, &m.DeliveredAt, &m.ReadAt,
	)
	return m, err
}

func (s *Store) BumpUsage(ctx context.Context, tx txish, tenantID, direction string) error {
	return s.BumpUsageN(ctx, tx, tenantID, direction, 1)
}

func (s *Store) BumpUsageN(ctx context.Context, tx txish, tenantID, direction string, n int) error {
	if n <= 0 {
		return nil
	}
	outbound := 0
	inbound := 0
	switch direction {
	case "outbound":
		outbound = n
	case "inbound":
		inbound = n
	default:
		return nil
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO usage_counters (tenant_id, date, outbound_count, inbound_count)
		SELECT t.id, (now() AT TIME ZONE t.timezone)::date, $2, $3
		FROM tenants t
		WHERE t.id = $1::uuid
		ON CONFLICT (tenant_id, date) DO UPDATE SET
			outbound_count = usage_counters.outbound_count + EXCLUDED.outbound_count,
			inbound_count = usage_counters.inbound_count + EXCLUDED.inbound_count`,
		tenantID, outbound, inbound)
	return err
}

func (s *Store) TouchConversation(ctx context.Context, tx txish, convID, msgID string, at time.Time, unreadDelta int) error {
	_, err := tx.Exec(ctx, `
		UPDATE conversations
		SET last_message_id = $2::uuid,
		    last_message_at = $3,
		    unread_count = GREATEST(0, unread_count + $4),
		    updated_at = now()
		WHERE id = $1::uuid`, convID, msgID, at, unreadDelta)
	return err
}

func (s *Store) AppendStatus(ctx context.Context, tx txish, messageID, status string, at time.Time, raw json.RawMessage) error {
	var rawAny any
	if len(raw) > 0 {
		rawAny = string(raw)
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO message_status_events (message_id, status, occurred_at, raw_ref)
		VALUES ($1::uuid, $2, $3, $4::jsonb)`, messageID, status, at, rawAny)
	return err
}

func (s *Store) InsertJob(ctx context.Context, tx txish, tenantID, jobType string, payload any) (string, error) {
	b, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	var id string
	err = tx.QueryRow(ctx, `
		INSERT INTO jobs (tenant_id, type, payload)
		VALUES ($1::uuid, $2, $3::jsonb)
		RETURNING id::text`, tenantID, jobType, string(b)).Scan(&id)
	return id, err
}

func (s *Store) DeviceMeta(ctx context.Context, tenantID, deviceID string) (status string, country string, err error) {
	err = s.pool.QueryRow(ctx, `
		SELECT d.status, t.default_country_code
		FROM devices d
		JOIN tenants t ON t.id = d.tenant_id
		WHERE d.tenant_id = $1::uuid AND d.id = $2::uuid AND d.deleted_at IS NULL`,
		tenantID, deviceID,
	).Scan(&status, &country)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", ErrNotFound
	}
	return status, country, err
}

func (s *Store) QueueDepth(ctx context.Context, tx txish, tenantID string) (int, error) {
	var n int
	err := tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM jobs
		WHERE tenant_id = $1::uuid AND status = 'queued'`, tenantID).Scan(&n)
	return n, err
}

func (s *Store) FinishSend(ctx context.Context, messageID, jobID, providerID string, at time.Time) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	tenantID, deviceID, err := messageOwner(ctx, tx, messageID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	tag, err := tx.Exec(ctx, `
		UPDATE messages
		SET status = 'sent',
		    provider_message_id = $2,
		    sent_at = $3,
		    failure_code = NULL,
		    failure_reason = NULL
		WHERE id = $1::uuid
		  AND status IN ('queued', 'processing')`, messageID, providerID, at)
	if err != nil {
		return err
	}
	if tag.RowsAffected() > 0 {
		if err := s.AppendStatus(ctx, tx, messageID, "sent", at, nil); err != nil {
			return err
		}
		if s.events != nil {
			if err := s.events.Emit(ctx, tx, tenantID, "message.sent", map[string]any{
				"message_id": messageID, "device_id": deviceID,
				"provider_message_id": providerID, "status": "sent", "sent_at": at,
			}); err != nil {
				return err
			}
		}
	}
	_, err = tx.Exec(ctx, `
		UPDATE jobs
		SET status = 'done', stage = 'done', locked_by = NULL, locked_until = NULL, updated_at = now()
		WHERE id = $1::uuid`, jobID)
	if err != nil {
		return err
	}
	var progress *BroadcastProgress
	if tag.RowsAffected() > 0 {
		progress, _ = markBroadcastRecipient(ctx, tx, messageID, "sent", "", "")
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	publishBroadcastProgress(ctx, s.pool, progress)
	if tag.RowsAffected() > 0 {
		metrics.Inc("notify_messages_sent_total", map[string]string{"status": "sent"})
		s.publishStatusByID(ctx, messageID)
	}
	return nil
}

func (s *Store) FailSend(ctx context.Context, messageID, jobID, code, reason string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	now := time.Now().UTC()
	tenantID, deviceID, err := messageOwner(ctx, tx, messageID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	tag, err := tx.Exec(ctx, `
		UPDATE messages
		SET status = 'failed', failure_code = $2, failure_reason = $3
		WHERE id = $1::uuid AND status IN ('queued', 'processing')`, messageID, code, reason)
	if err != nil {
		return err
	}
	_ = s.AppendStatus(ctx, tx, messageID, "failed", now, nil)
	if tag.RowsAffected() > 0 && s.events != nil {
		if err := s.events.Emit(ctx, tx, tenantID, "message.failed", map[string]any{
			"message_id": messageID, "device_id": deviceID,
			"status": "failed", "failure_code": code, "failure_reason": reason, "failed_at": now,
		}); err != nil {
			return err
		}
	}
	_, err = tx.Exec(ctx, `
		UPDATE jobs
		SET status = 'failed', stage = 'done', last_error = $2,
		    locked_by = NULL, locked_until = NULL, updated_at = now()
		WHERE id = $1::uuid`, jobID, reason)
	if err != nil {
		return err
	}
	var progress *BroadcastProgress
	if tag.RowsAffected() > 0 {
		progress, _ = markBroadcastRecipient(ctx, tx, messageID, "failed", code, reason)
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	publishBroadcastProgress(ctx, s.pool, progress)
	if tag.RowsAffected() > 0 {
		metrics.Inc("notify_messages_sent_total", map[string]string{"status": "failed"})
		metrics.Inc("notify_jobs_failed_total", map[string]string{"reason": code})
		s.publishStatusByID(ctx, messageID)
	}
	return nil
}

type BroadcastProgress struct {
	ID          string
	TenantID    string
	DeviceID    string
	Status      string
	Total       int
	Queued      int
	Sent        int
	Failed      int
	Skipped     int
	ScheduledAt *time.Time
}

func markBroadcastRecipient(ctx context.Context, tx txish, messageID, status, code, reason string) (*BroadcastProgress, error) {
	var broadcastID string
	err := tx.QueryRow(ctx, `
		UPDATE broadcast_recipients
		SET status = $2,
		    failure_code = NULLIF($3, ''),
		    failure_reason = NULLIF($4, ''),
		    updated_at = now()
		WHERE message_id = $1::uuid
		  AND status IN ('pending', 'queued')
		RETURNING broadcast_id::text`, messageID, status, code, reason).Scan(&broadcastID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	_, err = tx.Exec(ctx, `
		UPDATE broadcasts b
		SET queued = sub.queued,
		    sent = sub.sent,
		    failed = sub.failed,
		    skipped = sub.skipped,
		    status = CASE
		      WHEN b.status = 'cancelled' THEN b.status
		      WHEN sub.open_count > 0 THEN 'running'
		      WHEN sub.failed > 0 AND sub.sent = 0 AND sub.queued = 0 THEN 'failed'
		      ELSE 'completed'
		    END,
		    started_at = COALESCE(b.started_at, now()),
		    finished_at = CASE WHEN sub.open_count = 0 THEN now() ELSE b.finished_at END
		FROM (
			SELECT
				COUNT(*) FILTER (WHERE status = 'queued') AS queued,
				COUNT(*) FILTER (WHERE status = 'sent') AS sent,
				COUNT(*) FILTER (WHERE status = 'failed') AS failed,
				COUNT(*) FILTER (WHERE status = 'skipped') AS skipped,
				COUNT(*) FILTER (WHERE status IN ('pending', 'queued')) AS open_count
			FROM broadcast_recipients
			WHERE broadcast_id = $1::uuid
		) sub
		WHERE b.id = $1::uuid`, broadcastID)
	if err != nil {
		return nil, err
	}
	var p BroadcastProgress
	err = tx.QueryRow(ctx, `
		SELECT id::text, tenant_id::text, device_id::text, status, total, queued, sent, failed, skipped, scheduled_at
		FROM broadcasts WHERE id = $1::uuid`, broadcastID).Scan(
		&p.ID, &p.TenantID, &p.DeviceID, &p.Status, &p.Total, &p.Queued, &p.Sent, &p.Failed, &p.Skipped, &p.ScheduledAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func PublishBroadcastProgress(ctx context.Context, pool *pgxpool.Pool, p BroadcastProgress) {
	if pool == nil || p.ID == "" || p.DeviceID == "" {
		return
	}
	body, _ := json.Marshal(map[string]any{
		"broadcast_id": p.ID,
		"device_id":    p.DeviceID,
		"status":       p.Status,
		"total":        p.Total,
		"queued":       p.Queued,
		"sent":         p.Sent,
		"failed":       p.Failed,
		"skipped":      p.Skipped,
		"scheduled_at": p.ScheduledAt,
	})
	_ = realtime.Publish(ctx, pool, realtime.Event{
		TenantID: p.TenantID,
		DeviceID: p.DeviceID,
		Type:     "broadcast.updated",
		Payload:  string(body),
	})
}

func publishBroadcastProgress(ctx context.Context, pool *pgxpool.Pool, p *BroadcastProgress) {
	if p == nil {
		return
	}
	PublishBroadcastProgress(ctx, pool, *p)
}

func (s *Store) MarkProcessing(ctx context.Context, messageID string) error {
	now := time.Now().UTC()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	tag, err := tx.Exec(ctx, `
		UPDATE messages SET status = 'processing'
		WHERE id = $1::uuid AND status = 'queued'`, messageID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() > 0 {
		if err := s.AppendStatus(ctx, tx, messageID, "processing", now, nil); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	if tag.RowsAffected() > 0 {
		s.publishStatusByID(ctx, messageID)
	}
	return nil
}

func (s *Store) AdvanceByProvider(ctx context.Context, deviceID, providerID, status string, at time.Time) error {
	var id, cur, tenantID, msgDeviceID string
	err := s.pool.QueryRow(ctx, `
		SELECT id::text, status, tenant_id::text, device_id::text FROM messages
		WHERE device_id = $1::uuid AND provider_message_id = $2`, deviceID, providerID).Scan(&id, &cur, &tenantID, &msgDeviceID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if !canAdvance(cur, status) {
		return nil
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	q := `UPDATE messages SET status = $2`
	switch status {
	case "delivered":
		q += `, delivered_at = COALESCE(delivered_at, $3)`
	case "read":
		q += `, delivered_at = COALESCE(delivered_at, $3), read_at = COALESCE(read_at, $3)`
	case "sent":
		q += `, sent_at = COALESCE(sent_at, $3)`
	}
	q += ` WHERE id = $1::uuid`
	if _, err := tx.Exec(ctx, q, id, status, at); err != nil {
		return err
	}
	if err := s.AppendStatus(ctx, tx, id, status, at, nil); err != nil {
		return err
	}
	if s.events != nil && (status == "delivered" || status == "read") {
		if err := s.events.Emit(ctx, tx, tenantID, "message."+status, map[string]any{
			"message_id": id, "device_id": msgDeviceID,
			"provider_message_id": providerID, "status": status, "occurred_at": at,
		}); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.publishStatusByID(ctx, id)
	return nil
}

func (s *Store) SaveInbound(ctx context.Context, tenantID, deviceID, jid string, phone, lid, name *string, providerID, msgType string, content json.RawMessage, fromMe bool, at time.Time) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	contact, err := s.UpsertContact(ctx, tx, tenantID, deviceID, jid, phone, lid, name)
	if err != nil {
		return err
	}
	conv, err := s.UpsertConversation(ctx, tx, tenantID, deviceID, contact.ID)
	if err != nil {
		return err
	}

	direction, status, source := "inbound", "received", "platform"
	unread := 1
	if fromMe {
		direction, status, source = "outbound", "sent", "external_device"
		unread = 0
	}

	m := Message{
		TenantID:          tenantID,
		DeviceID:          deviceID,
		ConversationID:    conv.ID,
		Direction:         direction,
		Type:              msgType,
		Content:           content,
		Status:            status,
		ProviderMessageID: &providerID,
		Source:            source,
	}
	if fromMe {
		m.SentAt = &at
	}
	m, err = s.InsertMessage(ctx, tx, m)
	if err != nil {
		if isUnique(err, "messages_provider_uq") {
			return nil
		}
		return err
	}
	if err := s.BumpUsage(ctx, tx, tenantID, direction); err != nil {
		return err
	}
	if err := s.AppendStatus(ctx, tx, m.ID, status, at, nil); err != nil {
		return err
	}
	if err := s.TouchConversation(ctx, tx, conv.ID, m.ID, at, unread); err != nil {
		return err
	}
	if !fromMe && s.events != nil {
		data := map[string]any{
			"message_id": m.ID, "device_id": deviceID, "conversation_id": conv.ID,
			"contact_id": contact.ID, "direction": "inbound", "type": msgType,
			"status": "received", "provider_message_id": providerID, "received_at": at,
		}
		if phone != nil {
			data["from"] = *phone
		}
		if err := s.events.Emit(ctx, tx, tenantID, "message.received", data); err != nil {
			return err
		}
	}
	if err := publishMessageCreated(ctx, tx, m); err != nil {
		return err
	}
	if err := publishConversationUpdated(ctx, tx, tenantID, deviceID, conv.ID, conv.UnreadCount+unread, previewFromContent(content, msgType), at); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) AttachInboundMedia(ctx context.Context, deviceID, providerID string, content json.RawMessage) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var m Message
	err = tx.QueryRow(ctx, `
		SELECT id::text, tenant_id::text, device_id::text, conversation_id::text,
			direction, type, status, source, created_at
		FROM messages WHERE device_id = $1::uuid AND provider_message_id = $2`,
		deviceID, providerID).Scan(&m.ID, &m.TenantID, &m.DeviceID, &m.ConversationID,
		&m.Direction, &m.Type, &m.Status, &m.Source, &m.CreatedAt)
	if err != nil {
		return err
	}
	m.Content = content
	tag, err := tx.Exec(ctx, `UPDATE messages SET content = $2::jsonb WHERE id = $1::uuid`, m.ID, string(content))
	if err != nil || tag.RowsAffected() == 0 {
		return err
	}
	if err := publishMessageUpdated(ctx, tx, m); err != nil {
		return err
	}
	var unreadTotal int
	var lastID *string
	var lastAt *time.Time
	if err := tx.QueryRow(ctx, `
		SELECT unread_count, last_message_id::text, last_message_at
		FROM conversations WHERE id = $1::uuid`, m.ConversationID).
		Scan(&unreadTotal, &lastID, &lastAt); err == nil && lastID != nil && *lastID == m.ID && lastAt != nil {
		if err := publishConversationUpdated(ctx, tx, m.TenantID, deviceID, m.ConversationID, unreadTotal, previewFromContent(content, m.Type), *lastAt); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *Store) TenantDevice(ctx context.Context, deviceID string) (tenantID string, err error) {
	err = s.pool.QueryRow(ctx, `
		SELECT tenant_id::text FROM devices
		WHERE id = $1::uuid AND deleted_at IS NULL`, deviceID).Scan(&tenantID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return tenantID, err
}

func messageOwner(ctx context.Context, q txish, messageID string) (tenantID, deviceID string, err error) {
	err = q.QueryRow(ctx, `
		SELECT tenant_id::text, device_id::text FROM messages WHERE id = $1::uuid`, messageID).
		Scan(&tenantID, &deviceID)
	return tenantID, deviceID, err
}

func isUnique(err error, name string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" && (name == "" || pgErr.ConstraintName == name)
}
