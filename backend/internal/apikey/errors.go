package apikey

import "errors"

var (
	ErrNotFound         = errors.New("api key not found")
	ErrInvalid          = errors.New("invalid api key")
	ErrRevoked          = errors.New("api key revoked")
	ErrExpired          = errors.New("api key expired")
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

func (e ValidationError) Error() string { return "validation failed" }

func invalid(field, message string) error {
	return ValidationError{Fields: []FieldError{{Field: field, Message: message}}}
}
