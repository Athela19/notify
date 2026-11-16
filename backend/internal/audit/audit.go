// Package audit centralizes writing rows to audit_logs.
package audit

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5/pgconn"
)

type DBTX interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

type Entry struct {
	TenantID     string
	ActorType    string // user, api_key, admin, system
	ActorID      string
	Action       string
	ResourceType string
	ResourceID   string
	IP           string
	RequestID    string
	Reason       string
}

func Insert(ctx context.Context, db DBTX, e Entry) error {
	actorType := e.ActorType
	if actorType == "" {
		actorType = "system"
	}
	_, err := db.Exec(ctx, `
		INSERT INTO audit_logs (tenant_id, actor_type, actor_id, action, resource_type, resource_id, ip, request_id, reason)
		VALUES (NULLIF($1, '')::uuid, $2, NULLIF($3, '')::uuid, $4,
			NULLIF($5, '')::text, NULLIF($6, '')::uuid, NULLIF($7, '')::inet,
			NULLIF($8, ''), NULLIF($9, ''))`,
		e.TenantID, actorType, e.ActorID, e.Action, e.ResourceType, e.ResourceID,
		e.IP, e.RequestID, e.Reason)
	return err
}

// BestEffort writes an audit row and only logs a warning on failure.
func BestEffort(ctx context.Context, log *slog.Logger, db DBTX, e Entry) {
	if err := Insert(ctx, db, e); err != nil && log != nil {
		log.Warn("audit insert failed", "action", e.Action, "error", err)
	}
}
