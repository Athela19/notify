package retention

import (
	"context"
	"fmt"
	"time"

	"notifwa/internal/media"
)

func (r *Runner) cleanupMessages(ctx context.Context, now time.Time) (Result, error) {
	started := time.Now()
	cutoff := r.cutoff(now, r.opts.MessagesDays)
	result := Result{Table: "messages"}
	if r.opts.DryRun {
		count, err := r.dryCount(ctx, `SELECT COUNT(*) FROM messages WHERE created_at < $1`, cutoff)
		result.Candidates = count
		result.Duration = time.Since(started)
		return result, err
	}

	for {
		deleted, mediaFiles, conversationIDs, err := r.deleteMessageBatch(ctx, cutoff)
		if err != nil {
			return result, err
		}
		if deleted == 0 {
			break
		}
		result.Deleted += deleted
		result.Candidates += deleted
		for _, file := range mediaFiles {
			if file.path == "" {
				continue
			}
			if err := media.Remove(file.tenantID, file.path); err != nil {
				result.MediaFailed++
				r.log.Warn("retention media delete failed", "tenant_id", file.tenantID, "path", file.path, "error", err)
				continue
			}
			result.MediaDeleted++
		}
		if err := r.recalcConversations(ctx, conversationIDs); err != nil {
			return result, err
		}
	}
	result.Duration = time.Since(started)
	return result, nil
}

type mediaFile struct {
	tenantID string
	path     string
}

func (r *Runner) deleteMessageBatch(ctx context.Context, cutoff time.Time) (int64, []mediaFile, []string, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, nil, nil, err
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, `
		WITH doomed AS (
			SELECT id FROM messages
			WHERE created_at < $1
			ORDER BY created_at, id
			LIMIT $2
			FOR UPDATE SKIP LOCKED
		), cleared AS (
			UPDATE conversations c
			SET last_message_id = NULL, last_message_at = NULL
			WHERE c.last_message_id IN (SELECT id FROM doomed)
		)
		DELETE FROM messages m
		USING doomed d
		WHERE m.id = d.id
		RETURNING m.id::text, m.tenant_id::text, m.conversation_id::text,
			COALESCE(m.content->>'media_path', '')`, cutoff, r.opts.Batch)
	if err != nil {
		return 0, nil, nil, err
	}
	var files []mediaFile
	conversations := make(map[string]struct{})
	var deleted int64
	for rows.Next() {
		var id string
		var file mediaFile
		var conversationID string
		if err := rows.Scan(&id, &file.tenantID, &conversationID, &file.path); err != nil {
			rows.Close()
			return 0, nil, nil, err
		}
		deleted++
		if file.path != "" {
			files = append(files, file)
		}
		conversations[conversationID] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, nil, nil, err
	}
	rows.Close()
	if err := tx.Commit(ctx); err != nil {
		return 0, nil, nil, err
	}
	ids := make([]string, 0, len(conversations))
	for id := range conversations {
		ids = append(ids, id)
	}
	return deleted, files, ids, nil
}

func (r *Runner) recalcConversations(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := r.pool.Exec(ctx, `
		UPDATE conversations c
		SET last_message_id = latest.id,
		    last_message_at = latest.created_at
		FROM (SELECT unnest($1::text[])::uuid AS id) x
		LEFT JOIN LATERAL (
			SELECT m.id, m.created_at
			FROM messages m
			WHERE m.conversation_id = x.id
			ORDER BY m.created_at DESC, m.id DESC
			LIMIT 1
		) latest ON true
		WHERE c.id = x.id`, ids)
	if err != nil {
		return fmt.Errorf("recalculate conversations: %w", err)
	}
	return nil
}
