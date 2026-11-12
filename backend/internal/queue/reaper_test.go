package queue

import "testing"

func TestParseSend(t *testing.T) {
	t.Parallel()
	p, err := ParseSend([]byte(`{"message_id":"a","device_id":"b","to":"62","text":"hi"}`))
	if err != nil {
		t.Fatal(err)
	}
	if p.MessageID != "a" || p.DeviceID != "b" || p.To != "62" || p.Text != "hi" {
		t.Fatalf("%+v", p)
	}
}
