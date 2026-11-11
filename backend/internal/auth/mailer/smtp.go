package mailer

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/mail"
	"net/smtp"
	"strconv"
	"strings"
	"time"
)

type smtpMailer struct {
	opts Options
}

func (s *smtpMailer) sender() (mail.Address, error) {
	from, err := mail.ParseAddress(s.opts.From)
	if err == nil {
		return *from, nil
	}
	if s.opts.Username != "" && !strings.Contains(s.opts.From, "@") {
		if username, usernameErr := mail.ParseAddress(s.opts.Username); usernameErr == nil {
			return mail.Address{Name: strings.TrimSpace(s.opts.From), Address: username.Address}, nil
		}
	}
	return mail.Address{}, fmt.Errorf("smtp from tidak valid: %w", err)
}

func (s *smtpMailer) SendOTP(ctx context.Context, to, code string, kind Kind, ttl time.Duration) error {
	from, err := s.sender()
	if err != nil {
		return err
	}
	recipient, err := mail.ParseAddress(to)
	if err != nil {
		return fmt.Errorf("email tujuan tidak valid: %w", err)
	}

	msg := buildMessage(messageInput{
		From:    from.String(),
		To:      recipient.String(),
		Email:   recipient.Address,
		Code:    code,
		Kind:    kind,
		TTL:     ttl,
		AppName: s.opts.AppName,
		BaseURL: s.opts.AppBaseURL,
	})
	addr := net.JoinHostPort(s.opts.Host, strconv.Itoa(s.opts.Port))

	if s.opts.TLS == "tls" {
		return s.sendImplicitTLS(ctx, addr, from.Address, recipient.Address, msg)
	}
	return s.sendStartTLS(ctx, addr, from.Address, recipient.Address, msg)
}

func (s *smtpMailer) sendStartTLS(ctx context.Context, addr, from, to string, msg []byte) error {
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	defer conn.Close()

	deadline, ok := ctx.Deadline()
	if !ok {
		deadline = time.Now().Add(15 * time.Second)
	}
	_ = conn.SetDeadline(deadline)

	client, err := smtp.NewClient(conn, s.opts.Host)
	if err != nil {
		return err
	}
	defer client.Close()

	ok, _ = client.Extension("STARTTLS")
	if !ok {
		return fmt.Errorf("smtp server tidak mendukung STARTTLS")
	}
	if err := client.StartTLS(&tls.Config{ServerName: s.opts.Host, MinVersion: tls.VersionTLS12}); err != nil {
		return err
	}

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
	_ = client.Quit()
	return nil
}

func (s *smtpMailer) sendImplicitTLS(ctx context.Context, addr, from, to string, msg []byte) error {
	dialer := &tls.Dialer{
		NetDialer: &net.Dialer{Timeout: 15 * time.Second},
		Config:    &tls.Config{ServerName: s.opts.Host, MinVersion: tls.VersionTLS12},
	}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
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
	_ = client.Quit()
	return nil
}
