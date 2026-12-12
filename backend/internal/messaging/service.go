package messaging

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/auth"
	"notifwa/internal/platform/metrics"
)

const (
	maxTextLen        = 4096
	defaultQueueLimit = 1000
	idempoTTL         = 24 * time.Hour
)

type Service struct {
	repo  *Repo
	store *Store
	pool  *pgxpool.Pool
	log   *slog.Logger

	queueLimit int
	paceMin    time.Duration
	paceJitter time.Duration
}

func New(pool *pgxpool.Pool, log *slog.Logger) *Service {
	return &Service{
		repo: NewRepo(pool), store: NewStore(pool), pool: pool, log: log,
		queueLimit: defaultQueueLimit, paceMin: 4 * time.Second, paceJitter: 4 * time.Second,
	}
}

func (s *Service) SetQueueLimit(n int) {
	if n > 0 {
		s.queueLimit = n
	}
}

func (s *Service) SetSendPace(min, jitter time.Duration) {
	if min >= 0 {
		s.paceMin = min
	}
	if jitter >= 0 {
		s.paceJitter = jitter
	}
}

func (s *Service) effectiveQueueLimit() int {
	if s.queueLimit > 0 {
		return s.queueLimit
	}
	return defaultQueueLimit
}

func (s *Service) Store() *Store { return s.store }

func requireVerified(user auth.User) error {
	if user.EmailVerifiedAt == nil {
		return ErrEmailNotVerified
	}
	return nil
}

func validUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, c := range s {
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		default:
			if (c < '0' || c > '9') && (c < 'a' || c > 'f') && (c < 'A' || c > 'F') {
				return false
			}
		}
	}
	return true
}

func (s *Service) Send(ctx context.Context, user auth.User, tenant auth.Tenant, in SendInput) (Message, error) {
	if err := requireVerified(user); err != nil {
		return Message{}, err
	}
	if !validUUID(in.DeviceID) {
		return Message{}, ErrNotFound
	}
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

	status, country, err := s.store.DeviceMeta(ctx, tenant.ID, in.DeviceID)
	if err != nil {
		return Message{}, err
	}
	if status != "connected" {
		return Message{}, ErrDeviceNotConnected
	}

	phone, err := normalizePhone(in.To, country)
	if err != nil {
		return Message{}, err
	}

	key := strings.TrimSpace(in.IdempotencyKey)
	hash := requestHash(in.DeviceID, phone, text, in.ClientReference, in.MediaPath)
	if key != "" {
		row, err := s.repo.GetIdempo(ctx, tenant.ID, key)
		if err == nil {
			if time.Now().After(row.ExpiresAt) {

			} else if row.Hash != hash {
				return Message{}, ErrIdempotencyReuse
			} else if row.Status == "in_progress" {
				return Message{}, ErrIdempotencyBusy
			} else if row.MessageID != nil {
				return s.repo.GetMessage(ctx, tenant.ID, *row.MessageID)
			}
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return Message{}, err
		}
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Message{}, err
	}
	defer tx.Rollback(ctx)

	depth, err := s.store.QueueDepth(ctx, tx, tenant.ID)
	if err != nil {
		return Message{}, err
	}
	if depth >= s.effectiveQueueLimit() {
		return Message{}, ErrQueueLimit
	}

	if key != "" {
		if err := s.repo.PutIdempo(ctx, tx, tenant.ID, key, hash, time.Now().UTC().Add(idempoTTL)); err != nil {
			if isUnique(err, "") {
				return Message{}, ErrIdempotencyBusy
			}
			return Message{}, err
		}
	}

	jid := phoneJID(phone)
	phoneCopy := phone
	contact, err := s.store.UpsertContact(ctx, tx, tenant.ID, in.DeviceID, jid, &phoneCopy, nil, nil)
	if err != nil {
		return Message{}, err
	}
	conv, err := s.store.UpsertConversation(ctx, tx, tenant.ID, in.DeviceID, contact.ID)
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
		TenantID:        tenant.ID,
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
	if err := s.store.BumpUsage(ctx, tx, tenant.ID, "outbound"); err != nil {
		return Message{}, err
	}
	now := msg.CreatedAt
	if err := s.store.AppendStatus(ctx, tx, msg.ID, "queued", now, nil); err != nil {
		return Message{}, err
	}
	if err := s.store.TouchConversation(ctx, tx, conv.ID, msg.ID, now, 0); err != nil {
		return Message{}, err
	}
	jobPayload := sendJobPayload(msg.ID, phone, text, msgType, in)
	if _, err := s.store.InsertJob(ctx, tx, tenant.ID, "send_message", jobPayload); err != nil {
		return Message{}, err
	}
	if key != "" {
		if err := s.repo.CompleteIdempo(ctx, tx, tenant.ID, key, msg.ID); err != nil {
			return Message{}, err
		}
	}
	msg.To = &phone
	if err := publishMessageCreated(ctx, tx, msg); err != nil {
		return Message{}, err
	}
	if err := publishConversationUpdated(ctx, tx, tenant.ID, in.DeviceID, conv.ID, conv.UnreadCount, previewFromContent(msg.Content, msg.Type), msg.CreatedAt); err != nil {
		return Message{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Message{}, err
	}
	metrics.Inc("notify_messages_enqueued_total", map[string]string{"type": msgType})
	return msg, nil
}

func (s *Service) List(ctx context.Context, user auth.User, tenantID string, f ListFilter) ([]Message, CursorMeta, error) {
	if err := requireVerified(user); err != nil {
		return nil, CursorMeta{}, err
	}
	msgs, next, err := s.repo.ListMessages(ctx, tenantID, f)
	if err != nil {
		return nil, CursorMeta{}, err
	}
	limit := f.Limit
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	return msgs, CursorMeta{NextCursor: next, Limit: limit}, nil
}

func (s *Service) ListPage(ctx context.Context, user auth.User, tenantID string, f ListFilter) ([]Message, PageMeta, error) {
	if err := requireVerified(user); err != nil {
		return nil, PageMeta{}, err
	}
	return s.repo.ListMessagesPage(ctx, tenantID, f)
}

func (s *Service) Get(ctx context.Context, user auth.User, tenantID, id string) (Message, []StatusEvent, error) {
	if err := requireVerified(user); err != nil {
		return Message{}, nil, err
	}
	if !validUUID(id) {
		return Message{}, nil, ErrNotFound
	}
	msg, err := s.repo.GetMessage(ctx, tenantID, id)
	if err != nil {
		return Message{}, nil, err
	}
	events, err := s.repo.StatusEvents(ctx, msg.ID)
	return msg, events, err
}

func (s *Service) Media(ctx context.Context, tenantID, id string) (MediaFile, error) {
	if !validUUID(id) {
		return MediaFile{}, ErrNotFound
	}
	msg, err := s.repo.GetMessage(ctx, tenantID, id)
	if err != nil {
		return MediaFile{}, err
	}
	var body struct {
		MediaPath string `json:"media_path"`
		MediaMIME string `json:"media_mime"`
		MediaName string `json:"media_name"`
	}
	_ = json.Unmarshal(msg.Content, &body)
	if strings.TrimSpace(body.MediaPath) == "" {
		return MediaFile{}, ErrNotFound
	}
	return MediaFile{Path: body.MediaPath, MIME: body.MediaMIME, Name: body.MediaName}, nil
}

func (s *Service) Resend(ctx context.Context, user auth.User, tenant auth.Tenant, id, requestID string) (Message, error) {
	if err := requireVerified(user); err != nil {
		return Message{}, err
	}
	if !validUUID(id) {
		return Message{}, ErrNotFound
	}
	msg, err := s.repo.GetMessage(ctx, tenant.ID, id)
	if err != nil {
		return Message{}, err
	}
	if msg.Status != "failed" || msg.Direction != "outbound" {
		return Message{}, ErrInvalidState
	}
	var body struct {
		Text      string `json:"text"`
		MediaPath string `json:"media_path"`
		MediaMIME string `json:"media_mime"`
		MediaName string `json:"media_name"`
	}
	_ = json.Unmarshal(msg.Content, &body)
	return s.Send(ctx, user, tenant, SendInput{
		DeviceID:  msg.DeviceID,
		To:        mustContactPhone(ctx, s, tenant.ID, msg),
		Text:      body.Text,
		MsgType:   msg.Type,
		MediaPath: body.MediaPath,
		MediaMIME: body.MediaMIME,
		MediaName: body.MediaName,
		RequestID: requestID,
	})
}

func (s *Service) Hide(ctx context.Context, user auth.User, tenantID, id string) error {
	if err := requireVerified(user); err != nil {
		return err
	}
	if !validUUID(id) {
		return ErrNotFound
	}
	return s.repo.HideMessage(ctx, tenantID, id)
}

func validateReply(in ReplyInput) error {
	if strings.TrimSpace(in.Text) == "" && strings.TrimSpace(in.MediaPath) == "" {
		return invalid("text", "Pesan tidak boleh kosong.")
	}
	return nil
}

func mustContactPhone(ctx context.Context, s *Service, tenantID string, msg Message) string {
	var phone string
	_ = s.pool.QueryRow(ctx, `
		SELECT COALESCE(ct.phone_number, '')
		FROM conversations c
		JOIN contacts ct ON ct.id = c.contact_id
		WHERE c.id = $1::uuid AND c.tenant_id = $2::uuid`, msg.ConversationID, tenantID).Scan(&phone)
	return phone
}

func (s *Service) ListConversations(ctx context.Context, user auth.User, tenantID, deviceID, q, cursor string, limit int) ([]Conversation, CursorMeta, error) {
	if err := requireVerified(user); err != nil {
		return nil, CursorMeta{}, err
	}
	items, next, err := s.repo.ListConversations(ctx, tenantID, deviceID, q, limit, cursor)
	if err != nil {
		return nil, CursorMeta{}, err
	}
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	missing := make([]string, 0, len(items))
	for _, item := range items {
		if item.AvatarURL == nil {
			missing = append(missing, item.ContactID)
		}
	}

	_ = s.repo.MaybeEnqueueAvatarFetch(ctx, tenantID, missing)
	return items, CursorMeta{NextCursor: next, Limit: limit}, nil
}

func (s *Service) ListConversationsPage(ctx context.Context, user auth.User, tenantID, deviceID, q string, page, perPage int) ([]Conversation, PageMeta, error) {
	if err := requireVerified(user); err != nil {
		return nil, PageMeta{}, err
	}
	return s.repo.ListConversationsPage(ctx, tenantID, deviceID, q, page, perPage)
}

func (s *Service) ConvMessages(ctx context.Context, user auth.User, tenantID, convID, cursor string, limit int) ([]Message, CursorMeta, error) {
	if err := requireVerified(user); err != nil {
		return nil, CursorMeta{}, err
	}
	if !validUUID(convID) {
		return nil, CursorMeta{}, ErrNotFound
	}
	if _, err := s.repo.GetConversation(ctx, tenantID, convID); err != nil {
		return nil, CursorMeta{}, err
	}
	msgs, next, err := s.repo.ConvMessages(ctx, tenantID, convID, cursor, limit)
	if err != nil {
		return nil, CursorMeta{}, err
	}
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	return msgs, CursorMeta{NextCursor: next, Limit: limit}, nil
}

func (s *Service) Reply(ctx context.Context, user auth.User, tenant auth.Tenant, convID string, in ReplyInput) (Message, error) {
	if err := requireVerified(user); err != nil {
		return Message{}, err
	}
	if !validUUID(convID) {
		return Message{}, ErrNotFound
	}
	if err := validateReply(in); err != nil {
		return Message{}, err
	}
	conv, err := s.repo.GetConversation(ctx, tenant.ID, convID)
	if err != nil {
		return Message{}, err
	}
	phone, err := s.repo.ContactPhone(ctx, tenant.ID, conv.ContactID)
	if err != nil {
		return Message{}, err
	}
	return s.Send(ctx, user, tenant, SendInput{
		DeviceID:  conv.DeviceID,
		To:        phone,
		Text:      in.Text,
		MsgType:   in.MsgType,
		MediaPath: in.MediaPath,
		MediaMIME: in.MediaMIME,
		MediaName: in.MediaName,
		RequestID: in.RequestID,
	})
}

func (s *Service) MarkRead(ctx context.Context, user auth.User, tenantID, convID string) error {
	if err := requireVerified(user); err != nil {
		return err
	}
	if !validUUID(convID) {
		return ErrNotFound
	}
	return s.repo.MarkRead(ctx, tenantID, convID)
}

func requestHash(deviceID, to, text, ref, media string) string {
	sum := sha256.Sum256([]byte(deviceID + "|" + to + "|" + text + "|" + ref + "|" + media))
	return hex.EncodeToString(sum[:])
}
