package device

import "errors"

var (
	ErrNotFound         = errors.New("device not found")
	ErrEmailNotVerified = errors.New("email not verified")
	ErrAlreadyConnected = errors.New("device already connected")
	ErrInvalidState     = errors.New("device state invalid")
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
