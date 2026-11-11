package device

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/auth"
)

type Service struct {
	repo *Repo
	pool *pgxpool.Pool
	log  *slog.Logger
}

func New(pool *pgxpool.Pool, log *slog.Logger) *Service {
	return &Service{repo: NewRepo(pool), pool: pool, log: log}
}

func (s *Service) List(ctx context.Context, user auth.User, tenantID string) ([]Device, error) {
	if err := requireVerified(user); err != nil {
		return nil, err
	}
	return s.repo.List(ctx, tenantID)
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

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	s.audit(ctx, tenant.ID, user.ID, "device.delete", deletedID, meta)
	return nil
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
