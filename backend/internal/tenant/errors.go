package tenant

import "errors"

var (
	ErrNotFound         = errors.New("tenant not found")
	ErrEmailNotVerified = errors.New("email not verified")
	ErrUnauthorized     = errors.New("unauthorized")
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
