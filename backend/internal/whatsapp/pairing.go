package whatsapp

import (
	"context"
	"errors"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
)

func (e *Engine) startPairing(parent context.Context, d Dev) {
	e.pairMu.Lock()
	if _, running := e.pairing[d.ID]; running {
		e.pairMu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(parent)
	job := &pairJob{cancel: cancel}
	e.pairing[d.ID] = job
	e.pairMu.Unlock()

	go func() {
		defer func() {
			e.pairMu.Lock()
			if cur := e.pairing[d.ID]; cur == job {
				delete(e.pairing, d.ID)
			}
			e.pairMu.Unlock()
			cancel()
		}()
		if err := e.pair(ctx, d); err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
			e.log.Error("pairing failed", "device_id", d.ID, "error", err)
		}
	}()
}

func (e *Engine) stopPairingExcept(keep map[string]struct{}) {
	e.pairMu.Lock()
	var cancelList []context.CancelFunc
	for id, job := range e.pairing {
		if _, ok := keep[id]; ok {
			continue
		}
		delete(e.pairing, id)
		cancelList = append(cancelList, job.cancel)
	}
	e.pairMu.Unlock()
	for _, cancel := range cancelList {
		cancel()
	}
}

func (e *Engine) pair(ctx context.Context, d Dev) error {
	deadline := time.Now().Add(e.opts.PairingTimeout)
	ctx, cancel := context.WithDeadline(ctx, deadline)
	defer cancel()

	cli, err := e.clients.Ensure(ctx, d.ID)
	if err != nil {
		return e.failPair(ctx, d, "PAIRING_FAILED", "Gagal menghubungkan. Silakan coba lagi.", err)
	}

	if cli.IsLoggedIn() {
		if e.hasPhone(ctx, d.ID) {
			return e.finishExisting(ctx, d, cli)
		}
		e.purgeSession(ctx, d.ID)
		cli, err = e.clients.Ensure(ctx, d.ID)
		if err != nil {
			return e.failPair(ctx, d, "PAIRING_FAILED", "Gagal menghubungkan. Silakan coba lagi.", err)
		}
	}

	qrCh, err := cli.GetQRChannel(ctx)
	if err != nil {
		if errors.Is(err, whatsmeow.ErrQRStoreContainsID) || errors.Is(err, whatsmeow.ErrQRAlreadyConnected) {
			if e.hasPhone(ctx, d.ID) {
				return e.finishExisting(ctx, d, cli)
			}
			e.purgeSession(ctx, d.ID)
			cli, err = e.clients.Ensure(ctx, d.ID)
			if err != nil {
				return e.failPair(ctx, d, "PAIRING_FAILED", "Gagal menghubungkan. Silakan coba lagi.", err)
			}
			qrCh, err = cli.GetQRChannel(ctx)
			if err != nil {
				return e.failPair(ctx, d, "PAIRING_FAILED", "Gagal menghubungkan. Silakan coba lagi.", err)
			}
		} else {
			return e.failPair(ctx, d, "PAIRING_FAILED", "Gagal menghubungkan. Silakan coba lagi.", err)
		}
	}

	if err := cli.Connect(); err != nil {
		return e.failPair(ctx, d, "PAIRING_FAILED", "Tidak bisa menghubungi WhatsApp. Coba lagi sebentar ya.", err)
	}

	for {
		select {
		case <-ctx.Done():
			cli.Disconnect()
			bg := context.WithoutCancel(ctx)
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				if err := setPending(bg, e.pool, d.ID); err != nil {
					e.log.Error("reset pending failed", "device_id", d.ID, "error", err)
				}
				publishError(bg, e.pool, d.ID, "PAIRING_TIMEOUT", "Waktu habis. Silakan hubungkan ulang.")
				publishStatus(bg, e.pool, d.ID, "pending")
				e.log.Info("pairing timeout", "device_id", d.ID)
			} else {
				e.log.Info("pairing canceled", "device_id", d.ID)
			}
			return ctx.Err()
		case item, ok := <-qrCh:
			if !ok {
				return nil
			}
			switch item.Event {
			case whatsmeow.QRChannelEventCode:
				expires := time.Now().UTC().Add(item.Timeout)
				if err := setStatus(ctx, e.pool, d.ID, "qr_pending"); err != nil {
					return e.failPair(ctx, d, "PAIRING_FAILED", "Gagal menghubungkan. Silakan coba lagi.", err)
				}
				publishStatus(ctx, e.pool, d.ID, "qr_pending")
				publishQR(ctx, e.pool, d.ID, item.Code, expires)
				e.log.Info("qr issued", "device_id", d.ID)
			case "success":
				return e.onPaired(ctx, d, cli)
			case "timeout":
				cli.Disconnect()
				bg := context.WithoutCancel(ctx)
				_ = setPending(bg, e.pool, d.ID)
				publishError(bg, e.pool, d.ID, "PAIRING_TIMEOUT", "Waktu habis. Silakan hubungkan ulang.")
				publishStatus(bg, e.pool, d.ID, "pending")
				return nil
			case "error", "err-unexpected-state", "err-client-outdated", "err-scanned-without-multidevice":
				msg := "Gagal menghubungkan. Silakan coba lagi."
				if item.Event == "err-scanned-without-multidevice" {
					msg = "Aktifkan WhatsApp multi-device di HP Anda, lalu coba lagi."
				}
				cause := item.Error
				if cause == nil {
					cause = errors.New(item.Event)
				}
				return e.failPair(ctx, d, "PAIRING_FAILED", msg, cause)
			}
		}
	}
}

func (e *Engine) failPair(ctx context.Context, d Dev, code, message string, cause error) error {
	bg := context.WithoutCancel(ctx)
	if cli, ok := e.clients.Get(d.ID); ok {
		cli.Disconnect()
	}
	if err := setError(bg, e.pool, d.ID); err != nil {
		e.log.Error("set error status failed", "device_id", d.ID, "error", err)
	}
	publishError(bg, e.pool, d.ID, code, message)
	publishStatus(bg, e.pool, d.ID, "error")
	return cause
}

func (e *Engine) finishExisting(ctx context.Context, d Dev, cli *whatsmeow.Client) error {
	if !cli.IsConnected() {
		if err := cli.Connect(); err != nil {
			return e.failPair(ctx, d, "PAIRING_FAILED", "Tidak bisa menghubungi WhatsApp. Coba lagi sebentar ya.", err)
		}
	}
	return e.onPaired(ctx, d, cli)
}

func (e *Engine) onPaired(ctx context.Context, d Dev, cli *whatsmeow.Client) error {
	jid := types.EmptyJID
	if cli.Store != nil && cli.Store.ID != nil {
		jid = *cli.Store.ID
	}
	if jid.IsEmpty() {
		return e.failPair(ctx, d, "PAIRING_FAILED", "Gagal menghubungkan. Silakan coba lagi.", errors.New("paired without jid"))
	}

	linkJID, phone := resolveIdentity(ctx, cli, jid)
	if err := e.store.Link(ctx, d.ID, linkJID); err != nil {
		return e.failPair(ctx, d, "PAIRING_FAILED", "Gagal menghubungkan. Silakan coba lagi.", err)
	}

	if err := setConnected(ctx, e.pool, d.ID, phone); err != nil {
		if errors.Is(err, errPhoneTaken) {
			cli.Disconnect()
			_ = setError(ctx, e.pool, d.ID)
			publishError(ctx, e.pool, d.ID, "PHONE_ALREADY_LINKED", "Nomor WhatsApp ini sudah dipakai device lain.")
			publishStatus(ctx, e.pool, d.ID, "error")
			e.log.Warn("phone already linked", "device_id", d.ID)
			return err
		}
		return e.failPair(ctx, d, "PAIRING_FAILED", "Gagal menghubungkan. Silakan coba lagi.", err)
	}
	publishStatus(ctx, e.pool, d.ID, "connected")
	if err := auditConnected(ctx, e.pool, d.TenantID, d.ID); err != nil {
		e.log.Warn("audit device.connected failed", "device_id", d.ID, "error", err)
	}
	e.emitDeviceEvent(ctx, d.TenantID, d.ID, "device.connected", "connected")
	e.log.Info("device connected", "device_id", d.ID)
	return nil
}

func resolveIdentity(ctx context.Context, cli *whatsmeow.Client, jid types.JID) (linkJID string, phone string) {
	linkJID = jid.String()
	switch jid.Server {
	case types.DefaultUserServer, types.LegacyUserServer:
		return linkJID, phoneDigits(jid.User)
	case types.HiddenUserServer:
		if cli != nil && cli.Store != nil && cli.Store.LIDs != nil {
			pn, err := cli.Store.LIDs.GetPNForLID(ctx, jid)
			if err == nil && !pn.IsEmpty() {
				return pn.String(), phoneDigits(pn.User)
			}
		}
	}
	return linkJID, phoneDigits(jid.User)
}
