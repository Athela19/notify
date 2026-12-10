# 06 — Webhook

| Atribut | Nilai |
|---|---|
| Modul | WEB |
| Prioritas | P0 |
| Status | Selesai — backend, dispatcher, UI, unit/build lulus |
| Dokumen acuan | [PRD](../PRD.md) · [TRD §2.7, §3.14](../TRD.md) · [ERD §3.14–3.16](../ERD.md) |

## Tujuan

Mengirim event platform ke endpoint tenant secara real-time, aman (HMAC), dan tahan kegagalan (retry, riwayat, redeliver).

## Requirement

### FR-WEB-001 Endpoint Webhook

- Atribut: URL, Secret (dibuat sistem, ditampilkan sekali, dapat di-rotate), Subscribed Events, Status (`active`/`paused`/`disabled`), Created At.
- Batas 3 endpoint per tenant (free tier).

### FR-WEB-002 Event yang Didukung

| Event | Deskripsi |
|---|---|
| `device.connected` | Device terhubung |
| `device.disconnected` | Device terputus |
| `device.logged_out` | Session dicabut, perlu pairing ulang |
| `message.received` | Pesan masuk diterima |
| `message.sent` | Pesan terkonfirmasi terkirim |
| `message.delivered` | Pesan diterima perangkat penerima |
| `message.read` | Pesan dibaca |
| `message.failed` | Pengiriman gagal |
| `device.temporary_ban` | **Belum dapat disubscribe** — ban sementara WhatsApp saat ini hanya dicatat di log engine (`handleTemporaryBan`, `internal/whatsapp/session.go`) dan memublikasikan status `suspended`; event ini tidak ada di `supportedEvents` (`internal/webhook/service.go`: `device.connected`/`device.disconnected`/`device.logged_out` + event pesan di atas) sehingga belum pernah di-emit sebagai webhook |

### FR-WEB-003 Signature

HMAC-SHA256 dengan secret endpoint atas `"{timestamp}.{raw_body}"`. Header timestamp memungkinkan penerima menolak request lama (toleransi default 5 menit).

### FR-WEB-004 Retry

- Exponential backoff, maksimum 5 percobaan (30 dtk, 2 mnt, 10 mnt, 1 jam; percobaan ke-5 gagal → `exhausted`).
- Timeout per request default 10 detik.
- Sukses = `2xx`. `410 Gone` langsung menonaktifkan endpoint. `4xx` lain tetap di-retry.
- Auto-pause setelah 50 delivery gagal beruntun. Notifikasi tenant menyusul sebagai follow-up.
- At-least-once; penerima harus idempoten menggunakan `event_id`.

### FR-WEB-005 Delivery History

Event Type, Endpoint, HTTP Status, Attempt Count, Response Time, Delivery Status, Last Attempt, redeliver manual. Response body disimpan terpotong 2 KB. Riwayat 30 hari.

### FR-WEB-006 Keamanan Webhook

- HTTPS wajib di produksi.
- Proteksi SSRF: resolusi DNS lalu blokir IP privat/loopback/link-local/metadata (RFC1918, 127.0.0.0/8, 169.254.0.0/16, ::1, fc00::/7) pada saat koneksi; blokir port non-standar bila perlu.
- Redirect dinonaktifkan atau maksimal 3 dengan validasi tiap hop.
- Batas timeout dan ukuran response.
- Secret endpoint tidak pernah muncul di log.

### FR-WEB-007 Test Endpoint

Event uji `webhook.test` untuk memastikan endpoint dan verifikasi signature berfungsi.

### FR-WEB-008 Ordering

Urutan event tidak dijamin; payload menyertakan `occurred_at` dan `sequence` (per message) bila tersedia.

## Kontrak

Envelope, header, dan langkah verifikasi mengikuti [TRD §2.7](../TRD.md). Rotasi secret: secret lama valid 24 jam, header dapat memuat dua signature.

Header yang dikirim: `X-Notify-Event`, `X-Notify-Delivery`, `X-Notify-Timestamp`, dan satu atau dua `X-Notify-Signature`.

```ts
import { createHmac, timingSafeEqual } from 'node:crypto'

function verify(rawBody: string, timestamp: string, signatures: string[], secret: string) {
  const expected = 'v1=' + createHmac('sha256', secret)
    .update(`${timestamp}.${rawBody}`)
    .digest('hex')
  return signatures.some((value) =>
    value.length === expected.length &&
    timingSafeEqual(Buffer.from(value), Buffer.from(expected)),
  )
}
```


## Kebutuhan UI

- Wajib memakai shared `components/ui`: `PageHeader`, `DataList`/`ResponsiveDataList`, `DataTable`, `Button`, `Input`, `Dialog`, `Badge`, `EmptyState`, `Pagination`. Search/filter daftar endpoint di `PageHeader`; riwayat delivery di dialog memakai `Dialog` header untuk filter/search, bukan body list.
- Daftar endpoint: URL, status, dan success rate.
- Aksi: buat, ubah, hapus, test, rotasi secret, lihat delivery history, redeliver.

## Kontrak API

| Method | Endpoint | Deskripsi |
|---|---|---|
| GET | `/webhooks` | Daftar endpoint |
| POST | `/webhooks` | Buat endpoint |
| PUT | `/webhooks/:id` | Ubah endpoint |
| DELETE | `/webhooks/:id` | Hapus endpoint |
| POST | `/webhooks/:id/rotate-secret` | Rotasi secret |
| POST | `/webhooks/:id/test` | Kirim event uji |
| GET | `/webhooks/:id/deliveries` | Riwayat delivery |
| POST | `/webhooks/deliveries/:id/redeliver` | Kirim ulang delivery |

## Acceptance Criteria

- [x] Membuat endpoint dan mengirim event uji.
- [x] `message.received` dan event status diteruskan.
- [x] Signature + timestamp dapat diverifikasi dengan contoh kode di dokumentasi.
- [x] Retry sesuai kebijakan (maks. 5 percobaan, backoff).
- [x] Delivery history tersedia dan redeliver manual berfungsi.
- [x] URL internal/privat (SSRF) ditolak.
- [x] Secret hanya ditampilkan sekali dan tidak masuk log.
- [x] Endpoint auto-pause setelah ambang kegagalan beruntun.
- [ ] Verifikasi manual end-to-end dengan API/database/dispatcher berjalan.

## Catatan Implementasi

- Migrasi `0007_webhooks.sql`: `webhook_endpoints`, `webhook_events`, `webhook_deliveries` dengan indeks tenant/status, retensi kandidat, dan klaim delivery.
- Secret endpoint dienkripsi AES-256-GCM memakai `WEBHOOK_SECRET_KEY` (32 byte hex / 64 karakter). Secret hanya dikembalikan saat create/rotate; list/get hanya menampilkan `has_secret`.
- Outbox ditulis dalam transaksi yang sama untuk `message.received`, `message.sent`, `message.delivered`, `message.read`, `message.failed`. Event device (`device.connected`/`device.disconnected`/`device.logged_out`) ditulis best-effort setelah status berubah, dipancarkan engine `internal/whatsapp` lewat `emitDeviceEvent`/`emitDeviceEventByID` (`device_events.go`). `device.temporary_ban` belum termasuk: hanya field log di `handleTemporaryBan` (`internal/whatsapp/session.go`), tidak ada di `supportedEvents` `internal/webhook/service.go`.
- Dispatcher klaim atomik `FOR UPDATE SKIP LOCKED`, konkurensi 4, signature `X-Notify-Signature: v1=<hex>` atas `timestamp.body`, timestamp Unix detik. Rotasi menyimpan secret lama dan menambahkan signature kedua selama 24 jam.
- SSRF dicek saat koneksi: DNS di-resolve, IP privat/loopback/link-local/metadata ditolak, redirect dinonaktifkan, proxy tidak dipakai, body respons dibatasi 2 KB.
- HTTP API: list/create/update/delete/rotate-secret/test/deliveries/redeliver, semua sesi + CSRF dan audit aksi tulis (`webhook.*`).
- UI `/webhooks`: daftar dengan search/filter/pagination, dialog form event, dialog secret sekali tampil, konfirmasi rotasi/hapus, test event, dan riwayat delivery dengan filter + kirim ulang.

### Verifikasi

```bash
cd backend && go vet ./... && go test ./... -count=1
cd frontend && npm run build
```

Manual: jalankan `api` + `dispatcher` dengan `WEBHOOK_SECRET_KEY`, buat endpoint HTTPS, kirim test, lalu cek signature dan riwayat delivery.

### Audit UI � response feedback (toast)

- Dialog form webhook: response server non-field ? toast; field error diikat ke input URL endpoint (`fields.url`) dan select Status (`fields.status`); field error yang tidak terikat (mis. `events`) tampil di Alert inline. Halaman: error simpan/update endpoint ? toast bila tidak ada field error.
