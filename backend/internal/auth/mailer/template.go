package mailer

import (
	"fmt"
	"html"
	"strings"
	"time"
)

type mailContent struct {
	Subject     string
	Heading     string
	Description string
	Disclaimer  string
	Footer      string
}

func contentFor(kind Kind) mailContent {
	switch kind {
	case KindChangeEmail:
		return mailContent{
			Subject:     "Verifikasi email baru",
			Heading:     "Verifikasi email baru",
			Description: "Kami menerima permintaan untuk mengganti alamat email akun Anda. Masukkan kode OTP di bawah untuk mengonfirmasi email baru.",
			Disclaimer:  "Jika Anda tidak meminta perubahan email, abaikan pesan ini. Email akun Anda tidak akan berubah.",
			Footer:      "Anda menerima email ini karena ada permintaan verifikasi email baru pada akun Anda.",
		}
	case KindResetPassword:
		return mailContent{
			Subject:     "Atur ulang password",
			Heading:     "Atur ulang password",
			Description: "Kami menerima permintaan untuk mengatur ulang password akun Anda. Masukkan kode OTP di bawah untuk melanjutkan.",
			Disclaimer:  "Jika Anda tidak meminta reset password, abaikan pesan ini. Password Anda tetap aman.",
			Footer:      "Anda menerima email ini karena ada permintaan reset password pada akun Anda.",
		}
	default:
		return mailContent{
			Subject:     "Selesaikan registrasi",
			Heading:     "Selesaikan registrasi",
			Description: "Terima kasih telah mendaftar. Masukkan kode OTP di bawah untuk mengaktifkan akun dan menyelesaikan registrasi.",
			Disclaimer:  "Jika Anda tidak merasa mendaftar, abaikan email ini. Tidak ada tindakan lebih lanjut yang diperlukan.",
			Footer:      "Anda menerima email ini karena alamat ini digunakan saat registrasi akun.",
		}
	}
}

func subject(kind Kind, appName string) string {
	c := contentFor(kind)
	if appName == "" {
		return c.Subject
	}
	return c.Subject + " — " + appName
}

type messageInput struct {
	From    string
	To      string
	Email   string
	Code    string
	Kind    Kind
	TTL     time.Duration
	AppName string
	BaseURL string
}

func buildMessage(in messageInput) []byte {
	c := contentFor(in.Kind)
	minutes := int(in.TTL.Minutes())
	if minutes < 1 {
		minutes = 1
	}
	appName := strings.TrimSpace(in.AppName)
	if appName == "" {
		appName = "notify"
	}
	base := strings.TrimRight(strings.TrimSpace(in.BaseURL), "/")
	if base == "" {
		base = "http://localhost:3000"
	}
	logoURL := html.EscapeString(base + "/logo.png")
	safeName := html.EscapeString(appName)
	safeCode := html.EscapeString(in.Code)
	safeHeading := html.EscapeString(c.Heading)
	safeDesc := html.EscapeString(c.Description)
	safeDisclaimer := html.EscapeString(c.Disclaimer)
	safeFooter := html.EscapeString(c.Footer)

	text := fmt.Sprintf(
		"%s\n\n%s\n\nKode OTP: %s\nBerlaku %d menit.\n\n%s\n\n%s\n",
		c.Heading,
		c.Description,
		in.Code,
		minutes,
		c.Disclaimer,
		c.Footer,
	)

	htmlBody := fmt.Sprintf(`<!doctype html>
<html lang="id">
<head><meta charset="UTF-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>%s</title></head>
<body style="margin:0;padding:0;background:#F8FAFC;font-family:Arial,Helvetica,sans-serif;color:#0F172A">
<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" style="background:#F8FAFC;padding:32px 16px">
<tr><td align="center">

<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" style="max-width:560px;background:#FFFFFF;border:1px solid #E2E8F0;border-radius:12px">

<tr><td align="left" style="padding:28px 28px 20px">
<img src="%s" alt="%s" width="160" style="display:block;border:0;outline:none;text-decoration:none;height:auto;max-width:160px">
</td></tr>

<tr><td align="left" style="padding:0 28px 8px">
<h1 style="margin:0;font-size:28px;line-height:36px;font-weight:700;color:#0F172A;text-align:left">%s</h1>
</td></tr>

<tr><td align="left" style="padding:0 28px 24px">
<p style="margin:0;font-size:15px;line-height:24px;color:#475569;text-align:left">%s</p>
</td></tr>

<tr><td style="padding:0 28px 8px">
<table role="presentation" width="100%%" cellpadding="0" cellspacing="0">
<tr><td align="center" style="background:#F1F5F9;border-radius:10px;padding:22px 16px">
<div style="font-size:36px;line-height:44px;font-weight:700;letter-spacing:10px;color:#0F172A;font-family:Consolas,'Courier New',monospace;text-align:center">%s</div>
</td></tr>
</table>
</td></tr>

<tr><td align="left" style="padding:8px 28px 24px">
<p style="margin:0;font-size:13px;line-height:20px;color:#64748B;text-align:left">Kode berlaku %d menit</p>
</td></tr>

<tr><td align="left" style="padding:0 28px 28px">
<p style="margin:0;font-size:13px;line-height:20px;color:#94A3B8;text-align:left">%s</p>
</td></tr>

</table>

<p style="margin:20px 0 0;font-size:12px;line-height:18px;color:#94A3B8;text-align:center;max-width:560px">%s</p>

</td></tr>
</table>
</body>
</html>`,
		safeHeading,
		logoURL,
		safeName,
		safeHeading,
		safeDesc,
		safeCode,
		minutes,
		safeDisclaimer,
		safeFooter,
	)

	var b strings.Builder
	writeHeader(&b, "From", in.From)
	writeHeader(&b, "To", in.To)
	writeHeader(&b, "Subject", subject(in.Kind, appName))
	writeHeader(&b, "Date", time.Now().Format(time.RFC1123Z))
	writeHeader(&b, "MIME-Version", "1.0")
	writeHeader(&b, "Content-Type", `multipart/alternative; boundary="notify-boundary"`)

	b.WriteString("\r\n--notify-boundary\r\n")
	b.WriteString("Content-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n")
	b.WriteString(text)
	b.WriteString("\r\n--notify-boundary\r\n")
	b.WriteString("Content-Type: text/html; charset=UTF-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n")
	b.WriteString(htmlBody)
	b.WriteString("\r\n--notify-boundary--\r\n")
	return []byte(b.String())
}

func writeHeader(b *strings.Builder, key, value string) {
	b.WriteString(key)
	b.WriteString(": ")
	b.WriteString(value)
	b.WriteString("\r\n")
}
