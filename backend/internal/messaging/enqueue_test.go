package messaging

import "testing"

func TestSendJobPayloadPropagatesRequestID(t *testing.T) {
	t.Parallel()
	in := SendInput{DeviceID: "device-1", RequestID: "req_abc123"}
	payload := sendJobPayload("message-1", "628123", "halo", "text", in)
	if payload["request_id"] != "req_abc123" {
		t.Fatalf("request_id=%q", payload["request_id"])
	}
	if payload["message_id"] != "message-1" || payload["device_id"] != "device-1" {
		t.Fatalf("unexpected payload=%v", payload)
	}

	without := sendJobPayload("message-2", "628123", "halo", "text", SendInput{DeviceID: "device-1"})
	if _, ok := without["request_id"]; ok {
		t.Fatalf("empty request_id should not be written: %v", without)
	}
}
