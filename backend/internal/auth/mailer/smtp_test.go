package mailer

import "testing"

func TestSenderFallsBackToUsername(t *testing.T) {
	m := &smtpMailer{opts: Options{
		From:     "Wanot",
		Username: "sender@example.com",
	}}

	from, err := m.sender()
	if err != nil {
		t.Fatalf("sender: %v", err)
	}
	if from.Name != "Wanot" {
		t.Fatalf("name = %q, want Wanot", from.Name)
	}
	if from.Address != "sender@example.com" {
		t.Fatalf("address = %q, want sender@example.com", from.Address)
	}
}

func TestSenderKeepsValidFrom(t *testing.T) {
	m := &smtpMailer{opts: Options{
		From:     "Wanot <hello@example.com>",
		Username: "sender@example.com",
	}}

	from, err := m.sender()
	if err != nil {
		t.Fatalf("sender: %v", err)
	}
	if from.Name != "Wanot" || from.Address != "hello@example.com" {
		t.Fatalf("from = %+v", from)
	}
}

func TestSenderRejectsInvalidFromWithoutFallback(t *testing.T) {
	m := &smtpMailer{opts: Options{From: "bukan alamat"}}

	if _, err := m.sender(); err == nil {
		t.Fatal("expected error for invalid from")
	}
}
