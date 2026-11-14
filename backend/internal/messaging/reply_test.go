package messaging

import (
	"errors"
	"testing"
)

func TestValidateReply(t *testing.T) {
	cases := []struct {
		name    string
		in      ReplyInput
		wantErr bool
	}{
		{name: "empty", in: ReplyInput{}, wantErr: true},
		{name: "whitespace only", in: ReplyInput{Text: "   "}, wantErr: true},
		{name: "text", in: ReplyInput{Text: "Halo"}, wantErr: false},
		{name: "media only", in: ReplyInput{MediaPath: "tenant/file.jpg"}, wantErr: false},
		{name: "caption and media", in: ReplyInput{Text: "Lihat ini", MediaPath: "tenant/file.jpg"}, wantErr: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateReply(tc.in)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected validation error")
				}
				var validation ValidationError
				if !errors.As(err, &validation) {
					t.Fatalf("expected ValidationError, got %T", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
