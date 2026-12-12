package messaging

import (
	"encoding/json"
	"testing"
)

func TestPreviewFromContent(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		content string
		typ     string
		want    string
	}{
		{"teks biasa", `{"text":"halo"}`, "text", "halo"},
		{"dokumen tanpa caption memakai nama file", `{"text":"","media_name":"laporan.pdf"}`, "document", "laporan.pdf"},
		{"gambar tanpa caption", `{"text":""}`, "image", "Gambar"},
		{"video tanpa caption", `{"text":""}`, "video", "Video"},
		{"dokumen tanpa nama file", `{"text":""}`, "document", "Dokumen"},
		{"audio tanpa teks", `{"note":"audio"}`, "audio", "Audio"},
		{"caption menang atas nama file", `{"text":"caption","media_name":"x.jpg"}`, "image", "caption"},
		{"lokasi", `{"note":"location"}`, "location", "Lokasi"},
		{"unsupported memakai note", `{"note":"sticker"}`, "unsupported", "sticker"},
		{"kosong", `{}`, "text", "—"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := previewFromContent(json.RawMessage(tc.content), tc.typ); got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
}
