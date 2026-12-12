package whatsapp

import "testing"

func TestParseMarkReadCmd(t *testing.T) {
	t.Parallel()
	valid := `{"op":"mark_read","tenant_id":"11111111-2222-3333-4444-555555555555","conversation_id":"11111111-2222-3333-4444-555555555555","chat_jid":"628123@s.whatsapp.net","message_ids":["AAA1","AAA2"],"timestamp":"2026-01-01T00:00:00Z"}`
	cmd, ok := parseMarkReadCmd(valid)
	if !ok {
		t.Fatalf("valid payload ditolak: %+v", cmd)
	}
	if len(cmd.MessageIDs) != 2 || cmd.ChatJID != "628123@s.whatsapp.net" {
		t.Fatalf("payload terurai salah: %+v", cmd)
	}

	cases := map[string]string{
		"bukan json":       `mark_read`,
		"op lain":          `{"op":"send","tenant_id":"11111111-2222-3333-4444-555555555555","conversation_id":"11111111-2222-3333-4444-555555555555","chat_jid":"628123@s.whatsapp.net","message_ids":["AAA1"]}`,
		"tanpa message_id": `{"op":"mark_read","tenant_id":"11111111-2222-3333-4444-555555555555","conversation_id":"11111111-2222-3333-4444-555555555555","chat_jid":"628123@s.whatsapp.net","message_ids":[]}`,
		"jid tidak valid":  `{"op":"mark_read","tenant_id":"11111111-2222-3333-4444-555555555555","conversation_id":"11111111-2222-3333-4444-555555555555","chat_jid":"","message_ids":["AAA1"]}`,
		"uuid tidak valid": `{"op":"mark_read","tenant_id":"x","conversation_id":"11111111-2222-3333-4444-555555555555","chat_jid":"628123@s.whatsapp.net","message_ids":["AAA1"]}`,
	}
	for name, payload := range cases {
		if _, ok := parseMarkReadCmd(payload); ok {
			t.Fatalf("%s: payload seharusnya ditolak", name)
		}
	}
}
