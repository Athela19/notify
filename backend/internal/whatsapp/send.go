package whatsapp

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

type sendCmd struct {
	Op        string `json:"op"`
	JobID     string `json:"job_id"`
	MessageID string `json:"message_id"`
	To        string `json:"to"`
	Text      string `json:"text"`
	MsgType   string `json:"msg_type"`
	MediaPath string `json:"media_path"`
	MediaMIME string `json:"media_mime"`
	MediaName string `json:"media_name"`
}

func (e *Engine) handleSend(ctx context.Context, deviceID string, cmd sendCmd) {
	if cmd.JobID == "" || cmd.MessageID == "" || cmd.To == "" {
		return
	}
	var tenantStatus string
	err := e.pool.QueryRow(ctx, `
		SELECT t.status FROM devices d
		JOIN tenants t ON t.id = d.tenant_id
		WHERE d.id = $1::uuid`, deviceID).Scan(&tenantStatus)
	if err == nil && tenantStatus == "suspended" {
		_ = e.msg.FailSend(ctx, cmd.MessageID, cmd.JobID, "ACCOUNT_SUSPENDED", "Akun sedang ditangguhkan.")
		return
	}
	cli, err := e.clients.Ensure(ctx, deviceID)
	if err != nil {
		_ = e.msg.FailSend(ctx, cmd.MessageID, cmd.JobID, "PROVIDER_ERROR", "Client WhatsApp tidak siap.")
		return
	}
	if !cli.IsConnected() || !cli.IsLoggedIn() {
		_ = e.msg.FailSend(ctx, cmd.MessageID, cmd.JobID, "DEVICE_UNAVAILABLE", "Device tidak terhubung.")
		return
	}

	phone := digitsOnly(cmd.To)
	onWA, err := cli.IsOnWhatsApp(ctx, []string{"+" + phone})
	if err == nil && len(onWA) > 0 && !onWA[0].IsIn {
		_ = e.msg.FailSend(ctx, cmd.MessageID, cmd.JobID, "RECIPIENT_NOT_ON_WHATSAPP", "Nomor tujuan tidak terdaftar di WhatsApp.")
		return
	}

	jid := types.NewJID(phone, types.DefaultUserServer)
	msg, err := buildOutbound(ctx, cli, cmd)
	if err != nil {
		e.log.Warn("build outbound failed", "device_id", deviceID, "error", err)
		_ = e.msg.FailSend(ctx, cmd.MessageID, cmd.JobID, "PROVIDER_ERROR", "Gagal menyiapkan pesan. Coba lagi nanti.")
		return
	}
	resp, err := cli.SendMessage(ctx, jid, msg)
	if err != nil {
		e.log.Warn("send message failed", "device_id", deviceID, "error", err)
		_ = e.msg.FailSend(ctx, cmd.MessageID, cmd.JobID, "PROVIDER_ERROR", "Gagal mengirim pesan. Coba lagi nanti.")
		return
	}
	if err := e.msg.FinishSend(ctx, cmd.MessageID, cmd.JobID, string(resp.ID), resp.Timestamp.UTC()); err != nil {
		e.log.Error("finish send failed", "device_id", deviceID, "error", err)
	}
}

func buildOutbound(ctx context.Context, cli *whatsmeow.Client, cmd sendCmd) (*waE2E.Message, error) {
	if strings.TrimSpace(cmd.MediaPath) == "" {
		return &waE2E.Message{Conversation: proto.String(cmd.Text)}, nil
	}
	data, err := os.ReadFile(cmd.MediaPath)
	if err != nil {
		return nil, err
	}
	mediaType := whatsmeow.MediaDocument
	switch cmd.MsgType {
	case "image":
		mediaType = whatsmeow.MediaImage
	case "video":
		mediaType = whatsmeow.MediaVideo
	case "audio":
		mediaType = whatsmeow.MediaAudio
	}
	up, err := cli.Upload(ctx, data, mediaType)
	if err != nil {
		return nil, err
	}
	caption := strings.TrimSpace(cmd.Text)
	name := cmd.MediaName
	if name == "" {
		name = filepath.Base(cmd.MediaPath)
	}
	mime := cmd.MediaMIME
	if mime == "" {
		mime = "application/octet-stream"
	}
	switch cmd.MsgType {
	case "image":
		return &waE2E.Message{ImageMessage: &waE2E.ImageMessage{
			URL:           proto.String(up.URL),
			DirectPath:    proto.String(up.DirectPath),
			MediaKey:      up.MediaKey,
			Mimetype:      proto.String(mime),
			FileEncSHA256: up.FileEncSHA256,
			FileSHA256:    up.FileSHA256,
			FileLength:    proto.Uint64(up.FileLength),
			Caption:       proto.String(caption),
		}}, nil
	case "video":
		return &waE2E.Message{VideoMessage: &waE2E.VideoMessage{
			URL:           proto.String(up.URL),
			DirectPath:    proto.String(up.DirectPath),
			MediaKey:      up.MediaKey,
			Mimetype:      proto.String(mime),
			FileEncSHA256: up.FileEncSHA256,
			FileSHA256:    up.FileSHA256,
			FileLength:    proto.Uint64(up.FileLength),
			Caption:       proto.String(caption),
		}}, nil
	case "audio":
		return &waE2E.Message{AudioMessage: &waE2E.AudioMessage{
			URL:           proto.String(up.URL),
			DirectPath:    proto.String(up.DirectPath),
			MediaKey:      up.MediaKey,
			Mimetype:      proto.String(mime),
			FileEncSHA256: up.FileEncSHA256,
			FileSHA256:    up.FileSHA256,
			FileLength:    proto.Uint64(up.FileLength),
		}}, nil
	default:
		return &waE2E.Message{DocumentMessage: &waE2E.DocumentMessage{
			URL:           proto.String(up.URL),
			DirectPath:    proto.String(up.DirectPath),
			MediaKey:      up.MediaKey,
			Mimetype:      proto.String(mime),
			FileEncSHA256: up.FileEncSHA256,
			FileSHA256:    up.FileSHA256,
			FileLength:    proto.Uint64(up.FileLength),
			FileName:      proto.String(name),
			Caption:       proto.String(caption),
		}}, nil
	}
}

func parseSendCmd(payload string) (sendCmd, bool) {
	payload = strings.TrimSpace(payload)
	if !strings.HasPrefix(payload, "{") {
		return sendCmd{}, false
	}
	var cmd sendCmd
	if err := json.Unmarshal([]byte(payload), &cmd); err != nil {
		return sendCmd{}, false
	}
	return cmd, cmd.Op == "send"
}

func digitsOnly(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}
