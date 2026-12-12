package realtime

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// TestWriteTenantEventShapes menjalankan WriteTenantEvent produksi lewat
// koneksi WebSocket sungguhan (server httptest + client coder/websocket),
// bukan dengan menyalin logika switch ke dalam test.
func TestWriteTenantEventShapes(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 12, 10, 0, 0, 123000000, time.UTC)
	events := []Event{
		{Type: "status", DeviceID: "d1", Status: "connected", OccurredAt: &now},
		{Type: "error", DeviceID: "d2", Code: "PAIRING_TIMEOUT", Message: "qr kedaluwarsa"},
		{Type: "broadcast.updated", DeviceID: "d1", Payload: `{"broadcast_id":"b1","status":"running","total":2}`},
		{Type: "message.created", DeviceID: "dX", Payload: `{"message_id":"m1","device_id":"d9","status":"queued"}`},
		{Type: "mystery", DeviceID: "d1", Payload: `{"x":1}`}, // tidak dikenal: tidak boleh ditulis
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: []string{"*"}})
		if err != nil {
			return
		}
		defer conn.Close(websocket.StatusNormalClosure, "")
		for _, ev := range events {
			if err := WriteTenantEvent(r.Context(), conn, ev); err != nil {
				return
			}
		}
		// Tahan koneksi sampai client menutup agar semua frame terbaca.
		_, _, _ = conn.Read(r.Context())
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws"
	conn, _, err := websocket.Dial(ctx, url, &websocket.DialOptions{
		HTTPHeader: http.Header{"Origin": {"http://localhost:5173"}},
	})
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close(websocket.StatusNormalClosure, "")

	readOne := func() map[string]any {
		t.Helper()
		_, data, err := conn.Read(ctx)
		if err != nil {
			t.Fatalf("read: %v", err)
		}
		var payload map[string]any
		if err := json.Unmarshal(data, &payload); err != nil {
			t.Fatalf("payload bukan JSON: %v (%s)", err, data)
		}
		return payload
	}

	got := readOne()
	if got["type"] != "device.status" || got["device_id"] != "d1" || got["status"] != "connected" {
		t.Fatalf("status payload=%v", got)
	}
	if got["occurred_at"] != now.Format(time.RFC3339Nano) {
		t.Fatalf("occurred_at=%v want %v", got["occurred_at"], now.Format(time.RFC3339Nano))
	}

	got = readOne()
	if got["type"] != "device.error" || got["device_id"] != "d2" || got["code"] != "PAIRING_TIMEOUT" || got["message"] != "qr kedaluwarsa" {
		t.Fatalf("error payload=%v", got)
	}

	got = readOne()
	// Payload broadcast tidak memuat device_id: fallback ke ev.DeviceID.
	if got["type"] != "broadcast.updated" || got["broadcast_id"] != "b1" || got["status"] != "running" || got["device_id"] != "d1" {
		t.Fatalf("broadcast payload=%v", got)
	}

	got = readOne()
	// device_id dari payload menang atas ev.DeviceID.
	if got["type"] != "message.created" || got["message_id"] != "m1" || got["device_id"] != "d9" {
		t.Fatalf("message payload=%v", got)
	}

	// Event tak dikenal tidak menghasilkan frame apa pun.
	noMsgCtx, cancel2 := context.WithTimeout(ctx, 300*time.Millisecond)
	defer cancel2()
	if _, data, err := conn.Read(noMsgCtx); err == nil {
		t.Fatalf("event tak dikenal menghasilkan frame: %s", data)
	}
}

// TestWSHandlerTenantIsolation menjalankan WSHandler produksi: hanya tenant
// pemilik yang menerima event tenantnya, event QR tidak pernah difanout ke
// subscriber tenant, dan dial tanpa identitas ditolak RequireUser.
func TestWSHandlerTenantIsolation(t *testing.T) {
	t.Parallel()
	hub := NewHub(nil, slog.Default())
	handler := &WSHandler{
		Hub:         hub,
		OriginHosts: []string{"localhost:5173"},
		RequireUser: func(w http.ResponseWriter, r *http.Request) (string, bool) {
			tenantID := r.Header.Get("X-Test-Tenant")
			if tenantID == "" {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return "", false
			}
			return tenantID, true
		},
	}
	srv := httptest.NewServer(handler)
	defer srv.Close()
	url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/api/v1/realtime/ws"

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// Tanpa identitas: RequireUser menolak sebelum upgrade.
	if _, _, err := websocket.Dial(ctx, url, &websocket.DialOptions{
		HTTPHeader: http.Header{"Origin": {"http://localhost:5173"}},
	}); err == nil {
		t.Fatal("dial tanpa tenant harus ditolak")
	}

	conn, _, err := websocket.Dial(ctx, url, &websocket.DialOptions{
		HTTPHeader: http.Header{
			"Origin":       {"http://localhost:5173"},
			"X-Test-Tenant": {"t1"},
		},
	})
	if err != nil {
		t.Fatalf("dial tenant t1: %v", err)
	}
	defer conn.Close(websocket.StatusNormalClosure, "")

	// Tunggu sampai handler benar-benar subscribe (SubscribeTenant tidak
	// melakukan replay, jadi fanout sebelum ini akan hilang).
	deadline := time.Now().Add(3 * time.Second)
	for {
		hub.mu.Lock()
		n := len(hub.tenantSubs["t1"])
		hub.mu.Unlock()
		if n > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("handler tidak subscribe tenant")
		}
		time.Sleep(10 * time.Millisecond)
	}

	// Event tenant lain dan QR tidak boleh sampai ke client t1.
	hub.fanout(Event{TenantID: "t2", DeviceID: "d1", Type: "status", Status: "connected"})
	hub.fanout(Event{TenantID: "t1", DeviceID: "d1", Type: "qr", Payload: "SECRET-QR"})

	// Event milik t1 harus sampai dengan bentuk device.status.
	hub.fanout(Event{TenantID: "t1", DeviceID: "d1", Type: "status", Status: "disconnected"})

	_, data, err := conn.Read(ctx)
	if err != nil {
		t.Fatalf("read event t1: %v", err)
	}
	var payload map[string]any
	if err := json.Unmarshal(data, &payload); err != nil {
		t.Fatalf("payload bukan JSON: %v (%s)", err, data)
	}
	if payload["type"] != "device.status" || payload["status"] != "disconnected" || payload["device_id"] != "d1" {
		t.Fatalf("payload=%v (event t2/qr bocor atau bentuk salah)", payload)
	}

	shortCtx, cancel2 := context.WithTimeout(ctx, 300*time.Millisecond)
	defer cancel2()
	if _, data, err := conn.Read(shortCtx); err == nil {
		t.Fatalf("frame tak terduga untuk t1: %s", data)
	}
}
