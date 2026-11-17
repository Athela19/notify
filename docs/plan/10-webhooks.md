# Rencana — Webhook

Dokumen acuan: `docs/CLAUDE.md`, `docs/TRD.md` (§2.7, §3.14), `docs/ERD.md` (§3.14–3.16), `docs/feat/06-WEBHOOK.md`.

Status: selesai - backend, dispatcher, UI, unit/build lulus; integration test dan verifikasi manual menunggu environment.
Prasyarat: plan 07 (`internal/audit`), plan 09 (pola guard/aktor). Boleh dikerjakan paralel dengan plan 09 setelah migrasi disetujui.

## 1. Tujuan

Mengirim event platform ke endpoint tenant secara aman dan tahan kegagalan.

Saat ini `cmd/dispatcher` hanya heartbeat dan tidak ada event yang pernah dibuat. Menu `/webhooks` masih placeholder.

## 2. Ruang Lingkup

| Masuk | Di luar |
|---|---|
| Tabel endpoint, event, delivery | Event `broadcast.*` |
| Outbox untuk event pesan dan device | Ordering terjamin |
| Dispatcher + HMAC + retry + auto-pause | Distribusi multi-region |
| SSRF guard | UI analitik success rate historis |
| Riwayat delivery + redeliver | Retensi (plan 12) |
| UI kelola endpoint | Rotasi kunci enkripsi |

## 3. Keputusan yang Perlu Dikonfirmasi

| # | Keputusan | Usulan |
|---|---|---|
| 1 | Enkripsi secret | AES-256-GCM dengan `WEBHOOK_SECRET_KEY` (base64 32 byte) |
| 2 | Header signature | `X-Notify-Signature: v1=<hex>` atas `"{timestamp}.{body}"` |
| 3 | Retry | 30 dtk, 2 mnt, 10 mnt, 1 jam, 6 jam; maksimal 5 percobaan |
| 4 | Auto-pause | 50 kegagalan beruntun |
| 5 | Dispatcher | Proses terpisah `cmd/dispatcher`, konkurensi 4 |
| 6 | Event device | Dipancarkan dari engine lewat sink |
| 7 | Payload | `{ id, type, occurred_at, data }`; `id` = `webhook_events.id` |

## 4. Migrasi Database

File baru: `backend/migrations/0007_webhooks.sql` (butuh izin skema saat eksekusi).

Mengikuti ERD §3.14–3.16:

- `webhook_endpoints`: `id`, `tenant_id`, `url`, `secret_encrypted bytea`, `secret_prev_encrypted bytea`, `secret_rotated_at`, `events text[]`, `status`, `consecutive_failures`, `created_at`, `updated_at`.
- `webhook_events`: `id`, `tenant_id`, `type`, `payload jsonb`, `created_at`.
- `webhook_deliveries`: `id`, `tenant_id`, `endpoint_id`, `event_id`, `attempt`, `http_status`, `response_ms`, `response_snippet`, `status`, `next_attempt_at`, `created_at`.

Indeks:

- `(tenant_id, status)` pada endpoint.
- `(tenant_id, created_at DESC)` pada event.
- `(endpoint_id, created_at DESC)` dan `(status, next_attempt_at)` pada delivery.

Tidak ada kolom lease tambahan; klaim memakai `next_attempt_at` yang digeser maju saat diambil.

## 5. Backend

### 5.1 Paket `internal/webhook`

| File | Isi |
|---|---|
| `model.go` | `Endpoint`, `Event`, `Delivery`, `Payload` |
| `crypto.go` | enkripsi/dekripsi secret, generate secret, HMAC |
| `repo.go` | CRUD endpoint, insert event + delivery, klaim delivery, update hasil |
| `outbox.go` | `Emit(ctx, tx, tenantID, type, data)` |
| `service.go` | validasi URL, rotasi, test, redeliver |
| `handler.go` | endpoint HTTP |
| `routes.go` | registrasi |
| `dispatcher.go` | loop pengiriman |

Aturan:

- `WEBHOOK_SECRET_KEY` wajib saat API/dispatcher start; gagal cepat bila tidak ada atau bukan 32 byte.
- Secret 32 byte acak, disimpan terenkripsi (`nonce || ciphertext`).
- Respons API tidak pernah memuat secret; hanya `has_secret` dan waktu rotasi.
- URL wajib `https` bila `APP_ENV=production`; `http` hanya untuk development.
- `events` divalidasi terhadap daftar yang didukung; minimal satu.
- Maksimum 3 endpoint aktif tidak ditegakkan (di luar scope).

### 5.2 Outbox

Interface di modul pemanggil agar tidak ada import cycle:

```go
type EventSink interface {
    Emit(ctx context.Context, tx pgx.Tx, tenantID, eventType string, data any) error
}
```

Titik pancar:

| Event | Lokasi |
|---|---|
| `message.received` | `messaging.Store.SaveInbound` |
| `message.sent` | `messaging.Store.MarkSent` |
| `message.delivered` / `message.read` | `messaging.Store.Advance*` |
| `message.failed` | `messaging.Store.FailSend` |
| `device.connected` / `disconnected` / `logged_out` | `whatsapp/status.go` |
| `webhook.test` | `webhook.Service.Test` |

- Untuk event pesan, insert outbox **dalam transaksi yang sama** dengan perubahan status.
- Untuk event device, best-effort setelah perubahan status; kegagalan dicatat warning.
- `Emit` membuat satu baris `webhook_events` dan satu `webhook_deliveries` per endpoint aktif yang berlangganan.
- Bila tidak ada endpoint yang cocok, jangan simpan event (hindari tabel membengkak).

Wiring: `cmd/api` dan `cmd/worker` membuat sink; `cmd/engine` menerima sink lewat `Options`.

### 5.3 Dispatcher

File: `backend/cmd/dispatcher/main.go`, `internal/webhook/dispatcher.go`.

- Loop setiap 1 detik; ambil maksimal 10 delivery siap kirim dengan `FOR UPDATE SKIP LOCKED`.
- Geser `next_attempt_at = now() + 60s` saat klaim untuk mencegah dua dispatcher mengambil baris yang sama.
- Konkurensi 4; timeout HTTP 10 detik; redirect dinonaktifkan.
- Kirim `POST` JSON dengan header:
  - `Content-Type: application/json`
  - `User-Agent: Notify-Webhook/1.0`
  - `X-Notify-Event`
  - `X-Notify-Delivery`
  - `X-Notify-Timestamp` (Unix detik)
  - `X-Notify-Signature` (boleh dua nilai selama jendela rotasi 24 jam)
- Sukses `2xx`: `status = success`, reset `consecutive_failures`, kosongkan `next_attempt_at`.
- Gagal: naikkan `attempt`, simpan `http_status`, `response_ms`, `response_snippet` (maks 2 KB), jadwalkan backoff; setelah percobaan ke-5 → `exhausted`.
- `410 Gone`: endpoint menjadi `disabled`.
- Auto-pause: bila `consecutive_failures >= 50`, set endpoint `paused` dan catat log.
- Signature: HMAC-SHA256(secret, `timestamp + "." + body`), hex.

### 5.4 SSRF

- Resolver khusus: resolusi DNS, tolak semua IP privat/loopback/link-local/metadata (RFC1918, `127.0.0.0/8`, `169.254.0.0/16`, `::1`, `fc00::/7`, `0.0.0.0/8`).
- Dial ke IP hasil resolusi, bukan hostname, untuk mencegah DNS rebinding.
- Tolak skema selain `http`/`https`.
- Batasi ukuran body respons yang dibaca (2 KB + discard sisanya).

## 6. Kontrak API

Mengikuti `docs/feat/06-WEBHOOK.md`:

| Method | Endpoint |
|---|---|
| GET | `/api/v1/webhooks` |
| POST | `/api/v1/webhooks` |
| PUT | `/api/v1/webhooks/{id}` |
| DELETE | `/api/v1/webhooks/{id}` |
| POST | `/api/v1/webhooks/{id}/rotate-secret` |
| POST | `/api/v1/webhooks/{id}/test` |
| GET | `/api/v1/webhooks/{id}/deliveries` |
| POST | `/api/v1/webhooks/deliveries/{id}/redeliver` |

Semua endpoint sesi + CSRF + audit untuk aksi tulis.

## 7. Frontend

| File | Isi |
|---|---|
| `src/types/webhook.ts` | tipe endpoint, event, delivery |
| `src/services/webhooks.ts` | CRUD, rotate, test, deliveries, redeliver |
| `src/hooks/useWebhooks.ts` | query + mutation |
| `src/pages/Webhooks.tsx` | daftar endpoint |
| `src/components/webhooks/EndpointDialog.tsx` | form URL + checkbox event |
| `src/components/webhooks/DeliveriesDialog.tsx` | riwayat + redeliver |
| `src/App.tsx` | ganti route placeholder |

Perilaku UI:

- Wajib memakai shared `components/ui`: `PageHeader`, `DataList`, `DataTable`, `Button`, `Input`, `Dialog`, `Badge`, `EmptyState`, `Pagination`.
- Search/filter daftar endpoint di `PageHeader`; filter/search riwayat delivery di slot `header` `Dialog`, bukan di body list.
- Daftar menampilkan URL, event, status, delivery terakhir, success rate.
- Secret hanya tampil sekali saat create/rotate, dengan tombol salin.
- Aksi test mengirim `webhook.test` dan menampilkan hasil.
- Riwayat delivery menampilkan status HTTP, percobaan, waktu, dan snippet respons.
- Peringatan jelas bahwa endpoint menerima event secara at-least-once dan harus idempoten.

## 8. Test dan Verifikasi

- Unit: enkripsi/dekripsi secret, format signature dengan vektor tetap.
- Unit: perhitungan backoff dan ambang `exhausted`.
- Unit: SSRF menolak `127.0.0.1`, `10.0.0.1`, `169.254.169.254`, `[::1]`.
- Integration: create endpoint → test → delivery `success`.
- Integration: server uji mengembalikan 500 → retry terjadwal → `exhausted` setelah 5.
- Integration: auto-pause setelah 50 kegagalan beruntun.
- Integration: redeliver membuat delivery baru dan terkirim.
- Integration: endpoint tenant lain → `404`.
- `go vet ./...`, `go test ./...`, `npm run build`.
- Manual: jalankan api + dispatcher, gunakan endpoint uji lokal di luar jam produksi.

## 9. Urutan Pengerjaan

1. Migrasi `0007_webhooks.sql`.
2. Kriptografi + repo + service.
3. Outbox dan wiring event pesan.
4. Event device dari engine.
5. Dispatcher + SSRF + retry.
6. Endpoint HTTP + audit.
7. UI.
8. Test dan dokumentasi `docs/feat/06-WEBHOOK.md`.

Bila terlalu besar, eksekusi boleh dipecah: (a) skema + outbox + endpoint, (b) dispatcher + UI. Namun file plan tetap satu.

## 10. Risiko

- **Kunci enkripsi hilang**: secret tidak bisa didekripsi. Dokumentasikan prosedur backup; jangan simpan kunci di database.
- **At-least-once**: duplikasi mungkin terjadi; dokumentasikan `event_id` untuk idempotensi penerima.
- **Dispatcher ganda**: klaim harus atomik; uji dengan dua proses.
- **SSRF**: jangan mengandalkan validasi URL saat create saja; validasi saat koneksi.
- **Beban retry**: auto-pause dan `exhausted` wajib agar endpoint mati tidak membebani sistem.
- **Body besar**: batasi payload event; jangan sertakan seluruh isi media.

## 11. Definisi Selesai

- [x] Endpoint webhook bisa dibuat, diubah, dihapus, dirotasi, dan diuji.
- [x] Event pesan dan device terkirim dengan signature valid.
- [x] Retry, `exhausted`, dan auto-pause bekerja.
- [x] Riwayat delivery dan redeliver tersedia.
- [x] SSRF teruji (unit); isolasi tenant diterapkan di seluruh query.
- [x] Secret tidak pernah muncul di log atau respons list.
- [x] Test dan build lulus.
- [ ] Integration test isolasi tenant dengan `TEST_DATABASE_URL` dan verifikasi manual browser.

## 12. Follow-up

- Event `broadcast.completed` dan `broadcast.failed`.
- Retensi delivery (plan 12).
- Notifikasi ke tenant saat endpoint auto-pause.
- Dokumentasi verifikasi signature di halaman API docs.
