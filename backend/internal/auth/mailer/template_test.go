package mailer

import (
	"strings"
	"testing"
	"time"
)

func TestBuildMessageVerifyEmailSections(t *testing.T) {
	msg := string(buildMessage(messageInput{
		From:    "Notify <hello@example.com>",
		To:      "user@example.com",
		Email:   "user@example.com",
		Code:    "123456",
		Kind:    KindVerifyEmail,
		TTL:     10 * time.Minute,
		AppName: "Citra Niaga Teknologi",
		BaseURL: "http://localhost:3000",
	}))

	wants := []string{
		"Selesaikan registrasi",
		"123456",
		"http://localhost:3000/logo.png",
		"Citra Niaga Teknologi",
		"Jika Anda tidak merasa mendaftar",
		"Anda menerima email ini karena alamat ini digunakan saat registrasi akun",
		"Kode berlaku 10 menit",
		`text-align:center`,
		`text-align:left`,
	}
	for _, want := range wants {
		if !strings.Contains(msg, want) {
			t.Fatalf("missing %q in message", want)
		}
	}

	for _, banned := range []string{
		"Konfirmasi email",
		"Buka aplikasi",
		">Masuk<",
		"border-bottom",
		"border-top",
		"/verify-email?email=",
	} {
		if strings.Contains(msg, banned) {
			t.Fatalf("unexpected %q in message", banned)
		}
	}
}

func TestBuildMessageResetPassword(t *testing.T) {
	msg := string(buildMessage(messageInput{
		From:    "a@example.com",
		To:      "b@example.com",
		Email:   "b@example.com",
		Code:    "654321",
		Kind:    KindResetPassword,
		TTL:     5 * time.Minute,
		AppName: "notify",
		BaseURL: "https://app.example.com",
	}))

	if !strings.Contains(msg, "Atur ulang password") {
		t.Fatal("missing reset heading")
	}
	if !strings.Contains(msg, "https://app.example.com/logo.png") {
		t.Fatal("missing logo url")
	}
	if strings.Contains(msg, "reset-password?email=") {
		t.Fatal("cta link should be removed")
	}
}
