package whatsapp

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
)

type avatarCmd struct {
	Op        string `json:"op"`
	ContactID string `json:"contact_id"`
	TenantID  string `json:"tenant_id"`
}

func parseAvatarCmd(payload string) (avatarCmd, bool) {
	var cmd avatarCmd
	if err := json.Unmarshal([]byte(strings.TrimSpace(payload)), &cmd); err != nil {
		return avatarCmd{}, false
	}
	if cmd.Op != "fetch_avatar" || !isUUID(cmd.ContactID) || !isUUID(cmd.TenantID) {
		return avatarCmd{}, false
	}
	return cmd, true
}

func (e *Engine) handleFetchAvatar(ctx context.Context, deviceID string, cmd avatarCmd) {
	var held bool
	err := e.pool.QueryRow(ctx, `
		SELECT true FROM devices
		WHERE id = $1::uuid AND engine_instance_id = $2 AND lease_expires_at > now()`,
		deviceID, e.opts.InstanceID).Scan(&held)
	if err != nil || !held {
		return
	}
	var jidStr string
	err = e.pool.QueryRow(ctx, `
		SELECT jid FROM contacts
		WHERE id = $1::uuid AND tenant_id = $2::uuid AND device_id = $3::uuid`,
		cmd.ContactID, cmd.TenantID, deviceID).Scan(&jidStr)
	if err != nil {
		return
	}
	jid, err := types.ParseJID(jidStr)
	if err != nil {
		e.log.Warn("avatar: jid tidak valid", "device_id", deviceID, "error", err)
		return
	}
	cli, err := e.clients.Ensure(ctx, deviceID)
	if err != nil {
		e.log.Warn("avatar: client tidak tersedia", "device_id", deviceID, "error", err)
		return
	}
	if !cli.IsConnected() || !cli.IsLoggedIn() {
		return
	}
	info, err := cli.GetProfilePictureInfo(ctx, jid, &whatsmeow.GetProfilePictureParams{Preview: true})
	if err != nil {
		if errors.Is(err, whatsmeow.ErrProfilePictureNotSet) || errors.Is(err, whatsmeow.ErrProfilePictureUnauthorized) {
			e.upsertAvatar(ctx, cmd, "", "", true)
			return
		}
		e.log.Warn("avatar: gagal ambil foto profil", "device_id", deviceID, "error", err)
		return
	}
	if info == nil || info.URL == "" {
		e.upsertAvatar(ctx, cmd, "", "", true)
		return
	}
	e.upsertAvatar(ctx, cmd, info.URL, info.ID, false)
}

func (e *Engine) upsertAvatar(ctx context.Context, cmd avatarCmd, url, pictureID string, notFound bool) {
	_, err := e.pool.Exec(ctx, `
		INSERT INTO contact_avatars (contact_id, tenant_id, url, picture_id, not_found, fetched_at, requested_at)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5, now(), now())
		ON CONFLICT (contact_id) DO UPDATE
		SET url = $3, picture_id = $4, not_found = $5, fetched_at = now(), requested_at = now()`,
		cmd.ContactID, cmd.TenantID, url, pictureID, notFound)
	if err != nil {
		e.log.Error("avatar: gagal simpan foto profil", "error", err)
	}
}
