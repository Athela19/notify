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

func TestResolveIdentityDefaultUser(t *testing.T) {
	t.Parallel()
	jid := types.NewJID("6281234567890", types.DefaultUserServer)
	link, phone := resolveIdentity(t.Context(), nil, jid)
	if phone != "6281234567890" || link != jid.String() {
		t.Fatalf("link=%s phone=%s", link, phone)
	}
}

func TestResolveIdentityLIDWithoutMapping(t *testing.T) {
	t.Parallel()
	jid := types.NewJID("123456789012345", types.HiddenUserServer)
	link, phone := resolveIdentity(t.Context(), nil, jid)
	if link != jid.String() || phone != "123456789012345" {
		t.Fatalf("link=%s phone=%s", link, phone)
	}
}
