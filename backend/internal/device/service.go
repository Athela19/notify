package device

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/auth"
	"notifwa/internal/limits"
	"notifwa/internal/platform/realtime"
)

type Service struct {
	repo      *Repo
	pool      *pgxpool.Pool
	log       *slog.Logger
	limitsSvc *limits.Service
}

func New(pool *pgxpool.Pool, log *slog.Logger) *Service {
	if log == nil {
		log = slog.Default()
	}
	return &Service{repo: NewRepo(pool), pool: pool, log: log, limitsSvc: limits.New(pool, log)}
}

func (s *Service) SetLimits(svc *limits.Service) {
	if svc != nil {
		s.limitsSvc = svc
	}
}

func (s *Service) List(ctx context.Context, user auth.User, tenantID string, f ListFilter) (ListResult, error) {
	if err := requireVerified(user); err != nil {
		return ListResult{}, err
	}
	f = normalizeListFilter(f)
	total, err := s.repo.Count(ctx, tenantID, f)
	if err != nil {
		return ListResult{}, err
	}
	totalPages := 0
	if total > 0 {
		totalPages = (total + f.PerPage - 1) / f.PerPage
	}
	if totalPages > 0 && f.Page > totalPages {
		f.Page = totalPages
	}
	devices, err := s.repo.List(ctx, tenantID, f)
	if err != nil {
		return ListResult{}, err
	}
	return ListResult{
		Devices: devices,
		Meta: ListMeta{
			Page:       f.Page,
			PerPage:    f.PerPage,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func (s *Service) Get(ctx context.Context, user auth.User, tenantID, id string) (Device, error) {
	if err := requireVerified(user); err != nil {
		return Device{}, err
	}
	if !validUUID(id) {
		return Device{}, ErrNotFound
	}
	d, err := s.repo.Find(ctx, tenantID, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Device{}, ErrNotFound
	}
	return d, err
}

func (s *Service) Create(ctx context.Context, user auth.User, tenant auth.Tenant, in CreateInput, meta Meta) (Device, error) {
	if err := requireVerified(user); err != nil {
		return Device{}, err
	}

	name, err := normalizeName(in.Name)
	if err != nil {
		return Device{}, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Device{}, err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('device_limit:' || $1))`, tenant.ID); err != nil {
		return Device{}, err
	}
	limit := s.limitsSvc.Effective(ctx, tenant.ID).DeviceLimit
	active, err := s.repo.CountActive(ctx, tx, tenant.ID)
	if err != nil {
		return Device{}, err
	}
	if int64(active) >= limit {
		return Device{}, limits.NewLimitReachedError("device", limit,
			fmt.Sprintf("Batas device tercapai (maksimal %d). Hapus device lama untuk menambah device baru.", limit))
	}

	d, err := s.repo.Create(ctx, tx, tenant.ID, name)
	if err != nil {
		if isUniqueViolation(err, "devices_tenant_name_uq") {
			return Device{}, invalid("name", "Nama device sudah dipakai.")
		}
		return Device{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return Device{}, err
	}

	s.audit(ctx, tenant.ID, user.ID, "device.create", d.ID, meta)
	return d, nil
}

func (s *Service) Connect(ctx context.Context, user auth.User, tenant auth.Tenant, id string, meta Meta) (Device, error) {
	if err := requireVerified(user); err != nil {
		return Device{}, err
	}
	if !validUUID(id) {
		return Device{}, ErrNotFound
	}

	d, err := s.repo.Find(ctx, tenant.ID, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Device{}, ErrNotFound
	}
	if err != nil {
		return Device{}, err
	}

	idempotent, err := connectAction(d.Status)
	if err != nil {
		return Device{}, err
	}
	if idempotent {
		return d, nil
	}

	updated, err := s.repo.MarkConnecting(ctx, tenant.ID, id)
	if errors.Is(err, pgx.ErrNoRows) {
		d, err = s.repo.Find(ctx, tenant.ID, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return Device{}, ErrNotFound
		}
		if err != nil {
			return Device{}, err
		}
		switch d.Status {
		case "connecting", "qr_pending":
			return d, nil
		case "connected":
			return Device{}, ErrAlreadyConnected
		default:
			return Device{}, ErrInvalidState
		}
	}
	if err != nil {
		return Device{}, err
	}

	s.audit(ctx, tenant.ID, user.ID, "device.connect", updated.ID, meta)
	return updated, nil
}

func (s *Service) Disconnect(ctx context.Context, user auth.User, tenant auth.Tenant, id string, meta Meta) (Device, error) {
	if err := requireVerified(user); err != nil {
		return Device{}, err
	}
	if !validUUID(id) {
		return Device{}, ErrNotFound
	}
	d, err := s.repo.Find(ctx, tenant.ID, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Device{}, ErrNotFound
	}
	if err != nil {
		return Device{}, err
	}
	if d.Status == "disconnected" {
		return d, nil
	}
	if d.Status != "connected" {
		return Device{}, ErrInvalidState
	}
	updated, err := s.repo.MarkDisconnected(ctx, tenant.ID, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Device{}, ErrInvalidState
	}
	if err != nil {
		return Device{}, err
	}
	s.audit(ctx, tenant.ID, user.ID, "device.disconnect", updated.ID, meta)
	s.signal(ctx, updated.ID, "disconnect")
	return updated, nil
}

func (s *Service) Logout(ctx context.Context, user auth.User, tenant auth.Tenant, id string, meta Meta) (Device, error) {
	if err := requireVerified(user); err != nil {
		return Device{}, err
	}
	if !validUUID(id) {
		return Device{}, ErrNotFound
	}
	d, err := s.repo.Find(ctx, tenant.ID, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Device{}, ErrNotFound
	}
	if err != nil {
		return Device{}, err
	}
	if d.Status != "connected" && d.Status != "disconnected" {
		return Device{}, ErrInvalidState
	}
	updated, err := s.repo.MarkLoggedOut(ctx, tenant.ID, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Device{}, ErrInvalidState
	}
	if err != nil {
		return Device{}, err
	}
	s.audit(ctx, tenant.ID, user.ID, "device.logout", updated.ID, meta)
	s.signal(ctx, updated.ID, "logout")
	return updated, nil
}

func (s *Service) Reconnect(ctx context.Context, user auth.User, tenant auth.Tenant, id string, meta Meta) (Device, error) {
	if err := requireVerified(user); err != nil {
		return Device{}, err
	}
	if !validUUID(id) {
		return Device{}, ErrNotFound
	}
	d, err := s.repo.Find(ctx, tenant.ID, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Device{}, ErrNotFound
	}
	if err != nil {
		return Device{}, err
	}
	if d.Status != "disconnected" {
		return Device{}, ErrInvalidState
	}
	updated, err := s.repo.MarkConnecting(ctx, tenant.ID, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Device{}, ErrInvalidState
	}
	if err != nil {
		return Device{}, err
	}
	s.audit(ctx, tenant.ID, user.ID, "device.reconnect", updated.ID, meta)
	return updated, nil
}

func (s *Service) Deactivate(ctx context.Context, user auth.User, tenant auth.Tenant, id string, meta Meta) (Device, error) {
	if err := requireVerified(user); err != nil {
		return Device{}, err
	}
	if !validUUID(id) {
		return Device{}, ErrNotFound
	}
	d, err := s.repo.Find(ctx, tenant.ID, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Device{}, ErrNotFound
	}
	if err != nil {
		return Device{}, err
	}
	if d.Status == "suspended" {
		return d, nil
	}
	if d.Status != "connected" && d.Status != "disconnected" {
		return Device{}, ErrInvalidState
	}
	updated, err := s.repo.MarkSuspended(ctx, tenant.ID, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Device{}, ErrInvalidState
	}
	if err != nil {
		return Device{}, err
	}
	s.audit(ctx, tenant.ID, user.ID, "device.deactivate", updated.ID, meta)
	s.signal(ctx, updated.ID, "deactivate")
	return updated, nil
}

func (s *Service) Activate(ctx context.Context, user auth.User, tenant auth.Tenant, id string, meta Meta) (Device, error) {
	if err := requireVerified(user); err != nil {
		return Device{}, err
	}
	if !validUUID(id) {
		return Device{}, ErrNotFound
	}
	d, err := s.repo.Find(ctx, tenant.ID, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Device{}, ErrNotFound
	}
	if err != nil {
		return Device{}, err
	}
	if d.Status != "suspended" {
		return Device{}, ErrInvalidState
	}
	updated, err := s.repo.MarkConnecting(ctx, tenant.ID, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Device{}, ErrInvalidState
	}
	if err != nil {
		return Device{}, err
	}
	s.audit(ctx, tenant.ID, user.ID, "device.activate", updated.ID, meta)
	return updated, nil
}

func (s *Service) Delete(ctx context.Context, user auth.User, tenant auth.Tenant, id string, meta Meta) error {
	if err := requireVerified(user); err != nil {
		return err
	}
	if !validUUID(id) {
		return ErrNotFound
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	deletedID, err := s.repo.SoftDelete(ctx, tx, tenant.ID, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if err := s.repo.CancelPendingForDevice(ctx, tx, tenant.ID, deletedID); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	s.audit(ctx, tenant.ID, user.ID, "device.delete", deletedID, meta)
	s.signal(ctx, deletedID, "logout")
	return nil
}

func (s *Service) signal(ctx context.Context, deviceID, command string) {
	_ = realtime.Publish(ctx, s.pool, realtime.Event{
		DeviceID: deviceID,
		Type:     "command",
		Payload:  command,
	})
}

func (s *Service) audit(ctx context.Context, tenantID, actorID, action, resourceID string, meta Meta) {
	if err := s.repo.InsertAudit(ctx, s.pool, tenantID, actorID, action, resourceID, meta.IP, meta.RequestID); err != nil {
		s.log.Warn("audit insert failed", "action", action, "error", err)
	}
}

func requireVerified(user auth.User) error {
	if user.EmailVerifiedAt == nil {
		return ErrEmailNotVerified
	}
	return nil
}

func connectAction(status string) (idempotent bool, err error) {
	switch status {
	case "connected":
		return false, ErrAlreadyConnected
	case "suspended":
		return false, ErrInvalidState
	case "pending", "logged_out", "error", "disconnected", "connecting", "qr_pending":
		return false, nil
	default:
		return false, ErrInvalidState
	}
}

func normalizeName(raw string) (string, error) {
	name := strings.Join(strings.Fields(strings.TrimSpace(raw)), " ")
	n := utf8.RuneCountInString(name)
	if n < 1 || n > 64 {
		return "", invalid("name", "Nama device harus 1–64 karakter.")
	}
	return name, nil
}

func normalizeListFilter(f ListFilter) ListFilter {
	f.Query = strings.TrimSpace(f.Query)
	if utf8.RuneCountInString(f.Query) > 64 {
		f.Query = string([]rune(f.Query)[:64])
	}
	f.Status = strings.TrimSpace(strings.ToLower(f.Status))
	if !validDeviceStatus(f.Status) {
		f.Status = ""
	}
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PerPage < 1 {
		f.PerPage = 10
	}
	if f.PerPage > 50 {
		f.PerPage = 50
	}
	return f
}

func validDeviceStatus(status string) bool {
	switch status {
	case "pending", "connecting", "qr_pending", "connected", "disconnected", "logged_out", "error", "suspended":
		return true
	default:
		return false
	}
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
			if !isHex(c) {
				return false
			}
		}
	}
	return true
}

func isHex(r rune) bool {
	return (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')
}
