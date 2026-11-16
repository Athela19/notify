package auth

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"notifwa/internal/audit"
)

type DBTX interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type account struct {
	User
	PasswordHash string
	Tenant       Tenant
}

type sessionRow struct {
	ID               string
	UserID           string
	FamilyID         string
	RefreshExpiresAt time.Time
	RevokedAt        *time.Time
	Account          account
}

type tokenRow struct {
	ID          string
	Hash        string
	Attempts    int
	ExpiresAt   time.Time
	UsedAt      *time.Time
	TargetEmail string
	CreatedAt   time.Time
}

func scanAccount(row pgx.Row) (account, error) {
	var a account
	err := row.Scan(
		&a.User.ID, &a.User.TenantID, &a.User.Name, &a.User.Email, &a.User.PendingEmail,
		&a.PasswordHash, &a.User.Role, &a.User.Status, &a.User.EmailVerifiedAt, &a.User.CreatedAt,
		&a.Tenant.ID, &a.Tenant.Name, &a.Tenant.Status, &a.Tenant.Timezone,
	)
	return a, err
}

const accountColumns = `
	u.id::text, u.tenant_id::text, u.name, u.email, COALESCE(u.pending_email, ''), u.password_hash,
	u.role, u.status, u.email_verified_at, u.created_at,
	t.id::text, t.name, t.status, t.timezone`

func findAccountByEmail(ctx context.Context, db DBTX, email string) (account, error) {
	return scanAccount(db.QueryRow(ctx, `
		SELECT `+accountColumns+`
		FROM users u JOIN tenants t ON t.id = u.tenant_id
		WHERE lower(u.email) = lower($1) AND u.deleted_at IS NULL`, email))
}

func findAccountByPendingEmail(ctx context.Context, db DBTX, email string) (account, error) {
	return scanAccount(db.QueryRow(ctx, `
		SELECT `+accountColumns+`
		FROM users u JOIN tenants t ON t.id = u.tenant_id
		WHERE lower(u.pending_email) = lower($1) AND u.deleted_at IS NULL`, email))
}

func findAccountByID(ctx context.Context, db DBTX, id string) (account, error) {
	return scanAccount(db.QueryRow(ctx, `
		SELECT `+accountColumns+`
		FROM users u JOIN tenants t ON t.id = u.tenant_id
		WHERE u.id = $1::uuid AND u.deleted_at IS NULL`, id))
}

func emailTaken(ctx context.Context, db DBTX, email, excludeUserID string) (bool, error) {
	var exists bool
	err := db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM users
			WHERE (lower(email) = lower($1) OR lower(pending_email) = lower($1))
			  AND id <> COALESCE(NULLIF($2, '')::uuid, '00000000-0000-0000-0000-000000000000'::uuid)
		)`, email, excludeUserID).Scan(&exists)
	return exists, err
}

func createTenant(ctx context.Context, db DBTX, name string) (string, error) {
	var id string
	err := db.QueryRow(ctx, `
		INSERT INTO tenants (name) VALUES ($1) RETURNING id::text`, name).Scan(&id)
	return id, err
}

func createUser(ctx context.Context, db DBTX, tenantID, name, email, hash string, verified bool) (string, error) {
	var id string
	err := db.QueryRow(ctx, `
		INSERT INTO users (tenant_id, name, email, password_hash, status, email_verified_at)
		VALUES (
			$1::uuid, $2, lower($3), $4,
			CASE WHEN $5 THEN 'active' ELSE 'unverified' END,
			CASE WHEN $5 THEN now() ELSE NULL END
		)
		RETURNING id::text`, tenantID, name, email, hash, verified).Scan(&id)
	return id, err
}

func updateUserName(ctx context.Context, db DBTX, userID, name string) error {
	_, err := db.Exec(ctx, `UPDATE users SET name = $2, updated_at = now() WHERE id = $1::uuid`, userID, name)
	return err
}

func updateUserPassword(ctx context.Context, db DBTX, userID, hash string) error {
	_, err := db.Exec(ctx, `UPDATE users SET password_hash = $2, updated_at = now() WHERE id = $1::uuid`, userID, hash)
	return err
}

func setPendingEmail(ctx context.Context, db DBTX, userID, email string) error {
	_, err := db.Exec(ctx, `UPDATE users SET pending_email = lower($2), updated_at = now() WHERE id = $1::uuid`, userID, email)
	return err
}

func markEmailVerified(ctx context.Context, db DBTX, userID, email string) error {
	_, err := db.Exec(ctx, `
		UPDATE users
		SET email = lower($2), pending_email = NULL, email_verified_at = now(),
		    status = CASE WHEN status = 'unverified' THEN 'active' ELSE status END,
		    updated_at = now()
		WHERE id = $1::uuid`, userID, email)
	return err
}

func insertToken(ctx context.Context, db DBTX, userID string, purpose Purpose, hash, targetEmail string, expires time.Time) error {
	_, err := db.Exec(ctx, `
		INSERT INTO auth_tokens (user_id, purpose, token_hash, target_email, expires_at)
		VALUES ($1::uuid, $2, $3, NULLIF($4, ''), $5)`,
		userID, string(purpose), hash, targetEmail, expires)
	return err
}

func invalidateTokens(ctx context.Context, db DBTX, userID string, purpose Purpose) error {
	_, err := db.Exec(ctx, `
		UPDATE auth_tokens SET used_at = now()
		WHERE user_id = $1::uuid AND purpose = $2 AND used_at IS NULL`, userID, string(purpose))
	return err
}

func latestToken(ctx context.Context, db DBTX, userID string, purpose Purpose) (tokenRow, error) {
	var t tokenRow
	err := db.QueryRow(ctx, `
		SELECT id::text, token_hash, attempts, expires_at, used_at, COALESCE(target_email, ''), created_at
		FROM auth_tokens
		WHERE user_id = $1::uuid AND purpose = $2
		ORDER BY created_at DESC
		LIMIT 1`, userID, string(purpose)).Scan(
		&t.ID, &t.Hash, &t.Attempts, &t.ExpiresAt, &t.UsedAt, &t.TargetEmail, &t.CreatedAt)
	return t, err
}

func incrementTokenAttempts(ctx context.Context, db DBTX, tokenID string) error {
	_, err := db.Exec(ctx, `UPDATE auth_tokens SET attempts = attempts + 1 WHERE id = $1::uuid`, tokenID)
	return err
}

func consumeToken(ctx context.Context, db DBTX, tokenID string) error {
	_, err := db.Exec(ctx, `UPDATE auth_tokens SET used_at = now() WHERE id = $1::uuid`, tokenID)
	return err
}

func insertSession(ctx context.Context, db DBTX, userID, familyID, accessHash string, accessExp time.Time, refreshHash string, refreshExp time.Time, meta Meta) (string, error) {
	var id string
	err := db.QueryRow(ctx, `
		INSERT INTO auth_sessions
			(user_id, family_id, access_hash, access_expires_at, refresh_hash, refresh_expires_at, ip, user_agent, last_used_at)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, NULLIF($7, '')::inet, NULLIF($8, ''), now())
		RETURNING id::text`,
		userID, familyID, accessHash, accessExp, refreshHash, refreshExp, meta.IP, meta.UserAgent).Scan(&id)
	return id, err
}

func findSessionByAccess(ctx context.Context, db DBTX, hash string) (sessionRow, error) {
	return scanSession(db.QueryRow(ctx, `
		SELECT s.id::text, s.user_id::text, s.family_id::text, s.refresh_expires_at, s.revoked_at, `+accountColumns+`
		FROM auth_sessions s
		JOIN users u ON u.id = s.user_id
		JOIN tenants t ON t.id = u.tenant_id
		WHERE s.access_hash = $1 AND s.revoked_at IS NULL
		  AND s.access_expires_at > now() AND u.deleted_at IS NULL`, hash))
}

func findSessionByRefresh(ctx context.Context, db DBTX, hash string) (sessionRow, error) {
	return scanSession(db.QueryRow(ctx, `
		SELECT s.id::text, s.user_id::text, s.family_id::text, s.refresh_expires_at, s.revoked_at, `+accountColumns+`
		FROM auth_sessions s
		JOIN users u ON u.id = s.user_id
		JOIN tenants t ON t.id = u.tenant_id
		WHERE s.refresh_hash = $1 AND u.deleted_at IS NULL
		FOR UPDATE OF s`, hash))
}

func scanSession(row pgx.Row) (sessionRow, error) {
	var s sessionRow
	var a account
	err := row.Scan(
		&s.ID, &s.UserID, &s.FamilyID, &s.RefreshExpiresAt, &s.RevokedAt,
		&a.User.ID, &a.User.TenantID, &a.User.Name, &a.User.Email, &a.User.PendingEmail,
		&a.PasswordHash, &a.User.Role, &a.User.Status, &a.User.EmailVerifiedAt, &a.User.CreatedAt,
		&a.Tenant.ID, &a.Tenant.Name, &a.Tenant.Status, &a.Tenant.Timezone,
	)
	s.Account = a
	return s, err
}

func revokeFamily(ctx context.Context, db DBTX, familyID string) error {
	_, err := db.Exec(ctx, `UPDATE auth_sessions SET revoked_at = now() WHERE family_id = $1::uuid AND revoked_at IS NULL`, familyID)
	return err
}

func listSessions(ctx context.Context, db DBTX, userID string) ([]SessionInfo, error) {
	rows, err := db.Query(ctx, `
		SELECT id::text, COALESCE(host(ip), ''), COALESCE(user_agent, ''), created_at, last_used_at
		FROM auth_sessions
		WHERE user_id = $1::uuid AND revoked_at IS NULL AND refresh_expires_at > now()
		ORDER BY last_used_at DESC NULLS LAST, created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	sessions := make([]SessionInfo, 0)
	for rows.Next() {
		var s SessionInfo
		if err := rows.Scan(&s.ID, &s.IP, &s.UserAgent, &s.CreatedAt, &s.LastUsedAt); err != nil {
			return nil, err
		}
		sessions = append(sessions, s)
	}
	return sessions, rows.Err()
}

func revokeSession(ctx context.Context, db DBTX, userID, sessionID string) (bool, error) {
	tag, err := db.Exec(ctx, `
		UPDATE auth_sessions SET revoked_at = now()
		WHERE id = $2::uuid AND user_id = $1::uuid AND revoked_at IS NULL`, userID, sessionID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func revokeOtherSessions(ctx context.Context, db DBTX, userID, keepSessionID string) error {
	_, err := db.Exec(ctx, `
		UPDATE auth_sessions SET revoked_at = now()
		WHERE user_id = $1::uuid AND revoked_at IS NULL AND id <> $2::uuid`, userID, keepSessionID)
	return err
}

func revokeAllSessions(ctx context.Context, db DBTX, userID string) error {
	_, err := db.Exec(ctx, `UPDATE auth_sessions SET revoked_at = now() WHERE user_id = $1::uuid AND revoked_at IS NULL`, userID)
	return err
}

func markSessionReplaced(ctx context.Context, db DBTX, oldID, newID string) error {
	_, err := db.Exec(ctx, `
		UPDATE auth_sessions SET revoked_at = now(), replaced_by = $2::uuid
		WHERE id = $1::uuid`, oldID, newID)
	return err
}

func touchSession(ctx context.Context, db DBTX, sessionID string) error {
	_, err := db.Exec(ctx, `
		UPDATE auth_sessions SET last_used_at = now()
		WHERE id = $1::uuid AND (last_used_at IS NULL OR last_used_at < now() - interval '5 minutes')`, sessionID)
	return err
}

func insertAudit(ctx context.Context, db DBTX, tenantID string, actorType string, actorID, action, resourceType, resourceID, ip, requestID, reason string) error {
	return audit.Insert(ctx, db, audit.Entry{
		TenantID:     tenantID,
		ActorType:    actorType,
		ActorID:      actorID,
		Action:       action,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		IP:           ip,
		RequestID:    requestID,
		Reason:       reason,
	})
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
