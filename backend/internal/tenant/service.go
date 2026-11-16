package tenant

import (
	"context"
	"errors"
	"log/slog"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/audit"
	"notifwa/internal/auth"
)

var countryCodePattern = regexp.MustCompile(`^[0-9]{1,4}$`)

type Service struct {
	repo *Repo
	pool *pgxpool.Pool
	log  *slog.Logger
}

func New(pool *pgxpool.Pool, log *slog.Logger) *Service {
	return &Service{repo: NewRepo(pool), pool: pool, log: log}
}

func (s *Service) Get(ctx context.Context, tenantID string) (Tenant, error) {
	t, err := s.repo.Get(ctx, tenantID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Tenant{}, ErrNotFound
	}
	return t, err
}

func (s *Service) Update(ctx context.Context, user auth.User, tenantID string, in UpdateInput, meta Meta) (Tenant, error) {
	if user.EmailVerifiedAt == nil {
		return Tenant{}, ErrEmailNotVerified
	}

	current, err := s.Get(ctx, tenantID)
	if err != nil {
		return Tenant{}, err
	}

	name := current.Name
	timezone := current.Timezone
	country := current.DefaultCountryCode
	changed := make([]string, 0, 3)

	if in.Name != nil {
		value := normalizeName(*in.Name)
		if err := validateName(value); err != nil {
			return Tenant{}, err
		}
		if value != current.Name {
			name = value
			changed = append(changed, "name")
		}
	}

	if in.Timezone != nil {
		value := strings.TrimSpace(*in.Timezone)
		if err := validateTimezone(value); err != nil {
			return Tenant{}, err
		}
		if value != current.Timezone {
			timezone = value
			changed = append(changed, "timezone")
		}
	}

	if in.DefaultCountryCode != nil {
		value := strings.TrimSpace(*in.DefaultCountryCode)
		if err := validateCountryCode(value); err != nil {
			return Tenant{}, err
		}
		if value != current.DefaultCountryCode {
			country = value
			changed = append(changed, "default_country_code")
		}
	}

	if len(changed) == 0 {
		return Tenant{}, invalid("_", "Tidak ada perubahan.")
	}

	updated, err := s.repo.Update(ctx, tenantID, name, timezone, country)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Tenant{}, ErrNotFound
		}
		return Tenant{}, err
	}

	audit.BestEffort(ctx, s.log, s.pool, audit.Entry{
		TenantID:     tenantID,
		ActorType:    "user",
		ActorID:      user.ID,
		Action:       "tenant.update",
		ResourceType: "tenant",
		ResourceID:   tenantID,
		IP:           meta.IP,
		RequestID:    meta.RequestID,
		Reason:       "fields: " + strings.Join(changed, ", "),
	})

	return updated, nil
}

func normalizeName(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

func validateName(value string) error {
	if value == "" || utf8.RuneCountInString(value) > 80 {
		return invalid("name", "Nama workspace harus 1–80 karakter.")
	}
	return nil
}

func validateTimezone(value string) error {
	if value == "" {
		return invalid("timezone", "Timezone wajib diisi.")
	}
	if _, err := time.LoadLocation(value); err != nil {
		return invalid("timezone", "Timezone tidak valid.")
	}
	return nil
}

func validateCountryCode(value string) error {
	if !countryCodePattern.MatchString(value) {
		return invalid("default_country_code", "Kode negara harus 1–4 digit angka.")
	}
	return nil
}
