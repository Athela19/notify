package dashboard

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/auth"
	"notifwa/internal/limits"
)

type Service struct {
	repo      *Repo
	limitsSvc *limits.Service
}

func New(pool *pgxpool.Pool) *Service {
	return &Service{repo: NewRepo(pool), limitsSvc: limits.New(pool, nil)}
}

func (s *Service) SetLimits(svc *limits.Service) {
	if svc != nil {
		s.limitsSvc = svc
	}
}

func requireVerified(user auth.User) error {
	if user.EmailVerifiedAt == nil {
		return ErrEmailNotVerified
	}
	return nil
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

func periodRange(period StatsPeriod, loc *time.Location, now time.Time) (from, to time.Time, err error) {
	now = now.In(loc)
	startToday := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	to = startToday.AddDate(0, 0, 1)
	switch period {
	case PeriodToday:
		from = startToday
	case Period7d:
		from = startToday.AddDate(0, 0, -6)
	case Period30d:
		from = startToday.AddDate(0, 0, -29)
	default:
		return time.Time{}, time.Time{}, ErrInvalidPeriod
	}
	return from, to, nil
}

func (s *Service) Overview(ctx context.Context, user auth.User, tenantID string) (Overview, error) {
	if err := requireVerified(user); err != nil {
		return Overview{}, err
	}
	return s.repo.Overview(ctx, tenantID)
}

func (s *Service) Stats(ctx context.Context, user auth.User, tenant auth.Tenant, period StatsPeriod) (Stats, error) {
	if err := requireVerified(user); err != nil {
		return Stats{}, err
	}
	tz := tenant.Timezone
	if tz == "" {
		var err error
		tz, err = s.repo.TenantTimezone(ctx, tenant.ID)
		if err != nil {
			return Stats{}, err
		}
	}
	loc := resolveLocation(tz)
	from, to, err := periodRange(period, loc, time.Now())
	if err != nil {
		return Stats{}, err
	}

	aggs, err := s.repo.MessageDayStats(ctx, tenant.ID, loc.String(), from, to)
	if err != nil {
		return Stats{}, err
	}
	byDay := make(map[string]dayAgg, len(aggs))
	for _, a := range aggs {
		key := a.Day.Format("2006-01-02")
		byDay[key] = a
	}

	var series []DayStat
	var sent, failed, received int64
	for d := from; d.Before(to); d = d.AddDate(0, 0, 1) {
		key := d.Format("2006-01-02")
		a := byDay[key]
		series = append(series, DayStat{
			Date:     key,
			Sent:     a.Sent,
			Failed:   a.Failed,
			Received: a.Received,
		})
		sent += a.Sent
		failed += a.Failed
		received += a.Received
	}

	return Stats{
		Period:   period,
		Timezone: loc.String(),
		From:     from.UTC(),
		To:       to.UTC(),
		Series:   series,
		Sent:     sent,
		Failed:   failed,
		Received: received,
	}, nil
}

func (s *Service) Activities(ctx context.Context, user auth.User, tenantID string, limit, offset int) ([]Activity, error) {
	if err := requireVerified(user); err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	fetch := limit + offset

	audits, err := s.repo.RecentDeviceAudits(ctx, tenantID, fetch)
	if err != nil {
		return nil, err
	}
	msgs, err := s.repo.RecentMessageActivities(ctx, tenantID, fetch)
	if err != nil {
		return nil, err
	}

	out := make([]Activity, 0, len(audits)+len(msgs))
	for _, a := range audits {
		title, typ := deviceActivity(a.Action)
		out = append(out, Activity{
			ID:         "audit:" + a.ID,
			Type:       typ,
			Title:      title,
			ResourceID: a.ResourceID,
			OccurredAt: a.CreatedAt.UTC(),
		})
	}
	for _, m := range msgs {
		title, typ, ok := messageActivity(m.Direction, m.Status)
		if !ok {
			continue
		}
		id := m.ID
		out = append(out, Activity{
			ID:         "msg:" + m.ID,
			Type:       typ,
			Title:      title,
			ResourceID: &id,
			OccurredAt: m.CreatedAt.UTC(),
		})
	}

	sort.Slice(out, func(i, j int) bool {
		return out[i].OccurredAt.After(out[j].OccurredAt)
	})
	if offset >= len(out) {
		return []Activity{}, nil
	}
	out = out[offset:]
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func deviceActivity(action string) (title, typ string) {
	switch action {
	case "device.connect", "device.connected":
		return "Perangkat terhubung", "device.connected"
	case "device.disconnect":
		return "Perangkat terputus", "device.disconnected"
	default:
		return action, action
	}
}

func messageActivity(direction, status string) (title, typ string, ok bool) {
	if status == "failed" {
		return "Pesan gagal dikirim", "message.failed", true
	}
	if direction == "inbound" {
		return "Pesan diterima", "message.received", true
	}
	if direction == "outbound" && (status == "sent" || status == "delivered" || status == "read") {
		return "Pesan terkirim", "message.sent", true
	}
	return "", "", false
}

func monthRange(now time.Time) (start, next time.Time) {
	start = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	return start, start.AddDate(0, 1, 0)
}

func costCurrentMonth(outboundMonth, pricePerMessageIDR int64) int64 {
	if outboundMonth <= 0 || pricePerMessageIDR <= 0 {
		return 0
	}
	return outboundMonth * pricePerMessageIDR
}

func (s *Service) Usage(ctx context.Context, user auth.User, tenant auth.Tenant) (Usage, error) {
	if err := requireVerified(user); err != nil {
		return Usage{}, err
	}
	tz := tenant.Timezone
	if tz == "" {
		var err error
		tz, err = s.repo.TenantTimezone(ctx, tenant.ID)
		if err != nil {
			return Usage{}, err
		}
	}
	loc := resolveLocation(tz)
	now := time.Now().In(loc)
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)

	outbound, inbound, err := s.repo.Usage(ctx, tenant.ID, day)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return Usage{}, err
	}
	price := limits.DefaultPricePerMessageIDR
	if s.limitsSvc != nil {
		price = s.limitsSvc.PricePerMessageIDRForTenant(ctx, tenant.ID)
	}
	monthStart, nextMonth := monthRange(now)
	outboundMonth, err := s.repo.SuccessfulOutboundMonthCount(ctx, tenant.ID, monthStart, nextMonth)
	if err != nil {
		return Usage{}, err
	}
	return Usage{
		Date:                day.Format("2006-01-02"),
		Timezone:            loc.String(),
		OutboundCount:       outbound,
		InboundCount:        inbound,
		PricePerMessageIDR:  price,
		OutboundMonthCount:  outboundMonth,
		CostCurrentMonthIDR: costCurrentMonth(outboundMonth, price),
		MonthStart:          monthStart.Format("2006-01-02"),
	}, nil
}
