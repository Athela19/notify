package device

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"time"

	"github.com/coder/websocket"

	"notifwa/internal/platform/httpapi"
	"notifwa/internal/platform/realtime"
)

func (h *Handler) ws(w http.ResponseWriter, r *http.Request) {
	user, tenant, ok := h.actor(w, r)
	if !ok {
		return
	}
	if err := requireVerified(user); err != nil {
		h.fail(w, r, err)
		return
	}

	id := r.PathValue("id")
	if !validUUID(id) {
		h.fail(w, r, ErrNotFound)
		return
	}
	if _, err := h.svc.Get(r.Context(), user, tenant.ID, id); err != nil {
		h.fail(w, r, err)
		return
	}

	if h.hub == nil {
		h.fail(w, r, errRealtimeUnavailable)
		return
	}

	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		OriginPatterns: h.originHosts,
	})
	if err != nil {
		h.log.Warn("websocket accept failed",
			"request_id", httpapi.RequestIDFrom(r.Context()),
			"device_id", id,
			"error", err,
		)
		return
	}
	defer conn.Close(websocket.StatusNormalClosure, "")

	ctx := conn.CloseRead(r.Context())

	events, unsub := h.hub.Subscribe(id)
	defer unsub()

	ping := time.NewTicker(25 * time.Second)
	defer ping.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ping.C:
			pctx, cancel := context.WithTimeout(ctx, 5*time.Second)
			err := conn.Ping(pctx)
			cancel()
			if err != nil {
				return
			}
		case ev, ok := <-events:
			if !ok {
				return
			}
			if err := writeWSEvent(ctx, conn, ev); err != nil {
				return
			}
		}
	}
}

func writeWSEvent(ctx context.Context, conn *websocket.Conn, ev realtime.Event) error {
	payload := map[string]any{"type": ev.Type}
	switch ev.Type {
	case "qr":
		payload["payload"] = ev.Payload
		if ev.ExpiresAt != nil {
			payload["expires_at"] = ev.ExpiresAt.UTC().Format(time.RFC3339Nano)
		}
	case "status":
		payload["status"] = ev.Status
		if ev.OccurredAt != nil {
			payload["occurred_at"] = ev.OccurredAt.UTC().Format(time.RFC3339Nano)
		}
	case "error":
		payload["code"] = ev.Code
		payload["message"] = ev.Message
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	wctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return conn.Write(wctx, websocket.MessageText, b)
}

func originHosts(origins []string) []string {
	out := make([]string, 0, len(origins))
	seen := map[string]struct{}{}
	for _, raw := range origins {
		u, err := url.Parse(raw)
		if err != nil || u.Host == "" {
			continue
		}
		if _, ok := seen[u.Host]; ok {
			continue
		}
		seen[u.Host] = struct{}{}
		out = append(out, u.Host)
	}
	return out
}
