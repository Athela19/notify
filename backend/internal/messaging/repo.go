package messaging

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

func (r *Repo) GetMessage(ctx context.Context, tenantID, id string) (Message, error) {
	var m Message
	err := r.pool.QueryRow(ctx, `
		SELECT m.id::text, m.tenant_id::text, m.device_id::text, m.conversation_id::text,
			m.direction, m.type, m.content, m.status, m.provider_message_id, m.client_reference, m.source,
			m.failure_code, m.failure_reason, m.created_at, m.sent_at, m.delivered_at, m.read_at,
			ct.phone_number, d.name, d.phone_number
		FROM messages m
		JOIN conversations c ON c.id = m.conversation_id AND c.tenant_id = m.tenant_id
		JOIN contacts ct ON ct.id = c.contact_id AND ct.tenant_id = m.tenant_id
		JOIN devices d ON d.id = m.device_id AND d.tenant_id = m.tenant_id
		WHERE m.tenant_id = $1::uuid AND m.id = $2::uuid`, tenantID, id,
	).Scan(
		&m.ID, &m.TenantID, &m.DeviceID, &m.ConversationID, &m.Direction, &m.Type, &m.Content, &m.Status,
		&m.ProviderMessageID, &m.ClientReference, &m.Source, &m.FailureCode, &m.FailureReason,
		&m.CreatedAt, &m.SentAt, &m.DeliveredAt, &m.ReadAt, &m.To, &m.DeviceName, &m.DevicePhone,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Message{}, ErrNotFound
	}
	annotateMessage(&m)
	return m, err
}

func (r *Repo) StatusEvents(ctx context.Context, messageID string) ([]StatusEvent, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, message_id::text, status, occurred_at, raw_ref, created_at
		FROM message_status_events
		WHERE message_id = $1::uuid
		ORDER BY occurred_at ASC, created_at ASC`, messageID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]StatusEvent, 0)
	for rows.Next() {
		var e StatusEvent
		if err := rows.Scan(&e.ID, &e.MessageID, &e.Status, &e.OccurredAt, &e.RawRef, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *Repo) ListMessages(ctx context.Context, tenantID string, f ListFilter) ([]Message, *string, error) {
	limit := f.Limit
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	args := []any{tenantID}
	where := []string{"m.tenant_id = $1::uuid", "m.hidden_at IS NULL"}
	n := 2
	if f.DeviceID != "" {
		where = append(where, fmt.Sprintf("m.device_id = $%d::uuid", n))
		args = append(args, f.DeviceID)
		n++
	}
	if f.ContactID != "" {
		where = append(where, fmt.Sprintf(`m.conversation_id IN (
			SELECT id FROM conversations WHERE tenant_id = $1::uuid AND contact_id = $%d::uuid)`, n))
		args = append(args, f.ContactID)
		n++
	}
	if f.Direction != "" {
		where = append(where, fmt.Sprintf("m.direction = $%d", n))
		args = append(args, f.Direction)
		n++
	}
	if f.Status != "" {
		where = append(where, fmt.Sprintf("m.status = $%d", n))
		args = append(args, f.Status)
		n++
	}
	if f.From != nil {
		where = append(where, fmt.Sprintf("m.created_at >= $%d", n))
		args = append(args, *f.From)
		n++
	}
	if f.To != nil {
		where = append(where, fmt.Sprintf("m.created_at <= $%d", n))
		args = append(args, *f.To)
		n++
	}
	if f.Search != "" {
		where = append(where, fmt.Sprintf(`(
			COALESCE(ct.phone_number, '') ILIKE '%%' || $%d || '%%'
			OR COALESCE(ct.display_name, '') ILIKE '%%' || $%d || '%%'
			OR m.content::text ILIKE '%%' || $%d || '%%'
		)`, n, n, n))
		args = append(args, f.Search)
		n++
	}
	if f.Cursor != "" {
		at, id, err := decodeCursor(f.Cursor)
		if err != nil {
			return nil, nil, invalid("cursor", "Cursor tidak valid.")
		}
		where = append(where, fmt.Sprintf("(m.created_at, m.id) < ($%d, $%d::uuid)", n, n+1))
		args = append(args, at, id)
		n += 2
	}
	args = append(args, limit+1)
	q := `
		SELECT m.id::text, m.tenant_id::text, m.device_id::text, m.conversation_id::text,
			m.direction, m.type, m.content, m.status, m.provider_message_id, m.client_reference, m.source,
			m.failure_code, m.failure_reason, m.created_at, m.sent_at, m.delivered_at, m.read_at,
			ct.phone_number, d.name
		FROM messages m
		JOIN conversations c ON c.id = m.conversation_id AND c.tenant_id = m.tenant_id
		JOIN contacts ct ON ct.id = c.contact_id AND ct.tenant_id = m.tenant_id
		JOIN devices d ON d.id = m.device_id AND d.tenant_id = m.tenant_id
		WHERE ` + strings.Join(where, " AND ") + `
		ORDER BY m.created_at DESC, m.id DESC
		LIMIT $` + fmt.Sprint(n)
	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	out := make([]Message, 0)
	for rows.Next() {
		var m Message
		if err := rows.Scan(
			&m.ID, &m.TenantID, &m.DeviceID, &m.ConversationID, &m.Direction, &m.Type, &m.Content, &m.Status,
			&m.ProviderMessageID, &m.ClientReference, &m.Source, &m.FailureCode, &m.FailureReason,
			&m.CreatedAt, &m.SentAt, &m.DeliveredAt, &m.ReadAt, &m.To, &m.DeviceName,
		); err != nil {
			return nil, nil, err
		}
		annotateMessage(&m)
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	var next *string
	if len(out) > limit {
		out = out[:limit]
		c := encodeCursor(out[len(out)-1].CreatedAt, out[len(out)-1].ID)
		next = &c
	}
	return out, next, nil
}

func (r *Repo) ListMessagesPage(ctx context.Context, tenantID string, f ListFilter) ([]Message, PageMeta, error) {
	page := f.Page
	if page <= 0 {
		page = 1
	}
	perPage := f.PerPage
	if perPage <= 0 || perPage > 100 {
		perPage = 50
	}
	args := []any{tenantID}
	where := []string{"m.tenant_id = $1::uuid", "m.hidden_at IS NULL"}
	n := 2
	if f.DeviceID != "" {
		where = append(where, fmt.Sprintf("m.device_id = $%d::uuid", n))
		args = append(args, f.DeviceID)
		n++
	}
	if f.ContactID != "" {
		where = append(where, fmt.Sprintf(`m.conversation_id IN (
			SELECT id FROM conversations WHERE tenant_id = $1::uuid AND contact_id = $%d::uuid)`, n))
		args = append(args, f.ContactID)
		n++
	}
	if f.Direction != "" {
		where = append(where, fmt.Sprintf("m.direction = $%d", n))
		args = append(args, f.Direction)
		n++
	}
	if f.Status != "" {
		where = append(where, fmt.Sprintf("m.status = $%d", n))
		args = append(args, f.Status)
		n++
	}
	if f.From != nil {
		where = append(where, fmt.Sprintf("m.created_at >= $%d", n))
		args = append(args, *f.From)
		n++
	}
	if f.To != nil {
		where = append(where, fmt.Sprintf("m.created_at <= $%d", n))
		args = append(args, *f.To)
		n++
	}
	if f.Search != "" {
		where = append(where, fmt.Sprintf(`(
			COALESCE(ct.phone_number, '') ILIKE '%%' || $%d || '%%'
			OR COALESCE(ct.display_name, '') ILIKE '%%' || $%d || '%%'
			OR m.content::text ILIKE '%%' || $%d || '%%'
			OR (
				NULLIF(ltrim(regexp_replace($%d, '[^0-9]', '', 'g'), '0'), '') IS NOT NULL
				AND ltrim(regexp_replace(COALESCE(ct.phone_number, ''), '[^0-9]', '', 'g'), '0')
					ILIKE '%%' || ltrim(regexp_replace($%d, '[^0-9]', '', 'g'), '0') || '%%'
			)
		)`, n, n, n, n, n))
		args = append(args, f.Search)
		n++
	}

	countArgs := args
	countQ := `SELECT count(*) FROM messages m
		JOIN conversations c ON c.id = m.conversation_id AND c.tenant_id = m.tenant_id
		JOIN contacts ct ON ct.id = c.contact_id AND ct.tenant_id = m.tenant_id
		JOIN devices d ON d.id = m.device_id AND d.tenant_id = m.tenant_id
		WHERE ` + strings.Join(where, " AND ")
	var total int
	if err := r.pool.QueryRow(ctx, countQ, countArgs...).Scan(&total); err != nil {
		return nil, PageMeta{}, err
	}
	totalPages := 0
	if total > 0 {
		totalPages = (total + perPage - 1) / perPage
	}
	if totalPages > 0 && page > totalPages {
		page = totalPages
	}
	offset := (page - 1) * perPage
	args = append(args, perPage, offset)
	q := `
		SELECT m.id::text, m.tenant_id::text, m.device_id::text, m.conversation_id::text,
			m.direction, m.type, m.content, m.status, m.provider_message_id, m.client_reference, m.source,
			m.failure_code, m.failure_reason, m.created_at, m.sent_at, m.delivered_at, m.read_at,
			ct.phone_number, d.name
		FROM messages m
		JOIN conversations c ON c.id = m.conversation_id AND c.tenant_id = m.tenant_id
		JOIN contacts ct ON ct.id = c.contact_id AND ct.tenant_id = m.tenant_id
		JOIN devices d ON d.id = m.device_id AND d.tenant_id = m.tenant_id
		WHERE ` + strings.Join(where, " AND ") + `
		ORDER BY m.created_at DESC, m.id DESC
		LIMIT $` + fmt.Sprint(n) + ` OFFSET $` + fmt.Sprint(n+1)
	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, PageMeta{}, err
	}
	defer rows.Close()
	out := make([]Message, 0)
	for rows.Next() {
		var m Message
		if err := rows.Scan(
			&m.ID, &m.TenantID, &m.DeviceID, &m.ConversationID, &m.Direction, &m.Type, &m.Content, &m.Status,
			&m.ProviderMessageID, &m.ClientReference, &m.Source, &m.FailureCode, &m.FailureReason,
			&m.CreatedAt, &m.SentAt, &m.DeliveredAt, &m.ReadAt, &m.To, &m.DeviceName,
		); err != nil {
			return nil, PageMeta{}, err
		}
		annotateMessage(&m)
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, PageMeta{}, err
	}
	return out, PageMeta{Page: page, PerPage: perPage, Total: total, TotalPages: totalPages}, nil
}

func (r *Repo) HideMessage(ctx context.Context, tenantID, id string) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE messages SET hidden_at = COALESCE(hidden_at, now())
		WHERE tenant_id = $1::uuid AND id = $2::uuid`, tenantID, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func scanConversations(rows pgx.Rows) ([]Conversation, error) {
	out := make([]Conversation, 0)
	for rows.Next() {
		var c Conversation
		var msgType string
		var content json.RawMessage
		if err := rows.Scan(
			&c.ID, &c.TenantID, &c.DeviceID, &c.ContactID, &c.LastMessageID, &c.LastMessageAt,
			&c.UnreadCount, &c.CreatedAt, &c.UpdatedAt, &c.ContactPhone, &c.ContactName, &c.ContactJID,
			&msgType, &content, &c.DeviceName, &c.DeviceStatus, &c.AvatarURL,
		); err != nil {
			return nil, err
		}
		if msgType != "" {
			p := previewFromContent(content, msgType)
			c.Preview = &p
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *Repo) ListConversations(ctx context.Context, tenantID, deviceID, q string, limit int, cursor string) ([]Conversation, *string, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	args := []any{tenantID}
	where := []string{"c.tenant_id = $1::uuid"}
	n := 2
	if deviceID != "" {
		where = append(where, fmt.Sprintf("c.device_id = $%d::uuid", n))
		args = append(args, deviceID)
		n++
	}
	if q = strings.TrimSpace(q); q != "" {
		where = append(where, fmt.Sprintf(`(
			COALESCE(ct.phone_number, '') ILIKE '%%' || $%d || '%%'
			OR COALESCE(ct.display_name, '') ILIKE '%%' || $%d || '%%'
			OR (
				NULLIF(ltrim(regexp_replace($%d, '[^0-9]', '', 'g'), '0'), '') IS NOT NULL
				AND ltrim(regexp_replace(COALESCE(ct.phone_number, ''), '[^0-9]', '', 'g'), '0')
					ILIKE '%%' || ltrim(regexp_replace($%d, '[^0-9]', '', 'g'), '0') || '%%'
			)
		)`, n, n, n, n))
		args = append(args, q)
		n++
	}
	if cursor != "" {
		at, id, err := decodeCursor(cursor)
		if err != nil {
			return nil, nil, invalid("cursor", "Cursor tidak valid.")
		}
		where = append(where, fmt.Sprintf(`(c.last_message_at, c.id) < ($%d, $%d::uuid)`, n, n+1))
		args = append(args, at, id)
		n += 2
	}
	args = append(args, limit+1)
	sql := `
		SELECT c.id::text, c.tenant_id::text, c.device_id::text, c.contact_id::text,
			c.last_message_id::text, c.last_message_at, c.unread_count, c.created_at, c.updated_at,
			ct.phone_number, ct.display_name, ct.jid,
			COALESCE(m.type, ''), COALESCE(m.content, '{}'::jsonb), d.name, d.status, ca.url
		FROM conversations c
		JOIN contacts ct ON ct.id = c.contact_id AND ct.tenant_id = c.tenant_id
		JOIN devices d ON d.id = c.device_id AND d.tenant_id = c.tenant_id
		LEFT JOIN messages m ON m.id = c.last_message_id
		LEFT JOIN contact_avatars ca ON ca.contact_id = c.contact_id
			AND ca.not_found = false AND ca.url <> '' AND ca.fetched_at > now() - interval '24 hours'
		WHERE ` + strings.Join(where, " AND ") + `
		ORDER BY c.last_message_at DESC NULLS LAST, c.id DESC
		LIMIT $` + fmt.Sprint(n)
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	out, err := scanConversations(rows)
	if err != nil {
		return nil, nil, err
	}
	var next *string
	if len(out) > limit {
		out = out[:limit]
		last := out[len(out)-1]
		at := time.Time{}
		if last.LastMessageAt != nil {
			at = *last.LastMessageAt
		}
		c := encodeCursor(at, last.ID)
		next = &c
	}
	return out, next, nil
}

func (r *Repo) ListConversationsPage(ctx context.Context, tenantID, deviceID, q string, page, perPage int) ([]Conversation, PageMeta, error) {
	if page <= 0 {
		page = 1
	}
	if perPage <= 0 || perPage > 100 {
		perPage = 50
	}
	args := []any{tenantID}
	where := []string{"c.tenant_id = $1::uuid"}
	n := 2
	if deviceID != "" {
		where = append(where, fmt.Sprintf("c.device_id = $%d::uuid", n))
		args = append(args, deviceID)
		n++
	}
	if q = strings.TrimSpace(q); q != "" {
		where = append(where, fmt.Sprintf(`(
			COALESCE(ct.phone_number, '') ILIKE '%%' || $%d || '%%'
			OR COALESCE(ct.display_name, '') ILIKE '%%' || $%d || '%%'
			OR (
				NULLIF(ltrim(regexp_replace($%d, '[^0-9]', '', 'g'), '0'), '') IS NOT NULL
				AND ltrim(regexp_replace(COALESCE(ct.phone_number, ''), '[^0-9]', '', 'g'), '0')
					ILIKE '%%' || ltrim(regexp_replace($%d, '[^0-9]', '', 'g'), '0') || '%%'
			)
		)`, n, n, n, n))
		args = append(args, q)
		n++
	}

	countArgs := args
	countQ := `SELECT count(*) FROM conversations c
		JOIN contacts ct ON ct.id = c.contact_id AND ct.tenant_id = c.tenant_id
		JOIN devices d ON d.id = c.device_id AND d.tenant_id = c.tenant_id
		WHERE ` + strings.Join(where, " AND ")
	var total int
	if err := r.pool.QueryRow(ctx, countQ, countArgs...).Scan(&total); err != nil {
		return nil, PageMeta{}, err
	}
	totalPages := 0
	if total > 0 {
		totalPages = (total + perPage - 1) / perPage
	}
	if totalPages > 0 && page > totalPages {
		page = totalPages
	}
	offset := (page - 1) * perPage
	args = append(args, perPage, offset)
	sql := `
		SELECT c.id::text, c.tenant_id::text, c.device_id::text, c.contact_id::text,
			c.last_message_id::text, c.last_message_at, c.unread_count, c.created_at, c.updated_at,
			ct.phone_number, ct.display_name, ct.jid,
			COALESCE(m.type, ''), COALESCE(m.content, '{}'::jsonb), d.name, d.status, ca.url
		FROM conversations c
		JOIN contacts ct ON ct.id = c.contact_id AND ct.tenant_id = c.tenant_id
		JOIN devices d ON d.id = c.device_id AND d.tenant_id = c.tenant_id
		LEFT JOIN messages m ON m.id = c.last_message_id
		LEFT JOIN contact_avatars ca ON ca.contact_id = c.contact_id
			AND ca.not_found = false AND ca.url <> '' AND ca.fetched_at > now() - interval '24 hours'
		WHERE ` + strings.Join(where, " AND ") + `
		ORDER BY c.last_message_at DESC NULLS LAST, c.id DESC
		LIMIT $` + fmt.Sprint(n) + ` OFFSET $` + fmt.Sprint(n+1)
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, PageMeta{}, err
	}
	defer rows.Close()
	out, err := scanConversations(rows)
	if err != nil {
		return nil, PageMeta{}, err
	}
	return out, PageMeta{Page: page, PerPage: perPage, Total: total, TotalPages: totalPages}, nil
}

func (r *Repo) GetConversation(ctx context.Context, tenantID, id string) (Conversation, error) {
	var c Conversation
	err := r.pool.QueryRow(ctx, `
		SELECT c.id::text, c.tenant_id::text, c.device_id::text, c.contact_id::text,
			c.last_message_id::text, c.last_message_at, c.unread_count, c.created_at, c.updated_at,
			ct.phone_number, ct.display_name, ct.jid, d.name, d.status, ca.url
		FROM conversations c
		JOIN contacts ct ON ct.id = c.contact_id AND ct.tenant_id = c.tenant_id
		JOIN devices d ON d.id = c.device_id AND d.tenant_id = c.tenant_id
		LEFT JOIN contact_avatars ca ON ca.contact_id = c.contact_id
			AND ca.not_found = false AND ca.url <> '' AND ca.fetched_at > now() - interval '24 hours'
		WHERE c.tenant_id = $1::uuid AND c.id = $2::uuid`, tenantID, id,
	).Scan(
		&c.ID, &c.TenantID, &c.DeviceID, &c.ContactID, &c.LastMessageID, &c.LastMessageAt,
		&c.UnreadCount, &c.CreatedAt, &c.UpdatedAt, &c.ContactPhone, &c.ContactName, &c.ContactJID,
		&c.DeviceName, &c.DeviceStatus, &c.AvatarURL,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Conversation{}, ErrNotFound
	}
	return c, err
}

func (r *Repo) ConvMessages(ctx context.Context, tenantID, convID, cursor string, limit int) ([]Message, *string, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	args := []any{tenantID, convID}
	where := `tenant_id = $1::uuid AND conversation_id = $2::uuid`
	n := 3
	if cursor != "" {
		at, id, err := decodeCursor(cursor)
		if err != nil {
			return nil, nil, invalid("cursor", "Cursor tidak valid.")
		}
		where += fmt.Sprintf(` AND (created_at, id) < ($%d, $%d::uuid)`, n, n+1)
		args = append(args, at, id)
		n += 2
	}
	args = append(args, limit+1)
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, tenant_id::text, device_id::text, conversation_id::text,
			direction, type, content, status, provider_message_id, client_reference, source,
			failure_code, failure_reason, created_at, sent_at, delivered_at, read_at
		FROM messages
		WHERE `+where+`
		ORDER BY created_at DESC, id DESC
		LIMIT $`+fmt.Sprint(n), args...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	out := make([]Message, 0)
	for rows.Next() {
		var m Message
		if err := rows.Scan(
			&m.ID, &m.TenantID, &m.DeviceID, &m.ConversationID, &m.Direction, &m.Type, &m.Content, &m.Status,
			&m.ProviderMessageID, &m.ClientReference, &m.Source, &m.FailureCode, &m.FailureReason,
			&m.CreatedAt, &m.SentAt, &m.DeliveredAt, &m.ReadAt,
		); err != nil {
			return nil, nil, err
		}
		annotateMessage(&m)
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	var next *string
	if len(out) > limit {
		out = out[:limit]
		c := encodeCursor(out[len(out)-1].CreatedAt, out[len(out)-1].ID)
		next = &c
	}
	return out, next, nil
}

func (r *Repo) MarkRead(ctx context.Context, tenantID, convID string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var deviceID string
	var contactID string
	var prevUnread int
	var lastID *string
	var lastAt time.Time
	err = tx.QueryRow(ctx, `
		SELECT device_id::text, contact_id::text, unread_count, last_message_id::text,
			COALESCE(last_message_at, now())
		FROM conversations
		WHERE tenant_id = $1::uuid AND id = $2::uuid
		FOR UPDATE`, tenantID, convID).
		Scan(&deviceID, &contactID, &prevUnread, &lastID, &lastAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE conversations SET unread_count = 0, updated_at = now()
		WHERE tenant_id = $1::uuid AND id = $2::uuid`, tenantID, convID); err != nil {
		return err
	}
	if prevUnread > 0 {
		preview := "—"
		if lastID != nil {
			var content json.RawMessage
			var msgType string
			if err := tx.QueryRow(ctx, `
				SELECT content, type FROM messages WHERE id = $1::uuid`, *lastID).
				Scan(&content, &msgType); err == nil {
				preview = previewFromContent(content, msgType)
			}
		}
		if err := publishConversationUpdated(ctx, tx, tenantID, deviceID, convID, 0, preview, lastAt); err != nil {
			return err
		}
	}
	if err := publishPendingReadReceipt(ctx, tx, tenantID, deviceID, convID, contactID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func publishPendingReadReceipt(ctx context.Context, tx pgx.Tx, tenantID, deviceID, convID, contactID string) error {
	rows, err := tx.Query(ctx, `
		SELECT provider_message_id FROM messages
		WHERE tenant_id = $1::uuid AND conversation_id = $2::uuid
			AND direction = 'inbound' AND provider_message_id IS NOT NULL
			AND read_at IS NULL AND hidden_at IS NULL
		ORDER BY created_at ASC
		LIMIT 100`, tenantID, convID)
	if err != nil {
		return err
	}
	defer rows.Close()
	ids := make([]string, 0, 16)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(ids) == 0 {
		return nil
	}
	var chatJID string
	if err := tx.QueryRow(ctx, `SELECT jid FROM contacts WHERE id = $1::uuid`, contactID).Scan(&chatJID); err != nil {
		return err
	}
	return publishMarkReadCommand(ctx, tx, tenantID, deviceID, convID, chatJID, ids, time.Now())
}

func (r *Repo) ContactPhone(ctx context.Context, tenantID, contactID string) (string, error) {
	var phone *string
	err := r.pool.QueryRow(ctx, `
		SELECT phone_number FROM contacts
		WHERE tenant_id = $1::uuid AND id = $2::uuid`, tenantID, contactID).Scan(&phone)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	if phone == nil || *phone == "" {
		return "", invalid("to", "Kontak belum punya nomor telepon.")
	}
	return *phone, nil
}

type idempoRow struct {
	Hash      string
	MessageID *string
	Status    string
	ExpiresAt time.Time
}

func (r *Repo) GetIdempo(ctx context.Context, tenantID, key string) (idempoRow, error) {
	var row idempoRow
	err := r.pool.QueryRow(ctx, `
		SELECT request_hash, message_id::text, status, expires_at
		FROM idempotency_keys
		WHERE tenant_id = $1::uuid AND key = $2`, tenantID, key,
	).Scan(&row.Hash, &row.MessageID, &row.Status, &row.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return idempoRow{}, pgx.ErrNoRows
	}
	return row, err
}

func (r *Repo) PutIdempo(ctx context.Context, tx txish, tenantID, key, hash string, expires time.Time) error {
	tag, err := tx.Exec(ctx, `
		INSERT INTO idempotency_keys (tenant_id, key, request_hash, status, expires_at)
		VALUES ($1::uuid, $2, $3, 'in_progress', $4)
		ON CONFLICT (tenant_id, key) DO UPDATE SET
			request_hash = EXCLUDED.request_hash,
			message_id = NULL,
			status = 'in_progress',
			expires_at = EXCLUDED.expires_at
		WHERE idempotency_keys.expires_at < now()`, tenantID, key, hash, expires)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrIdempotencyBusy
	}
	return nil
}

func (r *Repo) CompleteIdempo(ctx context.Context, tx txish, tenantID, key, messageID string) error {
	_, err := tx.Exec(ctx, `
		UPDATE idempotency_keys
		SET status = 'completed', message_id = $3::uuid
		WHERE tenant_id = $1::uuid AND key = $2`, tenantID, key, messageID)
	return err
}

func encodeCursor(at time.Time, id string) string {
	raw := fmt.Sprintf("%s|%s", at.UTC().Format(time.RFC3339Nano), id)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func decodeCursor(cur string) (time.Time, string, error) {
	b, err := base64.RawURLEncoding.DecodeString(cur)
	if err != nil {
		return time.Time{}, "", err
	}
	parts := strings.SplitN(string(b), "|", 2)
	if len(parts) != 2 {
		return time.Time{}, "", errors.New("bad cursor")
	}
	at, err := time.Parse(time.RFC3339Nano, parts[0])
	if err != nil {
		return time.Time{}, "", err
	}
	return at, parts[1], nil
}

func textContent(text string) json.RawMessage {
	b, _ := json.Marshal(map[string]string{"text": text})
	return b
}

func (r *Repo) MaybeEnqueueAvatarFetch(ctx context.Context, tenantID string, contactIDs []string) error {
	if len(contactIDs) == 0 {
		return nil
	}
	if len(contactIDs) > 5 {
		contactIDs = contactIDs[:5]
	}
	type cmd struct{ contactID, deviceID, tenantID string }
	rows, err := r.pool.Query(ctx, `
		WITH need AS (
			SELECT c.id AS contact_id, c.tenant_id, c.device_id
			FROM contacts c
			WHERE c.tenant_id = $1::uuid AND c.id = ANY($2::uuid[])
			  AND NOT EXISTS (
					SELECT 1 FROM contact_avatars ca
					WHERE ca.contact_id = c.id
					  AND ca.fetched_at IS NOT NULL
					  AND ca.fetched_at > now() - interval '12 hours')
		),
		ins AS (
			INSERT INTO contact_avatars (contact_id, tenant_id, requested_at)
			SELECT contact_id, tenant_id, now() FROM need
			ON CONFLICT (contact_id) DO UPDATE SET requested_at = now()
			WHERE contact_avatars.requested_at < now() - interval '10 minutes'
			RETURNING contact_id
		)
		SELECT n.contact_id::text, n.device_id::text, n.tenant_id::text
		FROM ins JOIN need n ON n.contact_id = ins.contact_id`,
		tenantID, contactIDs)
	if err != nil {
		return err
	}
	defer rows.Close()
	var cmds []cmd
	for rows.Next() {
		var item cmd
		if err := rows.Scan(&item.contactID, &item.deviceID, &item.tenantID); err != nil {
			return err
		}
		cmds = append(cmds, item)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, item := range cmds {
		payload, err := json.Marshal(map[string]string{
			"op":         "fetch_avatar",
			"contact_id": item.contactID,
			"tenant_id":  item.tenantID,
		})
		if err != nil {
			continue
		}
		if _, err := r.pool.Exec(ctx, `
			INSERT INTO device_bus_events (device_id, tenant_id, type, payload)
			VALUES ($1::uuid, $2::uuid, 'command', $3)`, item.deviceID, item.tenantID, string(payload)); err != nil {
			return err
		}
	}
	return nil
}
