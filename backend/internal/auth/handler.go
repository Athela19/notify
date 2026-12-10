package auth

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"notifwa/internal/platform/httpapi"
)

type Handler struct {
	svc *Service
	cfg HTTPConfig
	log *slog.Logger
}

type registerRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type emailRequest struct {
	Email string `json:"email"`
}

type verifyRequest struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}

type resetRequest struct {
	Email       string `json:"email"`
	Code        string `json:"code"`
	NewPassword string `json:"new_password"`
}

type updateRequest struct {
	Name            string `json:"name"`
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
	NewEmail        string `json:"new_email"`
}

type sessionResponse struct {
	User      User   `json:"user"`
	Tenant    Tenant `json:"tenant"`
	CSRFToken string `json:"csrf_token"`
}

func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	var body registerRequest
	if !h.decode(w, r, &body) {
		return
	}

	user, err := h.svc.Register(r.Context(), RegisterInput{
		Name:     body.Name,
		Email:    body.Email,
		Password: body.Password,
	}, h.meta(r))
	if err != nil {
		h.fail(w, r, err)
		return
	}

	httpapi.WriteData(w, http.StatusCreated, map[string]any{"user": user}, nil)
}

func (h *Handler) verifyEmail(w http.ResponseWriter, r *http.Request) {
	var body verifyRequest
	if !h.decode(w, r, &body) {
		return
	}

	res, err := h.svc.VerifyEmail(r.Context(), VerifyInput{Email: body.Email, Code: body.Code}, h.meta(r))
	if err != nil {
		h.fail(w, r, err)
		return
	}

	h.setCookies(w, res.Tokens)
	httpapi.WriteData(w, http.StatusOK, sessionResponse{
		User:      res.User,
		Tenant:    res.Tenant,
		CSRFToken: res.Tokens.CSRF,
	}, nil)
}

func (h *Handler) resendVerification(w http.ResponseWriter, r *http.Request) {
	var body emailRequest
	if !h.decode(w, r, &body) {
		return
	}

	if err := h.svc.ResendVerification(r.Context(), body.Email, h.meta(r)); err != nil {
		h.fail(w, r, err)
		return
	}
	httpapi.WriteData(w, http.StatusAccepted, map[string]string{
		"message": "Jika email terdaftar, kode verifikasi baru telah dikirim.",
	}, nil)
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var body loginRequest
	if !h.decode(w, r, &body) {
		return
	}

	res, err := h.svc.Login(r.Context(), LoginInput{Email: body.Email, Password: body.Password}, h.meta(r))
	if err != nil {
		h.fail(w, r, err)
		return
	}

	h.setCookies(w, res.Tokens)
	httpapi.WriteData(w, http.StatusOK, sessionResponse{
		User:      res.User,
		Tenant:    res.Tenant,
		CSRFToken: res.Tokens.CSRF,
	}, nil)
}

func (h *Handler) googleStart(w http.ResponseWriter, r *http.Request) {
	if !h.svc.opts.Google.Configured() {
		h.redirectApp(w, r, "/login?error=sso_not_configured")
		return
	}

	state, err := newToken()
	if err != nil {
		h.log.Error("google oauth state failed", "error", err)
		h.redirectApp(w, r, "/login?error=sso_failed")
		return
	}

	h.cookie(w, oauthStateCookie, state, "/api/v1/auth/google", 10*time.Minute, true)
	http.Redirect(w, r, h.svc.GoogleAuthURL(state), http.StatusFound)
}

func (h *Handler) googleCallback(w http.ResponseWriter, r *http.Request) {
	state, want := r.URL.Query().Get("state"), cookie(r, oauthStateCookie)
	h.cookie(w, oauthStateCookie, "", "/api/v1/auth/google", -time.Second, true)

	if errParam := strings.TrimSpace(r.URL.Query().Get("error")); errParam != "" {
		code := "sso_failed"
		if errParam == "access_denied" {
			code = "sso_denied"
		}
		h.redirectApp(w, r, "/login?error="+code)
		return
	}
	if state == "" || want == "" || !constantTimeEqual(state, want) {
		h.redirectApp(w, r, "/login?error=sso_failed")
		return
	}

	res, err := h.svc.LoginWithGoogle(r.Context(), r.URL.Query().Get("code"), h.meta(r))
	if err != nil {
		h.logFailure(r, http.StatusUnauthorized, "SSO_FAILED", err, nil)
		h.redirectApp(w, r, "/login?error="+ssoQueryError(err))
		return
	}

	h.setCookies(w, res.Tokens)
	h.redirectApp(w, r, "/")
}

func ssoQueryError(err error) string {
	switch {
	case errors.Is(err, ErrSSONotConfigured):
		return "sso_not_configured"
	case errors.Is(err, ErrSSOEmail):
		return "sso_email"
	case errors.Is(err, ErrAccountSuspended):
		return "account_suspended"
	default:
		return "sso_failed"
	}
}

func (h *Handler) redirectApp(w http.ResponseWriter, r *http.Request, path string) {
	base := strings.TrimRight(h.cfg.AppBaseURL, "/")
	if base == "" {
		base = "http://localhost:3000"
	}
	http.Redirect(w, r, base+path, http.StatusFound)
}

func (h *Handler) refresh(w http.ResponseWriter, r *http.Request) {
	token := cookie(r, RefreshCookie)
	res, err := h.svc.Refresh(r.Context(), token, h.meta(r))
	if err != nil {
		h.clearCookies(w)
		h.fail(w, r, err)
		return
	}

	h.setCookies(w, res.Tokens)
	httpapi.WriteData(w, http.StatusOK, sessionResponse{
		User:      res.User,
		Tenant:    res.Tenant,
		CSRFToken: res.Tokens.CSRF,
	}, nil)
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	access := cookie(r, AccessCookie)
	refresh := cookie(r, RefreshCookie)
	if err := h.svc.Logout(r.Context(), access, refresh, h.meta(r)); err != nil {
		h.log.Warn("logout failed", "request_id", httpapi.RequestIDFrom(r.Context()), "method", r.Method, "path", r.URL.Path, "ip", httpapi.ClientIP(r), "error", err)
		h.auditFailure(r, http.StatusInternalServerError, "LOGOUT_FAILED")
	}

	h.clearCookies(w)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	user, _ := UserFrom(r.Context())
	tenant, _ := TenantFrom(r.Context())
	httpapi.WriteData(w, http.StatusOK, map[string]any{"user": user, "tenant": tenant}, nil)
}

func (h *Handler) sessions(w http.ResponseWriter, r *http.Request) {
	user, ok := UserFrom(r.Context())
	if !ok {
		h.fail(w, r, ErrUnauthorized)
		return
	}
	session, _ := SessionFrom(r.Context())
	list, err := h.svc.ListSessions(r.Context(), user.ID, session.ID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpapi.WriteData(w, http.StatusOK, list, nil)
}

func (h *Handler) revokeSession(w http.ResponseWriter, r *http.Request) {
	user, ok := UserFrom(r.Context())
	if !ok {
		h.fail(w, r, ErrUnauthorized)
		return
	}
	tenant, ok := TenantFrom(r.Context())
	if !ok {
		h.fail(w, r, ErrUnauthorized)
		return
	}
	session, _ := SessionFrom(r.Context())

	if err := h.svc.RevokeSession(r.Context(), user.ID, tenant.ID, r.PathValue("id"), h.meta(r)); err != nil {
		h.fail(w, r, err)
		return
	}
	if r.PathValue("id") == session.ID {
		h.clearCookies(w)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) logoutAll(w http.ResponseWriter, r *http.Request) {
	user, ok := UserFrom(r.Context())
	if !ok {
		h.fail(w, r, ErrUnauthorized)
		return
	}
	tenant, ok := TenantFrom(r.Context())
	if !ok {
		h.fail(w, r, ErrUnauthorized)
		return
	}
	session, _ := SessionFrom(r.Context())

	if err := h.svc.LogoutAllDevices(r.Context(), user.ID, tenant.ID, session.ID, h.meta(r)); err != nil {
		h.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) updateMe(w http.ResponseWriter, r *http.Request) {
	session, _ := SessionFrom(r.Context())
	var body updateRequest
	if !h.decode(w, r, &body) {
		return
	}

	user, emailChange, err := h.svc.UpdateProfile(r.Context(), session, UpdateInput{
		Name:            body.Name,
		CurrentPassword: body.CurrentPassword,
		NewPassword:     body.NewPassword,
		NewEmail:        body.NewEmail,
	}, h.meta(r))
	if err != nil {
		h.fail(w, r, err)
		return
	}

	message := "Profil berhasil diperbarui."
	switch {
	case emailChange:
		message = "Kode verifikasi telah dikirim ke email baru."
	case body.NewPassword != "":
		message = "Password berhasil diperbarui."
	}

	httpapi.WriteData(w, http.StatusOK, map[string]any{
		"user":                 user,
		"email_change_pending": emailChange,
		"message":              message,
	}, nil)
}

func (h *Handler) forgotPassword(w http.ResponseWriter, r *http.Request) {
	var body emailRequest
	if !h.decode(w, r, &body) {
		return
	}

	if err := h.svc.ForgotPassword(r.Context(), body.Email, h.meta(r)); err != nil {
		h.fail(w, r, err)
		return
	}
	httpapi.WriteData(w, http.StatusAccepted, map[string]string{
		"message": "Jika email terdaftar, kode reset password telah dikirim.",
	}, nil)
}

func (h *Handler) resetPassword(w http.ResponseWriter, r *http.Request) {
	var body resetRequest
	if !h.decode(w, r, &body) {
		return
	}

	err := h.svc.ResetPassword(r.Context(), ResetInput{
		Email:       body.Email,
		Code:        body.Code,
		NewPassword: body.NewPassword,
	}, h.meta(r))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpapi.WriteData(w, http.StatusOK, map[string]string{
		"message": "Silakan masuk kembali dengan password baru Anda.",
	}, nil)
}

func (h *Handler) decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		h.logFailure(r, http.StatusBadRequest, "INVALID_BODY", err, nil)
		httpapi.WriteError(w, r, http.StatusBadRequest, "INVALID_BODY", "Body permintaan tidak valid.")
		return false
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		h.logFailure(r, http.StatusBadRequest, "INVALID_BODY", err, nil)
		httpapi.WriteError(w, r, http.StatusBadRequest, "INVALID_BODY", "Body permintaan tidak valid.")
		return false
	}
	return true
}

const genericFailure = httpapi.GenericFailure

func setRateLimitHeaders(w http.ResponseWriter, limit, remaining, retryAfterSec int) {
	if limit > 0 {
		w.Header().Set("X-RateLimit-Limit", strconv.Itoa(limit))
	}
	if remaining < 0 {
		remaining = 0
	}
	w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
	reset := time.Now().Add(time.Duration(retryAfterSec) * time.Second).Unix()
	w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(reset, 10))
	w.Header().Set("Retry-After", strconv.Itoa(retryAfterSec))
}

func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	status, code, message := http.StatusInternalServerError, "INTERNAL_ERROR", genericFailure
	var details []any

	var validation ValidationError
	if errors.As(err, &validation) {
		status, code, message = http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Periksa kembali data Anda."
		details = make([]any, 0, len(validation.Fields))
		for _, f := range validation.Fields {
			details = append(details, f)
		}
	} else {
		var rate RateLimitError
		if errors.As(err, &rate) {
			seconds := int(rate.RetryAfter.Seconds())
			if seconds < 1 {
				seconds = 1
			}
			setRateLimitHeaders(w, rate.Limit, rate.Remaining, seconds)
			status, code, message = http.StatusTooManyRequests, "RATE_LIMITED", "Terlalu banyak percobaan. Coba lagi nanti."
		} else {
			switch {
			case errors.Is(err, ErrEmailUsed):
				status, code, message = http.StatusUnprocessableEntity, "EMAIL_ALREADY_USED", "Email sudah terdaftar. Jika akun belum diverifikasi, masuk lalu kirim ulang kode verifikasi."
			case errors.Is(err, ErrInvalidCredentials):
				status, code, message = http.StatusUnauthorized, "INVALID_CREDENTIALS", "Email atau password salah."
			case errors.Is(err, ErrEmailNotVerified):
				status, code, message = http.StatusForbidden, "EMAIL_NOT_VERIFIED", "Email belum diverifikasi. Kirim ulang kode verifikasi."
			case errors.Is(err, ErrAccountSuspended):
				status, code, message = http.StatusForbidden, "ACCOUNT_SUSPENDED", "Akun tidak aktif. Hubungi dukungan."
			case errors.Is(err, ErrInvalidOTP):
				status, code, message = http.StatusUnprocessableEntity, "INVALID_OTP", "Kode OTP salah atau kedaluwarsa."
			case errors.Is(err, ErrTooManyAttempts):
				setRateLimitHeaders(w, 5, 0, 60)
				status, code, message = http.StatusTooManyRequests, "OTP_TOO_MANY_ATTEMPTS", "Terlalu banyak percobaan. Minta kode baru."
			case errors.Is(err, ErrUnauthorized):
				status, code, message = http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak valid. Silakan masuk kembali."
			case errors.Is(err, ErrNotFound):
				status, code, message = http.StatusNotFound, "NOT_FOUND", "Data tidak ditemukan."
			case errors.Is(err, ErrEmailUnavailable):
				status, code = http.StatusServiceUnavailable, "EMAIL_UNAVAILABLE"
			}
		}
	}

	h.logFailure(r, status, code, err, details)
	httpapi.WriteError(w, r, status, code, message, details...)
}

func (h *Handler) logFailure(r *http.Request, status int, code string, err error, details []any) {
	level := slog.LevelInfo
	switch {
	case status >= http.StatusInternalServerError:
		level = slog.LevelError
	case status == http.StatusUnauthorized || status == http.StatusForbidden || status == http.StatusTooManyRequests:
		level = slog.LevelWarn
	}

	attrs := []any{
		"request_id", httpapi.RequestIDFrom(r.Context()),
		"method", r.Method,
		"path", r.URL.Path,
		"ip", httpapi.ClientIP(r),
		"status", status,
		"code", code,
		"error", err,
	}
	if len(details) > 0 {
		attrs = append(attrs, "details", details)
	}
	h.log.Log(r.Context(), level, "auth request failed", attrs...)
	h.auditFailure(r, status, code)
}

var failureActions = map[string]string{
	"POST /api/v1/auth/register":            "auth.register.failed",
	"POST /api/v1/auth/verify-email":        "auth.verify_email.failed",
	"POST /api/v1/auth/resend-verification": "auth.resend_verification.failed",
	"POST /api/v1/auth/login":               "auth.login.failed",
	"GET /api/v1/auth/google/callback":      "auth.google_callback.failed",
	"POST /api/v1/auth/refresh":             "auth.refresh.failed",
	"POST /api/v1/auth/logout":              "auth.logout.failed",
	"POST /api/v1/auth/forgot-password":     "auth.forgot_password.failed",
	"POST /api/v1/auth/reset-password":      "auth.reset_password.failed",
	"GET /api/v1/auth/me":                   "auth.profile.failed",
	"PATCH /api/v1/auth/me":                 "auth.profile_update.failed",
}

func failureAction(r *http.Request) string {
	if action, ok := failureActions[r.Method+" "+r.URL.Path]; ok {
		return action
	}
	return "auth.request.failed"
}

func (h *Handler) auditFailure(r *http.Request, status int, code string) {
	if h.svc == nil || h.svc.pool == nil {
		return
	}

	actorType, actorID, tenantID := "system", "", ""
	if user, ok := UserFrom(r.Context()); ok {
		actorType, actorID = "user", user.ID
	}
	if tenant, ok := TenantFrom(r.Context()); ok {
		tenantID = tenant.ID
	}

	action := failureAction(r)
	reason := fmt.Sprintf("HTTP %d %s", status, code)

	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 2*time.Second)
	defer cancel()

	if err := insertAudit(ctx, h.svc.pool, tenantID, actorType, actorID, action, "http_request", "", httpapi.ClientIP(r), httpapi.RequestIDFrom(r.Context()), reason); err != nil {
		h.log.Warn("audit failure insert failed", "action", action, "request_id", httpapi.RequestIDFrom(r.Context()), "error", err)
	}
}

func (h *Handler) meta(r *http.Request) Meta {
	return Meta{
		IP:        httpapi.ClientIP(r),
		UserAgent: truncate(r.UserAgent(), 512),
		RequestID: httpapi.RequestIDFrom(r.Context()),
	}
}

func (h *Handler) setCookies(w http.ResponseWriter, t Tokens) {
	h.cookie(w, AccessCookie, t.Access, "/", h.cfg.AccessTTL, true)
	h.cookie(w, RefreshCookie, t.Refresh, "/api/v1/auth", h.cfg.RefreshTTL, true)
	h.cookie(w, CSRFCookie, t.CSRF, "/", h.cfg.RefreshTTL, false)
}

func (h *Handler) clearCookies(w http.ResponseWriter) {
	h.cookie(w, AccessCookie, "", "/", -time.Second, true)
	h.cookie(w, RefreshCookie, "", "/api/v1/auth", -time.Second, true)
	h.cookie(w, CSRFCookie, "", "/", -time.Second, false)
}

func (h *Handler) cookie(w http.ResponseWriter, name, value, path string, ttl time.Duration, httpOnly bool) {
	maxAge := int(ttl.Seconds())
	if maxAge < 0 {
		maxAge = -1
	}
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     path,
		Domain:   h.cfg.CookieDomain,
		MaxAge:   maxAge,
		Expires:  time.Now().Add(ttl),
		HttpOnly: httpOnly,
		Secure:   h.cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func cookie(r *http.Request, name string) string {
	c, err := r.Cookie(name)
	if err != nil {
		return ""
	}
	return c.Value
}

func constantTimeEqual(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
