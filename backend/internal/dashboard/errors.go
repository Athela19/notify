package dashboard

import "errors"

var (
	ErrEmailNotVerified = errors.New("email not verified")
	ErrInvalidPeriod    = errors.New("invalid period")
)
