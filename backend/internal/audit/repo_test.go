package audit

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCursorRoundTrip(t *testing.T) {
	t.Parallel()
	created := time.Date(2026, 11, 17, 10, 20, 30, 123, time.UTC)
	id := "11111111-2222-3333-4444-555555555555"
	raw := encodeCursor(created, id)
	got, err := decodeCursor(raw)
	if err != nil {
		t.Fatal(err)
	}
	if !got.CreatedAt.Equal(created) || got.ID != id {
		t.Fatalf("cursor=%+v", got)
	}
	for _, value := range []string{"", "not-base64", "bad|not-a-uuid", "bad-time|" + id} {
		if _, err := decodeCursor(value); err == nil {
			t.Fatalf("decodeCursor(%q) succeeded", value)
		}
	}
}

func TestListValidation(t *testing.T) {
	t.Parallel()
	svc := &Service{}
	from := time.Now()
	to := from.Add(-time.Hour)
	cases := []Filter{
		{ActorType: "robot"},
		{From: &from, To: &to},
		{Cursor: "invalid"},
		{Action: string(make([]byte, 101))},
	}
	for _, filter := range cases {
		if _, _, err := svc.List(context.Background(), "tenant", filter); err == nil {
			t.Fatalf("filter %+v succeeded", filter)
		} else {
			var validation ValidationError
			if !errors.As(err, &validation) {
				t.Fatalf("filter %+v returned %T, want ValidationError", filter, err)
			}
		}
	}
}
