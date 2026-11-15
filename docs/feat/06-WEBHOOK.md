# 06 — Webhook

| Atribut | Nilai |
|---|---|
| Modul | WEB |
| Prioritas | P0 |
| Status | Belum diimplementasikan — halaman placeholder |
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

### FR-WEB-003 Signature

HMAC-SHA256 dengan secret endpoint atas `"{timestamp}.{raw_body}"`. Header timestamp memungkinkan penerima menolak request lama (toleransi default 5 menit).

### FR-WEB-004 Retry

- Exponential backoff + jitter, maksimum 5 percobaan (30 dtk, 2 mnt, 10 mnt, 1 jam, 6 jam; dapat dikonfigurasi).
- Timeout per request default 10 detik.
- Sukses = `2xx`. `410 Gone` dapat langsung menonaktifkan endpoint. `4xx` lain tetap di-retry, kecuali `400/401/403/404` berulang yang memicu penjedaan setelah ambang.
- Auto-pause setelah 50 delivery gagal beruntun + notifikasi tenant.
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

## Kebutuhan UI

- Wajib memakai shared `components/ui`: `PageHeader`, `DataList`/`ResponsiveDataList`, `DataTable`, `Button`, `Input`, `Dialog`, `Badge`, `EmptyState`, `Pagination`. Search/filter daftar endpoint di `PageHeader`; riwayat delivery di dialog memakai `Dialog` header untuk filter/search, bukan body list.
- Daftar endpoint: URL, event berlangganan, status, last delivery, success rate.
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

- [ ] Membuat endpoint dan mengirim event uji.
- [ ] `message.received` dan event status diteruskan.
- [ ] Signature + timestamp dapat diverifikasi dengan contoh kode di dokumentasi.
- [ ] Retry sesuai kebijakan (maks. 5 percobaan, backoff).
- [ ] Delivery history tersedia dan redeliver manual berfungsi.
- [ ] URL internal/privat (SSRF) ditolak.
- [ ] Secret hanya ditampilkan sekali dan tidak masuk log.
- [ ] Endpoint auto-pause setelah ambang kegagalan beruntun.

## Catatan Implementasi

- Belum ada tabel endpoint/delivery, signature, retry, atau dispatcher fungsional.
- `cmd/dispatcher` masih placeholder heartbeat; menu `/webhooks` masih placeholder.
