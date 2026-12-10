package broadcast

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/auth"
	"notifwa/internal/messaging"
)

type Service struct {
	repo *Repo
	pool *pgxpool.Pool
	msg  *messaging.Service
}

func New(pool *pgxpool.Pool, msg *messaging.Service) *Service {
	return &Service{repo: NewRepo(pool), pool: pool, msg: msg}
}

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

func (s *Service) Create(ctx context.Context, user auth.User, tenant auth.Tenant, in CreateInput) (Broadcast, error) {
	if err := requireVerified(user); err != nil {
		return Broadcast{}, err
	}
	if !validUUID(in.DeviceID) {
		return Broadcast{}, ErrNotFound
	}

	raw := dedupePreserve(in.Recipients)
	if len(raw) == 0 {
		return Broadcast{}, ErrNoRecipients
	}
	if len(raw) > maxRecipients {
		return Broadcast{}, ErrTooManyRecipients
	}

	text := strings.TrimSpace(in.Text)
	hasMedia := strings.TrimSpace(in.MediaPath) != ""
	if !hasMedia && text == "" {
		return Broadcast{}, invalid("text", "Pesan tidak boleh kosong.")
	}
	if len([]rune(text)) > 4096 {
		return Broadcast{}, invalid("text", "Pesan terlalu panjang.")
	}

	status, country, err := s.msg.DeviceCountry(ctx, tenant.ID, in.DeviceID)
	if err != nil {
		return Broadcast{}, ErrNotFound
	}
	if status != "connected" {
		return Broadcast{}, ErrDeviceNotConnected
	}

	name := strings.TrimSpace(in.Name)
	if name == "" {
		name = "Siaran " + time.Now().Format("02 Jan 15:04")
	}

	msgType := "text"
	content := map[string]string{"text": text}
	if hasMedia {
		msgType = mediaTypeFromMIME(in.MediaMIME)
		content["media_path"] = in.MediaPath
		content["media_mime"] = in.MediaMIME
		content["media_name"] = in.MediaName
	}
	contentJSON, _ := json.Marshal(content)

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Broadcast{}, err
	}
	defer tx.Rollback(ctx)

	b, err := s.repo.Insert(ctx, tx, Broadcast{
		TenantID: tenant.ID,
		DeviceID: in.DeviceID,
		Name:     name,
		Type:     msgType,
		Content:  contentJSON,
		Status:   "queued",
	})
	if err != nil {
		return Broadcast{}, err
	}

	queued, sent, failed, skipped := 0, 0, 0, 0
	seenPhone := map[string]struct{}{}
	validPhones := make([]string, 0, len(raw))
	recipients := make([]Recipient, 0, len(raw))
	invalidCode := "INVALID_PHONE"
	invalidReason := "Nomor tidak valid."

	for _, rawPhone := range raw {
		phone, nerr := messaging.NormalizePhone(rawPhone, country)
		if nerr != nil {
			recipients = append(recipients, Recipient{
				BroadcastID:   b.ID,
				TenantID:      tenant.ID,
				PhoneNumber:   strings.TrimSpace(rawPhone),
				Status:        "skipped",
				FailureCode:   &invalidCode,
				FailureReason: &invalidReason,
			})
			skipped++
			continue
		}
		if _, ok := seenPhone[phone]; ok {
			continue
		}
		seenPhone[phone] = struct{}{}
		validPhones = append(validPhones, phone)
	}

	if len(validPhones) > 0 {
		msgs, eerr := s.msg.EnqueueManyInTx(ctx, tx, tenant.ID, country, messaging.SendInput{
			DeviceID:  in.DeviceID,
			Text:      text,
			MediaPath: in.MediaPath,
			MediaMIME: in.MediaMIME,
			MediaName: in.MediaName,
			MsgType:   msgType,
			RequestID: in.RequestID,
		}, validPhones)
		if eerr != nil {
			if errors.Is(eerr, messaging.ErrQueueLimit) {
				return Broadcast{}, ErrQueueLimit
			}
			return Broadcast{}, eerr
		}
		for _, msg := range msgs {
			phone := ""
			if msg.To != nil {
				phone = *msg.To
			}
			mid := msg.ID
			recipients = append(recipients, Recipient{
				BroadcastID: b.ID,
				TenantID:    tenant.ID,
				PhoneNumber: phone,
				MessageID:   &mid,
				Status:      "queued",
			})
			queued++
		}
	}

	if err := s.repo.InsertRecipients(ctx, tx, recipients); err != nil {
		return Broadcast{}, err
	}

	total := queued + skipped
	bStatus := "queued"
	if queued == 0 {
		if skipped > 0 {
			bStatus = "failed"
		} else {
			return Broadcast{}, ErrNoRecipients
		}
	}
	if err := s.repo.UpdateCounts(ctx, tx, b.ID, total, queued, sent, failed, skipped, bStatus); err != nil {
		return Broadcast{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Broadcast{}, err
	}
	out, err := s.repo.Get(ctx, tenant.ID, b.ID)
	if err != nil {
		return Broadcast{}, err
	}
	messaging.PublishBroadcastProgress(ctx, s.pool, messaging.BroadcastProgress{
		ID: out.ID, TenantID: out.TenantID, DeviceID: out.DeviceID, Status: out.Status,
		Total: out.Total, Queued: out.Queued, Sent: out.Sent, Failed: out.Failed, Skipped: out.Skipped,
	})
	return out, nil
}

func mediaTypeFromMIME(mime string) string {
	mime = strings.ToLower(mime)
	switch {
	case strings.HasPrefix(mime, "image/"):
		return "image"
	case strings.HasPrefix(mime, "video/"):
		return "video"
	case strings.HasPrefix(mime, "audio/"):
		return "audio"
	default:
		return "document"
	}
}

func (s *Service) List(ctx context.Context, user auth.User, tenantID string, f ListFilter) ([]Broadcast, ListMeta, error) {
	if err := requireVerified(user); err != nil {
		return nil, ListMeta{}, err
	}
	f.Q = strings.TrimSpace(f.Q)
	if err := validateQuery(f.Q); err != nil {
		return nil, ListMeta{}, err
	}
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PerPage < 1 || f.PerPage > 50 {
		f.PerPage = 10
	}
	total, err := s.repo.Count(ctx, tenantID, f)
	if err != nil {
		return nil, ListMeta{}, err
	}
	items, err := s.repo.List(ctx, tenantID, f)
	if err != nil {
		return nil, ListMeta{}, err
	}
	pages := total / f.PerPage
	if total%f.PerPage != 0 {
		pages++
	}
	if pages == 0 {
		pages = 1
	}
	return items, ListMeta{Page: f.Page, PerPage: f.PerPage, Total: total, TotalPages: pages}, nil
}

func (s *Service) Get(ctx context.Context, user auth.User, tenantID, id string) (Broadcast, error) {
	if err := requireVerified(user); err != nil {
		return Broadcast{}, err
	}
	if !validUUID(id) {
		return Broadcast{}, ErrNotFound
	}
	return s.repo.Get(ctx, tenantID, id)
}

func (s *Service) Recipients(ctx context.Context, user auth.User, tenantID, id string, f RecipientFilter) ([]Recipient, ListMeta, error) {
	if err := requireVerified(user); err != nil {
		return nil, ListMeta{}, err
	}
	if !validUUID(id) {
		return nil, ListMeta{}, ErrNotFound
	}
	if _, err := s.repo.Get(ctx, tenantID, id); err != nil {
		return nil, ListMeta{}, err
	}

	f.Status = strings.TrimSpace(f.Status)
	if err := validateRecipientStatus(f.Status); err != nil {
		return nil, ListMeta{}, err
	}
	f.Q = strings.TrimSpace(f.Q)
	if err := validateQuery(f.Q); err != nil {
		return nil, ListMeta{}, err
	}
	if f.Limit < 1 || f.Limit > 100 {
		f.Limit = 50
	}
	if f.Offset < 0 {
		f.Offset = 0
	}

	total, err := s.repo.CountRecipients(ctx, tenantID, id, f)
	if err != nil {
		return nil, ListMeta{}, err
	}
	items, err := s.repo.ListRecipients(ctx, tenantID, id, f)
	if err != nil {
		return nil, ListMeta{}, err
	}
	pages := total / f.Limit
	if total%f.Limit != 0 {
		pages++
	}
	if pages == 0 {
		pages = 1
	}
	page := f.Offset/f.Limit + 1
	return items, ListMeta{Page: page, PerPage: f.Limit, Total: total, TotalPages: pages}, nil
}

var recipientStatuses = map[string]struct{}{
	"pending": {},
	"queued":  {},
	"sent":    {},
	"failed":  {},
	"skipped": {},
}

func validateRecipientStatus(status string) error {
	if status == "" {
		return nil
	}
	if _, ok := recipientStatuses[status]; !ok {
		return invalid("status", "Status penerima tidak valid.")
	}
	return nil
}

func validateQuery(q string) error {
	if utf8.RuneCountInString(q) > 100 {
		return invalid("q", "Kata kunci maksimal 100 karakter.")
	}
	return nil
}

func (s *Service) Cancel(ctx context.Context, user auth.User, tenantID, id string) (Broadcast, error) {
	if err := requireVerified(user); err != nil {
		return Broadcast{}, err
	}
	if !validUUID(id) {
		return Broadcast{}, ErrNotFound
	}
	b, err := s.repo.Get(ctx, tenantID, id)
	if err != nil {
		return Broadcast{}, err
	}
	if b.Status != "queued" && b.Status != "running" {
		return Broadcast{}, ErrInvalidState
	}
	if _, err := s.repo.CancelOpen(ctx, tenantID, id); err != nil {
		return Broadcast{}, err
	}
	out, err := s.repo.Get(ctx, tenantID, id)
	if err != nil {
		return Broadcast{}, err
	}
	messaging.PublishBroadcastProgress(ctx, s.pool, messaging.BroadcastProgress{
		ID: out.ID, TenantID: out.TenantID, DeviceID: out.DeviceID, Status: out.Status,
		Total: out.Total, Queued: out.Queued, Sent: out.Sent, Failed: out.Failed, Skipped: out.Skipped,
	})
	return out, nil
}
