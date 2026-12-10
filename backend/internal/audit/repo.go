package audit

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Log struct {
	ID           string    `json:"id"`
	ActorType    string    `json:"actor_type"`
	ActorID      string    `json:"actor_id,omitempty"`
	Action       string    `json:"action"`
	ResourceType string    `json:"resource_type"`
	ResourceID   string    `json:"resource_id,omitempty"`
	IP           string    `json:"ip,omitempty"`
	RequestID    string    `json:"request_id,omitempty"`
	Reason       string    `json:"reason,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

type Filter struct {
	Action       string
	ResourceType string
	ActorType    string
	ActorID      string
	From         *time.Time
	To           *time.Time
	Cursor       string
	Limit        int
}

type PageMeta struct {
	NextCursor *string `json:"next_cursor"`
}

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ValidationError struct {
	Fields []FieldError
}

func (e ValidationError) Error() string { return "validation failed" }

func invalid(field, message string) error {
	return ValidationError{Fields: []FieldError{{Field: field, Message: message}}}
}

type cursor struct {
	CreatedAt time.Time
	ID        string
}

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

func encodeCursor(createdAt time.Time, id string) string {
	raw := createdAt.UTC().Format(time.RFC3339Nano) + "|" + id
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func decodeCursor(raw string) (cursor, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return cursor{}, invalid("cursor", "Cursor tidak valid.")
	}
	parts := strings.SplitN(string(decoded), "|", 2)
	if len(parts) != 2 || !validUUID(parts[1]) {
		return cursor{}, invalid("cursor", "Cursor tidak valid.")
	}
	createdAt, err := time.Parse(time.RFC3339Nano, parts[0])
	if err != nil {
		return cursor{}, invalid("cursor", "Cursor tidak valid.")
	}
	return cursor{CreatedAt: createdAt, ID: parts[1]}, nil
}

func (r *Repo) List(ctx context.Context, tenantID string, f Filter, cur *cursor) ([]Log, error) {
	where := []string{"tenant_id = $1::uuid"}
	args := []any{tenantID}
	n := 2
	if f.Action != "" {
		where = append(where, fmt.Sprintf("action = $%d", n))
		args = append(args, f.Action)
		n++
	}
	if f.ResourceType != "" {
		where = append(where, fmt.Sprintf("resource_type = $%d", n))
		args = append(args, f.ResourceType)
		n++
	}
	if f.ActorType != "" {
		where = append(where, fmt.Sprintf("actor_type = $%d", n))
		args = append(args, f.ActorType)
		n++
	}
	if f.ActorID != "" {
		where = append(where, fmt.Sprintf("actor_id = $%d::uuid", n))
		args = append(args, f.ActorID)
		n++
	}
	if f.From != nil {
		where = append(where, fmt.Sprintf("created_at >= $%d", n))
		args = append(args, *f.From)
		n++
	}
	if f.To != nil {
		where = append(where, fmt.Sprintf("created_at <= $%d", n))
		args = append(args, *f.To)
		n++
	}
	if cur != nil {
		where = append(where, fmt.Sprintf("(created_at < $%d OR (created_at = $%d AND id < $%d))", n, n, n+1))
		args = append(args, cur.CreatedAt, cur.ID)
		n += 2
	}
	args = append(args, f.Limit+1)
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, actor_type, COALESCE(actor_id::text, ''), action, resource_type,
			COALESCE(resource_id::text, ''), COALESCE(host(ip), ''), COALESCE(request_id, ''),
			COALESCE(reason, ''), created_at
		FROM audit_logs
		WHERE `+strings.Join(where, " AND ")+`
		ORDER BY created_at DESC, id DESC
		LIMIT $`+fmt.Sprint(n), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Log, 0, f.Limit+1)
	for rows.Next() {
		var entry Log
		if err := rows.Scan(
			&entry.ID, &entry.ActorType, &entry.ActorID, &entry.Action, &entry.ResourceType,
			&entry.ResourceID, &entry.IP, &entry.RequestID, &entry.Reason, &entry.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, entry)
	}
	return out, rows.Err()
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

type Service struct {
	repo *Repo
	log  *slog.Logger
}

func New(pool *pgxpool.Pool, log *slog.Logger) *Service {
	return &Service{repo: NewRepo(pool), log: log}
}

func (s *Service) List(ctx context.Context, tenantID string, f Filter) ([]Log, PageMeta, error) {
	f.Action = strings.TrimSpace(f.Action)
	f.ResourceType = strings.TrimSpace(f.ResourceType)
	f.ActorType = strings.TrimSpace(f.ActorType)
	f.ActorID = strings.TrimSpace(f.ActorID)
	if len(f.Action) > 100 {
		return nil, PageMeta{}, invalid("action", "Action terlalu panjang.")
	}
	if len(f.ResourceType) > 100 {
		return nil, PageMeta{}, invalid("resource_type", "Tipe resource terlalu panjang.")
	}
	if f.ActorType != "" && f.ActorType != "user" && f.ActorType != "api_key" && f.ActorType != "admin" && f.ActorType != "system" {
		return nil, PageMeta{}, invalid("actor_type", "Tipe aktor tidak valid.")
	}
	if f.ActorID != "" && !validUUID(f.ActorID) {
		return nil, PageMeta{}, invalid("actor_id", "ID aktor tidak valid.")
	}
	if f.From != nil && f.To != nil && f.From.After(*f.To) {
		return nil, PageMeta{}, invalid("from", "Rentang tanggal tidak valid.")
	}
	if f.Limit <= 0 || f.Limit > 100 {
		f.Limit = 50
	}
	var cur *cursor
	if f.Cursor != "" {
		parsed, err := decodeCursor(f.Cursor)
		if err != nil {
			return nil, PageMeta{}, err
		}
		cur = &parsed
	}
	items, err := s.repo.List(ctx, tenantID, f, cur)
	if err != nil {
		return nil, PageMeta{}, err
	}
	var next *string
	if len(items) > f.Limit {
		items = items[:f.Limit]
		if len(items) > 0 {
			last := items[len(items)-1]
			value := encodeCursor(last.CreatedAt, last.ID)
			next = &value
		}
	}
	return items, PageMeta{NextCursor: next}, nil
}

var ErrUnauthorized = errors.New("unauthorized")
