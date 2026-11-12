package messaging

import (
	"encoding/json"
	"regexp"
	"strings"
	"unicode"
)

var nonDigit = regexp.MustCompile(`\D+`)

func normalizePhone(raw, country string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", invalid("to", "Nomor tujuan wajib diisi.")
	}
	cc := digitsOnly(country)
	if cc == "" {
		cc = "62"
	}
	s = strings.TrimPrefix(s, "+")
	s = nonDigit.ReplaceAllString(s, "")
	if s == "" {
		return "", invalid("to", "Nomor tujuan tidak valid.")
	}
	if strings.HasPrefix(s, "0") {
		s = cc + strings.TrimPrefix(s, "0")
	}
	if len(s) < 8 || len(s) > 16 {
		return "", invalid("to", "Nomor tujuan tidak valid.")
	}
	for _, r := range s {
		if !unicode.IsDigit(r) {
			return "", invalid("to", "Nomor tujuan tidak valid.")
		}
	}
	return s, nil
}

func digitsOnly(s string) string {
	return nonDigit.ReplaceAllString(strings.TrimSpace(s), "")
}

func phoneJID(phone string) string {
	return phone + "@s.whatsapp.net"
}

func normalizeText(text string, max int) (string, error) {
	t := strings.TrimSpace(text)
	if t == "" {
		return "", invalid("text", "Pesan tidak boleh kosong.")
	}
	if max <= 0 {
		max = 4096
	}
	if len([]rune(t)) > max {
		return "", ErrMessageTooLong
	}
	return t, nil
}

func mediaType(hint, mime string) string {
	hint = strings.TrimSpace(strings.ToLower(hint))
	mime = strings.ToLower(mime)
	switch {
	case hint == "image" || strings.HasPrefix(mime, "image/"):
		return "image"
	case hint == "video" || strings.HasPrefix(mime, "video/"):
		return "video"
	case hint == "audio" || strings.HasPrefix(mime, "audio/"):
		return "audio"
	default:
		return "document"
	}
}

func mediaContent(text, path, mime, name string) json.RawMessage {
	b, _ := json.Marshal(map[string]string{
		"text":       text,
		"media_path": path,
		"media_mime": mime,
		"media_name": name,
	})
	return b
}
