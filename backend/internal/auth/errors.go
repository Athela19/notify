package auth

import (
	"errors"
	"time"
)

var (
	ErrInvalidCredentials    = errors.New("invalid credentials")
	ErrEmailNotVerified      = errors.New("email not verified")
	ErrAccountSuspended      = errors.New("account suspended")
	ErrEmailUsed             = errors.New("email already used")
	ErrInvalidOTP            = errors.New("invalid otp")
	ErrTooManyAttempts       = errors.New("too many otp attempts")
	ErrUnauthorized          = errors.New("unauthorized")
	ErrNotFound              = errors.New("not found")
	ErrEmailUnavailable      = errors.New("email service unavailable")
	ErrSSONotConfigured      = errors.New("google sso not configured")
	ErrSSOFailed             = errors.New("google sso failed")
	ErrSSOEmail              = errors.New("google email unavailable")
	errAPIKeyUnavailable     = errors.New("api key authenticator unavailable")
	errAPIKeyInvalid         = errors.New("api key invalid")
	errAPIKeyTenantSuspended = errors.New("api key tenant suspended")
	errAPIKeyRateLimited     = errors.New("api key rate limited")
	errAPIKeyScope           = errors.New("api key scope missing")
)

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ValidationError struct {
	Fields []FieldError
}

func (e ValidationError) Error() string {
	return "validation failed"
}

func invalid(field, message string) error {
	return ValidationError{Fields: []FieldError{{Field: field, Message: message}}}
}

type RateLimitError struct {
	RetryAfter time.Duration
	Limit      int
	Remaining  int
}

func (e RateLimitError) Error() string {
	return "rate limited"
}
