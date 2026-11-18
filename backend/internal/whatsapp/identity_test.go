package whatsapp

import (
	"testing"

	"go.mau.fi/whatsmeow/types"
)

func TestPhoneDigits(t *testing.T) {
	t.Parallel()
	if got := phoneDigits("+62 812-3456"); got != "628123456" {
		t.Fatalf("got=%q", got)
	}
}

func TestResolvePhoneDefaultUser(t *testing.T) {
	t.Parallel()
	jid := types.NewJID("6281234567890", types.DefaultUserServer)
	if phone := resolvePhone(t.Context(), nil, jid); phone != "6281234567890" {
		t.Fatalf("phone=%s", phone)
	}
}

func TestResolvePhoneLIDWithoutMapping(t *testing.T) {
	t.Parallel()
	jid := types.NewJID("123456789012345", types.HiddenUserServer)
	if phone := resolvePhone(t.Context(), nil, jid); phone != "123456789012345" {
		t.Fatalf("phone=%s", phone)
	}
}
