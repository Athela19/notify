package admin

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/audit"
	"notifwa/internal/limits"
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
	return &Service{repo: NewRepo(pool), pool: pool, log: log}
}

func (s *Service) SetLimits(svc *limits.Service) {
	if svc != nil {
		s.limitsSvc = svc
	}
}

func resolveLocation(tz string) *time.Location {
	if tz == "" {
		tz = "Asia/Jakarta"
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc, _ = time.LoadLocation("Asia/Jakarta")
	}
	return loc
}

func (s *Service) ListTenants(ctx context.Context, f TenantFilter) ([]TenantSummary, int64, error) {
	f.Query = strings.TrimSpace(f.Query)
	f.Status = strings.TrimSpace(f.Status)
	if f.Status != "" && f.Status != "active" && f.Status != "suspended" {
		return nil, 0, ErrValidation
	}
	f.Page, f.PerPage = clampPage(f.Page, f.PerPage)
	return s.repo.ListTenants(ctx, f)
}

func (s *Service) TenantDetail(ctx context.Context, tenantID string) (TenantDetail, error) {
	summary, err := s.repo.GetTenant(ctx, tenantID)
	if errors.Is(err, pgx.ErrNoRows) {
		return TenantDetail{}, ErrNotFound
	}
	if err != nil {
		return TenantDetail{}, err
	}
	loc := resolveLocation(summary.Timezone)
	now := time.Now().In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	detail := TenantDetail{TenantSummary: summary}
	outbound, inbound, err := s.repo.TodayUsage(ctx, tenantID, today)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return TenantDetail{}, err
	}
	detail.OutboundToday, detail.InboundToday = outbound, inbound
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
	successful, err := s.repo.SuccessfulOutboundMonth(ctx, tenantID, monthStart, monthStart.AddDate(0, 1, 0))
	if err != nil {
		return TenantDetail{}, err
	}
	detail.OutboundSuccessfulMonth = successful
	price := limits.DefaultPricePerMessageIDR
	if s.limitsSvc != nil {
		price = s.limitsSvc.PricePerMessageIDRForTenant(ctx, tenantID)
	}
	detail.OutboundCostMonthIDR = successful * price
	return detail, nil
}

func (s *Service) EffectiveLimits(ctx context.Context, tenantID string) (limits.Limits, bool) {
	if s.limitsSvc == nil {
		return limits.Limits{}, false
	}
	return s.limitsSvc.Effective(ctx, tenantID), true
}

func (s *Service) SetTenantStatus(ctx context.Context, entry audit.Entry, actorTenantID, tenantID, status, reason string) (TenantSummary, error) {
	status, err := ValidateTenantStatus(status)
	if err != nil {
		return TenantSummary{}, err
	}
	if status == "suspended" && tenantID == actorTenantID {
		return TenantSummary{}, ErrOwnTenant
	}
	reason, err = ValidateReason(reason)
	if err != nil {
		return TenantSummary{}, err
	}
	entry.TenantID = tenantID
	entry.ActorType = "admin"
	entry.Action = "admin.tenant_" + status
	entry.ResourceType = "tenant"
	entry.ResourceID = tenantID
	entry.Reason = reason
	updated, err := s.repo.SetTenantStatus(ctx, entry, tenantID, status)
	if errors.Is(err, pgx.ErrNoRows) {
		return TenantSummary{}, ErrNotFound
	}
	return updated, err
}

func (s *Service) ListDevices(ctx context.Context, f DeviceFilter) ([]DeviceSummary, int64, error) {
	f.Query = strings.TrimSpace(f.Query)
	f.Status = strings.TrimSpace(f.Status)
	f.TenantID = strings.TrimSpace(f.TenantID)
	if f.TenantID != "" && !validUUID(f.TenantID) {
		return nil, 0, ErrValidation
	}
	f.Page, f.PerPage = clampPage(f.Page, f.PerPage)
	return s.repo.ListDevices(ctx, f)
}

func (s *Service) ListWebhookFailures(ctx context.Context, f WebhookFilter) ([]WebhookFailure, int64, error) {
	f.Query = strings.TrimSpace(f.Query)
	f.Status = strings.TrimSpace(f.Status)
	f.TenantID = strings.TrimSpace(f.TenantID)
	if f.Status != "" && f.Status != "failed" && f.Status != "exhausted" {
		return nil, 0, ErrValidation
	}
	if f.TenantID != "" && !validUUID(f.TenantID) {
		return nil, 0, ErrValidation
	}
	f.Page, f.PerPage = clampPage(f.Page, f.PerPage)
	return s.repo.ListWebhookFailures(ctx, f)
}

func (s *Service) ListAudit(ctx context.Context, f AuditFilter) ([]AuditEntry, int64, error) {
	f.Action = strings.TrimSpace(f.Action)
	f.ResourceType = strings.TrimSpace(f.ResourceType)
	f.ActorType = strings.TrimSpace(f.ActorType)
	f.ActorID = strings.TrimSpace(f.ActorID)
	f.TenantID = strings.TrimSpace(f.TenantID)
	if f.TenantID != "" && !validUUID(f.TenantID) {
		return nil, 0, ErrValidation
	}
	if f.ActorID != "" && !validUUID(f.ActorID) {
		return nil, 0, ErrValidation
	}
	if f.ActorType != "" && f.ActorType != "user" && f.ActorType != "api_key" && f.ActorType != "admin" && f.ActorType != "system" {
		return nil, 0, ErrValidation
	}
	if f.From != nil && f.To != nil && f.From.After(*f.To) {
		return nil, 0, ErrValidation
	}
	f.Page, f.PerPage = clampPage(f.Page, f.PerPage)
	return s.repo.ListAudit(ctx, f)
}

func (s *Service) AuditAccessDenied(ctx context.Context, entry audit.Entry) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
	defer cancel()
	audit.BestEffort(ctx, s.log, s.pool, entry)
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
