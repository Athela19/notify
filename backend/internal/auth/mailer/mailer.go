package mailer

import (
	"context"
	"errors"
	"time"
)

type Kind string

const (
	KindVerifyEmail   Kind = "verify_email"
	KindChangeEmail   Kind = "change_email"
	KindResetPassword Kind = "reset_password"
)

var ErrNotConfigured = errors.New("smtp is not configured")

type Mailer interface {
	SendOTP(ctx context.Context, to, code string, kind Kind, ttl time.Duration) error
}

type Options struct {
	Host       string
	Port       int
	TLS        string
	Username   string
	Password   string
	From       string
	AppName    string
	AppBaseURL string
}

func (o Options) configured() bool {
	return o.Host != "" && o.From != ""
}

func New(opts Options) Mailer {
	if !opts.configured() {
		return disabled{}
	}
	return &smtpMailer{opts: opts}
}

type disabled struct{}

func (disabled) SendOTP(context.Context, string, string, Kind, time.Duration) error {
	return ErrNotConfigured
}
