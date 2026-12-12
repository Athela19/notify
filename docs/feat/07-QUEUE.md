# 07 — Queue & Worker

| Atribut | Nilai |
|---|---|
| Modul | QUEUE |
| Prioritas | P0 |
| Status | Selesai untuk `send_message` MVP + job retensi worker + observability; pengiriman webhook ditangani proses terpisah `cmd/dispatcher` |
| Dokumen acuan | [PRD](../PRD.md) · [TRD §3.4–3.9](../TRD.md) · [ERD §3.12](../ERD.md) |

## Tujuan

Memproses pengiriman pesan secara asynchronous, durabel, dan serial per device, tanpa komponen tambahan di luar PostgreSQL.

## Keputusan Arsitektur

Antrean memakai tabel `jobs` di PostgreSQL dengan `SELECT … FOR UPDATE SKIP LOCKED`.

Worker klaim job → `stage=dispatching` → publish command ke `device_bus_events` → engine mengirim via whatsmeow → update message/job. Worker menunggu status job terminal atau timeout.

## Requirement (status)

| Item | Status |
|---|---|
| Enqueue message+job satu transaksi | Selesai (modul messaging) |
| Claim SKIP LOCKED + lease | Selesai |
| Serial per device | Selesai |
| Pacing per device | Selesai (plan 09: jeda minimum + jitter per device) |
| Circuit breaker device | Selesai (plan 09: pause otomatis `send_paused_until`) |
| Reaper claimed→queued / dispatching→OUTCOME_UNKNOWN | Selesai |
| Backpressure 1000 queued/tenant | Selesai |
| Klasifikasi error FR-QUEUE-003 | Selesai dasar |
| Tenant suspend enforcement di worker | Selesai (plan 05) |
| Webhook delivery (outbox) | Selesai — proses terpisah `cmd/dispatcher` (`webhook.NewDispatcher(...).Run`), bukan tipe job di tabel `jobs` |

## Catatan Implementasi

- Paket `internal/queue`, binary `cmd/worker`.
- Hanya tipe job `send_message` di MVP.
- Hapus device membatalkan job `queued`/`processing` untuk `payload.device_id` tersebut; worker menghentikan poll bila status jadi `cancelled`.
- Webhook delivery jobs: **sudah berjalan** sebagai proses terpisah `cmd/dispatcher` (`backend/cmd/dispatcher/main.go` menjalankan `webhook.NewDispatcher(webhookSvc, log).Run(ctx)`). Dispatcher mengklaim baris `webhook_deliveries` dari outbox dengan `FOR UPDATE SKIP LOCKED` (lihat [06-WEBHOOK](./06-WEBHOOK.md)) — bukan sebagai tipe job `send_message` di tabel `jobs` yang diproses `cmd/worker`. Klaim lama "dispatcher masih placeholder" sudah tidak berlaku.
- Retensi data (plan 12): `internal/retention` berjalan sebagai goroutine di `cmd/worker`, default tiap 6 jam, batch 1000, dan mendukung `RETENTION_DRY_RUN`. Data yang dibersihkan: pesan + status event (cascade) + file media, delivery/event webhook, job terminal, idempotency key kedaluwarsa, audit 12 bulan, sesi auth, dan token auth.
- Scheduler siaran terjadwal (plan 08): goroutine kedua di `cmd/worker` menjalankan `broadcast.Service.RunScheduler` tiap 30 detik. Berbeda dari job `send_message`, klaim siaran jatuh tempo memakai `SELECT ... FOR UPDATE SKIP LOCKED` langsung di transaksi expand (maks 10 siaran per siklus), sehingga aman multi-instance dan tidak dobel kirim; siaran terlewat >24 jam ditandai `failed` (`MISSED_SCHEDULE`). Job `send_message` yang di-enqueue setelah expand diproses worker antrean yang sama.
- Pembersihan batch memakai `FOR UPDATE SKIP LOCKED`/`LIMIT`; pesan yang dihapus memperbarui `conversations.last_message_id` ke pesan terbaru yang tersisa (atau NULL). File media hanya dihapus di dalam direktori tenant.
- Siklus retensi mencatat ringkasan per tabel: kandidat, terhapus, media berhasil/gagal, durasi, `dry_run`.
- Observability (plan 13): `request_id` HTTP diteruskan ke payload job dan command engine; worker/engine mencatatnya bersama `job_id`/`message_id`. Registry metrik tanpa dependency ada di `internal/platform/metrics`; `GET /internal/metrics` mengekspos teks Prometheus.
- Metrik: `notify_http_requests_total{method,route,status}`, `notify_messages_enqueued_total{type}`, `notify_messages_sent_total{status}`, `notify_jobs_failed_total{reason}`, gauge `notify_queue_depth{status}`/`notify_devices_by_status{status}` saat scrape, `notify_webhook_deliveries_total{status}`, dan histogram `notify_delivery_latency_ms{event}`.
- Peringatan log: device `logged_out`/`temporary_ban`, >10 job gagal dalam 5 menit, queue depth >1000 saat scrape, webhook `exhausted`/auto-pause, dan worker idle >10 menit saat masih ada job `queued`.

### Tenant Suspend Enforcement (Plan 05)

- `Job.CreatedAt` ditambahkan untuk batas waktu suspend berbasis umur job.
- Worker cek tenant via `Repo.TenantStatus` sebelum cek device. Tenant terhapus → `FailSend` `TENANT_DELETED`.
- Tenant `suspended`:
  - Job < 24 jam → `Delay` 5 menit, alasan `tenant suspended` (tidak menambah `attempts`).
  - Job ≥ 24 jam → `Fail` job + `FailSend` `ACCOUNT_SUSPENDED`.
- `suspendDecision(createdAt, now)` fungsi murni untuk unit test.
- Lease `Claim`/`Held` join `tenants`; `Claim` hanya mengambil tenant `active`.
- Engine `step` melepas device tenant suspended (`Disconnect` + `lease.Free`) tanpa `purgeSession` agar reaktivasi tidak perlu pairing ulang.
- `handleSend` guard tambahan satu query join `devices`/`tenants` → `ACCOUNT_SUSPENDED`.

### Verifikasi

```bash
cd backend && go test ./internal/queue -count=1
go run ./cmd/worker
```

### Pacing Per Device & Circuit Breaker (plan 09, 2026-12-12)

- Pace global `WORKER_SEND_PACE` dihapus. Worker kini menyimpan waktu kirim berikutnya per device (`nextSendByDevice`) = akhir kirim terakhir + `SEND_PACE_MIN_MS` + jitter acak `SEND_PACE_JITTER_MS` (default 4000/4000). Job yang diklaim sebelum waktunya di-`Delay` ke waktu itu (tanpa menambah kegagalan) dan metrik `notify_send_paced_total` naik.
- Circuit breaker: kegagalan device-side beruntun (`PROVIDER_ERROR`, `DEVICE_UNAVAILABLE` � dibaca dari `messages.failure_code` saat job terminal, plus jalur `DEVICE_UNAVAILABLE` setelah 30x delay di worker) dihitung per device di memori worker. = `SEND_PAUSE_FAILS` (default 5) ? `devices.send_paused_until = now + SEND_PAUSE_MINUTES` (default 15), counter direset, audit `device.send_paused` (actor `system`), metrik `notify_device_paused_total` + `notify_circuit_breaker_total{reason}`, event realtime tenant `device.send_paused`. Sukses atau kegagalan non-device-side mereset counter.
- `Repo.Claim` melewati job milik device yang `send_paused_until > now()` (multi-worker aman; job tetap `queued` dan lanjut otomatis setelah jeda berakhir). Breaker hanya menjeda device, bukan siaran.
- Compose menjalankan `worker` dengan `deploy.replicas: 2`. Catatan: counter breaker & pacing adalah memori per instance � restart instance meresetnya (defense-in-depth); batas jeda di DB adalah sumber kebenaran lintas instance.
- Verifikasi: `go test ./internal/queue -count=1` (batas jitter, trip/reset breaker); integration `TestSendPacingIntegration` di `backend/tests/` (claim ter-skip saat terjeda, lanjut setelah `send_paused_until` dibuka).
