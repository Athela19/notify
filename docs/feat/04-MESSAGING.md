# 04 — Messaging

| Atribut | Nilai |
|---|---|
| Modul | MSG |
| Prioritas | P0 (scheduler P2) |
| Status | Selesai MVP teks & media 1:1 + broadcast massal + Messages (chat, riwayat, detail, resend) |
| Dokumen acuan | [PRD](../PRD.md) · [TRD §3.4–3.13](../TRD.md) · [ERD §3.9–3.11](../ERD.md) |

## Tujuan

Mengirim dan menerima pesan WhatsApp dua arah, menyimpan riwayat, menyajikan chat 1:1, dan mengirim broadcast massal.

## Information architecture

| Route | Fungsi |
|---|---|
| `/messages` | Chat 1:1 (ex-Inbox): tab **Percakapan** (daftar percakapan + thread + balas + lampiran) dan tab **Riwayat** (filter global) |
| `/broadcast` | Kirim massal + progress batch |
| `/inbox` | Redirect ke `/messages` |

Sidebar Utama: Overview, Devices, **Messages**, **Broadcast**.

## Requirement

### FR-MSG-001 Kirim Pesan Teks

Input: `device_id`, `to`, `text`, opsional `idempotency_key`, opsional `client_reference`.

- Device milik tenant dan `connected` saat enqueue; jika tidak → `409 DEVICE_NOT_CONNECTED` (OQ-03, MVP: tolak).
- `to` dinormalisasi ke E.164 tanpa `+`; input lokal (`0812…`) dinormalisasi berdasarkan `default_country_code` tenant (default `62`).
- `text` tidak kosong; batas panjang default 4.096 karakter.
- Pengiriman asynchronous; API menjawab `202 Accepted` dengan `message_id` dan status `queued`.
- "Tidak terdaftar di WhatsApp" dilaporkan sebagai kegagalan pesan (`RECIPIENT_NOT_ON_WHATSAPP`), bukan error HTTP.

### FR-MSG-010 Broadcast (MVP)

- Satu konten (teks dan/atau file) ke banyak nomor; max **500** penerima/broadcast.
- Penerima: array JSON / textarea multi-baris / CSV (kolom nomor; header `phone`/`to`/`nomor` diabaikan).
- Normalisasi E.164 + dedupe; nomor invalid → recipient `skipped`.
- Tiap penerima valid di-expand jadi `messages` + job `send_message` (pacing/serial device tetap).
- Progress: `FinishSend` / `FailSend` memperbarui `broadcast_recipients` + counter `broadcasts`.
- Tanpa scheduler waktu kirim; tanpa segmentasi kontak lanjutan.
- Cancel: best-effort batalkan sisa `pending`/`queued`.

## Kontrak API

| Method | Endpoint | Deskripsi |
|---|---|---|
| POST | `/messages` | Kirim pesan (`202`) |
| GET | `/messages` | Riwayat (cursor) |
| GET | `/messages/:id` | Detail + riwayat status |
| GET | `/messages/:id/media` | Stream media pesan (sesi, tenant-scoped) |
| POST | `/messages/:id/resend` | Kirim ulang pesan `failed` |
| GET | `/conversations` | Daftar percakapan |
| GET | `/conversations/:id/messages` | Pesan dalam percakapan |
| POST | `/conversations/:id/messages` | Balas percakapan |
| POST | `/conversations/:id/read` | Tandai sudah dibaca |
| GET | `/broadcasts` | List broadcast (page) |
| POST | `/broadcasts` | Buat + enqueue (JSON atau multipart) |
| GET | `/broadcasts/:id` | Detail + counter |
| GET | `/broadcasts/:id/recipients` | Datagrid penerima |
| POST | `/broadcasts/:id/cancel` | Batalkan sisa antrean |

## Acceptance Criteria

- [x] Kirim pesan teks via dashboard dan REST API.
- [x] API mengembalikan `202` + `message_id`; pemrosesan asynchronous.
- [x] Pesan masuk 1:1 diterima, dideduplikasi, disimpan.
- [x] Status bergerak sesuai receipt dan tidak pernah mundur.
- [x] Riwayat dapat difilter dan dipaginasi cursor.
- [x] Messages (chat) menampilkan percakapan, unread count, dan dapat membalas.
- [x] Tab Riwayat global: filter device/status/arah/rentang waktu + muat halaman berikutnya.
- [x] Detail pesan menampilkan timeline status dan alasan gagal; resend hanya untuk pesan `failed`.
- [x] Media keluar dapat dilihat lewat endpoint media; lampiran bisa dikirim dari composer. Media masuk menampilkan placeholder aman sampai unduhan file dikerjakan di plan 06.
- [x] Idempotency mencegah pesan ganda; payload berbeda ditolak.
- [x] Pesan grup/channel/Status tidak disimpan.
- [x] Broadcast multi-nomor/CSV/file dengan progress dan cancel.

## Catatan Implementasi

### Selesai

- Migrasi `0003_messaging.sql`: contacts, conversations, messages, message_status_events, idempotency_keys, jobs.
- Migrasi `0004_broadcasts.sql`: broadcasts, broadcast_recipients.
- Modul `internal/messaging`: enqueue transaksional (`EnqueueInTx`), list/get/resend, conversations; hook progress broadcast di `FinishSend`/`FailSend`.
- Modul `internal/broadcast`: create/list/detail/recipients/cancel.
- Modul `internal/queue` + `cmd/worker`: claim `SKIP LOCKED`, serial per device, pacing, reaper, publish command `send`.
- Engine: `SendMessage` teks/media, inbound `events.Message`, receipt `delivered`/`read`.
- UI: `/messages` chat memakai `components/ui` (Input, Select, Button, Badge, Dialog). Tombol **Pesan baru** memakai dua modal terpisah: (1) **Pilih nomor** — daftar chat existing vs nomor baru; (2) **Tulis pesan** — compose untuk nomor baru. Dropdown Select filter tidak memakai `scrollbar-gutter` agar opsi tidak bergeser ke kiri.
- UI `/broadcast`: datagrid + pagination seperti Devices (`Input`/`Select`/`Card`). Wizard tambah broadcast 3 langkah — **Penerima** (device, nama, nomor/CSV) → **Konten** (teks/file) → **Konfirmasi**. Detail progress tetap di dialog; `/inbox` → `/messages`.
- Broadcast progress realtime via tenant WS event `broadcast.updated` (emit dari create/cancel + `FinishSend`/`FailSend`). List/detail/recipients **tanpa poll** saat WS connected; fallback 30s (list) / 3s (detail aktif) saat WS putus; list tetap **dijeda** saat modal tambah terbuka.
- Upload multipart: API max ~20 MiB; nginx `client_max_body_size 20m` (web). Lampiran media max 16 MiB; CSV max 2 MiB.
- Media store: `MEDIA_DIR` (default `/app/data/media` di Compose) + volume `media_data` dishare api/worker/engine. Image backend membuat `/app/data` writable untuk user `app` (hindari `mkdir data: permission denied`).
- Paket `internal/media`: `Abs` (path relatif terhadap `MEDIA_DIR`, absolut lama tetap didukung), `SaveUpload`, `Open` (cek containment tenant + symlink), `CanInline`, `FormatDisposition`.
- Path media baru disimpan **relatif** di `messages.content`; payload job tetap absolut agar engine bisa membaca file langsung.
- Kirim file: multipart `file` → simpan `MEDIA_DIR` (default `data/media`) → engine upload whatsmeow.
- `GET /api/v1/messages/{id}/media`: sesi + tenant-scoped, `X-Content-Type-Options: nosniff`, `Content-Disposition` aman, `Cache-Control: private, max-age=300`; hanya allowlist aman (JPEG/PNG/WebP/GIF, audio, MP4/WebM, PDF) yang `inline`, SVG/HTML selalu `attachment`. `http.ServeContent` mendukung Range untuk audio/video.
- Balasan percakapan menerima JSON teks atau multipart `text` + `file`; minimal salah satu terisi.
- UI `/messages`: tab **Percakapan** dan **Riwayat**; riwayat memakai infinite query dengan filter server (device, status, arah, rentang waktu); klik pesan membuka detail (timeline status, alasan gagal, resend untuk `failed`); thread memakai **Muat pesan sebelumnya** dengan cursor; composer mendukung lampiran + preview gambar.
- Realtime `message.created` di-*prepend* ke halaman pertama cache thread (API mengembalikan DESC) agar pesan baru tampil di bawah, bukan di atas.
- Media masuk: engine baru menyimpan metadata (`note`/caption); unduhan file ke `MEDIA_DIR` adalah scope plan 06 (`inbound-media`). UI menampilkan **Media tidak tersedia** tanpa merusak layout.
- Realtime dashboard: `GET /api/v1/realtime/ws` — Devices, Broadcast, dan chat 1:1 (`message.created`, `message.status`, `conversation.updated`). Polling Messages hanya fallback saat WS putus.
- Engine reconnect: event Disconnected non-terminal; claim multi-device per tick; mark dead setelah 10 gagal.

### Keputusan

- Device tidak connected → tolak enqueue (`409`).
- Worker poll hasil job (timeout → `OUTCOME_UNKNOWN`).
- Broadcast memakai antrean `send_message` yang sama; engine tidak perlu tahu broadcast.
- Media diakses lewat endpoint sesi (`/messages/:id/media`), bukan signed URL.
- Webhook message.* / API Key / scheduler: di luar scope MVP.

### Verifikasi

```bash
cd backend && go test ./internal/media ./internal/broadcast ./internal/messaging ./internal/queue ./internal/whatsapp ./internal/platform/realtime -count=1
TEST_DATABASE_URL='postgres://...' go test ./tests/... -run TestMessagingMediaHTTPIntegration -count=1 -v
cd frontend && npm run build
# jalankan migrate up, lalu api + worker + engine
# Manual: buka Devices/Broadcast → Network harus ada WS /api/v1/realtime/ws; progress broadcast tanpa GET spam tiap 4s
# Manual: kirim teks + file dari chat, buka tab Riwayat, filter failed, buka detail, resend, buka media
```
