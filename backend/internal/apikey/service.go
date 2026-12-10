package apikey

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/audit"
	"notifwa/internal/auth"
	"notifwa/internal/limits"
)

const (
	keyScheme  = "sk_live_"
	prefixLen  = 8
	secretSize = 32
)

var defaultScopes = []string{"messages:send", "messages:read"}

type Service struct {
	repo      *Repo
	pool      *pgxpool.Pool
	log       *slog.Logger
	limiter   *limits.RateLimiter
	limitsSvc *limits.Service
}

func New(pool *pgxpool.Pool, log *slog.Logger) *Service {
	if log == nil {
		log = slog.Default()
	}
	return &Service{
		repo:      NewRepo(pool),
		pool:      pool,
		log:       log,
		limiter:   limits.NewRateLimiter(pool, log),
		limitsSvc: limits.New(pool, log),
	}
}

func (s *Service) SetLimits(svc *limits.Service, limiter *limits.RateLimiter) {
	if svc != nil {
		s.limitsSvc = svc
	}
	if limiter != nil {
		s.limiter = limiter
	}
}

func requireVerified(user auth.User) error {
	if user.EmailVerifiedAt == nil {
		return ErrEmailNotVerified
	}
	return nil
}

func (s *Service) Create(ctx context.Context, user auth.User, tenantID string, in CreateInput, meta Meta) (CreateResult, error) {
	if err := requireVerified(user); err != nil {
		return CreateResult{}, err
	}
	name := normalizeName(in.Name)
	if err := validateName(name); err != nil {
		return CreateResult{}, err
	}
	if in.ExpiresAt != nil && !in.ExpiresAt.After(time.Now()) {
		return CreateResult{}, invalid("expires_at", "Tanggal kedaluwarsa harus di masa depan.")
	}

	limit := s.limitsSvc.Effective(ctx, tenantID).APIKeyActiveLimit
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return CreateResult{}, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('apikey_limit:' || $1))`, tenantID); err != nil {
		return CreateResult{}, err
	}
	active, err := s.repo.CountActive(ctx, tx, tenantID)
	if err != nil {
		return CreateResult{}, err
	}
	if int64(active) >= limit {
		return CreateResult{}, limits.NewLimitReachedError("api_key", limit,
			fmt.Sprintf("Batas API key aktif tercapai (maksimal %d). Cabut API key lama untuk membuat yang baru.", limit))
	}

	for attempt := 0; attempt < 3; attempt++ {
		prefix, secret, hash, err := generateKey()
		if err != nil {
			return CreateResult{}, err
		}
		sp, err := tx.Begin(ctx)
		if err != nil {
			return CreateResult{}, err
		}
		created, err := s.repo.CreateTx(ctx, sp, Key{
			TenantID:  tenantID,
			Name:      name,
			KeyPrefix: prefix,
			KeyHash:   hash,
			Scopes:    append([]string{}, defaultScopes...),
			ExpiresAt: in.ExpiresAt,
		})
		if err != nil {
			_ = sp.Rollback(ctx)
			if uniqueConstraint(err, "api_keys_tenant_name_uq") {
				return CreateResult{}, invalid("name", "Nama key sudah digunakan.")
			}
			if uniqueConstraint(err, "api_keys_prefix_uq") {
				continue
			}
			return CreateResult{}, err
		}
		if err := sp.Commit(ctx); err != nil {
			return CreateResult{}, err
		}
		if err := tx.Commit(ctx); err != nil {
			return CreateResult{}, err
		}

		audit.BestEffort(ctx, s.log, s.pool, audit.Entry{
			TenantID:     tenantID,
			ActorType:    "user",
			ActorID:      user.ID,
			Action:       "apikey.create",
			ResourceType: "api_key",
			ResourceID:   created.ID,
			IP:           meta.IP,
			RequestID:    meta.RequestID,
			Reason:       "name: " + created.Name,
		})
		return CreateResult{Key: created, Secret: keyScheme + prefix + "_" + secret}, nil
	}
	return CreateResult{}, errors.New("failed to generate a unique api key")
}

func (s *Service) List(ctx context.Context, tenantID string, f ListFilter) ([]Key, ListMeta, error) {
	f.Q = strings.TrimSpace(f.Q)
	if utf8.RuneCountInString(f.Q) > 100 {
		return nil, ListMeta{}, invalid("q", "Kata kunci maksimal 100 karakter.")
	}
	f.Status = strings.TrimSpace(f.Status)
	if f.Status != "" && f.Status != "active" && f.Status != "revoked" {
		return nil, ListMeta{}, invalid("status", "Status key tidak valid.")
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

func (s *Service) Revoke(ctx context.Context, user auth.User, tenantID, id string, meta Meta) (Key, error) {
	if err := requireVerified(user); err != nil {
		return Key{}, err
	}
	if !validUUID(id) {
		return Key{}, ErrNotFound
	}
	key, err := s.repo.Revoke(ctx, tenantID, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Key{}, ErrNotFound
	}
	if err != nil {
		return Key{}, err
	}

	audit.BestEffort(ctx, s.log, s.pool, audit.Entry{
		TenantID:     tenantID,
		ActorType:    "user",
		ActorID:      user.ID,
		Action:       "apikey.revoke",
		ResourceType: "api_key",
		ResourceID:   key.ID,
		IP:           meta.IP,
		RequestID:    meta.RequestID,
	})
	return key, nil
}

func (s *Service) AuthenticateAPIKey(ctx context.Context, raw string) (auth.APIKeyActor, error) {
	prefix, secret, err := parseKey(raw)
	if err != nil {
		return auth.APIKeyActor{}, ErrInvalid
	}
	found, err := s.repo.FindByPrefix(ctx, prefix)
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.APIKeyActor{}, ErrInvalid
	}
	if err != nil {
		return auth.APIKeyActor{}, err
	}
	if !verifySecret(found.Key.KeyHash, secret) {
		return auth.APIKeyActor{}, ErrInvalid
	}
	if found.Key.Status != "active" {
		return auth.APIKeyActor{}, ErrRevoked
	}
	if keyExpired(found.Key, time.Now()) {
		return auth.APIKeyActor{}, ErrExpired
	}

	s.repo.TouchLastUsed(ctx, found.Key.ID)
	return auth.APIKeyActor{
		KeyID:          found.Key.ID,
		KeyName:        found.Key.Name,
		TenantID:       found.Key.TenantID,
		TenantName:     found.Tenant.Name,
		TenantStatus:   found.Tenant.Status,
		TenantTimezone: found.Tenant.Timezone,
		Scopes:         append([]string{}, found.Key.Scopes...),
	}, nil
}

func (s *Service) TakeAPIKeyLimit(ctx context.Context, tenantID, keyID string, read bool) (bool, int, int, time.Duration, error) {
	eff := s.limitsSvc.Effective(ctx, tenantID)
	bucket := "apikey:" + keyID
	limit := eff.APIKeyRateLimitPerMinute
	if read {
		bucket += ":read"
		limit = eff.APIKeyReadRateLimitPerMinute
	}
	res, err := s.limiter.Take(ctx, bucket, int(limit), time.Minute)
	if err != nil {
		return false, int(limit), 0, time.Minute, err
	}
	return res.Allowed, res.Limit, res.Remaining, res.Reset, nil
}

func generateKey() (prefix, secret, hash string, err error) {
	prefixBytes := make([]byte, 5)
	if _, err = rand.Read(prefixBytes); err != nil {
		return "", "", "", err
	}
	prefix = strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(prefixBytes))
	if len(prefix) > prefixLen {
		prefix = prefix[:prefixLen]
	}

	secretBytes := make([]byte, secretSize)
	if _, err = rand.Read(secretBytes); err != nil {
		return "", "", "", err
	}
	secret = base64.RawURLEncoding.EncodeToString(secretBytes)
	hash = hashSecret(secret)
	return prefix, secret, hash, nil
}

func parseKey(raw string) (prefix, secret string, err error) {
	raw = strings.TrimSpace(raw)
	if !strings.HasPrefix(raw, keyScheme) {
		return "", "", ErrInvalid
	}
	rest := strings.TrimPrefix(raw, keyScheme)

	idx := strings.IndexByte(rest, '_')
	if idx != prefixLen {
		return "", "", ErrInvalid
	}
	prefix = rest[:idx]
	secret = rest[idx+1:]
	if secret == "" {
		return "", "", ErrInvalid
	}
	for _, r := range prefix {
		if (r < 'a' || r > 'z') && (r < '2' || r > '7') {
			return "", "", ErrInvalid
		}
	}
	return prefix, secret, nil
}

func hashSecret(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

func verifySecret(stored, secret string) bool {
	return hmac.Equal([]byte(stored), []byte(hashSecret(secret)))
}

func normalizeName(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

func validateName(value string) error {
	if value == "" || utf8.RuneCountInString(value) > 64 {
		return invalid("name", "Nama key harus 1–64 karakter.")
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

func uniqueConstraint(err error, name string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == name
}

func keyExpired(k Key, now time.Time) bool {
	return k.ExpiresAt != nil && !k.ExpiresAt.After(now)
}
