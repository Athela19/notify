# 04 — Messaging

| Atribut | Nilai |
|---|---|
| Modul | MSG |
| Prioritas | P0 (image/document P1; broadcast & scheduler P2) |
| Status | Belum diimplementasikan — halaman placeholder |
| Dokumen acuan | [PRD](../PRD.md) · [TRD §3.4–3.13](../TRD.md) · [ERD §3.9–3.11](../ERD.md) |

## Tujuan

Mengirim dan menerima pesan WhatsApp dua arah, menyimpan riwayat, dan menyajikan inbox percakapan.

## Requirement

### FR-MSG-001 Kirim Pesan Teks

Input: `device_id`, `to`, `text`, opsional `idempotency_key`, opsional `client_reference`.

- Device milik tenant dan `connected` saat enqueue; jika tidak → `409 DEVICE_NOT_CONNECTED` (opsi menahan pesan saat device terputus: OQ-03, MVP: tolak).
- `to` dinormalisasi ke E.164 tanpa `+`; input lokal (`0812…`) dinormalisasi berdasarkan `default_country_code` tenant (default `62`).
- `text` tidak kosong; batas panjang dapat dikonfigurasi (default 4.096 karakter).
- Pengiriman asynchronous; API menjawab `202 Accepted` dengan `message_id` dan status `queued`.
- "Tidak terdaftar di WhatsApp" dilaporkan sebagai kegagalan pesan (`RECIPIENT_NOT_ON_WHATSAPP`), bukan error HTTP.

### FR-MSG-002 Terima Pesan Masuk

Disimpan: Message ID, Tenant ID, Device ID, Sender, Recipient, Message Type, Content, Provider Message ID, Timestamp, Direction.

- Deduplikasi berdasarkan `(device_id, provider_message_id)`.
- Pesan dari ponsel utama pengguna tetap disimpan sebagai `outbound` dengan `source = external_device`.

### FR-MSG-003 Tipe Pesan

MVP: `text`. Berikutnya: image, document, video, audio, location. Representasi konsisten: `type` + `content` (JSON) + `media_ref` bila ada. Tipe belum didukung disimpan sebagai `unsupported` dengan metadata minimal agar tidak hilang diam-diam.

### FR-MSG-004 Riwayat Pesan

- Filter: device, contact, direction, status, date range.
- Pagination **cursor-based** dari backend (urutan stabil pada data yang terus bertambah).
- Batas `limit` maksimum ditetapkan server.

### FR-MSG-005 Conversation Inbox

- Satu conversation unik per `(tenant_id, device_id, contact_id)`.
- Informasi: Contact Number, Last Message (preview), Last Message Timestamp, Unread Count, Associated Device.
- Aksi: buka percakapan, lihat riwayat, kirim balasan, lihat status pesan, tandai sudah dibaca (`unread_count = 0`).
- Tidak mengirim read receipt ke WhatsApp pada MVP (OQ-04).
- Tidak ada assignment operator pada MVP.

### FR-MSG-006 Status Pesan Outbound

| Status | Deskripsi |
|---|---|
| `queued` | Masuk antrean |
| `processing` | Sedang diproses worker |
| `sent` | WhatsApp mengonfirmasi pengiriman ke server |
| `delivered` | Receipt diterima dari perangkat penerima |
| `read` | Receipt pembacaan diterima (bergantung privasi penerima) |
| `failed` | Gagal; berisi `failure_code` dan `failure_reason` |
| `cancelled` | Dibatalkan sebelum diproses |

Aturan: inbound memakai `received`; status hanya maju; receipt tidak berurutan tetap diterima dan status melompat ke tertinggi tanpa mundur; `delivered`/`read` tidak dijamin datang.

### FR-MSG-007 Idempotency

- Header `Idempotency-Key` (atau field body) pada `POST /messages`.
- Unik per tenant; berlaku minimal 24 jam.
- Key sama + payload sama → respons/pesan sama tanpa job baru.
- Key sama + payload berbeda → `422 IDEMPOTENCY_KEY_REUSED`.
- Key sama saat request pertama diproses → `409 IDEMPOTENCY_IN_PROGRESS`.
- Bukan jaminan exactly-once delivery WhatsApp.

### FR-MSG-008 Cakupan Chat

Hanya chat individual (1:1). Pesan grup, newsletter/channel, dan WhatsApp Status diabaikan (tidak disimpan, tidak memicu Webhook).

### FR-MSG-009 Identitas Kontak

Kontak diidentifikasi lewat JID dan nomor telepon bila tersedia. Simpan JID/LID asli agar percakapan tidak terpecah atau salah gabung.

## Kebutuhan UI

- Inbox: sidebar percakapan, header, timeline pesan, composer.
- Pencarian percakapan, indikator unread, status pengiriman (ikon + tooltip), pemilihan device.
- Banner dan composer nonaktif bila device tidak `connected`.
- Messages: tabel riwayat dengan filter, detail + timeline status, tombol kirim ulang untuk `failed`.

## Kontrak API

| Method | Endpoint | Deskripsi |
|---|---|---|
| POST | `/messages` | Kirim pesan (`202`) |
| GET | `/messages` | Riwayat (cursor) |
| GET | `/messages/:id` | Detail + riwayat status |
| POST | `/messages/:id/resend` | Kirim ulang pesan `failed` |
| GET | `/conversations` | Daftar percakapan |
| GET | `/conversations/:id/messages` | Pesan dalam percakapan |
| POST | `/conversations/:id/messages` | Balas percakapan |
| POST | `/conversations/:id/read` | Tandai sudah dibaca |

Failure code: `RECIPIENT_NOT_ON_WHATSAPP`, `DEVICE_UNAVAILABLE`, `DEVICE_LOGGED_OUT`, `DEVICE_DELETED`, `OUTCOME_UNKNOWN`, `PROVIDER_ERROR`, `MESSAGE_TOO_LONG`, `ACCOUNT_SUSPENDED`.

## Acceptance Criteria

- [ ] Kirim pesan teks via dashboard dan REST API.
- [ ] API mengembalikan `202` + `message_id`; pemrosesan asynchronous.
- [ ] Pesan masuk 1:1 diterima, dideduplikasi, disimpan.
- [ ] Status bergerak sesuai receipt dan tidak pernah mundur.
- [ ] Riwayat dapat difilter dan dipaginasi cursor.
- [ ] Inbox menampilkan percakapan, unread count, dan dapat membalas.
- [ ] Idempotency mencegah pesan ganda; payload berbeda ditolak.
- [ ] Pesan grup/channel/Status tidak disimpan dan tidak memicu Webhook.

## Catatan Implementasi

- Belum ada modul `messaging`/`conversation`, tabel pesan, atau endpoint pesan.
- Menu `/messages` dan `/inbox` masih placeholder.
- `cmd/worker` baru melakukan ping database secara berkala; belum memproses job.
