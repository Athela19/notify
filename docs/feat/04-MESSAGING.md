# 04 — Messaging

| Atribut | Nilai |
|---|---|
| Modul | MSG |
| Prioritas | P0 (scheduler P2) |
| Status | Selesai MVP teks & media 1:1 + siaran massal + Messages (chat, riwayat, detail, resend) |
| Dokumen acuan | [PRD](../PRD.md) · [TRD §3.4–3.13](../TRD.md) · [ERD §3.9–3.11](../ERD.md) |

## Tujuan

Mengirim dan menerima pesan WhatsApp dua arah, menyimpan riwayat, menyajikan chat 1:1, dan mengirim siaran massal.

## Information architecture

| Route | Fungsi |
|---|---|
| `/messages` | **Percakapan** (ex-Inbox): daftar percakapan + thread + balas + lampiran, masing-masing dalam card terpisah |
| `/messages/history` | **Riwayat Pesan** global: filter device/status/arah/rentang waktu, detail, resend |
| `/siaran` | Kirim massal + progress batch |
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

### FR-MSG-010 Siaran (MVP)

- Satu konten (teks dan/atau file) ke banyak nomor; max **500** penerima/siaran.
- Penerima: array JSON / textarea multi-baris / CSV (kolom nomor; header `phone`/`to`/`nomor` diabaikan).
- Normalisasi E.164 + dedupe; nomor invalid → recipient `skipped`.
- Tiap penerima valid di-expand jadi `messages` + job `send_message` (pacing/serial device tetap).
- Progress: `FinishSend` / `FailSend` memperbarui `broadcast_recipients` + counter `broadcasts`.
- Daftar siaran bisa dicari server-side lewat `q` (nama siaran dan nama device).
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
| GET | `/broadcasts` | List siaran page-based (`page`, `per_page`, `q`); `q` mencari nama siaran/device |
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
- [x] Media keluar dapat dilihat lewat endpoint media; lampiran bisa dikirim dari composer. Media masuk diunduh engine ke `MEDIA_DIR` (plan 06 selesai; bila unduhan gagal UI menampilkan **Media tidak tersedia** — lihat Catatan Implementasi).
- [x] Idempotency mencegah pesan ganda; payload berbeda ditolak.
- [x] Pesan grup/channel/Status tidak disimpan.
- [x] Siaran multi-nomor/CSV/file dengan progress dan cancel.
- [x] Daftar siaran mendukung pencarian server-side (`q`), total, dan pagination halaman.
- [x] Detail siaran: penerima dipaginasi, difilter status, dicari nomor, dengan rentang "Menampilkan x–y dari n penerima"; `failure_reason` tampil pada baris gagal.

## Catatan Implementasi

### Selesai

- Migrasi `0003_messaging.sql`: contacts, conversations, messages, message_status_events, idempotency_keys, jobs.
- Migrasi `0004_broadcasts.sql`: broadcasts, broadcast_recipients.
- Modul `internal/messaging`: enqueue transaksional (`EnqueueInTx`), list/get/resend, conversations; hook progress siaran di `FinishSend`/`FailSend`.
- Modul `internal/broadcast`: create/list/detail/recipients/cancel.
- Modul `internal/queue` + `cmd/worker`: claim `SKIP LOCKED`, serial per device, pacing, reaper, publish command `send`.
- Engine: `SendMessage` teks/media, inbound `events.Message`, receipt `delivered`/`read`.
- UI: `/messages` chat memakai komponen shared `components/ui` (`PageHeader`, `SearchInput`, `FilterSelect`, `Button`, `IconButton`, `Badge`, `Dialog`, `DataList`, `EmptyState`). Tombol **Pesan baru** memakai dua modal terpisah: (1) **Pilih nomor** — device/search di slot `header` `Dialog`, daftar chat existing vs nomor baru di body; (2) **Tulis pesan** — compose untuk nomor baru. Search/filter tidak diletakkan di dalam body data list.
- UI `/siaran`: datagrid + pagination seperti Devices memakai `PageHeader`, `SearchInput`, `FilterSelect`, `ResponsiveDataList`, `Button`, `Pagination`; pencarian nama/device dikirim ke server lewat `q` (debounce 300 ms, maks 100 karakter). Wizard tambah siaran 3 langkah — **Penerima** (device, nama, nomor/CSV) → **Konten** (teks/file) → **Konfirmasi**. Detail progress tetap di dialog; `/inbox` → `/messages`.
- Detail siaran (`BroadcastDetailDialog`) memakai shared `Dialog` + `DataTable` + `Pagination`. Search nomor dan filter status penerima berada di slot `header` `Dialog` (bukan body list), dikirim ke server bersama `page`/`per_page` (10). Halaman di-reset ke 1 saat filter/kata kunci berubah; pindah halaman memakai `placeholderData` agar dialog tidak kosong. Footer menampilkan rentang "Menampilkan x–y dari n penerima", state kosong dibedakan antara belum ada penerima dan tidak ada hasil filter, dan kolom keterangan menampilkan `failure_reason` (dengan tooltip).
- Siaran progress realtime via tenant WS event `broadcast.updated` (emit dari create/cancel + `FinishSend`/`FailSend`). List/detail/recipients **tanpa poll** saat WS connected; fallback 30s (list) / 3s (detail aktif) saat WS putus; list tetap **dijeda** saat modal tambah terbuka.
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
- Realtime dashboard: `GET /api/v1/realtime/ws` — Devices, Siaran, dan chat 1:1 (`message.created`, `message.status`, `conversation.updated`). Polling Messages hanya fallback saat WS putus.
- Engine reconnect: event Disconnected non-terminal; claim multi-device per tick; mark dead setelah 10 gagal.

### Keputusan

- Device tidak connected → tolak enqueue (`409`).
- Worker poll hasil job (timeout → `OUTCOME_UNKNOWN`).
- Siaran memakai antrean `send_message` yang sama; engine tidak perlu tahu siaran.
- Media diakses lewat endpoint sesi (`/messages/:id/media`), bukan signed URL.
- Webhook `message.*` dan autentikasi API Key **sudah** terimplementasi di luar modul ini (lihat [05-API-KEY](./05-API-KEY.md) dan [06-WEBHOOK](./06-WEBHOOK.md)); siaran terjadwal terimplementasi di plan 08 (lihat bagian “Siaran Terjadwal” di bawah; scheduler ada di `internal/broadcast/scheduler.go`, dijalankan goroutine di `cmd/worker` — bukan `cmd/dispatcher` yang khusus webhook).

### Verifikasi

```bash
cd backend && go test ./internal/media ./internal/broadcast ./internal/messaging ./internal/queue ./internal/whatsapp ./internal/platform/realtime -count=1
TEST_DATABASE_URL='postgres://...' go test ./tests/... -run 'TestMessagingMediaHTTPIntegration|TestBroadcastRecipientFiltersIntegration' -count=1 -v
cd frontend && npm run build
# jalankan migrate up, lalu api + worker + engine
# Manual: buka Devices/Siaran → Network harus ada WS /api/v1/realtime/ws; progress siaran tanpa GET spam tiap 4s
# Manual: kirim teks + file dari chat, buka menu Riwayat, filter failed, buka detail, resend, buka media
# Manual: Percakapan & Riwayat — cari, filter, pindah halaman; tombol Pesan baru dari Riwayat membuka chat
# Manual: Siaran — cari nama/device, buka detail 200+ penerima, cari nomor, filter status, pindah halaman; tenant lain harus 404
```

## Terminologi UI: Broadcast → Siaran (2026-11-19)

Seluruh teks tampilan yang menyebut fitur ini diganti dari **Broadcast** menjadi **Siaran** (menu sidebar sudah lebih dulu memakai "Siaran"). Perubahan mencakup:

- Frontend: judul halaman & PageHeader, wizard tambah siaran (`Tambah Siaran`/`Konten Siaran`/`Konfirmasi Data`, tombol `Mulai siaran`), toast (`Siaran dibuat`, `Siaran dibatalkan`, `Gagal membuat siaran`, `Gagal membatalkan`), empty state (`Belum ada siaran`, `Tidak ada siaran yang cocok`, `Tambah Siaran`), search/pagination label, aria-label, fallback nama (`Siaran`), dialog detail (`Detail siaran`), label baris **Jumlah nomor** di langkah Konfirmasi (daftar nomor mentah tidak lagi ditampilkan), kolom daftar (`Nama | Perangkat | Progress` format `x dari y terkirim` | `Status` | `Waktu Dibuat` | `Waktu Pengiriman` | aksi tanpa label) dan aksi memakai menu tiga titik tanpa label.
- Backend (pesan user-facing): `Maksimal 500 penerima per siaran.`, `Siaran ini sudah tidak bisa dibatalkan.`, nama default `Siaran <tanggal-jam>`, fallback nama pencarian `COALESCE(NULLIF(b.name, ''), 'Siaran')`, `failure_reason` penerima `Siaran dibatalkan.`.
- Route frontend diganti `/broadcast` → `/siaran` (sidebar menyatakan `/siaran`; API path `/api/v1/broadcasts` **tidak berubah**).
- Audit log: label `broadcast.create`/`broadcast.cancel` menjadi `Siaran dibuat`/`Siaran dibatalkan`; resource label `broadcast` → `Siaran`.
- Docs: terminologi prosa di PRD/TRD/ERD/README/feat/plan diganti mengikuti kebijakan yang sama.

Identifier teknis **tidak berubah**: tabel `broadcasts`/`broadcast_recipients`, `broadcast_id`, kolom counter, API path `/api/v1/broadcasts`, audit action `broadcast.create`/`broadcast.cancel`/`broadcast.create_rejected`, event WS `broadcast.updated` (+ `broadcast.completed`/`broadcast.failed`/`broadcast.scheduled` pada plan), file `0004_broadcasts.sql`, modul `internal/broadcast`, `src/pages/Broadcast.tsx`, `src/hooks/useBroadcasts.ts`, `src/services/broadcasts.ts`, tipe `Broadcast`, query key `broadcasts`, dan nama file plan `18-broadcast-scheduler.md`. Nama OpenAPI tag `Broadcasts` pada plan 14 juga dipertahankan.

## Modal Detail Siaran (2026-11-19)

`BroadcastDetailDialog` diselaraskan dengan design dialog lain (dl + `DetailRow` seperti `MessageDetailDialog`/langkah Konfirmasi, tabel tidak lagi dipakai di sini). Ringkasan isi modal:

- Baris: `Status`, `Perangkat` (`device_name` fallback `device_id`), `Jumlah nomor`, `Waktu dibuat` (`created_at`), `Waktu pengiriman` (`finished_at`, `—` bila belum selesai; konsisten dengan kolom "Waktu Pengiriman" di daftar), semuanya label kiri → value kanan.
- Baris statistik `Terkirim` (`broadcast.sent`), `Gagal`, `Dilewati`, `Antre` hanya muncul bila nilainya **> 0**, dengan satuan `pesan` (mis. `500 pesan`).
- Progress bar dan subtitle `{perangkat} · {tanggal}` dihapus; judul modal menjadi `Detail {nama siaran}` (fallback `Detail Siaran`).
- Blok `Pesan` tetap dt/dd bertumpuk (isi multi-line); blok `File` tampil bila `content.media_name`/`media_path` terisi (kartu ikon per tipe mime + nama + label ekstensi, pola sama seperti langkah Konfirmasi). Belum ada tombol unduh — backend tidak mengekspos endpoint media per-broadcast.
- Tabel & filter penerima serta footer "Menampilkan x–y dari n penerima" dihapus dari modal ini; `useBroadcastRecipients` tidak lagi dipakai (hook dibiarkan di `useBroadcasts.ts`).
- Verifikasi: `npm run build` lolos (`tsc --noEmit` + `vite build`).

## Siaran Terjadwal (plan 08, 2026-12-12)

- Migrasi `0012_broadcast_schedule.sql`: kolom `broadcasts.scheduled_at` + status `scheduled` pada constraint + index parsial `broadcasts_due_idx`.
- `POST /broadcasts` menerima `scheduled_at` opsional (JSON snake_case dan field form multipart, RFC3339). Validasi: minimal 1 menit dari sekarang, maksimal 1 tahun. Tanpa field itu perilaku lama (device wajib `connected`, langsung expand + enqueue). Dengan jadwal: status `scheduled`, penerima disimpan mentah berstatus `pending` tanpa job/pesan; device hanya wajib ada (status dicek ulang saat jatuh tempo).
- Worker: goroutine scheduler di `cmd/worker` memanggil `broadcast.Service.RunScheduler` tiap 30 detik (batch maks 10 per siklus). Klaim per siaran memakai `FOR UPDATE SKIP LOCKED` dalam transaksi yang sama dengan expand, sehingga multi-instance aman dan idempoten. Saat jatuh tempo: normalisasi nomor (invalid/duplikat → `skipped`), `EnqueueManyInTx`, penerima valid → `queued` dengan `message_id`, status siaran `queued` (atau `failed` bila tidak ada yang valid). Device tidak terhubung saat jatuh tempo → penerima `failed` (`DEVICE_NOT_CONNECTED`) dan siaran `failed`. Terlewat >24 jam → siaran `failed`, penerima `failed` (`MISSED_SCHEDULE`), audit `broadcast.schedule_missed` (actor `system`).
- `PATCH /broadcasts/:id`: hanya selama `scheduled`; mengubah `scheduled_at`/`text`/`name` (race aman: `UPDATE ... WHERE status='scheduled'`, selain itu `422 INVALID_STATE`). Audit `broadcast.schedule` (buat terjadwal) dan `broadcast.schedule_update`; realtime `broadcast.updated` kini juga membawa `scheduled_at`.
- Cancel: `scheduled` ikut bisa dibatalkan (penerima `pending` → `skipped` `CANCELLED`, tanpa pesan/job). Biaya tetap per pesan berhasil terkirim saat eksekusi (plan 04) — tidak ada metering saat penjadwalan.
- Frontend: wizard langkah Penerima menambah pilihan **Waktu kirim** (Kirim sekarang/Jadwalkan) dengan input `datetime-local` ber-zona waktu tenant (`lib/scheduleTime.ts`: konversi wall-clock tenant ↔ UTC) dan ringkasan “Akan dikirim …” di hint + langkah Konfirmasi. Daftar menampilkan badge `Terjadwal` dan waktu kirim pada kolom Waktu Pengiriman. Menu aksi siaran terjadwal: `Ubah jadwal` (modal edit jadwal + pesan) dan `Batalkan jadwal` (dialog konfirmasi). Detail menampilkan baris `Jadwal kirim` bila `scheduled_at` ada.
- Verifikasi: unit test `TestValidateScheduleTime`; integration test `TestBroadcastScheduleIntegration` lolos di Docker lawan DB asli (masa depan belum mengirim, jatuh tempo expand 2 queued + 1 skipped, dua worker konkuren tanpa dobel, missed >24h `failed`, cancel scheduled tidak mengirim, update pada cancelled ditolak).

## Latency Pengiriman Broadcast (2026-12-10)

Batch broadcast 40+ pesan terukur di DB dengan jeda antar `sent_at` 23–42 detik/pesan (fase `processing → sent` 15–30 detik), penyebabnya kombinasi worker serial, polling command engine 5 detik, dan beberapa round-trip WhatsApp per penerima baru (`IsOnWhatsApp` tanpa cache + fetch LID/device list di `SendMessage`).

Perbaikan yang diterapkan (Fase 0–2 planning optimasi latency):

- Engine: loop command terpisah dari loop maintenance, interval command `ENGINE_POLL_INTERVAL` default `1s` (100ms–30s).
- Cache hasil positif `IsOnWhatsApp` per `(device_id, nomor)` 1 jam di memori engine; negatif tidak di-cache; invalidasi saat client device di-drop.
- Logging durasi per fase di `handleSend` (termasuk `DebugTimings` whatsmeow dan `pickup_ms`), tanpa nomor/isi pesan.
- Worker, pace 1,5 detik, format payload job, skema DB, dan kontrak API **tidak berubah**. Pengiriman per client WhatsApp tetap serial oleh `messageSendLock` whatsmeow — target realistis ±5–10 detik/pesan untuk penerima baru.
- Guard in-flight: maintenance engine menunda disconnect/lease-free/drop client untuk device yang sedang mengirim, dan `purgeSession` menunggu send selesai (maks. 30 detik) sebelum membersihkan sesi.
- Verifikasi (Docker di WSL, `-mod=vendor`): gofmt bersih, `go vet` package terkait lolos, `go test ./internal/... ./cmd/...` lolos termasuk race test whatsapp (`-vet=off -p=1`). Integration test `backend/tests/` dan soak kirim ulang 40 pesan belum dijalankan (dicek mandiri pemilik).

## Pacing Anti-Ban (plan 09, 2026-12-12)

- Expand siaran (langsung maupun terjadwal saat jatuh tempo) kini menyebar `run_at` job per penerima: `base + i x paceMin + rand(jitter)` (`SEND_PACE_MIN_MS`/`SEND_PACE_JITTER_MS`, default 4000/4000). Pesan tunggal/chat tidak di-stagger; pacing worker per device tetap menegakkan jeda 4-8 detik antar-kirim aktual (lihat 07-QUEUE).
- Batas penerima per siaran dibaca dari `BROADCAST_MAX_RECIPIENTS` (default tetap 500; pesan error `Maksimal <n> penerima per siaran.` mengikuti nilai env). `QUEUE_LIMIT` (default 1000/tenant) kini juga bisa dioverride lewat env.
- Detail siaran API mengembalikan `estimated_finish_at` = `run_at` job antrean terakhir siaran; UI menampilkannya sebagai baris **Perkiraan selesai** di modal detail (hanya saat masih ada job antre).
- Cache cek WhatsApp di DB (migrasi `0014_send_pacing`): engine menyimpan `contacts.is_on_wa` + `wa_checked_at` untuk hasil positif & negatif; cek < 30 hari melewati panggilan `IsOnWhatsApp` (cache in-memory 1 jam tetap dipakai sebagai lapisan pertama). Nomor yang baru tidak aktif tetap gagal aman di `SendMessage`/cek langsung bila cache basi.
- Cache upload media di engine: hasil `Upload` per `(device, path, size, mtime)` selama 1 jam (maks 128 entri) � file siaran yang sama tidak di-upload ulang per penerima pada device yang sama.
- Verifikasi: unit `TestStaggeredRunAtBounds`, breaker di 07-QUEUE; integration `TestSendPacingIntegration` (10 penerima, `run_at` tersebar >=700ms dengan pace uji 100ms, `estimated_finish_at` terisi); `go vet ./...`, `go test ./...`, `npm run build`.
