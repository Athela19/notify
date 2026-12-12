package realtime

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"time"

	"github.com/coder/websocket"
)

type WSHandler struct {
	Hub          *Hub
	OriginHosts  []string
	RequireUser  func(w http.ResponseWriter, r *http.Request) (tenantID string, ok bool)
	OnAcceptFail func(r *http.Request, err error)
}

func OriginHosts(origins []string) []string {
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

func (h *WSHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if h == nil || h.Hub == nil || h.RequireUser == nil {
		http.Error(w, "realtime unavailable", http.StatusServiceUnavailable)
		return
	}
	tenantID, ok := h.RequireUser(w, r)
	if !ok {
		return
	}

	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		OriginPatterns: h.OriginHosts,
	})
	if err != nil {
		if h.OnAcceptFail != nil {
			h.OnAcceptFail(r, err)
		}
		return
	}
	defer conn.Close(websocket.StatusNormalClosure, "")

	ctx := conn.CloseRead(r.Context())
	events, unsub := h.Hub.SubscribeTenant(tenantID)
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
			if err := WriteTenantEvent(ctx, conn, ev); err != nil {
				return
			}
		}
	}
}

func WriteTenantEvent(ctx context.Context, conn *websocket.Conn, ev Event) error {
	payload := map[string]any{}
	switch ev.Type {
	case "status":
		payload["type"] = "device.status"
		payload["device_id"] = ev.DeviceID
		payload["status"] = ev.Status
		if ev.OccurredAt != nil {
			payload["occurred_at"] = ev.OccurredAt.UTC().Format(time.RFC3339Nano)
		}
	case "error":
		payload["type"] = "device.error"
		payload["device_id"] = ev.DeviceID
		payload["code"] = ev.Code
		payload["message"] = ev.Message
	case "broadcast.updated", "message.created", "message.status", "conversation.updated", "device.send_paused":
		payload["type"] = ev.Type
		if ev.Payload != "" {
			var body map[string]any
			if err := json.Unmarshal([]byte(ev.Payload), &body); err == nil {
				for k, v := range body {
					payload[k] = v
				}
			}
		}
		if _, ok := payload["device_id"]; !ok && ev.DeviceID != "" {
			payload["device_id"] = ev.DeviceID
		}
	default:
		return nil
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	wctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return conn.Write(wctx, websocket.MessageText, b)
}
