package admin

import (
	"errors"
	"strings"
	"unicode/utf8"
)

var (
	ErrNotFound   = errors.New("not found")
	ErrValidation = errors.New("validation error")
	ErrOwnTenant  = errors.New("own tenant cannot be suspended")
)

func ValidateReason(reason string) (string, error) {
	trimmed := strings.TrimSpace(reason)
	if n := utf8.RuneCountInString(trimmed); n < 10 || n > 500 {
		return "", ErrValidation
	}
	return trimmed, nil
}

func ValidateTenantStatus(status string) (string, error) {
	switch strings.TrimSpace(status) {
	case "active", "suspended":
		return strings.TrimSpace(status), nil
	default:
		return "", ErrValidation
	}
}

func clampPage(page, perPage int) (int, int) {
	if page < 1 {
		page = 1
	}
	if perPage <= 0 {
		perPage = 10
	}
	if perPage > 100 {
		perPage = 100
	}
	return page, perPage
}
