package whatsapp

import (
	"errors"
	"testing"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"

	"notifwa/internal/media"
)

func TestMimeExtOf(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"image/jpeg":                "jpg",
		"image/png; charset=binary": "png",
		"video/3gpp":                "3gp",
		"application/pdf":           "pdf",
		"":                          "bin",
		"application/x-unknown":     "bin",
	}
	for in, want := range cases {
		if got := mimeExtOf(in); got != want {
			t.Errorf("mimeExtOf(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMediaHintOf(t *testing.T) {
	t.Parallel()
	msg := &waE2E.Message{DocumentMessage: &waE2E.DocumentMessage{
		Mimetype: proto.String("application/pdf"),
		FileName: proto.String("laporan.pdf"),
	}}
	hint := mediaHintOf(msg)
	if hint == nil || hint.Kind != "document" || hint.Mime != "application/pdf" || hint.Name != "laporan.pdf" {
		t.Fatalf("unexpected hint %+v", hint)
	}
	if mediaHintOf(nil) != nil {
		t.Fatal("nil message must have no hint")
	}
}

func TestExtractContentMedia(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		msg  *waE2E.Message
		kind string
		note string
		text string
		mime string
	}{
		{
			name: "image",
			msg: &waE2E.Message{ImageMessage: &waE2E.ImageMessage{
				Caption:  proto.String("lihat"),
				Mimetype: proto.String("image/jpeg"),
			}},
			kind: "image", note: "image", text: "lihat", mime: "image/jpeg",
		},
		{
			name: "video",
			msg: &waE2E.Message{VideoMessage: &waE2E.VideoMessage{
				Caption:  proto.String("klip"),
				Mimetype: proto.String("video/mp4"),
			}},
			kind: "video", note: "video", text: "klip", mime: "video/mp4",
		},
		{
			name: "audio",
			msg: &waE2E.Message{AudioMessage: &waE2E.AudioMessage{
				Mimetype: proto.String("audio/ogg"),
			}},
			kind: "audio", note: "audio", mime: "audio/ogg",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := extractContent(&events.Message{Message: tc.msg})
			if got.Type != tc.kind {
				t.Fatalf("type = %q, want %q", got.Type, tc.kind)
			}
			if got.Content["note"] != tc.note {
				t.Fatalf("note = %v, want %q", got.Content["note"], tc.note)
			}
			if tc.text != "" && got.Content["text"] != tc.text {
				t.Fatalf("text = %v, want %q", got.Content["text"], tc.text)
			}
			if got.Media == nil || got.Media.Kind != tc.kind || got.Media.Mime != tc.mime {
				t.Fatalf("media = %+v", got.Media)
			}
		})
	}
}

func TestExtractContentTextHasNoMedia(t *testing.T) {
	t.Parallel()
	got := extractContent(&events.Message{Message: &waE2E.Message{Conversation: proto.String("halo")}})
	if got.Type != "text" || got.Content["text"] != "halo" || got.Media != nil {
		t.Fatalf("unexpected content %+v", got)
	}
}

func TestMediaErrorCode(t *testing.T) {
	t.Parallel()
	cases := map[error]string{
		media.ErrTooLarge:      "too_large",
		errMediaUnavailable:    "unavailable",
		errors.New("download"): "download_failed",
	}
	for err, want := range cases {
		if got := mediaErrorCode(err); got != want {
			t.Errorf("mediaErrorCode(%v) = %q, want %q", err, got, want)
		}
	}
}
