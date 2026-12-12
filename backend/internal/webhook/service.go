package webhook

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/audit"
	"notifwa/internal/auth"
	"notifwa/internal/limits"
)

const (
	EventTest = "webhook.test"

	StatusActive   = "active"
	StatusPaused   = "paused"
	StatusDisabled = "disabled"
)

func SupportedEvents() []string {
	out := make([]string, len(supportedEvents))
	copy(out, supportedEvents)
	return out
}

var supportedEvents = []string{
	"device.connected",
	"device.disconnected",
	"device.logged_out",
	"message.received",
	"message.sent",
	"message.delivered",
	"message.read",
	"message.failed",
}

var supportedSet = func() map[string]struct{} {
	set := make(map[string]struct{}, len(supportedEvents))
	for _, event := range supportedEvents {
		set[event] = struct{}{}
	}
	return set
}()

type Options struct {
	SecretKey string
	AllowHTTP bool
	Limits    *limits.Service
}

type Service struct {
	repo      *Repo
	pool      *pgxpool.Pool
	log       *slog.Logger
	key       []byte
	allowHTTP bool
	limitsSvc *limits.Service
}

func New(pool *pgxpool.Pool, log *slog.Logger, opts Options) (*Service, error) {
	key, err := decodeKey(opts.SecretKey)
	if err != nil {
		return nil, err
	}
	if log == nil {
		log = slog.Default()
	}
	limitsSvc := opts.Limits
	if limitsSvc == nil {
		limitsSvc = limits.New(pool, log)
	}
	return &Service{
		repo:      NewRepo(pool),
		pool:      pool,
		log:       log,
		key:       key,
		allowHTTP: opts.AllowHTTP,
		limitsSvc: limitsSvc,
	}, nil
}

func (s *Service) SetLimits(svc *limits.Service) {
	if svc != nil {
		s.limitsSvc = svc
	}
}

func (s *Service) limitReached(tenantID string, ctx context.Context) error {
	limit := s.limitsSvc.Effective(ctx, tenantID).WebhookEndpointLimit
	return limits.NewLimitReachedError("webhook", limit,
		fmt.Sprintf("Batas endpoint webhook aktif tercapai (maksimal %d). Hapus atau nonaktifkan endpoint lama untuk menambah yang baru.", limit))
}

func requireVerified(user auth.User) error {
	if user.EmailVerifiedAt == nil {
		return ErrEmailNotVerified
	}
	return nil
}

func (s *Service) List(ctx context.Context, tenantID string, f ListFilter) ([]Endpoint, ListMeta, error) {
	f.Q = strings.TrimSpace(f.Q)
	if utf8.RuneCountInString(f.Q) > 200 {
		return nil, ListMeta{}, invalid("q", "Kata kunci maksimal 200 karakter.")
	}
	if f.Status != "" && !validStatus(f.Status) {
		return nil, ListMeta{}, invalid("status", "Status endpoint tidak valid.")
	}
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PerPage < 1 || f.PerPage > 100 {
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

func (s *Service) Get(ctx context.Context, tenantID, id string) (Endpoint, error) {
	if !validUUID(id) {
		return Endpoint{}, ErrNotFound
	}
	e, err := s.repo.Get(ctx, tenantID, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Endpoint{}, ErrNotFound
	}
	return e, err
}

func (s *Service) Create(ctx context.Context, user auth.User, tenantID string, in EndpointInput, meta Meta) (CreateResult, error) {
	if err := requireVerified(user); err != nil {
		return CreateResult{}, err
	}
	url, events, err := s.validateInput(in, nil)
	if err != nil {
		return CreateResult{}, err
	}
	secret, err := generateSecret()
	if err != nil {
		return CreateResult{}, err
	}
	encrypted, err := encryptSecret(s.key, []byte(secret))
	if err != nil {
		return CreateResult{}, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return CreateResult{}, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('webhook_limit:' || $1))`, tenantID); err != nil {
		return CreateResult{}, err
	}
	limit := s.limitsSvc.Effective(ctx, tenantID).WebhookEndpointLimit
	active, err := s.repo.CountActive(ctx, tx, tenantID)
	if err != nil {
		return CreateResult{}, err
	}
	if int64(active) >= limit {
		return CreateResult{}, s.limitReached(tenantID, ctx)
	}
	created, err := s.repo.CreateTx(ctx, tx, Endpoint{
		TenantID: tenantID,
		URL:      url,
		Events:   events,
		Status:   StatusActive,
	}, encrypted)
	if err != nil {
		return CreateResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return CreateResult{}, err
	}
	audit.BestEffort(ctx, s.log, s.pool, audit.Entry{
		TenantID:     tenantID,
		ActorType:    "user",
		ActorID:      user.ID,
		Action:       "webhook.create",
		ResourceType: "webhook_endpoint",
		ResourceID:   created.ID,
		IP:           meta.IP,
		RequestID:    meta.RequestID,
		Reason:       created.URL,
	})
	return CreateResult{Endpoint: created, Secret: secret}, nil
}

func (s *Service) Update(ctx context.Context, user auth.User, tenantID, id string, in EndpointInput, meta Meta) (Endpoint, error) {
	if err := requireVerified(user); err != nil {
		return Endpoint{}, err
	}
	if !validUUID(id) {
		return Endpoint{}, ErrNotFound
	}
	current, err := s.Get(ctx, tenantID, id)
	if err != nil {
		return Endpoint{}, err
	}
	url, events, err := s.validateInput(in, &current)
	if err != nil {
		return Endpoint{}, err
	}
	status := strings.TrimSpace(in.Status)
	if status == "" {
		status = current.Status
	}
	if !validStatus(status) {
		return Endpoint{}, invalid("status", "Status endpoint tidak valid.")
	}
	var updated Endpoint
	if status == StatusActive && current.Status != StatusActive {
		tx, err := s.pool.Begin(ctx)
		if err != nil {
			return Endpoint{}, err
		}
		defer tx.Rollback(ctx)
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('webhook_limit:' || $1))`, tenantID); err != nil {
			return Endpoint{}, err
		}
		limit := s.limitsSvc.Effective(ctx, tenantID).WebhookEndpointLimit
		active, err := s.repo.CountActive(ctx, tx, tenantID)
		if err != nil {
			return Endpoint{}, err
		}
		if int64(active) >= limit {
			return Endpoint{}, s.limitReached(tenantID, ctx)
		}
		updated, err = s.repo.UpdateTx(ctx, tx, tenantID, id, url, events, status)
		if errors.Is(err, pgx.ErrNoRows) {
			return Endpoint{}, ErrNotFound
		}
		if err != nil {
			return Endpoint{}, err
		}
		if err := tx.Commit(ctx); err != nil {
			return Endpoint{}, err
		}
	} else {
		var err error
		updated, err = s.repo.Update(ctx, tenantID, id, url, events, status)
		if errors.Is(err, pgx.ErrNoRows) {
			return Endpoint{}, ErrNotFound
		}
		if err != nil {
			return Endpoint{}, err
		}
	}
	audit.BestEffort(ctx, s.log, s.pool, audit.Entry{
		TenantID:     tenantID,
		ActorType:    "user",
		ActorID:      user.ID,
		Action:       "webhook.update",
		ResourceType: "webhook_endpoint",
		ResourceID:   updated.ID,
		IP:           meta.IP,
		RequestID:    meta.RequestID,
		Reason:       updated.URL,
	})
	return updated, nil
}

func (s *Service) Delete(ctx context.Context, user auth.User, tenantID, id string, meta Meta) error {
	if err := requireVerified(user); err != nil {
		return err
	}
	if !validUUID(id) {
		return ErrNotFound
	}
	if err := s.repo.Delete(ctx, tenantID, id); errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	} else if err != nil {
		return err
	}
	audit.BestEffort(ctx, s.log, s.pool, audit.Entry{
		TenantID:     tenantID,
		ActorType:    "user",
		ActorID:      user.ID,
		Action:       "webhook.delete",
		ResourceType: "webhook_endpoint",
		ResourceID:   id,
		IP:           meta.IP,
		RequestID:    meta.RequestID,
	})
	return nil
}

func (s *Service) Rotate(ctx context.Context, user auth.User, tenantID, id string, meta Meta) (RotateResult, error) {
	if err := requireVerified(user); err != nil {
		return RotateResult{}, err
	}
	if !validUUID(id) {
		return RotateResult{}, ErrNotFound
	}
	secret, err := generateSecret()
	if err != nil {
		return RotateResult{}, err
	}
	encrypted, err := encryptSecret(s.key, []byte(secret))
	if err != nil {
		return RotateResult{}, err
	}
	rotated, err := s.repo.Rotate(ctx, tenantID, id, encrypted)
	if errors.Is(err, pgx.ErrNoRows) {
		return RotateResult{}, ErrNotFound
	}
	if err != nil {
		return RotateResult{}, err
	}
	audit.BestEffort(ctx, s.log, s.pool, audit.Entry{
		TenantID:     tenantID,
		ActorType:    "user",
		ActorID:      user.ID,
		Action:       "webhook.rotate_secret",
		ResourceType: "webhook_endpoint",
		ResourceID:   rotated.ID,
		IP:           meta.IP,
		RequestID:    meta.RequestID,
		Reason:       rotated.URL,
	})
	return RotateResult{Secret: secret}, nil
}

func (s *Service) Test(ctx context.Context, user auth.User, tenantID, id string, meta Meta) (TestResult, error) {
	if err := requireVerified(user); err != nil {
		return TestResult{}, err
	}
	endpoint, err := s.Get(ctx, tenantID, id)
	if err != nil {
		return TestResult{}, err
	}
	if endpoint.Status != StatusActive {
		return TestResult{}, invalid("status", "Aktifkan endpoint terlebih dahulu untuk mengirim test.")
	}
	eventID, err := newID()
	if err != nil {
		return TestResult{}, err
	}
	now := time.Now().UTC()
	payload, err := json.Marshal(eventPayload{
		ID:         eventID,
		Type:       EventTest,
		OccurredAt: now,
		Data: map[string]any{
			"endpoint_id": endpoint.ID,
			"message":     "Ini adalah event test dari notify.",
		},
	})
	if err != nil {
		return TestResult{}, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return TestResult{}, err
	}
	defer tx.Rollback(ctx)
	if err := s.repo.InsertEvent(ctx, tx, Event{
		ID: eventID, TenantID: tenantID, Type: EventTest, Payload: payload, OccurredAt: now,
	}); err != nil {
		return TestResult{}, err
	}
	deliveryID, err := s.repo.InsertDelivery(ctx, tx, tenantID, endpoint.ID, eventID, now)
	if err != nil {
		return TestResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return TestResult{}, err
	}
	audit.BestEffort(ctx, s.log, s.pool, audit.Entry{
		TenantID:     tenantID,
		ActorType:    "user",
		ActorID:      user.ID,
		Action:       "webhook.test",
		ResourceType: "webhook_endpoint",
		ResourceID:   endpoint.ID,
		IP:           meta.IP,
		RequestID:    meta.RequestID,
	})
	return TestResult{EventID: eventID, DeliveryID: deliveryID}, nil
}

func (s *Service) Deliveries(ctx context.Context, tenantID, endpointID string, f DeliveryFilter) ([]Delivery, ListMeta, error) {
	if !validUUID(endpointID) {
		return nil, ListMeta{}, ErrNotFound
	}
	if _, err := s.Get(ctx, tenantID, endpointID); err != nil {
		return nil, ListMeta{}, err
	}
	f.Status = strings.TrimSpace(f.Status)
	if f.Status != "" && f.Status != "pending" && f.Status != "success" && f.Status != "failed" && f.Status != "exhausted" {
		return nil, ListMeta{}, invalid("status", "Status delivery tidak valid.")
	}
	f.EventType = strings.TrimSpace(f.EventType)
	if f.EventType != "" && f.EventType != EventTest && !isSupportedEvent(f.EventType) {
		return nil, ListMeta{}, invalid("event_type", "Tipe event tidak valid.")
	}
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PerPage < 1 || f.PerPage > 100 {
		f.PerPage = 10
	}
	total, err := s.repo.CountDeliveries(ctx, tenantID, endpointID, f)
	if err != nil {
		return nil, ListMeta{}, err
	}
	items, err := s.repo.ListDeliveries(ctx, tenantID, endpointID, f)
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

func (s *Service) Redeliver(ctx context.Context, user auth.User, tenantID, id string, meta Meta) (Delivery, error) {
	if err := requireVerified(user); err != nil {
		return Delivery{}, err
	}
	if !validUUID(id) {
		return Delivery{}, ErrNotFound
	}
	original, err := s.repo.GetDelivery(ctx, tenantID, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Delivery{}, ErrNotFound
	}
	if err != nil {
		return Delivery{}, err
	}
	if original.Status == "pending" {
		return Delivery{}, invalid("status", "Delivery ini masih menunggu proses.")
	}
	now := time.Now().UTC()

	endpoint, err := s.Get(ctx, tenantID, original.EndpointID)
	if err != nil {
		return Delivery{}, err
	}
	newDeliveryID, err := s.repo.InsertDelivery(ctx, s.pool, tenantID, original.EndpointID, original.EventID, now)
	if err != nil {
		return Delivery{}, err
	}
	created, err := s.repo.GetDelivery(ctx, tenantID, newDeliveryID)
	if err != nil {
		return Delivery{}, err
	}
	audit.BestEffort(ctx, s.log, s.pool, audit.Entry{
		TenantID:     tenantID,
		ActorType:    "user",
		ActorID:      user.ID,
		Action:       "webhook.redeliver",
		ResourceType: "webhook_delivery",
		ResourceID:   created.ID,
		IP:           meta.IP,
		RequestID:    meta.RequestID,
		Reason:       endpoint.URL,
	})
	return created, nil
}

func (s *Service) Emit(ctx context.Context, tx pgx.Tx, tenantID, eventType string, data any) error {
	return s.emit(ctx, tx, tenantID, eventType, data)
}

func (s *Service) EmitBestEffort(ctx context.Context, tenantID, eventType string, data any) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		s.log.Warn("webhook event transaction failed", "type", eventType, "tenant_id", tenantID, "error", err)
		return
	}
	defer tx.Rollback(ctx)
	if err := s.emit(ctx, tx, tenantID, eventType, data); err != nil {
		s.log.Warn("webhook event emit failed", "type", eventType, "tenant_id", tenantID, "error", err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		s.log.Warn("webhook event commit failed", "type", eventType, "tenant_id", tenantID, "error", err)
	}
}

func (s *Service) emit(ctx context.Context, q DBTX, tenantID, eventType string, data any) error {
	endpoints, err := s.repo.ActiveEndpointsForEvent(ctx, q, tenantID, eventType)
	if err != nil {
		return err
	}
	if len(endpoints) == 0 {
		return nil
	}
	eventID, err := newID()
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	payload, err := json.Marshal(eventPayload{ID: eventID, Type: eventType, OccurredAt: now, Data: data})
	if err != nil {
		return err
	}
	if err := s.repo.InsertEvent(ctx, q, Event{
		ID: eventID, TenantID: tenantID, Type: eventType, Payload: payload, OccurredAt: now,
	}); err != nil {
		return err
	}
	for _, endpointID := range endpoints {
		if _, err := s.repo.InsertDelivery(ctx, q, tenantID, endpointID, eventID, now); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) validateInput(in EndpointInput, current *Endpoint) (string, []string, error) {
	rawURL := strings.TrimSpace(in.URL)
	if rawURL == "" && current != nil {
		rawURL = current.URL
	}
	url, err := validateURL(rawURL, s.allowHTTP)
	if err != nil {
		return "", nil, err
	}
	events := in.Events
	if events == nil && current != nil {
		events = current.Events
	}
	events, err = normalizeEvents(events)
	if err != nil {
		return "", nil, err
	}
	return url, events, nil
}

func normalizeEvents(events []string) ([]string, error) {
	if len(events) == 0 {
		return nil, invalid("events", "Pilih minimal satu event.")
	}
	seen := make(map[string]struct{}, len(events))
	out := make([]string, 0, len(events))
	for _, event := range events {
		event = strings.TrimSpace(event)
		if !isSupportedEvent(event) {
			return nil, invalid("events", "Tipe event tidak didukung.")
		}
		if _, ok := seen[event]; ok {
			continue
		}
		seen[event] = struct{}{}
		out = append(out, event)
	}
	sort.Slice(out, func(i, j int) bool {
		return eventOrder(out[i]) < eventOrder(out[j])
	})
	return out, nil
}

func eventOrder(event string) int {
	for i, candidate := range supportedEvents {
		if candidate == event {
			return i
		}
	}
	return len(supportedEvents)
}

func isSupportedEvent(event string) bool {
	_, ok := supportedSet[event]
	return ok
}

func validStatus(status string) bool {
	return status == StatusActive || status == StatusPaused || status == StatusDisabled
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
