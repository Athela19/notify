package whatsapp

import (
	"context"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"
)

func TestOpenStore(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		dsn = os.Getenv("WA_STORE_DSN")
	}
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL / WA_STORE_DSN tidak diisi")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	store, err := Open(ctx, dsn, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	dev := store.Container().NewDevice()
	if dev == nil || dev.RegistrationID == 0 {
		t.Fatal("NewDevice gagal")
	}
}
