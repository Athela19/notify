package broadcast

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"

	"notifwa/internal/audit"
	"notifwa/internal/messaging"
)

const (
	schedulerInterval = 30 * time.Second
	missedAfter       = 24 * time.Hour
	schedulerBatch    = 10
)

func (s *Service) RunScheduler(ctx context.Context) error {
	ticker := time.NewTicker(schedulerInterval)
	defer ticker.Stop()
	for {
		if _, err := s.ProcessDue(ctx); err != nil && ctx.Err() == nil {
			slog.Default().Warn("broadcast scheduler gagal memproses siaran jatuh tempo", "error", err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func (s *Service) ProcessDue(ctx context.Context) (int, error) {
	processed := 0
	for i := 0; i < schedulerBatch; i++ {
		done, err := s.ScheduleDueOnce(ctx)
		if err != nil {
			return processed, err
		}
		if !done {
			return processed, nil
		}
		processed++
	}
	return processed, nil
}

func (s *Service) ScheduleDueOnce(ctx context.Context) (bool, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	now := time.Now()
	b, found, err := s.repo.ClaimDueTx(ctx, tx, now)
	if err != nil {
		return false, err
	}
	if !found {
		return false, nil
	}

	if b.ScheduledAt != nil && b.ScheduledAt.Before(now.Add(-missedAfter)) {
		code, reason := "MISSED_SCHEDULE", "Jadwal terlewat."
		failedCount, err := s.repo.MarkPendingFailed(ctx, tx, b.TenantID, b.ID, code, reason)
		if err != nil {
			return false, err
		}
		if err := s.repo.UpdateCounts(ctx, tx, b.ID, b.Total, 0, 0, int(failedCount), b.Skipped, "failed"); err != nil {
			return false, err
		}
		if err := audit.Insert(ctx, tx, audit.Entry{
			TenantID: b.TenantID, ActorType: "system", Action: "broadcast.schedule_missed",
			ResourceType: "broadcast", ResourceID: b.ID, Reason: code,
		}); err != nil {
			return false, err
		}
		if err := tx.Commit(ctx); err != nil {
			return false, err
		}
		out, err := s.repo.Get(ctx, b.TenantID, b.ID)
		if err == nil {
			s.publishProgress(ctx, out)
		}
		return true, nil
	}

	if err := s.expandDue(ctx, tx, b); err != nil {
		return false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return false, err
	}
	out, err := s.repo.Get(ctx, b.TenantID, b.ID)
	if err == nil {
		s.publishProgress(ctx, out)
	}
	return true, nil
}

func (s *Service) expandDue(ctx context.Context, tx pgx.Tx, b Broadcast) error {
	pending, err := s.repo.PendingRecipients(ctx, tx, b.ID)
	if err != nil {
		return err
	}
	if len(pending) == 0 {
		return s.repo.UpdateCounts(ctx, tx, b.ID, b.Total, 0, 0, b.Failed, b.Skipped, "failed")
	}

	deviceStatus, country, derr := s.msg.DeviceCountry(ctx, b.TenantID, b.DeviceID)
	if derr != nil || deviceStatus != "connected" {
		failedCount, err := s.repo.MarkPendingFailed(ctx, tx, b.TenantID, b.ID, "DEVICE_NOT_CONNECTED", "Perangkat tidak terhubung.")
		if err != nil {
			return err
		}
		return s.repo.UpdateCounts(ctx, tx, b.ID, b.Total, 0, 0, int(failedCount), b.Skipped, "failed")
	}

	skipped := 0
	seen := make(map[string]struct{})
	valid := make([]Recipient, 0, len(pending))
	phones := make([]string, 0, len(pending))
	for _, rec := range pending {
		phone, nerr := messaging.NormalizePhone(rec.PhoneNumber, country)
		if nerr != nil {
			code, reason := "INVALID_PHONE", "Nomor tidak valid."
			rec.Status = "skipped"
			rec.FailureCode = &code
			rec.FailureReason = &reason
			if err := s.repo.UpdateRecipientExpanded(ctx, tx, b.TenantID, b.ID, rec); err != nil {
				return err
			}
			skipped++
			continue
		}
		if _, dup := seen[phone]; dup {
			code, reason := "DUPLICATE_PHONE", "Nomor duplikat."
			rec.Status = "skipped"
			rec.FailureCode = &code
			rec.FailureReason = &reason
			if err := s.repo.UpdateRecipientExpanded(ctx, tx, b.TenantID, b.ID, rec); err != nil {
				return err
			}
			skipped++
			continue
		}
		seen[phone] = struct{}{}
		rec.PhoneNumber = phone
		valid = append(valid, rec)
		phones = append(phones, phone)
	}

	queued := 0
	if len(phones) > 0 {
		var content map[string]string
		_ = json.Unmarshal(b.Content, &content)
		msgs, err := s.msg.EnqueueManyInTx(ctx, tx, b.TenantID, country, messaging.SendInput{
			DeviceID:  b.DeviceID,
			Text:      content["text"],
			MediaPath: content["media_path"],
			MediaMIME: content["media_mime"],
			MediaName: content["media_name"],
			MsgType:   b.Type,
			Spread:    true,
			RunAtBase: time.Now().UTC(),
		}, phones)
		if err != nil {
			return err
		}
		byPhone := make(map[string]string, len(msgs))
		for _, msg := range msgs {
			if msg.To != nil {
				byPhone[*msg.To] = msg.ID
			}
		}
		for _, rec := range valid {
			messageID := byPhone[rec.PhoneNumber]
			if messageID == "" {
				continue
			}
			rec.Status = "queued"
			rec.MessageID = &messageID
			if err := s.repo.UpdateRecipientExpanded(ctx, tx, b.TenantID, b.ID, rec); err != nil {
				return err
			}
			queued++
		}
	}

	status := "queued"
	if queued == 0 {
		status = "failed"
	}
	return s.repo.UpdateCounts(ctx, tx, b.ID, queued+skipped, queued, 0, 0, skipped, status)
}
