# Rencana — Observability, Request ID, dan Metrik

Dokumen acuan: `docs/CLAUDE.md`, `docs/TRD.md` (§5.1–5.5), `docs/AGENT.md` (§7).

Status: selesai - request ID dipropagasikan, metrik Prometheus tersedia di `/internal/metrics`, peringatan log ditambahkan; verifikasi manual scrape/DB-down menunggu environment. Prasyarat: tidak ada (manfaat paling besar setelah plan 05 dan 10).

## 1. Tujuan

Membuat kegagalan produksi bisa dilacak dari request sampai pengiriman, dan kondisi sistem bisa dipantau tanpa membuka database.

Saat ini `request_id` hanya hidup di HTTP. Payload job, worker, dan engine tidak membawanya. Tidak ada metrik maupun alert.

## 2. Ruang Lingkup

| Masuk | Di luar |
|---|---|
| Propagasi `request_id` ke job/command/log | Tracing terdistribusi (OTel) |
| Metrik counter/gauge sederhana | Dashboard Grafana |
| Endpoint `/internal/metrics` | Alerting eksternal berbayar |
| Metrik pool dan latensi DB | APM pihak ketiga |
| Ambang peringatan berbasis log | Auto-scaling |

## 3. Keputusan yang Perlu Dikonfirmasi

| # | Keputusan | Usulan |
|---|---|---|
| 1 | Format metrik | Teks eksposisi Prometheus tanpa dependency baru |
| 2 | Proteksi | `METRICS_TOKEN` bila diisi; jika kosong hanya bind internal |
| 3 | Propagasi | `request_id` masuk payload job dan command engine |
| 4 | Alert | Log level `warn`/`error` dengan kondisi ambang; bukan layanan baru |

## 4. Backend

### 4.1 Propagasi request ID

File: `backend/internal/messaging/enqueue.go`, `service.go`, `handler.go`, `queue/worker.go`, `whatsapp/send.go`.

- `httpapi.RequestIDFrom(r.Context())` sudah tersedia.
- Tambahkan `RequestID` ke `SendInput`/`ReplyInput`, lalu ke payload job (`request_id`).
- Worker menambahkan `request_id` ke semua log pada `handle`.
- Command ke engine menyertakan `request_id`; engine mencatatnya saat gagal.
- Pastikan tidak ada log yang memuatnya sebagai satu-satunya identitas; tetap sertakan `message_id`/`job_id`.
- Untuk endpoint tanpa job (mis. list), middleware sudah memberi `request_id` pada respons error.

### 4.2 Metrik

Paket baru `backend/internal/platform/metrics` tanpa dependency eksternal:

```go
type Registry struct { /* map nama → counter/gauge */ }
func (r *Registry) Inc(name string, labels map[string]string)
func (r *Registry) Set(name string, value float64)
func (r *Registry) Render() string // format teks Prometheus
```

Metrik awal:

| Nama | Tipe | Label |
|---|---|---|
| `notify_http_requests_total` | counter | `method`, `route`, `status` |
| `notify_messages_enqueued_total` | counter | `type` |
| `notify_messages_sent_total` | counter | `status` |
| `notify_jobs_failed_total` | counter | `reason` |
| `notify_queue_depth` | gauge | `status` (dari query saat scrape) |
| `notify_devices_by_status` | gauge | `status` |
| `notify_webhook_deliveries_total` | counter | `status` |
| `notify_delivery_latency_ms` | histogram sederhana | `event` |

Catatan: histogram bisa disederhanakan menjadi bucket tetap agar tidak menambah kompleksitas.

Titik instrumentasi minimal:

- Middleware HTTP (status dan route).
- `messaging.Service.Send` dan `queue.Worker.handle` (hasil).
- `webhook.Dispatcher` (hasil delivery).
- Scrape gauge lewat query `COUNT(*) GROUP BY status` untuk `jobs` dan `devices`.

### 4.3 Endpoint

File: `backend/internal/platform/httpapi/router.go`.

- `GET /internal/metrics`: teks, `Content-Type: text/plain; version=0.0.4`.
- `/health/live` dan `/health/ready` sudah ada dan tidak perlu diubah; pastikan metrik tidak menggandakan pengecekan DB.
- Bila `METRICS_TOKEN` diisi, wajib header `Authorization: Bearer <token>`; bila tidak, tolak akses dari IP non-lokal pada produksi.

### 4.4 Peringatan berbasis log

Tambahkan log terstruktur dengan kondisi:

- Device `logged_out` atau `temporary_ban`.
- Job gagal > 10 dalam 5 menit (hitung di memori worker).
- Queue depth > 1000 (cek saat siklus retensi/metrik).
- Delivery webhook `exhausted` atau endpoint auto-pause.
- Worker tidak menemukan job selama > 10 menit saat ada job `queued` (indikasi macet).

Jangan membuat subsystem alert baru; cukup log level `warn`/`error` dengan field yang konsisten agar bisa difilter.

## 5. Test dan Verifikasi

- Unit: registry menghasilkan format teks yang valid dan label ter-escape.
- Unit: `request_id` diteruskan dari `SendInput` ke payload job.
- Integration: kirim pesan → `request_id` muncul di log worker dan payload job.
- Manual: scrape `/internal/metrics` sebelum/sesudah kirim pesan; nilai bertambah.
- Manual: matikan database → `/health/ready` `503`, `/health/live` tetap `200`.
- `go vet ./...`, `go test ./...`.

## 6. Urutan Pengerjaan

1. Registry metrik + endpoint.
2. Middleware HTTP + gauge DB.
3. Propagasi `request_id`.
4. Instrumentasi messaging/queue/webhook.
5. Log ambang.
6. Dokumentasi `docs/feat/07-QUEUE.md` dan `docs/AGENT.md`.

## 7. Risiko

- **Kardinalitas label**: jangan memakai `message_id`/`tenant_id` sebagai label.
- **Overhead**: metrik disimpan di memori; hindari lock global pada jalur panas.
- **Keamanan**: metrik bisa membocorkan volume; batasi akses.
- **Tanpa dependency**: bila nanti butuh Prometheus client, ajukan terpisah dengan alasan.

## 8. Definisi Selesai

- [x] `request_id` bisa dilacak dari HTTP sampai worker/engine.
- [x] Metrik utama tersedia dan terisi.
- [x] Peringatan log untuk kondisi kritis.
- [x] Test dan build lulus.
- [ ] Integration test `request_id` dan scrape manual sebelum/sesudah kirim pesan (butuh `TEST_DATABASE_URL` dan runtime API/worker).

## 9. Follow-up

- Integrasi Prometheus/Grafana.
- Tracing OpenTelemetry.
- SLO dan alerting eksternal.
