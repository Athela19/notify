package whatsapp

import (
	"context"
	"encoding/json"
	"strings"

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
}

func (e *Engine) handleSend(ctx context.Context, deviceID string, cmd sendCmd) {
	if cmd.JobID == "" || cmd.MessageID == "" || cmd.To == "" {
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
	resp, err := cli.SendMessage(ctx, jid, &waE2E.Message{
		Conversation: proto.String(cmd.Text),
	})
	if err != nil {
		e.log.Warn("send message failed", "device_id", deviceID, "error", err)
		_ = e.msg.FailSend(ctx, cmd.MessageID, cmd.JobID, "PROVIDER_ERROR", "Gagal mengirim pesan. Coba lagi nanti.")
		return
	}
	if err := e.msg.FinishSend(ctx, cmd.MessageID, cmd.JobID, string(resp.ID), resp.Timestamp.UTC()); err != nil {
		e.log.Error("finish send failed", "device_id", deviceID, "error", err)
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
