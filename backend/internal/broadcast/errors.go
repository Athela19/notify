package broadcast

import "errors"

var (
	ErrNotFound           = errors.New("not found")
	ErrEmailNotVerified   = errors.New("email not verified")
	ErrDeviceNotConnected = errors.New("device not connected")
	ErrTooManyRecipients  = errors.New("too many recipients")
	ErrNoRecipients       = errors.New("no recipients")
	ErrInvalidState       = errors.New("invalid state")
	ErrQueueLimit         = errors.New("queue limit exceeded")
)

type TooManyRecipientsError struct{ Limit int }

func (e TooManyRecipientsError) Error() string { return "too many recipients" }

func (e TooManyRecipientsError) Is(target error) bool { return target == ErrTooManyRecipients }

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
