package whatsapp

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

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
	RequestID string `json:"request_id"`
}

func (e *Engine) handleSend(ctx context.Context, deviceID string, cmd sendCmd, publishedAt time.Time) {
	if cmd.JobID == "" || cmd.MessageID == "" || cmd.To == "" {
		return
	}
	e.beginSend(deviceID)
	defer e.endSend(deviceID)
	log := e.log.With("job_id", cmd.JobID, "message_id", cmd.MessageID, "request_id", cmd.RequestID, "device_id", deviceID)
	var pickupMs int64
	if !publishedAt.IsZero() {
		if d := time.Since(publishedAt).Milliseconds(); d > 0 {
			pickupMs = d
		}
	}
	mark := time.Now()
	var tenantStatus string
	err := e.pool.QueryRow(ctx, `
		SELECT t.status FROM devices d
		JOIN tenants t ON t.id = d.tenant_id
		WHERE d.id = $1::uuid`, deviceID).Scan(&tenantStatus)
	tenantMs := time.Since(mark).Milliseconds()
	if err == nil && tenantStatus == "suspended" {
		log.Warn("send blocked: tenant suspended", "pickup_ms", pickupMs, "tenant_ms", tenantMs)
		_ = e.msg.FailSend(ctx, cmd.MessageID, cmd.JobID, "ACCOUNT_SUSPENDED", "Akun sedang ditangguhkan.")
		return
	}
	mark = time.Now()
	cli, err := e.clients.Ensure(ctx, deviceID)
	ensureMs := time.Since(mark).Milliseconds()
	if err != nil {
		log.Warn("send failed: client unavailable", "error", err, "pickup_ms", pickupMs, "tenant_ms", tenantMs, "ensure_ms", ensureMs)
		_ = e.msg.FailSend(ctx, cmd.MessageID, cmd.JobID, "PROVIDER_ERROR", "Client WhatsApp tidak siap.")
		return
	}
	if !cli.IsConnected() || !cli.IsLoggedIn() {
		log.Warn("send failed: device unavailable", "pickup_ms", pickupMs, "tenant_ms", tenantMs, "ensure_ms", ensureMs)
		_ = e.msg.FailSend(ctx, cmd.MessageID, cmd.JobID, "DEVICE_UNAVAILABLE", "Device tidak terhubung.")
		return
	}

	phone := digitsOnly(cmd.To)
	waCacheHit := e.waCheck.get(deviceID, phone)
	var isOnWAMs int64
	if !waCacheHit {
		mark = time.Now()
		onWA, err := cli.IsOnWhatsApp(ctx, []string{"+" + phone})
		isOnWAMs = time.Since(mark).Milliseconds()
		if err == nil && len(onWA) > 0 {
			if !onWA[0].IsIn {
				log.Warn("send failed: recipient not on whatsapp", "pickup_ms", pickupMs, "tenant_ms", tenantMs, "ensure_ms", ensureMs, "isonwa_ms", isOnWAMs)
				_ = e.msg.FailSend(ctx, cmd.MessageID, cmd.JobID, "RECIPIENT_NOT_ON_WHATSAPP", "Nomor tujuan tidak terdaftar di WhatsApp.")
				return
			}
			e.waCheck.put(deviceID, phone)
		}
	}

	jid := types.NewJID(phone, types.DefaultUserServer)
	mark = time.Now()
	msg, err := buildOutbound(ctx, cli, cmd)
	buildMs := time.Since(mark).Milliseconds()
	if err != nil {
		log.Warn("build outbound failed", "error", err, "pickup_ms", pickupMs, "tenant_ms", tenantMs, "ensure_ms", ensureMs, "isonwa_ms", isOnWAMs, "build_ms", buildMs)
		_ = e.msg.FailSend(ctx, cmd.MessageID, cmd.JobID, "PROVIDER_ERROR", "Gagal menyiapkan pesan. Coba lagi nanti.")
		return
	}
	mark = time.Now()
	resp, err := cli.SendMessage(ctx, jid, msg)
	sendMs := time.Since(mark).Milliseconds()
	if err != nil {
		log.Warn("send message failed", "error", err, "pickup_ms", pickupMs, "tenant_ms", tenantMs, "ensure_ms", ensureMs, "isonwa_ms", isOnWAMs, "wa_cache_hit", waCacheHit, "build_ms", buildMs, "send_ms", sendMs)
		_ = e.msg.FailSend(ctx, cmd.MessageID, cmd.JobID, "PROVIDER_ERROR", "Gagal mengirim pesan. Coba lagi nanti.")
		return
	}
	mark = time.Now()
	if err := e.msg.FinishSend(ctx, cmd.MessageID, cmd.JobID, string(resp.ID), resp.Timestamp.UTC()); err != nil {
		log.Error("finish send failed", "error", err, "pickup_ms", pickupMs, "tenant_ms", tenantMs, "ensure_ms", ensureMs, "isonwa_ms", isOnWAMs, "wa_cache_hit", waCacheHit, "build_ms", buildMs, "send_ms", sendMs)
		return
	}
	finishMs := time.Since(mark).Milliseconds()
	dt := resp.DebugTimings
	log.Info("send done",
		"pickup_ms", pickupMs,
		"tenant_ms", tenantMs,
		"ensure_ms", ensureMs,
		"isonwa_ms", isOnWAMs,
		"wa_cache_hit", waCacheHit,
		"build_ms", buildMs,
		"send_ms", sendMs,
		"finish_ms", finishMs,
		"wa_lid_ms", dt.LIDFetch.Milliseconds(),
		"wa_queue_ms", dt.Queue.Milliseconds(),
		"wa_devices_ms", dt.GetDevices.Milliseconds(),
		"wa_send_ms", dt.Send.Milliseconds(),
		"wa_resp_ms", dt.Resp.Milliseconds(),
		"wa_retry_ms", dt.Retry.Milliseconds(),
	)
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
