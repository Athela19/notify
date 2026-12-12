package whatsapp

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"mime"
	"strings"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types/events"

	"notifwa/internal/media"
)

const inboundMediaTimeout = 60 * time.Second

var errMediaUnavailable = errors.New("media unavailable")

type mediaHint struct {
	Kind string
	Mime string
	Name string
	Size int64
}

type mediaRef struct {
	Path string
	Mime string
	Name string
	Size int64
}

var mimeExt = map[string]string{
	"image/jpeg":         "jpg",
	"image/png":          "png",
	"image/webp":         "webp",
	"image/gif":          "gif",
	"video/mp4":          "mp4",
	"video/3gpp":         "3gp",
	"video/quicktime":    "mov",
	"video/webm":         "webm",
	"audio/mpeg":         "mp3",
	"audio/ogg":          "ogg",
	"audio/opus":         "opus",
	"audio/mp4":          "m4a",
	"audio/aac":          "aac",
	"audio/amr":          "amr",
	"audio/wav":          "wav",
	"application/pdf":    "pdf",
	"application/msword": "doc",
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document": "docx",
	"application/vnd.ms-excel": "xls",
	"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":         "xlsx",
	"application/vnd.ms-powerpoint":                                             "ppt",
	"application/vnd.openxmlformats-officedocument.presentationml.presentation": "pptx",
	"text/plain":      "txt",
	"application/zip": "zip",
}

func normalizeMime(raw string) string {
	m, _, err := mime.ParseMediaType(strings.TrimSpace(raw))
	if err != nil || m == "" {
		return "application/octet-stream"
	}
	return m
}

func mimeExtOf(raw string) string {
	if ext, ok := mimeExt[normalizeMime(raw)]; ok {
		return ext
	}
	return "bin"
}

func mediaHintOf(msg *waE2E.Message) *mediaHint {
	if msg == nil {
		return nil
	}
	switch {
	case msg.GetImageMessage() != nil:
		m := msg.GetImageMessage()
		return &mediaHint{Kind: "image", Mime: m.GetMimetype(), Size: int64(m.GetFileLength())}
	case msg.GetDocumentMessage() != nil:
		d := msg.GetDocumentMessage()
		return &mediaHint{Kind: "document", Mime: d.GetMimetype(), Name: d.GetFileName(), Size: int64(d.GetFileLength())}
	case msg.GetVideoMessage() != nil:
		m := msg.GetVideoMessage()
		return &mediaHint{Kind: "video", Mime: m.GetMimetype(), Size: int64(m.GetFileLength())}
	case msg.GetAudioMessage() != nil:
		m := msg.GetAudioMessage()
		return &mediaHint{Kind: "audio", Mime: m.GetMimetype(), Size: int64(m.GetFileLength())}
	}
	return nil
}

func downloadableOf(msg *waE2E.Message) whatsmeow.DownloadableMessage {
	switch {
	case msg.GetImageMessage() != nil:
		return msg.GetImageMessage()
	case msg.GetDocumentMessage() != nil:
		return msg.GetDocumentMessage()
	case msg.GetVideoMessage() != nil:
		return msg.GetVideoMessage()
	case msg.GetAudioMessage() != nil:
		return msg.GetAudioMessage()
	}
	return nil
}

func (e *Engine) downloadInbound(ctx context.Context, cli *whatsmeow.Client, evt *events.Message, tenantID string, hint *mediaHint) (mediaRef, error) {
	if cli == nil || evt == nil || hint == nil {
		return mediaRef{}, errMediaUnavailable
	}
	src := downloadableOf(evt.Message)
	if src == nil {
		return mediaRef{}, errMediaUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, inboundMediaTimeout)
	defer cancel()
	data, err := cli.Download(ctx, src)
	if err != nil {
		return mediaRef{}, fmt.Errorf("download media: %w", err)
	}
	if len(data) > media.MaxBytes {
		return mediaRef{}, media.ErrTooLarge
	}
	ext := mimeExtOf(hint.Mime)
	display := strings.TrimSpace(hint.Name)
	if hint.Kind != "document" || display == "" {
		display = fmt.Sprintf("%s_%s.%s", hint.Kind, evt.Info.ID, ext)
	}
	display = strings.NewReplacer("/", "_", "\\", "_").Replace(display)
	filename := fmt.Sprintf("inbound_%d_%s", time.Now().UnixNano(), display)
	rel, _, size, err := media.SaveReader(tenantID, filename, bytes.NewReader(data))
	if err != nil {
		return mediaRef{}, err
	}
	return mediaRef{Path: rel, Mime: normalizeMime(hint.Mime), Name: display, Size: size}, nil
}

func mediaErrorCode(err error) string {
	switch {
	case errors.Is(err, media.ErrTooLarge):
		return "too_large"
	case errors.Is(err, errMediaUnavailable):
		return "unavailable"
	default:
		return "download_failed"
	}
}
