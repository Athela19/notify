package limits

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/audit"
)

const cacheTTL = 30 * time.Second

type Service struct {
	store *Store
	log   *slog.Logger

	mu            sync.Mutex
	globalCache   map[Key]int64
	globalExpires time.Time
	tenantCache   map[string]tenantCacheEntry
}

type tenantCacheEntry struct {
	values  map[Key]int64
	expires time.Time
}

func New(pool *pgxpool.Pool, log *slog.Logger) *Service {
	if log == nil {
		log = slog.Default()
	}
	return &Service{
		store:       NewStore(pool),
		log:         log,
		tenantCache: make(map[string]tenantCacheEntry),
	}
}

func (s *Service) global(ctx context.Context) map[Key]int64 {
	s.mu.Lock()
	if s.globalCache != nil && time.Now().Before(s.globalExpires) {
		out := s.globalCache
		s.mu.Unlock()
		return out
	}
	s.mu.Unlock()

	values, err := s.store.GlobalSettings(ctx)
	if err != nil {
		s.log.Warn("limits: gagal membaca system_settings, memakai default", "error", err)
		values = map[Key]int64{}
	}

	s.mu.Lock()
	s.globalCache = values
	s.globalExpires = time.Now().Add(cacheTTL)
	s.mu.Unlock()
	return values
}

func (s *Service) tenant(ctx context.Context, tenantID string) map[Key]int64 {
	if tenantID == "" {
		return nil
	}
	s.mu.Lock()
	if entry, ok := s.tenantCache[tenantID]; ok && time.Now().Before(entry.expires) {
		out := entry.values
		s.mu.Unlock()
		return out
	}
	s.mu.Unlock()

	values, err := s.store.TenantSettings(ctx, tenantID)
	if err != nil {
		s.log.Warn("limits: gagal membaca tenant_settings, memakai nilai global", "tenant_id", tenantID, "error", err)
		values = map[Key]int64{}
	}

	s.mu.Lock()
	s.tenantCache[tenantID] = tenantCacheEntry{values: values, expires: time.Now().Add(cacheTTL)}
	s.mu.Unlock()
	return values
}

func (s *Service) Effective(ctx context.Context, tenantID string) Limits {
	return resolveLimits(s.global(ctx), s.tenant(ctx, tenantID))
}

func (s *Service) Global(ctx context.Context) Limits {
	return resolveLimits(s.global(ctx), nil)
}

func (s *Service) PricePerMessageIDR(ctx context.Context) int64 {
	if v, ok := s.global(ctx)[KeyPricePerMessageIDR]; ok {
		return v
	}
	return DefaultPricePerMessageIDR
}

func (s *Service) PricePerMessageIDRForTenant(ctx context.Context, tenantID string) int64 {
	return s.Effective(ctx, tenantID).PricePerMessageIDR
}

func (s *Service) UpdateGlobal(ctx context.Context, values map[Key]int64) error {
	if err := ValidateMap(values); err != nil {
		return err
	}
	if err := s.store.SetGlobal(ctx, values); err != nil {
		return err
	}
	s.mu.Lock()
	s.globalCache = nil
	s.globalExpires = time.Time{}
	s.mu.Unlock()
	return nil
}

func (s *Service) UpdateTenant(ctx context.Context, tenantID string, values map[Key]int64) error {
	if tenantID == "" {
		return ValidateMap(values)
	}
	if err := ValidateMap(values); err != nil {
		return err
	}
	if err := s.store.SetTenant(ctx, tenantID, values); err != nil {
		return err
	}
	s.mu.Lock()
	delete(s.tenantCache, tenantID)
	s.mu.Unlock()
	return nil
}

func (s *Service) UpdateGlobalAudited(ctx context.Context, values map[Key]int64, entry audit.Entry) error {
	if err := ValidateMap(values); err != nil {
		return err
	}
	if s.store.pool == nil {
		return fmt.Errorf("database konfigurasi tidak tersedia")
	}
	tx, err := s.store.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := s.store.setInTx(ctx, tx, values, ""); err != nil {
		return err
	}
	if err := audit.Insert(ctx, tx, entry); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	s.globalCache = nil
	s.globalExpires = time.Time{}
	s.mu.Unlock()
	return nil
}

func (s *Service) UpdateTenantAudited(ctx context.Context, tenantID string, values map[Key]int64, entry audit.Entry) error {
	if tenantID == "" {
		return ValidateMap(values)
	}
	if err := ValidateMap(values); err != nil {
		return err
	}
	if s.store.pool == nil {
		return fmt.Errorf("database konfigurasi tidak tersedia")
	}
	tx, err := s.store.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := s.store.setInTx(ctx, tx, values, tenantID); err != nil {
		return err
	}
	if err := audit.Insert(ctx, tx, entry); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	delete(s.tenantCache, tenantID)
	s.mu.Unlock()
	return nil
}

func (s *Service) Invalidate() {
	s.mu.Lock()
	s.globalCache = nil
	s.globalExpires = time.Time{}
	s.tenantCache = make(map[string]tenantCacheEntry)
	s.mu.Unlock()
}
