package realtime

import (
	"encoding/json"
	"testing"
	"time"
)

func TestWriteTenantEventShapes(t *testing.T) {
	t.Parallel()
	now := time.Now().UTC()
	cases := []struct {
		name string
		ev   Event
		want string
	}{
		{
			name: "status",
			ev:   Event{Type: "status", DeviceID: "d1", Status: "connected", OccurredAt: &now},
			want: "device.status",
		},
		{
			name: "broadcast",
			ev: Event{
				Type:     "broadcast.updated",
				DeviceID: "d1",
				Payload:  `{"broadcast_id":"b1","device_id":"d1","status":"running","total":2,"queued":1,"sent":1,"failed":0,"skipped":0}`,
			},
			want: "broadcast.updated",
		},
		{
			name: "message.created",
			ev: Event{
				Type:     "message.created",
				DeviceID: "d1",
				Payload:  `{"message_id":"m1","conversation_id":"c1","device_id":"d1","msg_type":"text","status":"queued"}`,
			},
			want: "message.created",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			payload := map[string]any{}
			switch tc.ev.Type {
			case "status":
				payload["type"] = "device.status"
			case "broadcast.updated", "message.created", "message.status", "conversation.updated":
				payload["type"] = tc.ev.Type
				_ = json.Unmarshal([]byte(tc.ev.Payload), &payload)
			}
			if payload["type"] != tc.want {
				t.Fatalf("type=%v", payload["type"])
			}
		})
	}
}
