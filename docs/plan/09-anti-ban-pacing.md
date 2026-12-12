# Rencana — Pacing Pengiriman & Proteksi Anti-Ban

**Status:** Selesai dikerjakan (2026-12-12) — migrasi memakai nomor `0014_send_pacing.sql` karena `0011`–`0013` sudah terpakai; uji manual kirim nyata ke nomor uji belum dijalankan (dicek mandiri pemilik), integration test pacing lolos di DB Neon.
**Revisi:** 2026-11-18
**Prasyarat:** Tidak ada.

Dokumen acuan: `docs/feat/04-MESSAGING.md`, `docs/feat/07-QUEUE.md`, `docs/feat/03-DEVICE.md`.

## 1. Tujuan

Menaikkan kapasitas kirim secara **bertahap dan terlihat seperti manusia**, bukan dengan mempercepat. Fokus: pacing per device dengan jitter, penyebaran siaran lewat `jobs.run_at`, circuit breaker saat gagal beruntun, cache pemeriksaan WhatsApp, dan cache upload media — sehingga 10 device × 1000 penerima bisa terpenuhi dalam hitungan jam tanpa memicu ban.

## 2. Kondisi Saat Ini

| Area | Fakta |
|---|---|
| Worker | 1 instance, `pace = 1.5s` global, poll 500ms, wait 60s (`internal/queue/worker.go`). Job diklaim `LIMIT 1` + `NOT EXISTS` job `processing` untuk device yang sama (`internal/queue/job.go`), sehingga per device maksimal 1 job sekuensial. |
| Siaran | Expand penerima → `messages` + job `send_message` dalam satu transaksi; semua job `run_at = now()` (langsung eligible sekaligus). |
| WhatsApp check | `IsOnWhatsApp` dipanggil **per pesan** di `internal/whatsapp/send.go` (2x network call per kirim). |
| Media | File di-upload ulang per pesan, tanpa cache (`send.go` `buildOutbound`). |
| Rate limit | Tidak ada pacing/jitter; kegagalan tidak dihitung per device; penanganan ban reaktif (`TemporaryBan` → `suspended`). |
| Batas | `maxRecipients = 500` (`internal/broadcast/parse.go`), `queueLimit = 1000` per tenant, dihitung per tenant bukan per device (`internal/messaging/service.go`, `store.go`). |
| Deploy | docker-compose: 1 `worker`, 1 `engine`; `Claim` sudah `FOR UPDATE SKIP LOCKED` jadi multi-worker aman. |

## 3. Ruang Lingkup

| Masuk | Di luar |
|---|---|
| Pacing per device dengan jitter (konfigurasi `SEND_PACE_*`) | Segmentasi/template variasi konten di UI |
| Spread siaran: stagger `run_at` per penerima | Migrasi ke WhatsApp Business API |
| Circuit breaker: jeda otomatis device saat gagal beruntun | Gerbang penerima (plan 10) |
| Cache `IsOnWhatsApp` (kolom kontak) + TTL | Opt-out STOP (plan 11) |
| Cache upload media in-memory di engine | Perubahan alur billing/kuota |
| Backoff + jitter untuk retry job; `run_at` spread | Pengangkatan permanen `maxRecipients` |
| Multi-worker (compose `replicas`) untuk throughput | |
| Kenaikan `maxRecipients` bertahap (500→1000) via env | |

## 4. Keputusan yang Perlu Dikonfirmasi

| # | Keputusan | Usulan |
|---|---|---|
| 1 | Besaran pacing | Default `SEND_PACE_MIN_MS=4000`, `SEND_PACE_JITTER_MS=4000` (4–8 detik per pesan per device), bisa di override env per tenant saat plan 03. |
| 2 | Sebaran siaran | Saat expand, `run_at` per penerima = `now + i × pace + jitter`; estimasi selesai ditampilkan di detail siaran. |
| 3 | Circuit breaker | ≥5 kegagalan device-side berturut-turut (`PROVIDER_ERROR`/`DEVICE_UNAVAILABLE`, bukan `RECIPIENT_NOT_ON_WHATSAPP`) → `devices.send_paused_until = now + 15 menit`; reset otomatis setelah cooldown & 1 kirim sukses. |
| 4 | Threshold | Bisa dioverride `SEND_PAUSE_FAILS`, `SEND_PAUSE_MINUTES`. |
| 5 | Naikkan limit | `maxRecipients` tetap 500 fase A; naik ke 1000 (via `BROADCAST_MAX_RECIPIENTS`) **setelah** pacing aktif & metrik stabil; `queueLimit` tetap per tenant, bisa dioverride `QUEUE_LIMIT`. |
| 6 | Multi-worker | compose `worker` `replicas: 2`; per device tetap 1 job sekaligus; pacing dikendalikan `run_at`, bukan jumlah worker. |
| 7 | Cache WA check | Kolom `contacts.is_on_wa`, `wa_checked_at`; skip `IsOnWhatsApp` jika dicek < 30 hari. |
| 8 | Cache media | In-memory map di engine, key = path+size+mtime file, value = hasil `Upload`, TTL 1 jam; tidak ada skema DB. |
| 9 | Paused device di worker | Saat claim job dan `send_paused_until > now()` → `Delay(job, 60s, "device paused")` (tidak gagal). |
| 10 | Circuit jangan pause siaran otomatis | Breaker hanya menjeda **device**; siaran lanjut saat device pulih. |

## 5. Migrasi Database

File baru: `backend/migrations/0011_send_pacing.sql` — nomor adalah usulan; `0009`/`0010` sudah terpakai dan plan lain juga mengusulkan `0011`, jadi pakai nomor pertama yang bebas setelah `0010` saat eksekusi. Butuh izin skema saat eksekusi.

```sql
ALTER TABLE contacts
    ADD COLUMN IF NOT EXISTS is_on_wa boolean,
    ADD COLUMN IF NOT EXISTS wa_checked_at timestamptz;

ALTER TABLE devices
    ADD COLUMN IF NOT EXISTS send_paused_until timestamptz;
```

## 6. Backend

### 6.1 Siaran expand
- Di `internal/broadcast/service.go`, saat `EnqueueInTx` per penerima: set `run_at` = `now + index × pace + rand(jitter)` pada job (`InsertJob` perlu menerima `runAt` opsional).
- Simpan estimasi selesai? Cukup hitung di UI dari `Total × pace`.
- `BROADCAST_MAX_RECIPIENTS`: baca dari config, default 500.

### 6.2 Worker (`internal/queue/worker.go`)
- Hapus `pace` global; ganti per-device: peta in-memory `lastSend map[string]time.Time` + `minPace` dari config + jitter. Jika belum waktunya, lewati job device itu (biarkan job lain diklaim) atau sleep kecil.
- Saat gagal device-side: increment counter per device; jika ≥ threshold → set `send_paused_until` + audit `device.send_paused` + event realtime `device.send_paused`.
- Jika sukses: reset counter device.
- Claim melewati device yang sedang `send_paused_until > now()` (tambah kondisi di query `Claim` atau `Delay` setelah claim).

### 6.3 Engine (`internal/whatsapp/send.go`)
- Setelah `IsOnWhatsApp` ke reply, update `contacts.is_on_wa`, `wa_checked_at = now()`; jika cache segar (<30 hari) → skip panggilan `IsOnWhatsApp`.
- `buildOutbound`: cek cache in-memory upload sebelum `cli.Upload`; simpan hasil setelah upload; key = path+size+mtime.

### 6.4 Config & metrics
- Config baru: `SEND_PACE_MIN_MS`, `SEND_PACE_JITTER_MS`, `SEND_PAUSE_FAILS`, `SEND_PAUSE_MINUTES`, `BROADCAST_MAX_RECIPIENTS`, `QUEUE_LIMIT` (default 500/4000/5/15/500/1000 sesuai keputusan).
- Metrics: `notify_send_paced_total`, `notify_device_paused_total`, `notify_circuit_breaker_total`.
- Audit: `device.send_paused`.

## 7. Frontend
- Detail/list device: badge **"Terjeda (banyak gagal)"** selama `send_paused_until` aktif, dengan countdown.
- Detail siaran: tampilkan estimasi selesai (`queued × pace`) sebagai info teks.
- Tidak ada perubahan alur create.

## 8. Verifikasi

- Unit test: hitung stagger `run_at`, jitter bounds, breaker counter (trip/reset), skip-paused di claim.
- Integration test: siaran 50 penerima → `run_at` ter-stagger; device dengan 5 gagal berturut-turut → `send_paused_until` terisi & job di-delay; setelah 1 sukses counter reset.
- Manual: siaran 10 nomor ke device uji, amati jeda antar pesan; matikan engine → pulih otomatis.
- `go vet ./...`, `go test ./...`, `npm run build`.

## 9. Acceptance Criteria
- [x] Pesan keluar tidak lebih cepat dari pacing per device; ada jitter.
- [x] Siaran tidak langsung eligible semua; `run_at` tersebar.
- [x] Device dengan gagal beruntun terjeda otomatis dan pulih sendiri.
- [x] `IsOnWhatsApp` tidak dipanggil dua kali untuk kontak yang sama dalam 30 hari.
- [x] Media identik tidak di-upload ulang dalam 1 jam di device yang sama.
- [x] Multi-worker (2 replika) tidak mengirim dobel untuk device yang sama.
- [x] Tidak ada regresi pada siaran/queue/cancel yang ada.
- [x] `docs/feat/04-MESSAGING.md`, `docs/feat/07-QUEUE.md`, `docs/feat/03-DEVICE.md` diperbarui.

## 10. Risiko
- Pacing terlalu longgar → siaran besar butuh berjam-jam; komunikasikan di UI (estimasi), jangan dipaksa cepat.
- Breaker false-positive pada error jaringan sementara; threshold & cooldown bisa dioverride.
- Multi-worker + jeda per-device di memori: instance restart mereset counter → breaker hanya defense-in-depth, bukan jaminan.
- Cache WA 30 hari: nomor yang baru nonaktif bisa lolos; `SendMessage` tetap gagal aman (digagalkan dengan `RECIPIENT_NOT_ON_WHATSAPP` bila API menolak).
