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

func strp(t *testing.T, p *string) string {
	t.Helper()
	if p == nil {
		return ""
	}
	return *p
}

func TestCanonicalIdentity(t *testing.T) {
	t.Parallel()
	pn := types.NewJID("6281234567890", types.DefaultUserServer)
	lid := types.NewJID("987654321098765", types.HiddenUserServer)
	cases := []struct {
		name      string
		chat      types.JID
		info      types.MessageSource
		pnForLID  *types.JID
		wantJID   string
		wantPhone string
		wantLID   string
	}{
		{
			name:    "inbound LID dengan sender_pn merge ke PN",
			chat:    lid,
			info:    types.MessageSource{Chat: lid, SenderAlt: pn},
			wantJID: "6281234567890@s.whatsapp.net", wantPhone: "6281234567890", wantLID: "987654321098765@lid",
		},
		{
			name: "IsFromMe LID memakai RecipientAlt, bukan SenderAlt sendiri",
			chat: lid,
			info: types.MessageSource{Chat: lid, IsFromMe: true,
				SenderAlt:    types.NewJID("6200000000000", types.DefaultUserServer),
				RecipientAlt: pn},
			wantJID: "6281234567890@s.whatsapp.net", wantPhone: "6281234567890", wantLID: "987654321098765@lid",
		},
		{
			name:     "IsFromMe LID tanpa alt, resolve dari LID map",
			chat:     lid,
			info:     types.MessageSource{Chat: lid, IsFromMe: true},
			pnForLID: &pn,
			wantJID:  "6281234567890@s.whatsapp.net", wantPhone: "6281234567890", wantLID: "987654321098765@lid",
		},
		{
			name: "LID tak ter-resolve tetap @lid tanpa phone",
			chat: lid, info: types.MessageSource{Chat: lid},
			wantJID: "987654321098765@lid", wantPhone: "", wantLID: "987654321098765@lid",
		},
		{
			name:    "chat PN dengan alt LID mengisi lid untuk merge",
			chat:    pn,
			info:    types.MessageSource{Chat: pn, SenderAlt: lid},
			wantJID: "6281234567890@s.whatsapp.net", wantPhone: "6281234567890", wantLID: "987654321098765@lid",
		},
		{
			name:    "legacy c.us dinormalisasi ke s.whatsapp.net",
			chat:    types.NewJID("6281234567890", types.LegacyUserServer),
			info:    types.MessageSource{Chat: types.NewJID("6281234567890", types.LegacyUserServer)},
			wantJID: "6281234567890@s.whatsapp.net", wantPhone: "6281234567890",
		},
		{
			name:    "suffix device dibuang",
			chat:    types.JID{User: "6281234567890", Server: types.DefaultUserServer, Device: 3},
			info:    types.MessageSource{Chat: types.JID{User: "6281234567890", Server: types.DefaultUserServer, Device: 3}},
			wantJID: "6281234567890@s.whatsapp.net", wantPhone: "6281234567890",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			jid, phone, lidPtr := canonicalIdentity(tc.chat, tc.info, tc.pnForLID)
			if jid != tc.wantJID || strp(t, phone) != tc.wantPhone || strp(t, lidPtr) != tc.wantLID {
				t.Fatalf("got jid=%q phone=%q lid=%q, want %q/%q/%q", jid, strp(t, phone), strp(t, lidPtr), tc.wantJID, tc.wantPhone, tc.wantLID)
			}
		})
	}
}
