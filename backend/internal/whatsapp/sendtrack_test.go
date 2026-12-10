package whatsapp

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestSendTrackingRefcount(t *testing.T) {
	e := &Engine{}
	if e.sendActive("dev-a") {
		t.Fatal("engine baru tidak boleh punya send aktif")
	}
	e.beginSend("dev-a")
	e.beginSend("dev-a")
	e.beginSend("dev-b")
	if !e.sendActive("dev-a") || !e.sendActive("dev-b") {
		t.Fatal("device dengan beginSend harus aktif")
	}
	e.endSend("dev-a")
	if !e.sendActive("dev-a") {
		t.Fatal("refcount 2 dikurangi 1 harus tetap aktif")
	}
	e.endSend("dev-a")
	if e.sendActive("dev-a") {
		t.Fatal("refcount habis harus tidak aktif")
	}
	if !e.sendActive("dev-b") {
		t.Fatal("device lain tidak boleh terpengaruh")
	}
	snap := e.sendingSnapshot()
	if len(snap) != 1 {
		t.Fatalf("snapshot = %v, ingin hanya dev-b", snap)
	}
	if _, ok := snap["dev-b"]; !ok {
		t.Fatal("snapshot harus memuat dev-b")
	}
}

func TestWaitSendIdleReturnsWhenIdle(t *testing.T) {
	e := &Engine{}
	if !e.waitSendIdle(context.Background(), "dev-a") {
		t.Fatal("idle harus langsung true")
	}
}

func TestWaitSendIdleWaitsForEndSend(t *testing.T) {
	e := &Engine{}
	e.beginSend("dev-a")
	go func() {
		time.Sleep(50 * time.Millisecond)
		e.endSend("dev-a")
	}()
	start := time.Now()
	if !e.waitSendIdle(context.Background(), "dev-a") {
		t.Fatal("harus true setelah send selesai")
	}
	if time.Since(start) < 40*time.Millisecond {
		t.Fatal("waitSendIdle kembali terlalu cepat, tidak benar-benar menunggu")
	}
}

func TestWaitSendIdleContextTimeout(t *testing.T) {
	e := &Engine{}
	e.beginSend("dev-a")
	defer e.endSend("dev-a")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	if e.waitSendIdle(ctx, "dev-a") {
		t.Fatal("ctx habis saat send masih aktif harus false")
	}
}

func TestSendTrackingConcurrent(t *testing.T) {
	e := &Engine{}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				e.beginSend("dev-a")
				_ = e.sendActive("dev-a")
				_ = e.sendingSnapshot()
				e.endSend("dev-a")
			}
		}()
	}
	wg.Wait()
	if e.sendActive("dev-a") {
		t.Fatal("semua send harus selesai setelah goroutine selesai")
	}
}
