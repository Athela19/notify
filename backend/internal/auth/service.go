package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/audit"
	"notifwa/internal/auth/mailer"
	"notifwa/internal/limits"
)

type Options struct {
	Pepper           string
	OTPTTL           time.Duration
	OTPMaxAttempts   int
	AccessTTL        time.Duration
	RefreshTTL       time.Duration
	Google           GoogleConfig
	SuperAdminEmails []string
}

type GoogleConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

func (g GoogleConfig) Configured() bool {
	return g.ClientID != "" && g.ClientSecret != "" && g.RedirectURL != ""
}

type Service struct {
	pool        *pgxpool.Pool
	mail        mailer.Mailer
	opts        Options
	limiter     *limits.RateLimiter
	log         *slog.Logger
	dummy       string
	superAdmins map[string]bool
}

func New(pool *pgxpool.Pool, m mailer.Mailer, opts Options, log *slog.Logger) (*Service, error) {
	if strings.TrimSpace(opts.Pepper) == "" {
		return nil, errors.New("OTP_PEPPER wajib diisi")
	}
	if opts.OTPTTL <= 0 {
		opts.OTPTTL = 10 * time.Minute
	}
	if opts.OTPMaxAttempts <= 0 {
		opts.OTPMaxAttempts = 5
	}
	if opts.AccessTTL <= 0 {
		opts.AccessTTL = 15 * time.Minute
	}
	if opts.RefreshTTL <= 0 {
		opts.RefreshTTL = 30 * 24 * time.Hour
	}

	dummy, err := HashPassword("notify-timing-equalizer")
	if err != nil {
		return nil, err
	}

	superAdmins := make(map[string]bool, len(opts.SuperAdminEmails))
	for _, email := range opts.SuperAdminEmails {
		if normalized := strings.ToLower(strings.TrimSpace(email)); normalized != "" {
			superAdmins[normalized] = true
		}
	}

	return &Service{
		pool:        pool,
		mail:        m,
		opts:        opts,
		limiter:     limits.NewRateLimiter(pool, log),
		log:         log,
		dummy:       dummy,
		superAdmins: superAdmins,
	}, nil
}

func (s *Service) grantSuperAdmin(ctx context.Context, db DBTX, acc *account, meta Meta) error {
	if acc.User.Role == "super_admin" || !s.superAdmins[strings.ToLower(strings.TrimSpace(acc.User.Email))] {
		return nil
	}
	tag, err := db.Exec(ctx, `UPDATE users SET role = 'super_admin' WHERE id = $1::uuid AND role <> 'super_admin'`, acc.User.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return nil
	}
	acc.User.Role = "super_admin"
	audit.BestEffort(ctx, s.log, db, audit.Entry{
		TenantID: acc.Tenant.ID, ActorType: "admin", ActorID: acc.User.ID,
		Action: "admin.role_granted", ResourceType: "user", ResourceID: acc.User.ID,
		IP: meta.IP, RequestID: meta.RequestID, Reason: "bootstrap SUPER_ADMIN_EMAILS",
	})
	return nil
}

type RegisterInput struct {
	Name     string
	Email    string
	Password string
}

type LoginInput struct {
	Email    string
	Password string
}

type VerifyInput struct {
	Email string
	Code  string
}

type ResetInput struct {
	Email       string
	Code        string
	NewPassword string
}

type UpdateInput struct {
	Name            string
	CurrentPassword string
	NewPassword     string
	NewEmail        string
}

func (s *Service) Register(ctx context.Context, in RegisterInput, meta Meta) (User, error) {
	if err := s.checkLimit(ctx, "register:"+meta.IP, 10, time.Hour); err != nil {
		return User{}, err
	}

	name, err := normalizeName(in.Name)
	if err != nil {
		return User{}, err
	}
	email, err := normalizeEmail(in.Email)
	if err != nil {
		return User{}, err
	}
	if err := validatePassword(in.Password, email, name); err != nil {
		return User{}, err
	}

	hash, err := HashPassword(in.Password)
	if err != nil {
		return User{}, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return User{}, err
	}
	defer tx.Rollback(ctx)

	taken, err := emailTaken(ctx, tx, email, "")
	if err != nil {
		return User{}, err
	}
	if taken {
		existing, findErr := findAccountByEmail(ctx, tx, email)
		if findErr != nil && !errors.Is(findErr, pgx.ErrNoRows) {
			return User{}, findErr
		}
		if findErr == nil && existing.User.EmailVerifiedAt == nil && VerifyPassword(existing.PasswordHash, in.Password) {
			if err := statusError(existing); err != nil {
				return User{}, err
			}
			code, err := s.issueOTP(ctx, tx, existing.User.ID, PurposeVerifyEmail, "")
			if err != nil {
				return User{}, err
			}
			if err := s.sendOTP(ctx, email, code, PurposeVerifyEmail); err != nil {
				return User{}, emailError("register", err)
			}
			s.audit(ctx, tx, existing.Tenant.ID, existing.User.ID, "auth.register", "user", existing.User.ID, meta, "unverified re-register")
			if err := tx.Commit(ctx); err != nil {
				return User{}, err
			}
			return existing.User, nil
		}
		return User{}, ErrEmailUsed
	}

	tenantID, err := createTenant(ctx, tx, name+" Workspace")
	if err != nil {
		return User{}, err
	}
	userID, err := createUser(ctx, tx, tenantID, name, email, hash, false)
	if err != nil {
		if isUniqueViolation(err) {
			return User{}, ErrEmailUsed
		}
		return User{}, err
	}
	grantTarget := account{User: User{ID: userID, TenantID: tenantID, Email: email}, Tenant: Tenant{ID: tenantID}}
	if err := s.grantSuperAdmin(ctx, tx, &grantTarget, meta); err != nil {
		return User{}, err
	}

	code, err := s.issueOTP(ctx, tx, userID, PurposeVerifyEmail, "")
	if err != nil {
		return User{}, err
	}
	if err := s.sendOTP(ctx, email, code, PurposeVerifyEmail); err != nil {
		return User{}, emailError("register", err)
	}
	s.audit(ctx, tx, tenantID, userID, "auth.register", "user", userID, meta, "")

	if err := tx.Commit(ctx); err != nil {
		return User{}, err
	}

	acc, err := findAccountByID(ctx, s.pool, userID)
	if err != nil {
		return User{}, err
	}
	return acc.User, nil
}

func (s *Service) VerifyEmail(ctx context.Context, in VerifyInput, meta Meta) (Result, error) {
	if err := s.checkLimit(ctx, "otp:"+meta.IP, 30, 15*time.Minute); err != nil {
		return Result{}, err
	}

	email, err := normalizeEmail(in.Email)
	if err != nil {
		return Result{}, err
	}
	if !validCode(in.Code) {
		return Result{}, invalid("otp", "Kode OTP harus 6 digit.")
	}

	purpose := PurposeVerifyEmail
	acc, err := findAccountByEmail(ctx, s.pool, email)
	if errors.Is(err, pgx.ErrNoRows) {
		purpose = PurposeChangeEmail
		acc, err = findAccountByPendingEmail(ctx, s.pool, email)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return Result{}, ErrInvalidOTP
	}
	if err != nil {
		return Result{}, err
	}
	if err := statusError(acc); err != nil {
		return Result{}, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Result{}, err
	}
	defer tx.Rollback(ctx)

	target := ""
	if purpose == PurposeChangeEmail {
		target = email
	}
	if err := s.consumeOTP(ctx, tx, acc.User.ID, purpose, in.Code, target); err != nil {
		if errors.Is(err, ErrInvalidOTP) || errors.Is(err, ErrTooManyAttempts) {
			_ = tx.Commit(ctx)
		}
		return Result{}, err
	}

	if err := markEmailVerified(ctx, tx, acc.User.ID, email); err != nil {
		return Result{}, err
	}
	if err := revokeAllSessions(ctx, tx, acc.User.ID); err != nil {
		return Result{}, err
	}
	if err := s.grantSuperAdmin(ctx, tx, &acc, meta); err != nil {
		return Result{}, err
	}

	tokens, _, err := s.issueSession(ctx, tx, acc.User.ID, newUUID(), meta)
	if err != nil {
		return Result{}, err
	}

	action := "auth.verify_email"
	if purpose == PurposeChangeEmail {
		action = "auth.email_changed"
	}
	s.audit(ctx, tx, acc.Tenant.ID, acc.User.ID, action, "user", acc.User.ID, meta, "")

	if err := tx.Commit(ctx); err != nil {
		return Result{}, err
	}

	acc, err = findAccountByID(ctx, s.pool, acc.User.ID)
	if err != nil {
		return Result{}, err
	}
	return Result{User: acc.User, Tenant: acc.Tenant, Tokens: tokens}, nil
}

func (s *Service) ResendVerification(ctx context.Context, rawEmail string, meta Meta) error {
	email, err := normalizeEmail(rawEmail)
	if err != nil {
		return err
	}
	if err := s.checkLimit(ctx, "resend-ip:"+meta.IP, 5, time.Hour); err != nil {
		return err
	}

	purpose := PurposeVerifyEmail
	target := email
	acc, err := findAccountByEmail(ctx, s.pool, email)
	if errors.Is(err, pgx.ErrNoRows) {
		purpose = PurposeChangeEmail
		acc, err = findAccountByPendingEmail(ctx, s.pool, email)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if purpose == PurposeVerifyEmail && acc.User.EmailVerifiedAt != nil {
		return nil
	}

	latest, err := latestToken(ctx, s.pool, acc.User.ID, purpose)
	if err == nil && time.Since(latest.CreatedAt) < time.Minute {
		return RateLimitError{
			RetryAfter: time.Minute - time.Since(latest.CreatedAt),
			Limit:      1,
			Remaining:  0,
		}
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	code, err := s.issueOTP(ctx, tx, acc.User.ID, purpose, target)
	if err != nil {
		return err
	}
	if err := s.sendOTP(ctx, target, code, purpose); err != nil {
		return emailError("resend_verification", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return nil
}

func (s *Service) Login(ctx context.Context, in LoginInput, meta Meta) (Result, error) {
	email, err := normalizeEmail(in.Email)
	if err != nil {
		return Result{}, err
	}
	if in.Password == "" {
		return Result{}, invalid("password", "Password wajib diisi.")
	}

	key := "login:" + meta.IP + "|" + email
	if count, err := s.limiter.SlidingCount(ctx, key, 15*time.Minute); err != nil {
		s.log.Warn("auth login rate limit gagal, fail-open", "error", err)
	} else if count >= 5 {
		return Result{}, RateLimitError{RetryAfter: 15 * time.Minute, Limit: 5, Remaining: 0}
	}

	acc, err := findAccountByEmail(ctx, s.pool, email)
	if errors.Is(err, pgx.ErrNoRows) {
		VerifyPassword(s.dummy, in.Password)
		_ = s.limiter.RecordHit(ctx, key)
		return Result{}, ErrInvalidCredentials
	}
	if err != nil {
		return Result{}, err
	}

	if !VerifyPassword(acc.PasswordHash, in.Password) {
		_ = s.limiter.RecordHit(ctx, key)
		return Result{}, ErrInvalidCredentials
	}
	if err := statusError(acc); err != nil {
		return Result{}, err
	}
	if acc.User.Status == "unverified" || acc.User.EmailVerifiedAt == nil {
		return Result{}, ErrEmailNotVerified
	}
	_ = s.limiter.ResetBucket(ctx, key)

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Result{}, err
	}
	defer tx.Rollback(ctx)

	if err := s.grantSuperAdmin(ctx, tx, &acc, meta); err != nil {
		return Result{}, err
	}
	tokens, _, err := s.issueSession(ctx, tx, acc.User.ID, newUUID(), meta)
	if err != nil {
		return Result{}, err
	}
	s.audit(ctx, tx, acc.Tenant.ID, acc.User.ID, "auth.login", "user", acc.User.ID, meta, "")

	if err := tx.Commit(ctx); err != nil {
		return Result{}, err
	}
	return Result{User: acc.User, Tenant: acc.Tenant, Tokens: tokens}, nil
}

func (s *Service) Refresh(ctx context.Context, token string, meta Meta) (Result, error) {
	if token == "" {
		return Result{}, ErrUnauthorized
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Result{}, err
	}
	defer tx.Rollback(ctx)

	row, err := findSessionByRefresh(ctx, tx, hashToken(token))
	if errors.Is(err, pgx.ErrNoRows) {
		return Result{}, ErrUnauthorized
	}
	if err != nil {
		return Result{}, err
	}

	if row.RevokedAt != nil || time.Now().After(row.RefreshExpiresAt) {
		if row.RevokedAt != nil {
			_ = revokeFamily(ctx, tx, row.FamilyID)
			s.audit(ctx, tx, row.Account.Tenant.ID, row.UserID, "auth.refresh_reuse", "auth_session", row.ID, meta, "reuse detected")
		}
		if err := tx.Commit(ctx); err != nil {
			return Result{}, err
		}
		return Result{}, ErrUnauthorized
	}

	if err := statusError(row.Account); err != nil {
		return Result{}, err
	}
	if err := s.grantSuperAdmin(ctx, tx, &row.Account, meta); err != nil {
		return Result{}, err
	}

	tokens, newID, err := s.issueSession(ctx, tx, row.UserID, row.FamilyID, meta)
	if err != nil {
		return Result{}, err
	}
	if err := markSessionReplaced(ctx, tx, row.ID, newID); err != nil {
		return Result{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return Result{}, err
	}
	return Result{User: row.Account.User, Tenant: row.Account.Tenant, Tokens: tokens}, nil
}

func (s *Service) Logout(ctx context.Context, accessToken, refreshToken string, meta Meta) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var row sessionRow
	found := false

	if accessToken != "" {
		row, err = findSessionByAccess(ctx, tx, hashToken(accessToken))
		found = err == nil
	}
	if !found && refreshToken != "" {
		row, err = findSessionByRefresh(ctx, tx, hashToken(refreshToken))
		found = err == nil
	}
	if !found {
		return tx.Commit(ctx)
	}

	if err := revokeFamily(ctx, tx, row.FamilyID); err != nil {
		return err
	}
	s.audit(ctx, tx, row.Account.Tenant.ID, row.UserID, "auth.logout", "auth_session", row.ID, meta, "")
	return tx.Commit(ctx)
}

func (s *Service) Authenticate(ctx context.Context, accessToken string, meta Meta) (Session, User, Tenant, error) {
	if accessToken == "" {
		return Session{}, User{}, Tenant{}, ErrUnauthorized
	}

	row, err := findSessionByAccess(ctx, s.pool, hashToken(accessToken))
	if errors.Is(err, pgx.ErrNoRows) {
		return Session{}, User{}, Tenant{}, ErrUnauthorized
	}
	if err != nil {
		return Session{}, User{}, Tenant{}, err
	}
	if err := statusError(row.Account); err != nil {
		return Session{}, User{}, Tenant{}, err
	}

	_ = touchSession(ctx, s.pool, row.ID)
	return Session{ID: row.ID, UserID: row.UserID, FamilyID: row.FamilyID}, row.Account.User, row.Account.Tenant, nil
}

func (s *Service) ListSessions(ctx context.Context, userID, currentID string) ([]SessionInfo, error) {
	sessions, err := listSessions(ctx, s.pool, userID)
	if err != nil {
		return nil, err
	}
	for i := range sessions {
		sessions[i].Current = sessions[i].ID == currentID
	}
	return sessions, nil
}

func (s *Service) RevokeSession(ctx context.Context, userID, tenantID, sessionID string, meta Meta) error {
	if !validUUID(sessionID) {
		return ErrNotFound
	}
	revoked, err := revokeSession(ctx, s.pool, userID, sessionID)
	if err != nil {
		return err
	}
	if !revoked {
		return ErrNotFound
	}
	s.audit(ctx, s.pool, tenantID, userID, "auth.session_revoke", "auth_session", sessionID, meta, "")
	return nil
}

func (s *Service) LogoutAllDevices(ctx context.Context, userID, tenantID, currentSessionID string, meta Meta) error {
	if err := revokeOtherSessions(ctx, s.pool, userID, currentSessionID); err != nil {
		return err
	}
	s.audit(ctx, s.pool, tenantID, userID, "auth.logout_all_devices", "auth_session", currentSessionID, meta, "")
	return nil
}

func (s *Service) UpdateProfile(ctx context.Context, session Session, in UpdateInput, meta Meta) (User, bool, error) {
	acc, err := findAccountByID(ctx, s.pool, session.UserID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return User{}, false, ErrNotFound
		}
		return User{}, false, err
	}

	name := acc.User.Name
	if strings.TrimSpace(in.Name) != "" && strings.TrimSpace(in.Name) != acc.User.Name {
		name, err = normalizeName(in.Name)
		if err != nil {
			return User{}, false, err
		}
	}

	changePassword := in.NewPassword != ""
	changeEmail := strings.TrimSpace(in.NewEmail) != ""
	if !changePassword && !changeEmail && name == acc.User.Name {
		return User{}, false, invalid("name", "Tidak ada perubahan.")
	}
	if (changePassword || changeEmail) && in.CurrentPassword == "" {
		return User{}, false, invalid("current_password", "Password saat ini wajib diisi.")
	}
	if changePassword || changeEmail {
		if !VerifyPassword(acc.PasswordHash, in.CurrentPassword) {
			return User{}, false, invalid("current_password", "Password saat ini salah.")
		}
	}
	if changePassword {
		if err := validatePassword(in.NewPassword, acc.User.Email, name); err != nil {
			return User{}, false, err
		}
	}

	var newEmail string
	if changeEmail {
		newEmail, err = normalizeEmail(in.NewEmail)
		if err != nil {
			return User{}, false, err
		}
		if strings.EqualFold(newEmail, acc.User.Email) {
			return User{}, false, invalid("new_email", "Email baru harus berbeda.")
		}
		taken, err := emailTaken(ctx, s.pool, newEmail, acc.User.ID)
		if err != nil {
			return User{}, false, err
		}
		if taken {
			return User{}, false, ErrEmailUsed
		}
		if err := s.checkLimit(ctx, "email-change:"+acc.User.ID, 5, time.Hour); err != nil {
			return User{}, false, err
		}
	}

	newPasswordHash := ""
	if changePassword {
		newPasswordHash, err = HashPassword(in.NewPassword)
		if err != nil {
			return User{}, false, err
		}
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return User{}, false, err
	}
	defer tx.Rollback(ctx)

	var code string
	if name != acc.User.Name {
		if err := updateUserName(ctx, tx, acc.User.ID, name); err != nil {
			return User{}, false, err
		}
	}
	if changePassword {
		if err := updateUserPassword(ctx, tx, acc.User.ID, newPasswordHash); err != nil {
			return User{}, false, err
		}
		if err := revokeOtherSessions(ctx, tx, acc.User.ID, session.ID); err != nil {
			return User{}, false, err
		}
		s.audit(ctx, tx, acc.Tenant.ID, acc.User.ID, "auth.password_change", "user", acc.User.ID, meta, "")
	}
	if changeEmail {
		if err := setPendingEmail(ctx, tx, acc.User.ID, newEmail); err != nil {
			if isUniqueViolation(err) {
				return User{}, false, ErrEmailUsed
			}
			return User{}, false, err
		}
		code, err = s.issueOTP(ctx, tx, acc.User.ID, PurposeChangeEmail, newEmail)
		if err != nil {
			return User{}, false, err
		}
		s.audit(ctx, tx, acc.Tenant.ID, acc.User.ID, "auth.email_change_requested", "user", acc.User.ID, meta, newEmail)
	}
	if name != acc.User.Name {
		s.audit(ctx, tx, acc.Tenant.ID, acc.User.ID, "auth.profile_update", "user", acc.User.ID, meta, "")
	}

	if err := tx.Commit(ctx); err != nil {
		return User{}, false, err
	}

	if changeEmail {
		if err := s.sendOTP(ctx, newEmail, code, PurposeChangeEmail); err != nil {
			return User{}, true, emailError("change_email", err)
		}
	}

	acc, err = findAccountByID(ctx, s.pool, acc.User.ID)
	if err != nil {
		return User{}, changeEmail, err
	}
	return acc.User, changeEmail, nil
}

func (s *Service) ForgotPassword(ctx context.Context, rawEmail string, meta Meta) error {
	email, err := normalizeEmail(rawEmail)
	if err != nil {
		return err
	}
	if err := s.checkLimit(ctx, "forgot-ip:"+meta.IP, 10, time.Hour); err != nil {
		return err
	}
	if err := s.checkLimit(ctx, "forgot:"+email, 3, time.Hour); err != nil {
		return err
	}

	acc, err := findAccountByEmail(ctx, s.pool, email)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := statusError(acc); err != nil {
		return nil
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	code, err := s.issueOTP(ctx, tx, acc.User.ID, PurposeResetPassword, "")
	if err != nil {
		return err
	}
	if err := s.sendOTP(ctx, email, code, PurposeResetPassword); err != nil {
		return emailError("forgot_password", err)
	}
	s.audit(ctx, tx, acc.Tenant.ID, acc.User.ID, "auth.password_reset_requested", "user", acc.User.ID, meta, "")

	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return nil
}

func emailError(operation string, err error) error {
	return fmt.Errorf("%w (%s): %w", ErrEmailUnavailable, operation, err)
}

func (s *Service) ResetPassword(ctx context.Context, in ResetInput, meta Meta) error {
	email, err := normalizeEmail(in.Email)
	if err != nil {
		return err
	}
	if !validCode(in.Code) {
		return invalid("otp", "Kode OTP harus 6 digit.")
	}
	if err := s.checkLimit(ctx, "reset:"+meta.IP, 20, 15*time.Minute); err != nil {
		return err
	}

	acc, err := findAccountByEmail(ctx, s.pool, email)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrInvalidOTP
	}
	if err != nil {
		return err
	}
	if err := validatePassword(in.NewPassword, email, acc.User.Name); err != nil {
		return err
	}

	hash, err := HashPassword(in.NewPassword)
	if err != nil {
		return err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if err := s.consumeOTP(ctx, tx, acc.User.ID, PurposeResetPassword, in.Code, ""); err != nil {
		if errors.Is(err, ErrInvalidOTP) || errors.Is(err, ErrTooManyAttempts) {
			_ = tx.Commit(ctx)
		}
		return err
	}
	if err := updateUserPassword(ctx, tx, acc.User.ID, hash); err != nil {
		return err
	}
	if err := revokeAllSessions(ctx, tx, acc.User.ID); err != nil {
		return err
	}
	s.audit(ctx, tx, acc.Tenant.ID, acc.User.ID, "auth.password_reset", "user", acc.User.ID, meta, "")

	return tx.Commit(ctx)
}

func (s *Service) issueSession(ctx context.Context, db DBTX, userID, familyID string, meta Meta) (Tokens, string, error) {
	access, err := newToken()
	if err != nil {
		return Tokens{}, "", err
	}
	refresh, err := newToken()
	if err != nil {
		return Tokens{}, "", err
	}
	csrf, err := newToken()
	if err != nil {
		return Tokens{}, "", err
	}

	now := time.Now()
	tokens := Tokens{Access: access, Refresh: refresh, CSRF: csrf}

	id, err := insertSession(ctx, db, userID, familyID, hashToken(access), now.Add(s.opts.AccessTTL), hashToken(refresh), now.Add(s.opts.RefreshTTL), meta)
	if err != nil {
		return Tokens{}, "", err
	}
	return tokens, id, nil
}

func (s *Service) issueOTP(ctx context.Context, db DBTX, userID string, purpose Purpose, targetEmail string) (string, error) {
	if err := invalidateTokens(ctx, db, userID, purpose); err != nil {
		return "", err
	}
	code, err := newOTP()
	if err != nil {
		return "", err
	}
	if err := insertToken(ctx, db, userID, purpose, hashOTP(s.opts.Pepper, code), targetEmail, time.Now().Add(s.opts.OTPTTL)); err != nil {
		return "", err
	}
	return code, nil
}

func (s *Service) consumeOTP(ctx context.Context, db DBTX, userID string, purpose Purpose, code, targetEmail string) error {
	tok, err := latestToken(ctx, db, userID, purpose)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrInvalidOTP
	}
	if err != nil {
		return err
	}
	if tok.UsedAt != nil || time.Now().After(tok.ExpiresAt) {
		return ErrInvalidOTP
	}
	if tok.Attempts >= s.opts.OTPMaxAttempts {
		return ErrTooManyAttempts
	}
	if targetEmail != "" && !strings.EqualFold(tok.TargetEmail, targetEmail) {
		return ErrInvalidOTP
	}
	if !matchOTP(s.opts.Pepper, code, tok.Hash) {
		_ = incrementTokenAttempts(ctx, db, tok.ID)
		if tok.Attempts+1 >= s.opts.OTPMaxAttempts {
			return ErrTooManyAttempts
		}
		return ErrInvalidOTP
	}
	return consumeToken(ctx, db, tok.ID)
}

func (s *Service) sendOTP(ctx context.Context, to, code string, purpose Purpose) error {
	kind := mailer.KindVerifyEmail
	switch purpose {
	case PurposeChangeEmail:
		kind = mailer.KindChangeEmail
	case PurposeResetPassword:
		kind = mailer.KindResetPassword
	}
	sendCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	return s.mail.SendOTP(sendCtx, to, code, kind, s.opts.OTPTTL)
}

func (s *Service) checkLimit(ctx context.Context, key string, limit int, window time.Duration) error {
	res, err := s.limiter.Take(ctx, key, limit, window)
	if err != nil {
		s.log.Warn("auth rate limit gagal, fail-open", "key", key, "error", err)
		return nil
	}
	if res.Allowed {
		return nil
	}
	return RateLimitError{RetryAfter: res.Reset, Limit: limit, Remaining: res.Remaining}
}

func (s *Service) audit(ctx context.Context, db DBTX, tenantID, actorID, action, resourceType, resourceID string, meta Meta, reason string) {
	audit.BestEffort(ctx, s.log, db, audit.Entry{
		TenantID:     tenantID,
		ActorType:    "user",
		ActorID:      actorID,
		Action:       action,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		IP:           meta.IP,
		RequestID:    meta.RequestID,
		Reason:       reason,
	})
}

func statusError(a account) error {
	if a.User.Status == "suspended" || a.Tenant.Status == "suspended" {
		return ErrAccountSuspended
	}
	return nil
}

func normalizeEmail(raw string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(raw))
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || len(email) > 254 {
		return "", invalid("email", "Email tidak valid.")
	}
	parts := strings.SplitN(email, "@", 2)
	if len(parts) != 2 || parts[0] == "" || !strings.Contains(parts[1], ".") {
		return "", invalid("email", "Email tidak valid.")
	}
	return email, nil
}

func normalizeName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	n := utf8.RuneCountInString(name)
	if n < 2 || n > 100 {
		return "", invalid("name", "Nama harus 2-100 karakter.")
	}
	return name, nil
}

func validCode(code string) bool {
	if len(code) != 6 {
		return false
	}
	for _, r := range code {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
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
			if !isHex(c) {
				return false
			}
		}
	}
	return true
}

func isHex(r rune) bool {
	return (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')
}
