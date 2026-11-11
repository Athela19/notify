package mailer

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/mail"
	"net/smtp"
	"strconv"
	"time"
)

type smtpMailer struct {
	opts Options
}

func (s *smtpMailer) SendOTP(ctx context.Context, to, code string, kind Kind, ttl time.Duration) error {
	from, err := mail.ParseAddress(s.opts.From)
	if err != nil {
		return fmt.Errorf("smtp from tidak valid: %w", err)
	}
	recipient, err := mail.ParseAddress(to)
	if err != nil {
		return fmt.Errorf("email tujuan tidak valid: %w", err)
	}

	msg := buildMessage(from.String(), recipient.String(), code, kind, ttl)
	addr := net.JoinHostPort(s.opts.Host, strconv.Itoa(s.opts.Port))

	if s.opts.TLS == "tls" {
		return s.sendImplicitTLS(ctx, addr, from.Address, recipient.Address, msg)
	}
	return s.sendStartTLS(ctx, addr, from.Address, recipient.Address, msg)
}

func (s *smtpMailer) sendStartTLS(ctx context.Context, addr, from, to string, msg []byte) error {
	var auth smtp.Auth
	if s.opts.Username != "" {
		auth = smtp.PlainAuth("", s.opts.Username, s.opts.Password, s.opts.Host)
	}

	done := make(chan error, 1)
	go func() { done <- smtp.SendMail(addr, auth, from, []string{to}, msg) }()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-done:
		return err
	}
}

func (s *smtpMailer) sendImplicitTLS(ctx context.Context, addr, from, to string, msg []byte) error {
	dialer := &net.Dialer{Timeout: 15 * time.Second}
	conn, err := tls.DialWithDialer(dialer, "tcp", addr, &tls.Config{ServerName: s.opts.Host, MinVersion: tls.VersionTLS12})
	if err != nil {
		return err
	}
	defer conn.Close()

	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}

	client, err := smtp.NewClient(conn, s.opts.Host)
	if err != nil {
		return err
	}
	defer client.Close()

	if s.opts.Username != "" {
		if err := client.Auth(smtp.PlainAuth("", s.opts.Username, s.opts.Password, s.opts.Host)); err != nil {
			return err
		}
	}
	if err := client.Mail(from); err != nil {
		return err
	}
	if err := client.Rcpt(to); err != nil {
		return err
	}
	w, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(msg); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return client.Quit()
}
