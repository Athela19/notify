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
| `/messages` | **Percakapan** (ex-Inbox): daftar percakapan + thread + balas + lampiran, masing-masing dalam card terpisah |
| `/messages/history` | **Riwayat Pesan** global: filter device/status/arah/rentang waktu, detail, resend |
| `/broadcast` | Kirim massal + progress batch |
| `/inbox` | Redirect ke `/messages` |

Sidebar Utama: Ringkasan, Perangkat, **Percakapan**, **Riwayat Pesan**, **Siaran**.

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
- Daftar broadcast bisa dicari server-side lewat `q` (nama broadcast dan nama device).
- Daftar penerima dipaginasi (`page`, `per_page` default 50 / maks 100; UI mengirim 10), difilter status (`pending`, `queued`, `sent`, `failed`, `skipped`), dan dicari nomor telepon lewat `q`.
- Tanpa scheduler waktu kirim; tanpa segmentasi kontak lanjutan.
- Cancel: best-effort batalkan sisa `pending`/`queued`.

## Kontrak API

| Method | Endpoint | Deskripsi |
|---|---|---|
| POST | `/messages` | Kirim pesan (`202`) |
| GET | `/messages` | Riwayat (cursor) |
| GET | `/messages/page` | Riwayat page-based (`page`, `per_page`, `q`); dipakai UI Riwayat |
| GET | `/messages/:id` | Detail + riwayat status |
| GET | `/messages/:id/media` | Stream media pesan (sesi, tenant-scoped) |
| POST | `/messages/:id/resend` | Kirim ulang pesan `failed` |
| GET | `/conversations` | Daftar percakapan |
| GET | `/conversations/page` | Daftar percakapan page-based (`page`, `per_page`, `q`); dipakai UI Percakapan |
| GET | `/conversations/:id/messages` | Pesan dalam percakapan |
| POST | `/conversations/:id/messages` | Balas percakapan |
| POST | `/conversations/:id/read` | Tandai sudah dibaca |
| GET | `/broadcasts` | List broadcast page-based (`page`, `per_page`, `q`); `q` mencari nama broadcast/device |
| POST | `/broadcasts` | Buat + enqueue (JSON atau multipart) |
| GET | `/broadcasts/:id` | Detail + counter |
| GET | `/broadcasts/:id/recipients` | Datagrid penerima (`page`, `per_page`, `status`, `q`) + `meta.total` |
| POST | `/broadcasts/:id/cancel` | Batalkan sisa antrean |

## Acceptance Criteria

- [x] Kirim pesan teks via dashboard dan REST API.
- [x] API mengembalikan `202` + `message_id`; pemrosesan asynchronous.
- [x] Pesan masuk 1:1 diterima, dideduplikasi, disimpan.
- [x] Status bergerak sesuai receipt dan tidak pernah mundur.
- [x] Riwayat dapat difilter dan dipaginasi per halaman.
- [x] Messages (chat) menampilkan percakapan, unread count, dan dapat membalas.
- [x] Menu Riwayat global: filter device/status/arah/rentang waktu + pencarian + pagination halaman.
- [x] Detail pesan menampilkan timeline status dan alasan gagal; resend hanya untuk pesan `failed`.
- [x] Media keluar dapat dilihat lewat endpoint media; lampiran bisa dikirim dari composer. Media masuk menampilkan placeholder aman sampai unduhan file dikerjakan di plan 06.
- [x] Idempotency mencegah pesan ganda; payload berbeda ditolak.
- [x] Pesan grup/channel/Status tidak disimpan.
- [x] Broadcast multi-nomor/CSV/file dengan progress dan cancel.
- [x] Daftar broadcast mendukung pencarian server-side (`q`), total, dan pagination halaman.
- [x] Detail broadcast: penerima dipaginasi, difilter status, dicari nomor, dengan rentang "Menampilkan x–y dari n penerima"; `failure_reason` tampil pada baris gagal.

## Catatan Implementasi

### Selesai

- Migrasi `0003_messaging.sql`: contacts, conversations, messages, message_status_events, idempotency_keys, jobs.
- Migrasi `0004_broadcasts.sql`: broadcasts, broadcast_recipients.
- Modul `internal/messaging`: enqueue transaksional (`EnqueueInTx`), list/get/resend, conversations; hook progress broadcast di `FinishSend`/`FailSend`.
- Modul `internal/broadcast`: create/list/detail/recipients/cancel.
- Modul `internal/queue` + `cmd/worker`: claim `SKIP LOCKED`, serial per device, pacing, reaper, publish command `send`.
- Engine: `SendMessage` teks/media, inbound `events.Message`, receipt `delivered`/`read`.
- UI: `/messages` chat memakai komponen shared `components/ui` (`PageHeader`, `SearchInput`, `FilterSelect`, `Button`, `IconButton`, `Badge`, `Dialog`, `DataList`, `EmptyState`). Tombol **Pesan baru** memakai dua modal terpisah: (1) **Pilih nomor** — device/search di slot `header` `Dialog`, daftar chat existing vs nomor baru di body; (2) **Tulis pesan** — compose untuk nomor baru. Search/filter tidak diletakkan di dalam body data list.
- UI `/broadcast`: datagrid + pagination seperti Devices memakai `PageHeader`, `SearchInput`, `FilterSelect`, `ResponsiveDataList`, `Button`, `Pagination`; pencarian nama/device dikirim ke server lewat `q` (debounce 300 ms, maks 100 karakter). Wizard tambah broadcast 3 langkah — **Penerima** (device, nama, nomor/CSV) → **Konten** (teks/file) → **Konfirmasi**. Detail progress tetap di dialog; `/inbox` → `/messages`.
- Detail broadcast (`BroadcastDetailDialog`) memakai shared `Dialog` + `DataTable` + `Pagination`. Search nomor dan filter status penerima berada di slot `header` `Dialog` (bukan body list), dikirim ke server bersama `page`/`per_page` (10). Halaman di-reset ke 1 saat filter/kata kunci berubah; pindah halaman memakai `placeholderData` agar dialog tidak kosong. Footer menampilkan rentang "Menampilkan x–y dari n penerima", state kosong dibedakan antara belum ada penerima dan tidak ada hasil filter, dan kolom keterangan menampilkan `failure_reason` (dengan tooltip).
- Broadcast progress realtime via tenant WS event `broadcast.updated` (emit dari create/cancel + `FinishSend`/`FailSend`). List/detail/recipients **tanpa poll** saat WS connected; fallback 30s (list) / 3s (detail aktif) saat WS putus; list tetap **dijeda** saat modal tambah terbuka.
- Upload multipart: API max ~20 MiB; nginx `client_max_body_size 20m` (web). Lampiran media max 16 MiB; CSV max 2 MiB.
- Media store: `MEDIA_DIR` (default `/app/data/media` di Compose) + volume `media_data` dishare api/worker/engine. Image backend membuat `/app/data` writable untuk user `app` (hindari `mkdir data: permission denied`).
- Paket `internal/media`: `Abs` (path relatif terhadap `MEDIA_DIR`, absolut lama tetap didukung), `SaveUpload`, `SaveReader`, `Open` (cek containment tenant + symlink), `CanInline`, `FormatDisposition`. Direktori tenant dibuat `0750`, file `0640`.
- Path media baru disimpan **relatif** di `messages.content`; payload job tetap absolut agar engine bisa membaca file langsung.
- Kirim file: multipart `file` → simpan `MEDIA_DIR` (default `data/media`) → engine upload whatsmeow.
- `GET /api/v1/messages/{id}/media`: sesi + tenant-scoped, `X-Content-Type-Options: nosniff`, `Content-Disposition` aman, `Cache-Control: private, max-age=300`; hanya allowlist aman (JPEG/PNG/WebP/GIF, audio, MP4/WebM, PDF) yang `inline`, SVG/HTML selalu `attachment`. `http.ServeContent` mendukung Range untuk audio/video.
- Balasan percakapan menerima JSON teks atau multipart `text` + `file`; minimal salah satu terisi.
- UI `/messages`: **Percakapan** dan **Riwayat** dipisah menjadi dua menu sidebar (`/messages` dan `/messages/history`). Halaman percakapan memakai dua card terpisah — card daftar (320px) dan card thread — sehingga skeleton loading identik dengan layout akhir; di mobile hanya satu card tampil dan tombol kembali tersedia di header thread. Daftar percakapan dan Riwayat memakai **pagination halaman** (shared `Pagination`) dengan filter server (device, status, arah, rentang waktu) dan pencarian `q`; search/filter berada di `PageHeader`/`ListToolbar variant="header"`, bukan di dalam data list. Klik pesan membuka detail (timeline status, alasan gagal, resend untuk `failed`); thread tetap memakai **Muat pesan sebelumnya** dengan cursor; composer mendukung lampiran + preview gambar. Tombol **Pesan baru** tersedia di kedua halaman dan memakai komponen bersama.
- Endpoint page-based `/messages/page` dan `/conversations/page` dipakai UI untuk daftar Riwayat dan Percakapan dengan parameter `page`, `per_page`, dan `q` (pencarian kontak/isi pesan). Endpoint cursor `/conversations` dan `/conversations/:id/messages` tetap dipakai untuk pemilih penerima dan thread percakapan. Pencarian nomor menerima format lokal (`0812…`), E.164 (`62812…`), maupun `+62…`.
- Realtime `message.created` di-*prepend* ke halaman pertama cache thread (API mengembalikan DESC) agar pesan baru tampil di bawah, bukan di atas.
- Media masuk (plan 06): engine mengunduh image/document/video/audio via `whatsmeow` (timeout 60s, max 16 MiB) lalu menyimpan ke `MEDIA_DIR/<tenant_id>/inbound_<timestamp>_<nama>`. `messages.content` berisi `media_path` (relatif), `media_mime`, `media_name`, `media_size`, plus caption di `text`. Unduhan gagal tetap menyimpan pesan dengan `media_error` (`download_failed`, `too_large`, `unavailable`); UI menampilkan **Media tidak tersedia** tanpa merusak layout. Sticker/location tidak diunduh.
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
TEST_DATABASE_URL='postgres://...' go test ./tests/... -run 'TestMessagingMediaHTTPIntegration|TestBroadcastRecipientFiltersIntegration' -count=1 -v
cd frontend && npm run build
# jalankan migrate up, lalu api + worker + engine
# Manual: buka Devices/Broadcast → Network harus ada WS /api/v1/realtime/ws; progress broadcast tanpa GET spam tiap 4s
# Manual: kirim teks + file dari chat, buka menu Riwayat, filter failed, buka detail, resend, buka media
# Manual: Percakapan & Riwayat — cari, filter, pindah halaman; tombol Pesan baru dari Riwayat membuka chat
# Manual: Broadcast — cari nama/device, buka detail 200+ penerima, cari nomor, filter status, pindah halaman; tenant lain harus 404
```
