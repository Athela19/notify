package mailer

import (
	"fmt"
	"strings"
	"time"
)

func subject(kind Kind) string {
	switch kind {
	case KindChangeEmail:
		return "Kode verifikasi email baru Wanot"
	case KindResetPassword:
		return "Kode reset password Wanot"
	default:
		return "Kode verifikasi Wanot"
	}
}

func intro(kind Kind) string {
	switch kind {
	case KindChangeEmail:
		return "Gunakan kode berikut untuk memverifikasi email baru akun Wanot Anda."
	case KindResetPassword:
		return "Gunakan kode berikut untuk mengatur ulang password akun Wanot Anda."
	default:
		return "Gunakan kode berikut untuk memverifikasi email akun Wanot Anda."
	}
}

func buildMessage(from, to, code string, kind Kind, ttl time.Duration) []byte {
	minutes := int(ttl.Minutes())
	if minutes < 1 {
		minutes = 1
	}

	text := fmt.Sprintf("%s\n\nKode: %s\n\nKode berlaku %d menit. Abaikan email ini jika Anda tidak meminta kode.", intro(kind), code, minutes)
	html := fmt.Sprintf(`<!doctype html>
<html lang="id"><body style="margin:0;background:#F5F7FA;font-family:Arial,Helvetica,sans-serif;color:#0F172A">
<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" style="padding:32px 16px">
<tr><td align="center">
<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" style="max-width:520px;background:#FFFFFF;border:1px solid #E2E8F0;border-radius:12px;padding:32px">
<tr><td>
<div style="font-size:20px;font-weight:700;color:#1F5C8F">wanot</div>
<p style="font-size:14px;line-height:22px;margin:16px 0 24px">%s</p>
<div style="font-size:32px;font-weight:700;letter-spacing:8px;color:#1F5C8F;background:#EFF6FC;border-radius:8px;padding:16px;text-align:center">%s</div>
<p style="font-size:13px;line-height:20px;color:#64748B;margin:24px 0 0">Kode berlaku %d menit. Abaikan email ini jika Anda tidak meminta kode.</p>
</td></tr>
</table>
<p style="font-size:12px;color:#94A3B8;margin:16px 0 0">Wanot &middot; Notifikasi WhatsApp untuk tim layanan pelanggan</p>
</td></tr></table>
</body></html>`, intro(kind), code, minutes)

	var b strings.Builder
	writeHeader(&b, "From", from)
	writeHeader(&b, "To", to)
	writeHeader(&b, "Subject", subject(kind))
	writeHeader(&b, "Date", time.Now().Format(time.RFC1123Z))
	writeHeader(&b, "MIME-Version", "1.0")
	writeHeader(&b, "Content-Type", `multipart/alternative; boundary="wanot-boundary"`)

	b.WriteString("\r\n--wanot-boundary\r\n")
	b.WriteString("Content-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n")
	b.WriteString(text)
	b.WriteString("\r\n--wanot-boundary\r\n")
	b.WriteString("Content-Type: text/html; charset=UTF-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n")
	b.WriteString(html)
	b.WriteString("\r\n--wanot-boundary--\r\n")
	return []byte(b.String())
}

func writeHeader(b *strings.Builder, key, value string) {
	b.WriteString(key)
	b.WriteString(": ")
	b.WriteString(value)
	b.WriteString("\r\n")
}
