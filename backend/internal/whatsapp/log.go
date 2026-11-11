package whatsapp

import (
	"context"
	"fmt"
	"log/slog"
	"regexp"
	"strings"

	walog "go.mau.fi/whatsmeow/util/log"
)

type slogWA struct{ log *slog.Logger }

func toLog(log *slog.Logger) walog.Logger {
	if log == nil {
		return walog.Noop
	}
	return &slogWA{log: log}
}

func (l *slogWA) Errorf(msg string, args ...any) { l.emit(slog.LevelError, msg, args...) }
func (l *slogWA) Warnf(msg string, args ...any)  { l.emit(slog.LevelWarn, msg, args...) }
func (l *slogWA) Infof(msg string, args ...any)  { l.emit(slog.LevelInfo, msg, args...) }
func (l *slogWA) Debugf(msg string, args ...any) {
	l.log.Log(context.Background(), slog.LevelDebug, "[redacted]", "wa_msg", sanitizeFmt(msg))
}
func (l *slogWA) Sub(mod string) walog.Logger {
	return &slogWA{log: l.log.With("wa_module", mod)}
}

func (l *slogWA) emit(level slog.Level, msg string, args ...any) {
	text := fmt.Sprintf(msg, args...)
	if sensitive(text) {
		text = "[redacted]"
	}
	l.log.Log(context.Background(), level, text)
}

var (
	sensitiveWords = []string{
		"qr",
		"pair-success",
		"pair success",
		"noise key",
		"identity key",
		"prekey",
		"signed prekey",
		"session",
		"private key",
		"secret key",
		"adv secret",
		"sender key",
		"ciphertext",
		"plaintext key",
	}
	longHex    = regexp.MustCompile(`(?i)\b[0-9a-f]{32,}\b`)
	longB64    = regexp.MustCompile(`\b[A-Za-z0-9+/_-]{40,}={0,2}\b`)
	fmtTokens  = regexp.MustCompile(`%[#+\-\d\.]*[vTtbcdoOqxXeEfFgGspw]`)
)

func sensitive(text string) bool {
	lower := strings.ToLower(text)
	for _, n := range sensitiveWords {
		if strings.Contains(lower, n) {
			return true
		}
	}
	if longHex.MatchString(text) || longB64.MatchString(text) {
		return true
	}
	return false
}

func sanitizeFmt(msg string) string {
	return fmtTokens.ReplaceAllString(msg, "%")
}
