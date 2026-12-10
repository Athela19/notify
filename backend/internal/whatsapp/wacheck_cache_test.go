package whatsapp

import (
	"testing"
	"time"
)

func TestWACheckCacheHitAndDeviceIsolation(t *testing.T) {
	c := newWACheckCache()
	if c.get("dev-a", "62812") {
		t.Fatal("cache kosong harus miss")
	}
	c.put("dev-a", "62812")
	if !c.get("dev-a", "62812") {
		t.Fatal("setelah put harus hit")
	}
	if c.get("dev-b", "62812") {
		t.Fatal("device lain (tenant lain) tidak boleh hit")
	}
	if c.get("dev-a", "62813") {
		t.Fatal("nomor lain tidak boleh hit")
	}
}

func TestWACheckCacheExpiry(t *testing.T) {
	c := newWACheckCache()
	c.ttl = 20 * time.Millisecond
	c.put("dev-a", "62812")
	if !c.get("dev-a", "62812") {
		t.Fatal("sebelum expiry harus hit")
	}
	time.Sleep(40 * time.Millisecond)
	if c.get("dev-a", "62812") {
		t.Fatal("setelah expiry harus miss")
	}
}

func TestWACheckCacheDropDevice(t *testing.T) {
	c := newWACheckCache()
	c.put("dev-a", "62812")
	c.put("dev-a", "62813")
	c.put("dev-b", "62812")
	c.dropDevice("dev-a")
	if c.get("dev-a", "62812") || c.get("dev-a", "62813") {
		t.Fatal("entri device yang di-drop harus hilang")
	}
	if !c.get("dev-b", "62812") {
		t.Fatal("entri device lain tidak boleh ikut terhapus")
	}
}

func TestWACheckCacheEvictsOldestWhenFull(t *testing.T) {
	c := newWACheckCache()
	c.max = 2
	c.put("dev-a", "62811")
	c.put("dev-a", "62812")
	c.put("dev-a", "62813")
	if c.lenEntries() != 2 {
		t.Fatalf("ukuran cache = %d, ingin 2", c.lenEntries())
	}
	if c.get("dev-a", "62811") {
		t.Fatal("entri tertua harus ter-evict")
	}
	if !c.get("dev-a", "62812") || !c.get("dev-a", "62813") {
		t.Fatal("entri baru harus tetap ada")
	}
}

func TestWACheckCacheNilReceiver(t *testing.T) {
	var c *waCheckCache
	if c.get("dev-a", "62812") {
		t.Fatal("nil cache harus miss, bukan panic")
	}
	c.put("dev-a", "62812")
	c.dropDevice("dev-a")
}
