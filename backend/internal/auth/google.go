package auth

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	googleAuthURL    = "https://accounts.google.com/o/oauth2/v2/auth"
	oauthStateCookie = "notify_oauth_state"
)

// googleTokenURL dan googleUserURL adalah variabel (bukan konstanta)
// supaya test dapat mengarahkan exchange OAuth ke server palsu lokal
// tanpa mengubah permukaan publik Service.
var (
	googleTokenURL = "https://oauth2.googleapis.com/token"
	googleUserURL  = "https://www.googleapis.com/oauth2/v3/userinfo"
)

type googleProfile struct {
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
}

func (s *Service) GoogleAuthURL(state string) string {
	q := url.Values{
		"client_id":     {s.opts.Google.ClientID},
		"redirect_uri":  {s.opts.Google.RedirectURL},
		"response_type": {"code"},
		"scope":         {"openid email profile"},
		"state":         {state},
		"prompt":        {"select_account"},
	}
	return googleAuthURL + "?" + q.Encode()
}

func (s *Service) LoginWithGoogle(ctx context.Context, code string, meta Meta) (Result, error) {
	if !s.opts.Google.Configured() {
		return Result{}, ErrSSONotConfigured
	}
	if strings.TrimSpace(code) == "" {
		return Result{}, ErrSSOFailed
	}
	if err := s.checkLimit(ctx, "google:"+meta.IP, 20, 15*time.Minute); err != nil {
		return Result{}, err
	}

	profile, err := s.fetchGoogleProfile(ctx, code)
	if err != nil {
		return Result{}, err
	}
	if !profile.EmailVerified {
		return Result{}, ErrSSOEmail
	}
	email, err := normalizeEmail(profile.Email)
	if err != nil {
		return Result{}, ErrSSOEmail
	}
	name := googleDisplayName(profile.Name, email)

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Result{}, err
	}
	defer tx.Rollback(ctx)

	acc, err := findAccountByEmail(ctx, tx, email)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		raw, err := newToken()
		if err != nil {
			return Result{}, err
		}
		hash, err := HashPassword(raw)
		if err != nil {
			return Result{}, err
		}
		tenantID, err := createTenant(ctx, tx, name+" Workspace")
		if err != nil {
			return Result{}, err
		}
		userID, err := createUser(ctx, tx, tenantID, name, email, hash, true)
		if err != nil {
			if isUniqueViolation(err) {
				return Result{}, ErrEmailUsed
			}
			return Result{}, err
		}
		s.audit(ctx, tx, tenantID, userID, "auth.google_register", "user", userID, meta, "")
		acc, err = findAccountByID(ctx, tx, userID)
		if err != nil {
			return Result{}, err
		}
	case err != nil:
		return Result{}, err
	default:
		if err := statusError(acc); err != nil {
			return Result{}, err
		}
		if acc.User.EmailVerifiedAt == nil || acc.User.Status == "unverified" {
			if err := markEmailVerified(ctx, tx, acc.User.ID, email); err != nil {
				return Result{}, err
			}
			raw, err := newToken()
			if err != nil {
				return Result{}, err
			}
			hash, err := HashPassword(raw)
			if err != nil {
				return Result{}, err
			}
			if err := updateUserPassword(ctx, tx, acc.User.ID, hash); err != nil {
				return Result{}, err
			}
			if err := revokeAllSessions(ctx, tx, acc.User.ID); err != nil {
				return Result{}, err
			}
			s.audit(ctx, tx, acc.Tenant.ID, acc.User.ID, "auth.google_claim", "user", acc.User.ID, meta, "unverified account claimed via google; password rotated")
			acc, err = findAccountByID(ctx, tx, acc.User.ID)
			if err != nil {
				return Result{}, err
			}
		}
	}

	if err := s.grantSuperAdmin(ctx, tx, &acc, meta); err != nil {
		return Result{}, err
	}

	tokens, _, err := s.issueSession(ctx, tx, acc.User.ID, newUUID(), meta)
	if err != nil {
		return Result{}, err
	}
	s.audit(ctx, tx, acc.Tenant.ID, acc.User.ID, "auth.google_login", "user", acc.User.ID, meta, "")
	if err := tx.Commit(ctx); err != nil {
		return Result{}, err
	}
	return Result{User: acc.User, Tenant: acc.Tenant, Tokens: tokens}, nil
}

func googleDisplayName(raw, email string) string {
	if name, err := normalizeName(strings.TrimSpace(raw)); err == nil {
		return name
	}
	local, _, _ := strings.Cut(email, "@")
	if name, err := normalizeName(local); err == nil {
		return name
	}
	return "Pengguna"
}

func (s *Service) fetchGoogleProfile(ctx context.Context, code string) (googleProfile, error) {
	form := url.Values{
		"code":          {code},
		"client_id":     {s.opts.Google.ClientID},
		"client_secret": {s.opts.Google.ClientSecret},
		"redirect_uri":  {s.opts.Google.RedirectURL},
		"grant_type":    {"authorization_code"},
	}

	client := &http.Client{Timeout: 15 * time.Second}
	tokenReq, err := http.NewRequestWithContext(ctx, http.MethodPost, googleTokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return googleProfile{}, err
	}
	tokenReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	var token struct {
		AccessToken string `json:"access_token"`
	}
	if err := doJSON(client, tokenReq, &token); err != nil || token.AccessToken == "" {
		s.log.Error("google token exchange failed", "error", err)
		return googleProfile{}, ErrSSOFailed
	}

	userReq, err := http.NewRequestWithContext(ctx, http.MethodGet, googleUserURL, nil)
	if err != nil {
		return googleProfile{}, err
	}
	userReq.Header.Set("Authorization", "Bearer "+token.AccessToken)

	var profile googleProfile
	if err := doJSON(client, userReq, &profile); err != nil {
		s.log.Error("google userinfo failed", "error", err)
		return googleProfile{}, ErrSSOFailed
	}
	return profile, nil
}

func doJSON(client *http.Client, req *http.Request, dst any) error {
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return err
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return errors.New(res.Status)
	}
	return json.Unmarshal(body, dst)
}
