package messaging

import "errors"

var (
	ErrNotFound            = errors.New("not found")
	ErrEmailNotVerified    = errors.New("email not verified")
	ErrDeviceNotConnected  = errors.New("device not connected")
	ErrQueueLimit          = errors.New("queue limit exceeded")
	ErrIdempotencyReuse    = errors.New("idempotency key reused")
	ErrIdempotencyBusy     = errors.New("idempotency in progress")
	ErrInvalidState        = errors.New("invalid state")
	ErrMessageTooLong      = errors.New("message too long")
)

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
