package whatsapp

import (
	"testing"
	"time"

	"go.mau.fi/whatsmeow"
)

func TestUploadCacheHitAndDeviceIsolation(t *testing.T) {
	c := newUploadCache()
	keyA := uploadKey{deviceID: "dev-a", path: "/tmp/f.pdf", size: 10, mtimeNano: 42}
	keyB := uploadKey{deviceID: "dev-b", path: "/tmp/f.pdf", size: 10, mtimeNano: 42}
	up := whatsmeow.UploadResponse{URL: "https://contoh.invalid/media"}
	c.put(keyA, up)

	got, ok := c.get(keyA)
	if !ok || got.URL != up.URL {
		t.Fatalf("device-a harus hit, got %+v ok=%v", got, ok)
	}
	if _, ok := c.get(keyB); ok {
		t.Fatal("device-b tidak boleh memakai hasil upload device-a")
	}
	changed := keyA
	changed.mtimeNano = 43
	if _, ok := c.get(changed); ok {
		t.Fatal("file berubah (mtime beda) tidak boleh hit")
	}
}

func TestUploadCacheExpiryAndDropDevice(t *testing.T) {
	c := newUploadCache()
	key := uploadKey{deviceID: "dev-a", path: "/tmp/f.pdf", size: 10, mtimeNano: 42}
	c.put(key, whatsmeow.UploadResponse{URL: "https://contoh.invalid/media"})
	c.entries[key] = uploadEntry{up: whatsmeow.UploadResponse{URL: "https://contoh.invalid/media"}, expires: time.Now().Add(-time.Second)}
	if _, ok := c.get(key); ok {
		t.Fatal("entri kedaluwarsa tidak boleh hit")
	}

	c.put(key, whatsmeow.UploadResponse{URL: "https://contoh.invalid/media"})
	c.dropDevice("dev-a")
	if _, ok := c.get(key); ok {
		t.Fatal("entri device yang di-drop harus hilang")
	}
}

func TestWACheckFreshBoundaries(t *testing.T) {
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	if !waCheckFresh(now.Add(-29*24*time.Hour), now) {
		t.Fatal("cek 29 hari lalu harus segar")
	}
	if waCheckFresh(now.Add(-31*24*time.Hour), now) {
		t.Fatal("cek 31 hari lalu harus basi")
	}
	if waCheckFresh(time.Time{}, now) {
		t.Fatal("tanpa tanggal cek harus basi")
	}
}
