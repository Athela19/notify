# Notify

WhatsApp Notification & Messaging Gateway multi-tenant: hubungkan akun WhatsApp, kelola device, kirim dan terima pesan, jalankan siaran, lalu pantau semuanya dari dashboard.

Notify terdiri dari backend Go, database PostgreSQL, engine WhatsApp berbasis `whatsmeow`, queue worker, dan dashboard React. API memakai autentikasi cookie sesi dashboard; integrasi server-ke-server memakai API key Bearer.

> **Status:** MVP aktif. Authentication, Google SSO, Devices (CRUD + pairing QR + lifecycle), Messaging 1:1 (teks & media keluar, riwayat, detail, resend), Siaran (multi-nomor/CSV/file), Dashboard, Queue/Worker, Engine, API key (Bearer), dan Webhook sudah berjalan.
>
> **Penting:** Integrasi WhatsApp memakai protokol WhatsApp Web tidak resmi melalui `whatsmeow`, **bukan** WhatsApp Business Platform resmi milik Meta. Penggunaan berisiko terkena pembatasan atau banned. Gunakan nomor khusus, patuhi ketentuan WhatsApp, dan jangan menganggap ini jalur resmi untuk notifikasi bisnis kritikal.
>
> Repo ini masih berupa MVP. Sebelum dipakai sebagai layanan publik, selesaikan item di [Batasan & Roadmap](#batasan-dan-roadmap), terutama siaran terjadwal, admin/super admin, multi-user tenant, unduhan media masuk, dan keputusan harga Rp500/pesan (plan 03/04, belum terimplementasi).

## Daftar Isi

- [Ringkasan](#ringkasan)
- [Status Implementasi](#status-implementasi)
- [Fitur](#fitur)
- [Arsitektur](#arsitektur)
- [Stack](#stack)
- [Struktur Repositori](#struktur-repositori)
- [Prasyarat](#prasyarat)
- [Quick Start](#quick-start)
- [Konfigurasi Environment](#konfigurasi-environment)
- [Database & Migrasi](#database--migrasi)
- [Menjalankan Service](#menjalankan-service)
- [API](#api)
- [Contoh Penggunaan](#contoh-penggunaan)
- [Media](#media)
- [WebSocket](#websocket)
- [Error dan Status](#error-dan-status)
- [Testing](#testing)
- [Troubleshooting](#troubleshooting)
- [Keamanan](#keamanan)
- [Batasan dan Roadmap](#batasan-dan-roadmap)
- [Dokumentasi](#dokumentasi)
- [Kontribusi](#kontribusi)

## Ringkasan

Notify menyediakan satu workspace per tenant untuk:

1. Menghubungkan satu atau beberapa nomor WhatsApp sebagai **device**.
2. Mengirim pesan teks dan lampiran ke kontak WhatsApp.
3. Menerima pesan masuk dan menampilkannya sebagai percakapan.
4. Mengirim siaran ke banyak penerima sekaligus.
5. Memantau status device, pesan, siaran, dan aktivitas dari dashboard.

Setiap user yang mendaftar otomatis mendapat tenant sendiri. Saat ini satu tenant efektif dimiliki satu user; multi-user dan role management belum diimplementasikan.

Dokumen produk dan teknis yang lebih panjang ada di [`docs/`](./docs/). README ini menjelaskan kondisi implementasi saat ini, bukan hanya rencana.

## Status Implementasi

| Area | Status | Keterangan |
|---|---|---|
| Authentication & akun | Selesai | Register, verifikasi email OTP, login, refresh rotasi, logout, profil, ganti email/password, lupa/reset password. |
| Google SSO | Selesai (opsional) | Login OAuth Google; membuat tenant otomatis untuk email baru. |
| Dashboard | Selesai dasar | Ringkasan, statistik, aktivitas (infinite scroll), usage, settings profil. |
| Device management | Selesai | CRUD, pairing QR, disconnect/reconnect, logout, nonaktifkan/aktifkan, soft delete. |
| WhatsApp engine | Selesai dasar | Session store PostgreSQL, lease device, pairing, restore session, reconnect, deteksi logout/ban. |
| Messaging 1:1 | Selesai untuk teks & media keluar | Media masuk baru dicatat sebagai metadata/placeholder; file masuk belum diunduh. |
| Siaran | Selesai untuk kirim langsung | Penerima manual/CSV, teks dan/atau file, progress realtime, cancel sisa antrean. |
| Queue & worker | Selesai | Queue PostgreSQL, serial per device, pacing, lease, reaper, retry terbatas. |
| Realtime WebSocket | Selesai | Device pairing/status dan event tenant (device, siaran, chat). |
| API key / Bearer auth | Selesai | Bearer auth + manajemen key (`sk_live_*`), scope, revoke; lihat [feat/05-API-KEY](docs/feat/05-API-KEY.md). |
| Webhook | Selesai | Outbox + dispatcher + HMAC signature + retry terbatas; lihat [feat/06-WEBHOOK](docs/feat/06-WEBHOOK.md). |
| Dokumentasi API | Selesai | OpenAPI 3.1 + Swagger UI opsional di `/swagger/`; lihat [feat/20-API-DOCS](docs/feat/20-API-DOCS.md). |
| Siaran terjadwal | Belum | Siaran langsung dikirim; scheduler belum ada. |
| Admin / super admin | Belum | Role `super_admin` ada di skema, tetapi belum ada endpoint, guard, atau UI. |
| Retensi & pembersihan media | Selesai | Job retensi berjalan di `worker` (`internal/retention`, env `RETENTION_*`); pesan/media lama dibersihkan sesuai `RETENTION_MESSAGES_DAYS` (default 30 hari). |
| Multi-user tenant | Belum | Efektif satu user per tenant. |
| Observability | Sebagian | Health check, request ID, JSON log, metrik Prometheus di `/internal/metrics` (token `METRICS_TOKEN`), dan audit. Dashboard operasional belum ada. |

## Fitur

### Autentikasi dan Akun

- Registrasi dengan nama, email, dan password; tenant dibuat otomatis.
- Verifikasi email memakai OTP 6 digit yang berlaku 10 menit.
- OTP disimpan sebagai HMAC dengan `OTP_PEPPER`, bukan plaintext.
- Jumlah percobaan OTP per token dibatasi `OTP_MAX_ATTEMPTS` (default 5).
- Kirim ulang verifikasi dan ganti email; kode perubahan email dikirim ke alamat baru.
- Endpoint verifikasi yang sama dipakai untuk menyelesaikan perubahan email.
- Login dengan email/password; akun yang belum terverifikasi tidak bisa login.
- Access token opaque 15 menit dan refresh token 30 hari dengan rotasi.
- Deteksi reuse refresh token; sesi terkait dicabut dan kejadian dicatat.
- Logout server-side; cookie dan sesi dihapus.
- Profil: ganti nama, ganti email, ganti password dengan verifikasi password saat ini.
- Lupa password dan reset password memakai OTP.
- Google SSO opsional. Email baru otomatis mendapat tenant; akun unverified dengan email yang sama akan diverifikasi melalui Google.
- Cookie `HttpOnly`, `SameSite=Lax`, dan `Secure` mengikuti `APP_ENV`/`COOKIE_SECURE`.
- CSRF double-submit untuk request mutasi terautentikasi.
- Validasi `Origin` untuk semua request non-GET/HEAD/OPTIONS.
- Rate limit in-memory untuk register, login, OTP, reset password, perubahan email, dan Google callback.
- Audit log untuk aksi autentikasi dan device.
- Pesan error 4xx spesifik dan aman; error 5xx memakai pesan generik.

### Dashboard

- Halaman login, register, verifikasi email, lupa password, dan reset password.
- Halaman Ringkasan berisi jumlah device, device terhubung, pesan terkirim, gagal, dan diterima.
- Statistik harian dengan periode `today`, `7d`, atau `30d`, mengikuti timezone tenant (default `Asia/Jakarta`).
- Feed aktivitas terbaru (device + pesan) dengan infinite scroll (`limit` 20 + `offset`).
- Usage harian masuk/keluar; respons `GET /usage` memuat `price_per_message_idr` (default 500, dari `system_settings`; plan 03) serta estimasi Total Pengeluaran bulan berjalan dari pesan outbound berhasil (`outbound_month_count`, `cost_current_month_idr`, `month_start` menurut zona waktu tenant; plan 04). Kuota harian outbound dibatalkan (keputusan produk 2026-11-18); tidak ada `DAILY_LIMIT_EXCEEDED`. Kartu Total Pengeluaran di Ringkasan menampilkan nilai tersebut.
- Halaman Devices: daftar, pencarian/filter status, pagination 10/page di desktop, infinite scroll (10/fetch) di mobile, create, pairing QR, dan aksi lifecycle.
- Halaman Messages: tab Percakapan dan Riwayat; balas, lampiran, detail, timeline status, resend, dan media.
- Halaman Siaran: buat siaran, progres, detail penerima, dan cancel.
- Settings untuk profil/akun.
- Realtime WebSocket untuk memperbarui device, siaran, percakapan, dan status pesan.
- Halaman API Keys dan Webhooks tersedia (list, buat/kelola, deliveries, redeliver).

### Devices dan Pairing

- Daftar, buat, detail, dan hapus device (soft delete).
- Nama device unik per tenant (case-insensitive, hanya untuk device yang belum dihapus).
- Nomor telepon yang berhasil dipasangkan unik di seluruh platform.
- Tidak ada limit jumlah device saat ini.
- Pairing via QR:
  - `POST /devices/{id}/connect` memulai koneksi dan pairing.
  - QR dikirim lewat WebSocket device.
  - QR tidak disimpan permanen dan tidak ditulis ke log.
  - Sesi pairing dibatasi `PAIRING_TIMEOUT` (default 5 menit), lalu kembali ke `pending`.
- Status device: `pending`, `connecting`, `qr_pending`, `connected`, `disconnected`, `logged_out`, `error`, `suspended`.
- Lifecycle:
  - `disconnect`: memutus koneksi sementara, session WhatsApp tetap disimpan.
  - `reconnect`: menghubungkan kembali device yang terputus.
  - `logout`: logout WhatsApp, menghapus session, dan mengosongkan nomor.
  - `deactivate`: menonaktifkan device menjadi `suspended`; session tetap.
  - `activate`: mengaktifkan kembali dari `suspended` dan memulai koneksi.
  - `delete`: soft delete, membatalkan pekerjaan tertunda, dan engine membersihkan session.
- Disconnect manual bersifat `user-paused`; auto-reconnect tidak langsung mengambil alih sampai diminta.
- Engine mengembalikan session `connected` setelah restart tanpa perlu scan ulang.
- Ban WhatsApp atau logout dari sisi WhatsApp akan membuat device tersuspensi/terputus sesuai event yang diterima engine.
- Semua akses device dibatasi tenant; device tenant lain menghasilkan `404`.

### Messaging 1:1

- Kirim pesan teks maksimum 4096 karakter.
- Kirim lampiran maksimum 16 MB dengan caption opsional.
- Tipe lampiran keluar: image, document, video, audio (ditentukan dari MIME/hint).
- Nomor penerima dinormalisasi ke E.164 tanpa `+`; default kode negara tenant `62`.
- Device harus milik tenant dan berstatus `connected` saat enqueue.
- Pengiriman asynchronous; API membalas `202 Accepted`.
- `Idempotency-Key` berlaku 24 jam:
  - payload sama mengembalikan pesan yang sama;
  - payload berbeda dengan key sama menghasilkan `IDEMPOTENCY_KEY_REUSED`;
  - permintaan yang masih diproses menghasilkan `IDEMPOTENCY_IN_PROGRESS`.
- `client_reference` opsional disimpan dan dikembalikan untuk kebutuhan tracking.
- Antrean maksimum 1000 pesan per tenant; di atas itu `QUEUE_LIMIT_EXCEEDED`.
- Pesan diserialkan per device oleh worker, dengan pacing sekitar 1,5 detik antar pesan.
- Worker memakai lease 2 menit, menunggu hasil engine hingga 60 detik, dan reaper berjalan tiap 15 detik.
- Jika device tidak tersedia, job ditunda dan dicoba ulang; setelah terlalu lama pesan ditandai gagal `DEVICE_UNAVAILABLE`.
- Jika hasil pengiriman tidak diketahui dalam batas waktu, pesan ditandai `OUTCOME_UNKNOWN` dan dapat dikirim ulang.
- Status pesan: `queued`, `processing`, `sent`, `delivered`, `read`, `failed`, `cancelled`; pesan masuk memakai `received`.
- Receipt `delivered` dan `read` dari WhatsApp memperbarui status pesan keluar.
- Pesan masuk teks disimpan ke percakapan; media masuk (image/document/video/audio) baru disimpan sebagai metadata/placeholder, file aslinya belum diunduh.
- Daftar percakapan dengan unread count, pencarian kontak, dan cursor pagination.
- Riwayat global dengan filter device, arah, status, dan rentang waktu (RFC3339), cursor pagination.
- Detail pesan menyertakan `status_events` dan alasan gagal.
- Resend hanya untuk pesan `failed`; lampiran ikut dikirim ulang.
- Media pesan disajikan lewat endpoint terautentikasi dan tenant-scoped.
- Realtime `message.created`, `message.status`, dan `conversation.updated` untuk dashboard.

### Siaran

- Penerima maksimum 500 per siaran.
- Penerima dapat berasal dari:
  - JSON array `recipients`;
  - field multipart `recipients` (JSON array atau dipisah baris/koma/titik koma);
  - file CSV pada field `csv` (maksimum 2 MB, kolom pertama, header `phone`/`to`/`nomor`/`number` diabaikan);
  - upload file media pada field `file`.
- Nomor duplikat dihapus sambil mempertahankan urutan.
- Nomor tidak valid menjadi penerima `skipped`; siaran tetap dibuat.
- Siaran teks bisa memakai JSON; media/CSV memakai multipart.
- Satu file media dipakai untuk seluruh penerima.
- Siaran langsung di-enqueue; tidak ada penjadwalan.
- Status siaran: `draft`, `queued`, `running`, `completed`, `cancelled`, `failed`.
- Counter total/queued/sent/failed/skipped diperbarui dan dipublikasikan realtime.
- Cancel bersifat best-effort untuk sisa antrean; pesan yang sudah terkirim tidak bisa ditarik.
- Daftar siaran memakai pagination `page`/`per_page`; pencarian lanjutan belum ada.

### Queue, Worker, dan Engine

- Queue durable di PostgreSQL menggunakan tabel `jobs` dan `SELECT ... FOR UPDATE SKIP LOCKED`.
- Satu job diproses serial per device.
- Worker mengklaim job, publish command ke `device_bus_events`, lalu menunggu status terminal.
- Engine mengirim melalui `whatsmeow`, memperbarui status pesan, dan menerbitkan receipt.
- Lease dan reaper mencegah job menggantung setelah proses mati.
- Pacing per device membatasi laju pengiriman.
- Engine memakai lease device untuk mencegah dua instance menangani device yang sama.
- Session WhatsApp disimpan di PostgreSQL (skema `wa_store`), sehingga restart engine tidak selalu memerlukan pairing ulang.
- `cmd/dispatcher` memproses outbox webhook dengan HMAC signature, retry terbatas, dan backoff exponential; menerima event dari inbox queue.

## Arsitektur

```text
┌──────────────┐      HTTP / WebSocket       ┌────────────────────┐
│   Browser    │ ──────────────────────────► │  Nginx (web) /     │
│  React SPA   │                             │  Vite dev server   │
└──────────────┘                             └─────────┬──────────┘
                                                       │ /api, /health, /ws
                                                       ▼
                                             ┌────────────────────┐
                                             │        API         │
                                             │ auth, dashboard,   │
                                             │ devices, messages, │
                                             │ siaran, WS hub  │
                                             └───┬────────────┬───┘
                                                 │            │
                                   SQL (pgx)     │            │ media files
                                                 ▼            ▼
                                       ┌────────────────┐  ┌──────────────┐
                                       │  PostgreSQL    │  │ media volume │
                                       │ data + queue   │  │ (MEDIA_DIR)  │
                                       │ + bus events   │  └──────────────┘
                                       └───┬────────┬───┘
                                           │        │
                              claim jobs   │        │  claim device / sessions
                                           ▼        ▼
                                  ┌─────────────┐  ┌──────────────┐
                                  │   Worker    │  │    Engine    │
                                  │ queue loop  │  │  whatsmeow   │
                                  └──────┬──────┘  └──────┬───────┘
                                         │ command via    │ WhatsApp Web
                                         │ bus events     ▼
                                         └──────────►  WhatsApp
```

### Komponen

| Komponen | Fungsi |
|---|---|
| `frontend` | Dashboard React; di dev memakai Vite, di Compose dilayani Nginx. |
| `api` | HTTP API, autentikasi, CRUD, enqueue pesan/siaran, penyajian media, dan WebSocket hub. |
| `worker` | Mengklaim job `send_message`, memublikasikan command ke engine, memantau hasil, menjalankan reaper, dan menjalankan job retensi (`internal/retention`). |
| `engine` | Mengelola koneksi WhatsApp (`whatsmeow`), pairing QR, session, pengiriman, pesan masuk, dan receipt. |
| `dispatcher` | Memproses outbox webhook dengan HMAC signature, retry terbatas, dan backoff exponential. |
| `web` | Container Nginx yang menyajikan SPA dan mem-proxy `/api`, `/health`, serta WebSocket ke API. |
| PostgreSQL | Sumber kebenaran data, queue, idempotency, audit, usage, bus event, dan session WhatsApp. |
| Media volume | File lampiran yang ditulis API dan dibaca engine. |

### Alur Pengiriman Pesan

1. Dashboard/API memanggil `POST /api/v1/messages`.
2. API memvalidasi sesi, tenant, device `connected`, nomor, ukuran teks/media, dan kedalaman antrean.
3. Dalam satu transaksi, API membuat/meng-update contact dan conversation, menyimpan pesan berstatus `queued`, menulis status event, membuat job, dan menyimpan idempotency key bila ada.
4. API membalas `202` dengan objek `message`.
5. Worker mengklaim job, menandai pesan `processing`, dan memublikasikan command `send` ke `device_bus_events`.
6. Engine mengambil command, mengunggah media bila ada, mengirim ke WhatsApp, lalu memperbarui status dan job.
7. Worker melihat job selesai/gagal dan menerapkan pacing per device.
8. Receipt `delivered`/`read` dari WhatsApp memperbarui pesan dan dipublikasikan ke dashboard melalui WebSocket.

### Alur Pesan Masuk

1. Engine menerima event pesan dari WhatsApp.
2. Engine menyimpan/menemukan contact dan conversation.
3. Pesan masuk disimpan dengan status `received`; unread count bertambah.
4. Dashboard menerima `message.created` dan `conversation.updated`.
5. Untuk media masuk, engine saat ini hanya menyimpan metadata/caption. File media belum diunduh dan belum bisa disajikan.

### Isolasi Tenant

- Setiap tabel bisnis memiliki `tenant_id`.
- Query API selalu dibatasi tenant dari sesi.
- Akses lintas tenant dikembalikan sebagai `404` agar keberadaan resource tidak bocor.
- Media disimpan di subdirektori tenant dan diverifikasi berada di dalam root tenant.
- WebSocket device memvalidasi kepemilikan device; WebSocket tenant hanya menerima event tenant tersebut.
- Worker dan engine memakai tenant dari data job/device, bukan input klien.

## Stack

| Bagian | Teknologi |
|---|---|
| Backend | Go 1.26 (`backend/go.mod`), `net/http`, `github.com/coder/websocket` v1.8.15, `github.com/jackc/pgx/v5` v5.12.0, `github.com/lib/pq` v1.12.3, `golang.org/x/crypto` v0.58.0 |
| WhatsApp | `go.mau.fi/whatsmeow` (protokol WhatsApp Web tidak resmi) |
| Database | PostgreSQL 15+ (dikembangkan dengan Neon PostgreSQL 18) |
| Queue | Tabel PostgreSQL + `SKIP LOCKED` (tanpa Redis) |
| Frontend | React 19.3.1, `react-router-dom` ^7.18.5, `@tanstack/react-query` ^5.107.1, Vite ^8.3.7, Tailwind CSS ^3.4.19, TypeScript ^7.0.2 |
| Email | SMTP (Gmail App Password, STARTTLS atau implicit TLS) |
| Deployment | Docker Compose (services `api`, `worker`, `engine`, `dispatcher`, `web`); database eksternal di luar Compose. Build backend memakai `backend/vendor/` yang ter-commit (`go build -mod=vendor`) |
| Observability | JSON log ke stdout, request ID, health check, metrik Prometheus di `/internal/metrics` |

## Struktur Repositori

```text
notify/
├── backend/
│   ├── cmd/
│   │   ├── api/                 # HTTP API + WebSocket hub
│   │   ├── migrate/             # runner migrasi SQL
│   │   ├── worker/              # queue worker + retention job
│   │   ├── engine/              # WhatsApp engine
│   │   └── dispatcher/          # webhook dispatcher (outbox → HTTP + signature)
│   ├── internal/
│   │   ├── apikey/              # API key Bearer, scope, rate limit
│   │   ├── audit/               # pencatatan audit log
│   │   ├── auditapi/            # endpoint baca audit log
│   │   ├── auth/                # sesi, OTP, Google SSO, guard, mailer, rate limit
│   │   ├── broadcast/           # siaran, recipient, progress
│   │   ├── dashboard/           # overview, stats, activities, usage
│   │   ├── device/              # CRUD, pairing, lifecycle, WS device
│   │   ├── media/               # penyimpanan, path safety, inline policy
│   │   ├── messaging/           # pesan, conversation, status, media, realtime
│   │   ├── queue/               # job, worker, reaper
│   │   ├── retention/           # job retensi data/media (dijalankan worker)
│   │   ├── tenant/              # workspace: profil tenant, timezone
│   │   ├── webhook/             # endpoint webhook, outbox, dispatcher delivery
│   │   ├── whatsapp/            # engine whatsmeow, store, send, inbound
│   │   └── platform/
│   │       ├── app/             # bootstrap service
│   │       ├── auditmeta/       # metadata audit dari request
│   │       ├── config/          # environment
│   │       ├── db/              # pgx pool
│   │       ├── httpapi/         # router, envelope, middleware, CORS
│   │       ├── httpdocs/        # Swagger UI + aset vendored
│   │       ├── logger/          # JSON slog
│   │       ├── metrics/         # metrik Prometheus (/internal/metrics)
│   │       └── realtime/        # bus event, hub, WebSocket
│   ├── docs/openapi/            # sumber OpenAPI 3.1 yang di-embed
│   ├── migrations/              # migrasi SQL yang di-embed (0001_auth s/d 0010_message_hidden)
│   ├── tests/                   # integration test lintas package (termasuk openapi_coverage_test.go)
│   ├── vendor/                  # dependency Go ter-vendor (ter-commit); dipakai go build -mod=vendor
│   ├── Dockerfile               # COPY vendor + go build -mod=vendor (semua cmd: api, worker, engine, dispatcher, migrate)
│   ├── go.mod
│   └── go.sum
├── frontend/
│   ├── src/
│   │   ├── pages/               # auth/*, Overview, Devices, Messages, MessageHistory, Broadcast, ApiKeys, Webhooks, Settings
│   │   ├── components/          # layout, ui (40 file, termasuk Checkbox.tsx dan StatCard.tsx), devices, messages, siaran
│   │   ├── hooks/               # TanStack Query hooks
│   │   ├── services/            # pemanggilan API
│   │   ├── lib/                 # helper
│   │   └── types/               # tipe TypeScript
│   ├── nginx.conf
│   ├── Dockerfile
│   ├── package.json
│   └── vite.config.ts
├── docs/
│   ├── feat/                    # catatan fitur yang sudah dikerjakan
│   ├── plan/                    # backlog yang belum dikerjakan
│   ├── PRD.md
│   ├── TRD.md
│   ├── ERD.md
│   ├── DESIGN.md
│   ├── AGENT.md
│   └── CLAUDE.md
├── scripts/
│   └── vendor-go.sh             # regenerasi backend/vendor via Docker golang:1.26-alpine
├── docker-compose.yml
├── .env.example
└── README.md
```

Catatan:

- Unit test berada di samping kode package (`backend/internal/<paket>/*_test.go`).
- Integration test HTTP/WebSocket lintas package berada di [`backend/tests/`](./backend/tests/README.md).
- Frontend belum memiliki test runner atau test suite.
- `backend/vendor/` ter-commit (HEAD `4dd55d2`). Karena folder `vendor/` ada dan konsisten dengan `go.mod`, `go build`/`go test` lokal otomatis memakai mode vendor; Docker selalu memakai `-mod=vendor` secara eksplisit. Setiap perubahan `go.mod` **wajib** menjalankan `scripts/vendor-go.sh` (Docker `golang:1.26-alpine`) lalu meng-commit `backend/vendor/` hasilnya — lihat [Testing](#testing).

## Prasyarat

- **Go** sesuai `backend/go.mod` (Go 1.26).
- **Node.js** 22 LTS (minimal 20.19) dan npm.
- **PostgreSQL** 15+ yang bisa diakses dari mesin pengembangan (lokal, Neon, atau server lain).
- **SMTP** (opsional tetapi diperlukan untuk alur OTP email).
- **Google OAuth** (opsional untuk SSO).
- **Docker + Docker Compose** (opsional untuk menjalankan stack).
- Akses internet keluar ke server WhatsApp untuk engine.
- Port lokal yang tersedia: `8080` (API), `5173` (Vite), `3000` (web Compose).

Database **tidak** dijalankan oleh Docker Compose. Compose hanya menjalankan aplikasi dan menghubungkannya ke database eksternal. Redis juga tidak diperlukan.

## Quick Start

### 1. Siapkan environment

```bash
cp .env.example .env
```

Isi nilai wajib berikut:

```dotenv
DATABASE_URL=postgres://USER:PASSWORD@HOST:5432/DBNAME?sslmode=require
OTP_PEPPER=<hasil openssl rand -base64 32>
```

Contoh untuk Gmail:

```dotenv
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_TLS=starttls
SMTP_USERNAME=akun@gmail.com
SMTP_PASSWORD=app-password-16-digit
SMTP_FROM=Notify <akun@gmail.com>
```

Tanpa SMTP, API tetap berjalan, tetapi endpoint yang mengirim OTP membalas `503 EMAIL_UNAVAILABLE` dengan pesan generik. OTP disimpan sebagai hash, jadi kode tidak bisa dibaca dari database. Untuk pengembangan tanpa SMTP, gunakan Google SSO bila dikonfigurasi, atau siapkan SMTP.

> Go **tidak** membaca `.env` otomatis. Binary Go hanya membaca environment proses. File `.env` dibaca oleh Docker Compose dan Vite. Untuk menjalankan binary langsung, ekspor variabel ke shell terlebih dahulu.

### 2. Jalankan migrasi

Dari direktori `backend`:

```bash
cd backend
go run ./cmd/migrate up
go run ./cmd/migrate status
```

`cmd/migrate` membaca `DATABASE_URL` dari environment. Jika memakai PowerShell, muat `.env` terlebih dahulu:

```powershell
cd backend

Get-Content ..\.env |
  Where-Object { $_ -match '^[A-Za-z_][A-Za-z0-9_]*=' } |
  ForEach-Object {
    $name, $value = $_ -split '=', 2
    [Environment]::SetEnvironmentVariable($name, $value.Trim().Trim("'").Trim('"'), 'Process')
  }

go run ./cmd/migrate up
go run ./cmd/migrate status
```

Jika memakai Bash, ekspor minimal:

```bash
cd backend
export DATABASE_URL='postgres://USER:PASSWORD@HOST:5432/DBNAME?sslmode=require'
go run ./cmd/migrate up
go run ./cmd/migrate status
```

### 3. Jalankan backend

Jalankan di terminal terpisah, semuanya dari `backend` dan dengan environment yang sama:

```bash
# Terminal 1 — HTTP API
go run ./cmd/api

# Terminal 2 — queue worker (+ job retensi)
go run ./cmd/worker

# Terminal 3 — WhatsApp engine
go run ./cmd/engine

# Terminal 4 — webhook dispatcher (jalankan bila memakai webhook)
go run ./cmd/dispatcher
```

Karena `backend/vendor/` ter-commit, perintah Go di atas memakai dependency dari `vendor/` (bukan jaringan). Build Docker juga memakai `COPY vendor` + `go build -mod=vendor` sehingga build bisa offline.

API tersedia di `http://localhost:8080`.

- Tanpa `worker`, pesan akan tetap `queued`.
- Tanpa `engine`, pairing dan pengiriman WhatsApp tidak berjalan.
- `dispatcher` memproses pengiriman webhook; jalankan jika memakai webhook. Tanpa `dispatcher`, event webhook tetap menumpuk di outbox (status `pending`).
- Untuk uji lokal tanpa mengirim WhatsApp, API dan frontend tetap bisa dipakai untuk auth, device list, dan bagian dashboard.

Health check:

```bash
curl http://localhost:8080/health/live
curl http://localhost:8080/health/ready
```

### 4. Jalankan frontend

```bash
cd frontend
npm install
npm run dev
```

Frontend berjalan di `http://localhost:5173` dan mem-proxy `/api`, `/health`, serta WebSocket ke `http://localhost:8080`.

Untuk pengembangan lokal:

- `APP_BASE_URL` sebaiknya `http://localhost:5173`.
- `CORS_ORIGINS` harus memuat `http://localhost:5173` dan/atau origin yang dipakai.
- Google OAuth redirect URI harus `http://localhost:5173/api/v1/auth/google/callback` bila memakai Vite.

### 5. Akses dashboard

1. Buka `http://localhost:5173`.
2. Daftar akun baru.
3. Verifikasi email dengan OTP yang dikirim SMTP (atau login dengan Google jika SSO aktif).
4. Buat device, lalu klik Connect dan scan QR.
5. Setelah device `connected`, buka Messages atau Siaran.

## Konfigurasi Environment

Tabel berikut merangkum variabel yang dibaca backend/frontend. Default mengikuti kode di `backend/internal/platform/config/config.go`; Compose dapat memberi default berbeda seperti yang dicatat.

### Runtime dan Jaringan

| Variabel | Default | Wajib | Keterangan |
|---|---|---|---|
| `APP_ENV` | `development` | tidak | `production` membuat cookie Secure secara default dan menolak `ENGINE_SMOKE_DEVICE_IDS`. |
| `HTTP_ADDR` | `:8080` | tidak | Alamat listen API saat dijalankan langsung. |
| `API_PORT` | `8080` | tidak | Hanya Compose: port host yang dipetakan ke API `8080`. Compose mengikat ke `127.0.0.1`. |
| `WEB_PORT` | `3000` | tidak | Hanya Compose: port host untuk web Nginx. |
| `APP_BASE_URL` | `http://localhost:5173` | tidak | Origin dashboard, redirect OAuth, dan basis URL aset email. Compose biasanya `http://localhost:3000`. |
| `CORS_ORIGINS` | `http://localhost:5173,http://localhost:3000` | tidak | Daftar origin dipisah koma. `APP_BASE_URL` otomatis ditambahkan. |
| `TRUSTED_PROXIES` | kosong | tidak | CIDR/IP proxy yang boleh meneruskan `X-Forwarded-For`. Kosong = abaikan XFF (aman untuk API langsung). Compose default mengisi private ranges. |
| `LOG_LEVEL` | `info` | tidak | `debug`, `info`, `warn`, atau `error`. Log JSON ke stdout. |
| `SHUTDOWN_TIMEOUT` | `10s` | tidak | Batas waktu graceful shutdown. |
| `SWAGGER_ENABLED` | `false` | tidak | Menyajikan Swagger UI dan spec OpenAPI di `/swagger/`. Aktifkan hanya di dev/staging. |

### Database dan WhatsApp Engine

| Variabel | Default | Wajib | Keterangan |
|---|---|---|---|
| `DATABASE_URL` | — | **ya** | DSN PostgreSQL untuk semua service. |
| `WA_STORE_DSN` | kosong | tidak | DSN khusus session store WhatsApp. Kosong = pakai `DATABASE_URL` + skema `wa_store`. |
| `ENGINE_INSTANCE_ID` | kosong | tidak | Identitas instance engine; kosong = dibuat otomatis. |
| `ENGINE_LEASE_TTL` | `60s` | tidak | Lease device agar tidak diklaim dua engine. |
| `ENGINE_POLL_INTERVAL` | `1s` | tidak | Interval engine mempoll command kirim dari `device_bus_events` (100ms–30s). Loop maintenance/lease/pairing engine tetap 5s. |
| `ENGINE_SMOKE_DEVICE_IDS` | kosong | tidak | UUID device untuk smoke test development; ditolak saat `APP_ENV=production`. |
| `PAIRING_TIMEOUT` | `5m` | tidak | Batas total sesi pairing QR sebelum kembali `pending`. |
| `MEDIA_DIR` | `data/media` | tidak | Direktori media. Compose memakai `/app/data/media`; **semua service harus memakai path yang sama**. |

### Webhook dan Metrics

| Variabel | Default | Wajib | Keterangan |
|---|---|---|---|
| `WEBHOOK_SECRET_KEY` | — | **ya** untuk dispatcher | Kunci AES-256-GCM (hex 32 byte / 64 karakter) untuk enkripsi secret endpoint webhook. Dibaca API dan `dispatcher`. |
| `METRICS_TOKEN` | kosong | tidak | Token Bearer untuk `GET /internal/metrics`. Kosong = hanya akses loopback saat `APP_ENV=production`. |
| `SUPER_ADMIN_EMAILS` | kosong | tidak | Email (pisah koma) yang otomatis menjadi `super_admin` saat register/verifikasi/login/refresh/Google; tercatat audit `admin.role_granted`. |

### Retensi (job di `worker`)

| Variabel | Default | Wajib | Keterangan |
|---|---|---|---|
| `RETENTION_ENABLED` | `true` | tidak | Mengaktifkan job retensi di worker. |
| `RETENTION_DRY_RUN` | `false` | tidak | Hanya menghitung kandidat, tidak menghapus. |
| `RETENTION_INTERVAL` | `6h` | tidak | Jarak antar siklus retensi. |
| `RETENTION_BATCH` | `1000` | tidak | Baris per batch. |
| `RETENTION_MESSAGES_DAYS` | `30` | tidak | Retensi pesan + file media. |
| `RETENTION_JOBS_DAYS` | `7` | tidak | Retensi job terminal. |
| `RETENTION_DELIVERIES_DAYS` | `30` | tidak | Retensi delivery/event webhook. |
| `RETENTION_AUDIT_DAYS` | `365` | tidak | Retensi audit log. |
| `RETENTION_SESSIONS_DAYS` | `7` | tidak | Retensi sesi auth setelah kedaluwarsa/dicabut. |
| `RETENTION_TOKENS_DAYS` | `7` | tidak | Retensi token auth terpakai/kedaluwarsa. |

### Autentikasi, Cookie, dan OTP

| Variabel | Default | Wajib | Keterangan |
|---|---|---|---|
| `COOKIE_SECURE` | mengikuti `APP_ENV` | tidak | Kosong = `true` saat production, `false` saat development. Set `false` untuk HTTP lokal dengan `APP_ENV=production`. |
| `COOKIE_DOMAIN` | kosong | tidak | Isi hanya bila memakai subdomain. |
| `ACCESS_TTL` | `15m` | tidak | Umur access token/cookie. |
| `REFRESH_TTL` | `720h` | tidak | Umur refresh token/cookie (30 hari). |
| `OTP_PEPPER` | — | **ya** untuk API | Kunci HMAC OTP. Jangan diubah setelah ada OTP aktif; rotasi membutuhkan rencana. |
| `OTP_TTL` | `10m` | tidak | Masa berlaku OTP. |
| `OTP_MAX_ATTEMPTS` | `5` | tidak | Percobaan per token OTP. |

### SMTP

| Variabel | Default | Wajib | Keterangan |
|---|---|---|---|
| `SMTP_HOST` | kosong | tidak | Dianggap terkonfigurasi bila `SMTP_HOST` dan `SMTP_FROM` terisi. |
| `SMTP_PORT` | `587` | tidak | Port SMTP. |
| `SMTP_TLS` | `starttls` | tidak | `starttls` untuk port 587; `tls` untuk implicit TLS/port 465. |
| `SMTP_USERNAME` | kosong | tidak | Biasanya alamat email Gmail. |
| `SMTP_PASSWORD` | kosong | tidak | Gmail memakai App Password, bukan password akun. |
| `SMTP_FROM` | kosong | tidak | Contoh: `Notify <akun@gmail.com>`. |

### Google SSO

| Variabel | Default | Wajib | Keterangan |
|---|---|---|---|
| `GOOGLE_CLIENT_ID` | kosong | tidak | Client ID OAuth. |
| `GOOGLE_CLIENT_SECRET` | kosong | tidak | Client Secret OAuth. |
| `GOOGLE_REDIRECT_URL` | `{APP_BASE_URL}/api/v1/auth/google/callback` | tidak | Harus sama persis dengan Authorized redirect URI di Google Cloud Console. |

### Frontend

| Variabel | Default | Wajib | Keterangan |
|---|---|---|---|
| `VITE_API_URL` | `/api/v1` | tidak | Base URL API. Biarkan relatif agar memakai origin yang sama. |
| `VITE_APP_NAME` | `notify` | tidak | Nama aplikasi di UI/email. Nilai frontend dibaca saat build; rebuild setelah diubah. |

Catatan environment:

- `VITE_*` dibaca Vite dari root repo karena `envDir: '..'`.
- Nilai `VITE_APP_NAME` juga dipakai backend sebagai nama aplikasi.
- `CORS_ORIGINS` harus memuat origin yang benar-benar dipakai browser. Origin yang tidak cocok ditolak `403 FORBIDDEN`.
- `TRUSTED_PROXIES` sebaiknya kosong jika API diakses langsung. Jangan percaya `X-Forwarded-For` dari internet tanpa proxy tepercaya.
- Compose membaca `.env` di root. Compose memberikan default production untuk `APP_ENV` bila tidak diisi, jadi untuk HTTP lokal pastikan `COOKIE_SECURE=false` atau `APP_ENV=development`.

## Database & Migrasi

### Perintah Migrasi

`cmd/migrate` menyediakan:

```bash
go run ./cmd/migrate up
go run ./cmd/migrate status
```

- `up`: menerapkan migrasi yang belum tercatat.
- `status`: menampilkan status versi.
- Runner memakai advisory lock PostgreSQL.
- Versi tercatat di tabel `schema_migrations`.
- Migrasi di-embed ke binary dari folder `backend/migrations`.
- Tidak ada perintah rollback.
- Migrasi tidak dijalankan otomatis saat API/worker/engine start.

Jalankan migrasi sebelum deploy. Untuk production, backup database terlebih dahulu.

### Daftar Migrasi

| Versi | Isi |
|---|---|
| `0001_auth.sql` | `tenants`, `users`, `auth_sessions`, `auth_tokens`, `audit_logs`. |
| `0002_devices.sql` | `devices`, status device, lease, indeks unik nama/nomor. |
| `0003_messaging.sql` | `contacts`, `conversations`, `messages`, `message_status_events`, `idempotency_keys`, `jobs`. |
| `0004_broadcasts.sql` | `broadcasts`, `broadcast_recipients`. |
| `0005_usage_counters.sql` | `usage_counters` harian per tenant. |
| `0006_api_keys.sql` | `api_keys`. |
| `0007_webhooks.sql` | `webhook_endpoints`, `webhook_deliveries`, outbox. |
| `0008_audit_logs_read.sql` | Read-only view / grants untuk audit log. |
| `0009_contact_avatars.sql` | `contact_avatars` (avatar kontak hasil inbound). |
| `0010_message_hidden.sql` | Kolom `messages.hidden_at` + index visibilitas (pesan disembunyikan dari riwayat via `DELETE /messages/{id}`). |

Tabel runtime tambahan:

- `schema_migrations` — versi migrasi.
- `device_bus_events` — bus event internal untuk command engine dan event realtime; dibuat oleh `realtime.Ensure`.
- Skema `wa_store` — session WhatsApp yang dikelola `whatsmeow`; bukan bagian dari migrasi aplikasi.

### Ringkasan Tabel

| Tabel | Fungsi |
|---|---|
| `tenants` | Workspace; timezone dan default country code. |
| `users` | User, status verifikasi, role, password hash, pending email. |
| `auth_sessions` | Access/refresh hash, family rotasi, expiry, revoke, IP/UA. |
| `auth_tokens` | OTP verifikasi, perubahan email, reset password. |
| `audit_logs` | Jejak aksi auth/device dan kegagalan HTTP tertentu. |
| `devices` | Device WhatsApp, status, nomor, engine lease, soft delete. |
| `contacts` | Kontak per device (JID/LID, nomor, nama). |
| `conversations` | Percakapan per device+contact, last message, unread. |
| `messages` | Pesan masuk/keluar, tipe, konten JSON, status, receipt, `hidden_at`. |
| `contact_avatars` | Avatar kontak (URL, picture ID, waktu fetch) dari migrasi `0009`. |
| `message_status_events` | Timeline status per pesan. |
| `idempotency_keys` | Idempotency 24 jam untuk pengiriman. |
| `jobs` | Queue durable `send_message`. |
| `broadcasts` | Header siaran dan counter. |
| `broadcast_recipients` | Penerima, status, message ID, alasan gagal. |
| `usage_counters` | Counter harian masuk/keluar per tenant. |

Tidak ada seed data. Tenant pertama dibuat saat registrasi atau login Google pertama.

## Menjalankan Service

### Mode Development Tanpa Docker

Prasyarat: PostgreSQL aktif, migrasi sudah dijalankan, dan environment sudah diekspor.

| Service | Perintah | Peran |
|---|---|---|
| API | `go run ./cmd/api` | HTTP API dan WebSocket. |
| Worker | `go run ./cmd/worker` | Memproses queue pengiriman dan menjalankan job retensi. |
| Engine | `go run ./cmd/engine` | Pairing dan koneksi WhatsApp. |
| Migrate | `go run ./cmd/migrate up` | Menjalankan migrasi. |
| Dispatcher | `go run ./cmd/dispatcher` | Memproses outbox webhook (HMAC signature, retry, backoff). |

Disarankan menjalankan API, worker, dan engine bersamaan (tambah `dispatcher` bila memakai webhook). Jika `MEDIA_DIR` relatif, jalankan semuanya dari direktori kerja yang sama (biasanya `backend`) atau gunakan path absolut.

### Docker Compose

Compose menjalankan `api`, `worker`, `engine`, `dispatcher`, dan `web`. Database tetap eksternal.

Image backend memuat binary `migrate` (`/app/migrate`), tetapi Compose tidak menyediakan service `migrate` tersendiri dan migrasi tidak dijalankan otomatis saat service start. Jalankan migrasi dari host terlebih dahulu (atau via `docker compose run --rm api /app/migrate up` bila dibuat):

```bash
cd backend
# pastikan DATABASE_URL tersedia di environment
go run ./cmd/migrate up
cd ..
docker compose up -d --build
```

Akses:

- Web: `http://localhost:3000`
- API: `http://localhost:8080` (hanya di-bind ke `127.0.0.1` oleh Compose)
- Health via web: `http://localhost:3000/health/ready`
- Swagger UI (bila `SWAGGER_ENABLED=true`): `http://localhost:3000/swagger/`

Perilaku Compose:

- Web Nginx mem-proxy `/api`, `/health`, `/swagger/`, dan WebSocket ke API.
- Port API tidak terbuka ke jaringan luar secara default; akses dari mesin lain melalui web/Nginx atau ubah binding dengan sadar.
- `MEDIA_DIR` default `/app/data/media` dan volume `media_data` dibagi ke api/worker/engine.
- `DATABASE_URL` dan `OTP_PEPPER` wajib diisi.
- Default `APP_ENV` Compose adalah `production`; untuk HTTP lokal set `COOKIE_SECURE=false` atau `APP_ENV=development`.
- `TRUSTED_PROXIES` default Compose berisi private ranges agar API memercayai Nginx.
- Jika `WEB_PORT` berubah, sesuaikan `APP_BASE_URL` dan `CORS_ORIGINS`.
- Jika database berada di host Windows dan Docker berjalan di WSL, gunakan `host.docker.internal` pada `DATABASE_URL`.

Uji dengan port alternatif:

```bash
API_PORT=18080 WEB_PORT=13000 docker compose up -d --build
```

Perintah operasional:

```bash
docker compose ps
docker compose logs -f api
docker compose logs -f worker engine
docker compose down
```

> `docker compose down -v` juga menghapus volume media. Gunakan hanya jika memang ingin menghapus data media.

### Production

Checklist minimum:

- Jalankan di belakang reverse proxy TLS (Nginx/Caddy) atau tambahkan TLS ke deployment.
- Set `APP_ENV=production`, `COOKIE_SECURE=true`, `COOKIE_DOMAIN` bila perlu, dan origin asli di `CORS_ORIGINS`/`APP_BASE_URL`.
- Set `TRUSTED_PROXIES` hanya untuk jaringan proxy yang tepercaya.
- Ganti `OTP_PEPPER` dengan nilai acak kuat dan simpan di secret manager.
- Backup PostgreSQL dan volume media secara terjadwal.
- Pantau health check API, log worker/engine, dan kapasitas disk media.
- Batasi akses langsung ke database dan port internal.
- Biarkan `SWAGGER_ENABLED=false` di production, atau lindungi `/swagger/` dengan lapisan akses tambahan bila benar-benar diperlukan.
- Pastikan engine memiliki koneksi keluar stabil ke WhatsApp.

MVP ini belum memiliki HA (retensi dan webhook dispatcher sudah berjalan di worker/dispatcher; metrik tersedia di `/internal/metrics`, tetapi belum ada dashboard operasional). Baca [Batasan & Roadmap](#batasan-dan-roadmap).

## API

### Base URL dan Versioning

- Lokal: `http://localhost:8080/api/v1`
- Melalui web Compose: `http://localhost:3000/api/v1`
- Melalui Vite: `http://localhost:5173/api/v1`
- Versi mayor ada di path (`/v1`). Penambahan field non-breaking; breaking change memerlukan versi baru.

### Dokumentasi OpenAPI dan Swagger UI

Kontrak lengkap seluruh endpoint ada di [`backend/docs/openapi/openapi.yaml`](./backend/docs/openapi/openapi.yaml). Spec ini di-embed oleh backend dan menjadi satu-satunya sumber dokumentasi; tidak ada salinan terpisah di frontend.

Untuk mengaktifkan UI interaktif:

```bash
# Shell tempat API dijalankan
SWAGGER_ENABLED=true
```

Lalu buka `http://localhost:8080/swagger/` (API langsung) atau `http://localhost:3000/swagger/` (melalui Compose/Nginx). Saat `SWAGGER_ENABLED=false` (default), route tersebut tidak dipasang dan menghasilkan `404`.

Catatan Try It Out:

- Swagger UI memakai cookie sesi same-origin. Login dulu ke dashboard pada origin yang sama.
- Mutation POST/PUT/PATCH/DELETE otomatis mengirim `X-CSRF-Token` dari cookie `notify_csrf`.
- Spec mentah tersedia di `/swagger/openapi/openapi.yaml` dengan `Cache-Control: no-store`.
- Coverage test memastikan spec tidak tertinggal dari route aktual dan tidak memuat route fiktif.

### Autentikasi

Dashboard memakai **cookie sesi**, sedangkan integrasi mesin dapat memakai **API key Bearer**. Cookie sesi yang dipakai:

| Cookie | Path | HttpOnly | SameSite | Umur default | Fungsi |
|---|---|---|---|---|---|
| `notify_at` | `/` | ya | `Lax` | 15 menit | Access token opaque. |
| `notify_rt` | `/api/v1/auth` | ya | `Lax` | 30 hari | Refresh token dengan rotasi. |
| `notify_csrf` | `/` | tidak | `Lax` | 30 hari | Token CSRF yang bisa dibaca JavaScript. |

Aturan request:

- Request non-GET/HEAD/OPTIONS wajib mengirim `Origin` yang ada di daftar origin yang diizinkan. Ini juga berlaku untuk register/login.
- Request mutasi terautentikasi wajib mengirim `X-CSRF-Token` yang nilainya sama dengan cookie `notify_csrf`.
- Mutasi tanpa CSRF yang valid dibalas `403 FORBIDDEN`.
- Endpoint publik (register, verify, login, forgot/reset) tidak memakai CSRF, tetapi tetap memerlukan `Origin`.
- Access token yang kedaluwarsa dapat diperbarui lewat `POST /auth/refresh` memakai refresh cookie.
- API memakai Bearer (opsional, scope per key).

### Request dan Response

Body JSON maksimum umumnya 1 MB (siaran 2 MB). Field yang tidak dikenal ditolak. Untuk multipart:

- Pesan/balasan: total body maksimum 17 MB (file maksimum 16 MB).
- Siaran: total body maksimum 20 MB; file CSV maksimum 2 MB.

Success envelope:

```json
{
  "success": true,
  "data": {},
  "meta": null
}
```

Error envelope:

```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Periksa kembali data Anda.",
    "details": [
      { "field": "email", "message": "Format email tidak valid." }
    ]
  },
  "request_id": "01J..."
}
```

- `X-Request-Id` dikembalikan pada response.
- `meta` dapat berisi pagination (`page`, `per_page`, `total`, `total_pages`) atau cursor (`next_cursor`, `limit`).
- `204 No Content` tidak memiliki body.
- Pesan 5xx memakai pesan generik; detail internal hanya masuk log.

### Pagination dan Batas

| Endpoint | Mode | Default | Maksimum |
|---|---|---|---|
| `GET /devices` | page/per_page | 10 | 50 |
| `GET /messages` | cursor (`cursor`, `limit`) | 50 | 100 |
| `GET /messages/page` | page/per_page | 50 | 100 |
| `GET /conversations` | cursor | 50 | 100 |
| `GET /conversations/page` | page/per_page | 50 | 100 |
| `GET /conversations/{id}/messages` | cursor | 50 | 100 |
| `GET /broadcasts` | page/per_page | 10 | 50 |
| `GET /broadcasts/{id}/recipients` | page/per_page | 50 | 100 |
| `GET /api-keys` | page/per_page | 10 | 100 |
| `GET /webhooks` | page/per_page | 10 | 100 |
| `GET /webhooks/{id}/deliveries` | page/per_page | 10 | 100 |
| `GET /audit-logs` | cursor (`cursor`, `limit`) | 50 | 100 |
| `GET /dashboard/activities` | `limit` + `offset` | 20 | 50 |

> UI mengirim `per_page=10` untuk semua daftar page-based (standar desain); default API tetap sebagaimana tercantum pada tabel di atas.

### Rate Limit

Rate limit disimpan **in-memory per proses API**. Limit tidak dibagi antar-instance dan akan reset saat API restart.

| Aksi | Limit | Kunci |
|---|---|---|
| Register | 10 / jam | IP |
| Login gagal | 5 / 15 menit | IP + email; reset setelah login sukses |
| Verifikasi OTP | 30 / 15 menit | IP |
| Percobaan OTP per token | `OTP_MAX_ATTEMPTS` (5) | Token |
| Kirim ulang verifikasi | 5 / jam | IP |
| Perubahan email | 5 / jam | User |
| Lupa password | 10 / jam per IP, 3 / jam per email | IP/email |
| Reset password | 20 / 15 menit | IP |
| Google callback | 20 / 15 menit | IP |

Respons rate limit memakai `429` dan header `Retry-After`, `X-RateLimit-Limit`, `X-RateLimit-Remaining`, serta `X-RateLimit-Reset` pada error autentikasi terkait.

### Endpoint Health

| Method | Endpoint | Akses | Keterangan |
|---|---|---|---|
| GET | `/health/live` | publik | Liveness; tidak mengecek database. |
| GET | `/health/ready` | publik | Readiness; ping database, `503 NOT_READY` bila gagal. |
| GET | `/api/v1/health/live` | publik | Alias. |
| GET | `/api/v1/health/ready` | publik | Alias. |

### Endpoint Auth

Prefix: `/api/v1`.

| Method | Endpoint | Akses | Keterangan |
|---|---|---|---|
| POST | `/auth/register` | publik + Origin | Buat user + tenant; `201`. |
| POST | `/auth/verify-email` | publik + Origin | Verifikasi OTP; juga menyelesaikan perubahan email; `200` + cookie. |
| POST | `/auth/resend-verification` | publik + Origin | Kirim ulang OTP; `202`. |
| POST | `/auth/login` | publik + Origin | Login; `200` + cookie + `csrf_token`. |
| GET | `/auth/google` | publik | Mulai OAuth Google; redirect ke Google. |
| GET | `/auth/google/callback` | publik | Callback OAuth; set cookie lalu redirect ke `APP_BASE_URL`. |
| POST | `/auth/refresh` | refresh cookie + Origin | Rotasi token; `200` + cookie baru + `csrf_token`. |
| POST | `/auth/logout` | sesi + CSRF + Origin | Cabut sesi dan hapus cookie; `204`. |
| POST | `/auth/forgot-password` | publik + Origin | Kirim OTP reset; `202`, respons tidak membocorkan keberadaan email. |
| POST | `/auth/reset-password` | publik + Origin | Reset password dengan OTP; `200`. |
| GET | `/auth/me` | sesi | User + tenant. |
| PATCH | `/auth/me` | sesi + CSRF + Origin | Update nama/password/email; `200`. |
| GET | `/auth/sessions` | sesi | Daftar sesi aktif; menandai sesi saat ini. |
| DELETE | `/auth/sessions/{id}` | sesi + CSRF + Origin | Cabut satu sesi; `204`. |

Field `PATCH /auth/me`: `name`, `current_password`, `new_password`, `new_email`. Isi hanya field yang ingin diubah.

### Endpoint Devices

Prefix: `/api/v1`. Semua memakai sesi dashboard dan `Cache-Control: no-store`. Daftar device juga dapat memakai API key Bearer tanpa scope khusus. Mutasi wajib CSRF dan Origin.

| Method | Endpoint | Akses | Keterangan |
|---|---|---|---|
| GET | `/devices` | sesi/API key | Filter `q`, `status`; pagination `page`, `per_page`. |
| POST | `/devices` | sesi + CSRF | Body `{"name":"..."}`; `201`. |
| GET | `/devices/{id}` | sesi | Detail device. |
| POST | `/devices/{id}/connect` | sesi + CSRF | Mulai pairing/koneksi; `202`. |
| POST | `/devices/{id}/disconnect` | sesi + CSRF | Putus sementara; session tetap; `200`. |
| POST | `/devices/{id}/reconnect` | sesi + CSRF | Hubungkan ulang; `202`. |
| POST | `/devices/{id}/logout` | sesi + CSRF | Logout WhatsApp + hapus session; `200`. |
| POST | `/devices/{id}/deactivate` | sesi + CSRF | Nonaktifkan → `suspended`; `200`. |
| POST | `/devices/{id}/activate` | sesi + CSRF | Aktifkan dari `suspended`; `202`. |
| DELETE | `/devices/{id}` | sesi + CSRF | Soft delete; `204`. |
| GET | `/devices/{id}/ws` | sesi | WebSocket QR/status device. |

State machine ringkas:

```text
pending ──connect──► connecting ──► qr_pending ──scan──► connected
connected ──disconnect/network──► disconnected ──reconnect──► connecting
connected/disconnected ──logout──► logged_out ──connect──► connecting
connected/disconnected ──deactivate/ban──► suspended ──activate──► connecting
any ──unrecoverable──► error
```

### Endpoint Messaging

Prefix: `/api/v1`. Endpoint baca dapat memakai sesi dashboard atau API key Bearer dengan scope `messages:read`; pengiriman memerlukan `messages:send`. Mutasi memakai sesi juga wajib CSRF dan Origin.

| Method | Endpoint | Akses | Keterangan |
|---|---|---|---|
| POST | `/messages` | sesi/API key + CSRF untuk sesi | Kirim teks (JSON) atau media (multipart `file`); `202`. |
| GET | `/messages` | sesi/API key | Riwayat global cursor: `device_id`, `contact_id`, `direction`, `status`, `from`, `to`, `limit`, `cursor`. |
| GET | `/messages/page` | sesi/API key | Riwayat global page-based: `page`, `per_page` (maksimum 100). |
| GET | `/messages/{id}` | sesi/API key | Detail pesan + `status_events`. |
| GET | `/messages/{id}/media` | sesi/API key | Stream media tenant-scoped (respons biner). |
| DELETE | `/messages/{id}` | sesi + CSRF | Sembunyikan pesan dari riwayat; `204`. |
| POST | `/messages/{id}/resend` | sesi + CSRF | Kirim ulang pesan `failed`; `202`. |
| GET | `/conversations` | sesi/API key | Daftar percakapan cursor: `device_id`, `q`, `cursor`, `limit`. |
| GET | `/conversations/page` | sesi/API key | Daftar percakapan page-based: `page`, `per_page`. |
| GET | `/conversations/{id}/messages` | sesi/API key | Pesan percakapan: `cursor`, `limit`. |
| POST | `/conversations/{id}/messages` | sesi/API key + CSRF untuk sesi | Balas teks JSON atau multipart `text` + `file`; `202`. |
| POST | `/conversations/{id}/read` | sesi + CSRF | Tandai percakapan dibaca; `204`. |

Field kirim pesan JSON:

```json
{
  "device_id": "uuid-device",
  "to": "081234567890",
  "text": "Halo dari Notify",
  "client_reference": "order-123",
  "idempotency_key": "opsional"
}
```

`Idempotency-Key` juga dapat dikirim sebagai header. Untuk multipart, field: `device_id`, `to`, `text`, `client_reference`, `idempotency_key`, dan `file`.

`from`/`to` pada riwayat memakai timestamp RFC3339. `direction` berisi `inbound`/`outbound`; `status` mengikuti status pesan.

### Endpoint Siaran

Prefix: `/api/v1`. Semua memakai sesi dashboard; mutasi wajib CSRF dan Origin.

| Method | Endpoint | Akses | Keterangan |
|---|---|---|---|
| GET | `/broadcasts` | sesi | Daftar siaran: `device_id`, `status`, `page`, `per_page`. |
| POST | `/broadcasts` | sesi + CSRF | Buat + enqueue; `202`. |
| GET | `/broadcasts/{id}` | sesi | Detail + counter. |
| GET | `/broadcasts/{id}/recipients` | sesi | Daftar penerima: `page`, `per_page`. |
| POST | `/broadcasts/{id}/cancel` | sesi + CSRF | Batalkan sisa antrean; `200`. |

JSON (teks saja):

```json
{
  "device_id": "uuid-device",
  "name": "Promo Oktober",
  "text": "Halo, ini promo terbaru.",
  "recipients": ["081234567890", "081298765432"]
}
```

Multipart (teks dan/atau media/CSV):

| Field | Isi |
|---|---|
| `device_id` | UUID device. |
| `name` | Nama siaran (opsional). |
| `text` | Teks/caption. |
| `recipients` | JSON array atau daftar dipisah baris/koma/titik koma. |
| `csv` | File CSV, maksimum 2 MB, kolom pertama. |
| `file` | Lampiran media, maksimum 16 MB. |

### Endpoint Dashboard dan Usage

| Method | Endpoint | Akses | Keterangan |
|---|---|---|---|
| GET | `/dashboard/overview` | sesi | Ringkasan device dan pesan. |
| GET | `/dashboard/stats?period=today` | sesi | `today`, `7d`, atau `30d`; mengikuti timezone tenant. |
| GET | `/dashboard/activities?limit=20` | sesi | Aktivitas terbaru; maksimum 50. |
| GET | `/usage` | sesi | Counter harian masuk/keluar + `price_per_message_idr` (default 500) + estimasi biaya bulan berjalan (`outbound_month_count`, `cost_current_month_idr`, `month_start`). Kuota harian tidak berlaku (plan 03/04). |

### Endpoint Admin (Konsol Super Admin)

Khusus sesi `super_admin`; mutasi wajib CSRF dan `reason` 10–500 karakter yang dicatat di audit log (plan 05).

| Method | Endpoint | Akses | Keterangan |
|---|---|---|---|
| GET | `/admin/tenants` | super_admin | Daftar tenant (`q`, `status`, pagination halaman). |
| GET | `/admin/tenants/{id}` | super_admin | Detail tenant + pemakaian + limit efektif. |
| PATCH | `/admin/tenants/{id}` | super_admin | Suspend/aktifkan tenant dengan alasan. |
| GET | `/admin/devices` | super_admin | Device semua tenant (`q`, `status`, `tenant_id`). |
| GET | `/admin/webhooks` | super_admin | Kegagalan delivery webhook terbaru. |
| GET | `/admin/audit-logs` | super_admin | Audit lintas tenant. |
| GET/PATCH | `/admin/settings` | super_admin | Limit global + harga per pesan. |

### Endpoint API Key

Prefix: `/api/v1`. Semua memakai sesi dashboard; mutasi wajib CSRF dan Origin. Scope API key saat ini tetap `messages:send` dan `messages:read`.

| Method | Endpoint | Akses | Keterangan |
|---|---|---|---|
| GET | `/api-keys` | sesi | Daftar key (hanya prefix); filter `q`, `status`, pagination `page`, `per_page`. |
| POST | `/api-keys` | sesi + CSRF | Buat key; secret lengkap hanya dikembalikan sekali; `201`. |
| DELETE | `/api-keys/{id}` | sesi + CSRF | Revoke key; `204`. |

### Endpoint Webhook

Prefix: `/api/v1`. Ini adalah API pengelolaan endpoint webhook keluar; pengiriman dilakukan worker `cmd/dispatcher`, bukan HTTP API terpisah. Secret endpoint dienkripsi dengan `WEBHOOK_SECRET_KEY`.

| Method | Endpoint | Akses | Keterangan |
|---|---|---|---|
| GET | `/webhooks` | sesi | Daftar endpoint; filter `q`, `status`, pagination. |
| POST | `/webhooks` | sesi + CSRF | Buat endpoint + secret awal; `201`. |
| PUT | `/webhooks/{id}` | sesi + CSRF | Ganti URL/events/status endpoint; secret tidak berubah. |
| DELETE | `/webhooks/{id}` | sesi + CSRF | Hapus endpoint; `204`. |
| POST | `/webhooks/{id}/rotate-secret` | sesi + CSRF | Rotasi secret; secret baru dikembalikan sekali. |
| POST | `/webhooks/{id}/test` | sesi + CSRF | Buat event test `webhook.test`. |
| GET | `/webhooks/{id}/deliveries` | sesi | Riwayat delivery; filter `status`, `event_type`, pagination. |
| POST | `/webhooks/deliveries/{id}/redeliver` | sesi + CSRF | Buat delivery baru untuk event yang sama. |

URL wajib HTTPS di production, tanpa kredensial, dan tidak boleh mengarah ke host/IP privat (proteksi SSRF). Event endpoint: `device.connected`, `device.disconnected`, `device.logged_out`, `message.received`, `message.sent`, `message.delivered`, `message.read`, dan `message.failed` (lihat schema `WebhookEventType` di spec).

### Endpoint Audit Log

| Method | Endpoint | Akses | Keterangan |
|---|---|---|---|
| GET | `/audit-logs` | sesi + email terverifikasi | Filter `action`, `resource_type`, `actor_type`, `from`, `to`; cursor pagination dengan `AuditCursorMeta` (`next_cursor` saja). |

### Endpoint Realtime

| Method | Endpoint | Akses | Keterangan |
|---|---|---|---|
| GET | `/realtime/ws` | sesi + email terverifikasi | WebSocket event tenant (device, siaran, chat). |
| GET | `/devices/{id}/ws` | sesi + pemilik device | WebSocket QR/status pairing device. |

Detail event ada di [WebSocket](#websocket).

## Contoh Penggunaan

Contoh memakai `curl` di Bash. Di PowerShell, sesuaikan line continuation atau jalankan dalam satu baris. Ganti `<...>` dengan nilai sebenarnya.

### 1. Register, Verifikasi, dan Login

Register (perhatikan `Origin`):

```bash
curl -i -X POST http://localhost:8080/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -H 'Origin: http://localhost:5173' \
  -d '{
    "name": "Budi",
    "email": "budi@example.com",
    "password": "PasswordKuat123!"
  }'
```

Verifikasi OTP (simpan cookie dan ambil `csrf_token`):

```bash
curl -i -X POST http://localhost:8080/api/v1/auth/verify-email \
  -H 'Content-Type: application/json' \
  -H 'Origin: http://localhost:5173' \
  -c cookies.txt \
  -d '{
    "email": "budi@example.com",
    "code": "123456"
  }'
```

Login:

```bash
curl -i -X POST http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -H 'Origin: http://localhost:5173' \
  -c cookies.txt \
  -d '{
    "email": "budi@example.com",
    "password": "PasswordKuat123!"
  }'
```

Response login berisi `data.user`, `data.tenant`, dan `data.csrf_token`. Simpan token tersebut:

```bash
CSRF='<csrf_token-dari-response>'
```

Cek sesi:

```bash
curl -s http://localhost:8080/api/v1/auth/me \
  -b cookies.txt
```

### 2. Buat Device dan Pairing

Buat device:

```bash
curl -i -X POST http://localhost:8080/api/v1/devices \
  -H 'Content-Type: application/json' \
  -H 'Origin: http://localhost:5173' \
  -H "X-CSRF-Token: $CSRF" \
  -b cookies.txt \
  -d '{"name":"Nomor Utama"}'
```

Simpan `data.device.id`, lalu mulai koneksi:

```bash
curl -i -X POST http://localhost:8080/api/v1/devices/<device_id>/connect \
  -H 'Origin: http://localhost:5173' \
  -H "X-CSRF-Token: $CSRF" \
  -b cookies.txt
```

Buka WebSocket device dari dashboard:

```text
ws://localhost:5173/api/v1/devices/<device_id>/ws
```

QR akan dikirim sebagai event `qr`; setelah scan, event `status` menjadi `connected`.

### 3. Kirim Pesan Teks

```bash
curl -i -X POST http://localhost:8080/api/v1/messages \
  -H 'Content-Type: application/json' \
  -H 'Origin: http://localhost:5173' \
  -H "X-CSRF-Token: $CSRF" \
  -H 'Idempotency-Key: order-123-send-1' \
  -b cookies.txt \
  -d '{
    "device_id": "<device_id>",
    "to": "081234567890",
    "text": "Halo, pesanan Anda sudah diproses.",
    "client_reference": "order-123"
  }'
```

Response `202`:

```json
{
  "success": true,
  "data": {
    "message": {
      "id": "uuid-pesan",
      "device_id": "uuid-device",
      "conversation_id": "uuid-percakapan",
      "direction": "outbound",
      "type": "text",
      "content": { "text": "Halo, pesanan Anda sudah diproses." },
      "status": "queued",
      "client_reference": "order-123",
      "created_at": "2026-01-01T00:00:00Z"
    }
  },
  "meta": null
}
```

### 4. Kirim Media

```bash
curl -i -X POST http://localhost:8080/api/v1/messages \
  -H 'Origin: http://localhost:5173' \
  -H "X-CSRF-Token: $CSRF" \
  -b cookies.txt \
  -F 'device_id=<device_id>' \
  -F 'to=081234567890' \
  -F 'text=Invoice terlampir' \
  -F 'file=@./invoice.pdf'
```

Tipe media ditentukan dari MIME file. Batas file 16 MB.

### 5. Riwayat, Detail, Resend, dan Balasan

Riwayat:

```bash
curl -s -b cookies.txt \
  'http://localhost:8080/api/v1/messages?device_id=<device_id>&direction=outbound&status=failed&limit=50'
```

Detail:

```bash
curl -s -b cookies.txt \
  'http://localhost:8080/api/v1/messages/<message_id>'
```

Resend pesan gagal:

```bash
curl -i -X POST http://localhost:8080/api/v1/messages/<message_id>/resend \
  -H 'Origin: http://localhost:5173' \
  -H "X-CSRF-Token: $CSRF" \
  -b cookies.txt
```

Balas percakapan:

```bash
curl -i -X POST http://localhost:8080/api/v1/conversations/<conversation_id>/messages \
  -H 'Content-Type: application/json' \
  -H 'Origin: http://localhost:5173' \
  -H "X-CSRF-Token: $CSRF" \
  -b cookies.txt \
  -d '{"text":"Baik, terima kasih."}'
```

Balas dengan lampiran memakai multipart field `text` dan `file`.

### 6. Siaran

Siaran teks:

```bash
curl -i -X POST http://localhost:8080/api/v1/broadcasts \
  -H 'Content-Type: application/json' \
  -H 'Origin: http://localhost:5173' \
  -H "X-CSRF-Token: $CSRF" \
  -b cookies.txt \
  -d '{
    "device_id": "<device_id>",
    "name": "Promo Oktober",
    "text": "Halo, ini promo terbaru.",
    "recipients": ["081234567890", "081298765432"]
  }'
```

Siaran dengan CSV dan lampiran:

```bash
curl -i -X POST http://localhost:8080/api/v1/broadcasts \
  -H 'Origin: http://localhost:5173' \
  -H "X-CSRF-Token: $CSRF" \
  -b cookies.txt \
  -F 'device_id=<device_id>' \
  -F 'name=Promo dengan katalog' \
  -F 'text=Katalog terbaru ada di lampiran.' \
  -F 'csv=@./recipients.csv' \
  -F 'file=@./katalog.pdf'
```

CSV mengambil kolom pertama; header `phone`, `to`, `nomor`, atau `number` di baris pertama diabaikan. Maksimum 500 penerima setelah deduplikasi.

### 7. Dashboard

```bash
curl -s -b cookies.txt \
  'http://localhost:8080/api/v1/dashboard/overview'

curl -s -b cookies.txt \
  'http://localhost:8080/api/v1/dashboard/stats?period=7d'

curl -s -b cookies.txt \
  'http://localhost:8080/api/v1/usage'
```

## Media

- Ukuran file maksimum **16 MB**.
- Root penyimpanan: `MEDIA_DIR`; default relatif `data/media`, Compose `/app/data/media`.
- File disimpan di subdirektori `<tenant_id>`.
- Path di `messages.content` disimpan relatif (`<tenant_id>/<file>`); job payload engine memakai path absolut yang di-resolve dari `MEDIA_DIR`.
- API menulis file dan engine membacanya. `MEDIA_DIR` **harus sama** untuk api/worker/engine, atau gunakan volume bersama.
- Nama file disanitasi dan diberi prefix timestamp untuk menghindari tabrakan.
- Akses file memakai `GET /messages/{id}/media` dengan sesi dan pengecekan tenant.
- Path traversal dan symlink keluar dari direktori tenant ditolak.
- Respons memakai `X-Content-Type-Options: nosniff` dan `Cache-Control: private, max-age=300`.
- Tipe aman ditampilkan `inline`: JPEG, PNG, WebP, GIF, MP3, OGG, MP4 audio, WAV, AMR, MP4 video, WebM, PDF. Selain itu dikirim sebagai `attachment`.
- SVG/HTML tidak di-inline.
- Media masuk dari WhatsApp **belum diunduh**; yang tersimpan hanya tipe/caption/note.
- Pembersihan media otomatis berjalan lewat job retensi di `worker` (`internal/retention`): file media pesan yang melewati `RETENTION_MESSAGES_DAYS` (default 30 hari) dihapus. Aktifkan `RETENTION_DRY_RUN=true` untuk menghitung kandidat tanpa menghapus.

Di Docker Compose, media berada di volume `media_data`. Backup volume ini bersama database jika riwayat media penting.

## WebSocket

### Autentikasi dan Origin

- WebSocket memakai cookie sesi saat handshake.
- Header `Origin` harus cocok dengan origin yang diizinkan.
- Device WS juga memvalidasi device milik tenant.
- Tenant WS memerlukan email terverifikasi.
- Heartbeat ping dikirim setiap 25 detik.
- Klien harus reconnect dengan backoff bila koneksi terputus.
- Event `command` internal tidak diteruskan ke klien tenant.

### Device WebSocket

Endpoint: `GET /api/v1/devices/{id}/ws`

Event:

```json
{ "type": "qr", "payload": "<string-qr>", "expires_at": "..." }
{ "type": "status", "status": "qr_pending", "occurred_at": "..." }
{ "type": "status", "status": "connected", "occurred_at": "..." }
{ "type": "status", "status": "suspended", "occurred_at": "..." }
{ "type": "error", "code": "PAIRING_TIMEOUT", "message": "..." }
{ "type": "error", "code": "DEVICE_SUSPENDED", "message": "..." }
```

QR tidak disimpan permanen dan tidak ditulis ke log.

### Tenant WebSocket

Endpoint: `GET /api/v1/realtime/ws`

Event:

| Tipe | Field penting |
|---|---|
| `device.status` | `device_id`, `status`, `occurred_at` |
| `device.error` | `device_id`, `code`, `message` |
| `broadcast.updated` | `broadcast_id`, `device_id`, `status`, `total`, `queued`, `sent`, `failed`, `skipped` |
| `message.created` | `message_id`, `conversation_id`, `device_id`, `direction`, `msg_type`, `status`, `content`, `created_at`, `to` |
| `message.status` | `message_id`, `conversation_id`, `device_id`, `status`, `failure_code`, `failure_reason` |
| `conversation.updated` | `conversation_id`, `device_id`, `unread_count`, `preview`, `last_message_at` |

Contoh:

```json
{
  "type": "message.created",
  "message_id": "uuid",
  "conversation_id": "uuid",
  "device_id": "uuid",
  "direction": "inbound",
  "msg_type": "text",
  "status": "received",
  "content": { "text": "Halo" },
  "created_at": "2026-01-01T00:00:00Z"
}
```

`message.created` membawa `content` pesan agar dashboard bisa memperbarui thread tanpa polling. File media tetap hanya dapat diambil lewat endpoint media terautentikasi.

## Error dan Status

### HTTP Status

| Status | Arti |
|---|---|
| `200 OK` | Berhasil. |
| `201 Created` | Resource dibuat (register, create device). |
| `202 Accepted` | Diterima untuk diproses asynchronous (send, resend, connect, siaran). |
| `204 No Content` | Berhasil tanpa body (logout, delete, mark read). |
| `400 Bad Request` | Body/format request tidak valid. |
| `401 Unauthorized` | Sesi tidak ada/kedaluwarsa atau kredensial salah. |
| `403 Forbidden` | Origin/CSRF tidak valid, email belum terverifikasi, atau akun/device tersuspensi. |
| `404 Not Found` | Resource tidak ada atau bukan milik tenant. |
| `409 Conflict` | Device belum terhubung atau idempotency masih diproses. |
| `422 Unprocessable Entity` | Validasi bisnis gagal atau state tidak valid. |
| `429 Too Many Requests` | Rate limit atau antrean penuh. |
| `500 Internal Server Error` | Kesalahan server. |
| `503 Service Unavailable` | Email, media storage, realtime, atau database belum siap. |

### Katalog Error HTTP

| Kode | Status | Kapan |
|---|---|---|
| `INVALID_BODY` | 400 | JSON tidak valid, field tidak dikenal, atau body terlalu besar. |
| `UNAUTHORIZED` | 401 | Sesi tidak valid/kedaluwarsa. |
| `INVALID_CREDENTIALS` | 401 | Email/password salah. |
| `FORBIDDEN` | 403 | Origin atau CSRF tidak valid. |
| `EMAIL_NOT_VERIFIED` | 403 | Email belum diverifikasi. |
| `ACCOUNT_SUSPENDED` | 403 | Akun/tenant tidak aktif. |
| `NOT_FOUND` | 404 | Resource tidak ditemukan. |
| `DEVICE_NOT_CONNECTED` | 409 | Device belum `connected`. |
| `IDEMPOTENCY_IN_PROGRESS` | 409 | Request dengan key sama masih diproses. |
| `VALIDATION_ERROR` | 422 | Validasi field gagal; lihat `details`. |
| `EMAIL_ALREADY_USED` | 422 | Email sudah terdaftar. |
| `INVALID_OTP` | 422 | OTP salah, kedaluwarsa, atau sudah dipakai. |
| `DEVICE_ALREADY_CONNECTED` | 422 | Device sudah terhubung. |
| `DEVICE_INVALID_STATE` | 422 | Aksi device tidak sesuai status. |
| `IDEMPOTENCY_KEY_REUSED` | 422 | Key sama dipakai untuk payload berbeda. |
| `MESSAGE_TOO_LONG` | 422 | Teks melebihi 4096 karakter. |
| `MEDIA_TOO_LARGE` | 422 | File melebihi 16 MB. |
| `TOO_MANY_RECIPIENTS` | 422 | Siaran melebihi 500 penerima. |
| `NO_RECIPIENTS` | 422 | Siaran tanpa penerima valid. |
| `INVALID_STATE` | 422 | Siaran/pesan tidak bisa diproses pada status saat ini. |
| `RATE_LIMITED` | 429 | Rate limit autentikasi. |
| `OTP_TOO_MANY_ATTEMPTS` | 429 | Percobaan OTP per token habis. |
| `QUEUE_LIMIT_EXCEEDED` | 429 | Antrean tenant mencapai 1000 job. |
| `INTERNAL_ERROR` | 500 | Kesalahan server. |
| `EMAIL_UNAVAILABLE` | 503 | SMTP gagal/tidak dikonfigurasi; pesan generik. |
| `MEDIA_STORAGE_UNAVAILABLE` | 503 | Penyimpanan media bermasalah. |
| `SERVICE_UNAVAILABLE` | 503 | Realtime/komponen belum siap. |
| `NOT_READY` | 503 | Readiness database gagal. |

Kode error WebSocket antara lain `PAIRING_TIMEOUT`, `PHONE_ALREADY_LINKED`, dan `DEVICE_SUSPENDED`. Kode tersebut dikirim sebagai event `error`, bukan response HTTP.

## Testing

### Backend

```bash
cd backend
go vet ./...
go test ./... -count=1
```

Integration test memakai database dari `TEST_DATABASE_URL`, lalu `DATABASE_URL`. Jika keduanya tidak diekspor, helper test membaca `.env` di root repo otomatis, sehingga secara default memakai database yang sama dengan aplikasi. Test membuat tenant dan data sendiri lalu membersihkannya.

```bash
cd backend
go test ./tests/... -count=1 -v
```

Untuk memakai database lain secara eksplisit:

```bash
TEST_DATABASE_URL='postgres://user:pass@host:5432/db_test?sslmode=require' go test ./tests/... -count=1 -v
```

PowerShell:

```powershell
cd backend
$env:TEST_DATABASE_URL = 'postgres://user:pass@host:5432/db_test?sslmode=require'
go test ./tests/... -count=1 -v
```

Tanpa `TEST_DATABASE_URL`/`DATABASE_URL` dan tanpa `.env`, test di `backend/tests/` di-skip.

Test yang tersedia (daftar lengkap di [`backend/tests/README.md`](./backend/tests/README.md)):

- `TestAuthFlowIntegration` (service) dan `TestAuthHTTPIntegration` (HTTP penuh: cookie, lockout, OTP attempts/kedaluwarsa, sesi, reset password).
- `TestDeviceHTTPIntegration` — CRUD device, isolasi tenant, CSRF/Origin, connect, soft delete, audit.
- `TestDeviceWSIsolation` — penolakan origin asing dan akses WS lintas tenant.
- `TestMessagingMediaHTTPIntegration` — media multipart, path relatif/absolut, isolasi tenant, path traversal, file hilang, filter riwayat, detail, resend, balasan dengan lampiran.
- `TestMessagingSendIdempotencyIntegration` — `Idempotency-Key`, batas antrean, device tidak terhubung.
- `TestBroadcastRecipientFiltersIntegration`, `TestBroadcastScheduleIntegration`, `TestSendPacingIntegration` — siaran terjadwal, filter penerima, pacing.
- `TestAPIKeyHTTPIntegration`, `TestWebhookHTTPIntegration`, `TestAdminConsoleIntegration` — API key, webhook, konsol admin.
- `TestTenantAndSessionIntegration`, `TestDashboardUsageIntegration`, `TestMarkReadPublishesConversationUpdatedIntegration`, `TestMetaIntegration`.
- `TestOpenAPICoversActualRoutes` — memastikan spec OpenAPI memuat seluruh route aktual, tanpa route fiktif dan tanpa `/internal/metrics`.

Unit test white-box tetap berada di samping kode package (`internal/<paket>/*_test.go`) karena mengakses fungsi internal; aturan lokasi dan kualitas test ada di [`docs/AGENT.md`](./docs/AGENT.md) §6. Beberapa unit test bersifat DB-gated (dispatcher webhook, worker/queue, retensi, lease engine, Google SSO) dan memakai `TEST_DATABASE_URL` dari environment.

### Frontend

```bash
cd frontend
npm test        # vitest: unit test lib/ (scheduleTime, format) dan services/http
npm run build   # tsc --noEmit + vite build
```

Unit test frontend berada di samping sumbernya (`src/**/*.test.ts`), sejajar dengan aturan backend di atas.

### Update Dependency Go (vendor)

`backend/vendor/` ter-commit dan dipakai build Docker (`COPY vendor` + `go build -mod=vendor`) serta otomatis oleh `go build`/`go test` lokal bila `go.mod` sinkron dengan `vendor/modules.txt`. Setiap perubahan `backend/go.mod`/`go.sum` **wajib** menjalankan regenerasi vendor lalu meng-commit hasilnya:

```bash
# dari root repo; butuh Docker (image golang:1.26-alpine)
bash scripts/vendor-go.sh
git add backend/go.mod backend/go.sum backend/vendor
```

Script menjalankan `go mod download && go mod vendor` di dalam container `golang:1.26-alpine` (dengan retry). Jangan commit perubahan `go.mod` tanpa perubahan `backend/vendor/` yang menyertainya — build Docker akan gagal atau memakai dependency lama.

### Pemeriksaan Sebelum Commit

```bash
cd backend
go vet ./...
go test ./... -count=1

cd ../frontend
npm test
npm run build

cd ..
npx --yes @redocly/cli lint backend/docs/openapi/openapi.yaml
```

CI ([`.github/workflows/ci.yml`](./.github/workflows/ci.yml)) menjalankan pemeriksaan yang sama pada setiap push/pull request: backend (`go vet`, migrasi + `go test ./...` terhadap Postgres ephemeral dengan `TEST_DATABASE_URL` terisi sehingga integration test tidak di-skip, race detector subset, ringkasan coverage), frontend (`npm ci`, `npm test`, `npm run build`), dan lint OpenAPI.

## Troubleshooting

### Build Docker gagal karena vendor tidak sinkron

- Penyebab umum: `backend/go.mod`/`go.sum` diubah tanpa regenerasi `backend/vendor/`.
- Perbaiki dengan menjalankan `bash scripts/vendor-go.sh` dari root repo (butuh Docker), lalu commit `backend/vendor/`.
- Build Docker memakai `COPY vendor` + `go build -mod=vendor`, jadi vendor yang ketinggalan membuat build gagal konsisten (`go: inconsistent vendoring` / modul tidak ditemukan di vendor).

### `DATABASE_URL wajib diisi`

Binary Go tidak membaca `.env`. Ekspor variabel ke proses, gunakan PowerShell loader di [Quick Start](#quick-start), atau jalankan lewat Docker Compose yang membaca `.env`.

### Migrasi gagal atau menggantung

- Pastikan database dapat dijangkau dan `DATABASE_URL` benar.
- Cek `go run ./cmd/migrate status`.
- Advisory lock mencegah migrasi paralel; tunggu proses lain selesai.
- Jangan menjalankan migrasi terhadap database produksi tanpa backup.
- Image backend memuat binary `/app/migrate`, tetapi Compose tidak menyediakan service migrasi; jalankan migrasi dari host (`go run ./cmd/migrate up` dari `backend/`) sebelum stack naik.

### `403 FORBIDDEN` saat register/login/curl

- Request non-GET wajib mengirim `Origin`.
- Nilai `Origin` harus sama persis dengan salah satu origin di `CORS_ORIGINS` atau `APP_BASE_URL`.
- Untuk curl, tambahkan `-H 'Origin: http://localhost:5173'` (atau origin yang dikonfigurasi).
- Untuk mutasi terautentikasi, `X-CSRF-Token` harus sama dengan cookie `notify_csrf`.

### Login berhasil tetapi cookie tidak dikirim

- Jika memakai HTTP lokal dengan `APP_ENV=production`, cookie default `Secure` sehingga browser tidak mengirimnya. Set `COOKIE_SECURE=false` untuk pengujian HTTP lokal.
- Pastikan origin browser sama dengan origin cookie (gunakan proxy Vite/Nginx, bukan mencampur `localhost` dan `127.0.0.1`).
- `COOKIE_DOMAIN` yang salah dapat membuat cookie tidak berlaku.
- Cek tab Network: response login harus punya `Set-Cookie` untuk `notify_at`, `notify_rt`, dan `notify_csrf`.

### OTP tidak terkirim / `503 EMAIL_UNAVAILABLE`

- Isi `SMTP_HOST`, `SMTP_FROM`, kredensial, dan TLS yang benar.
- Gmail memakai App Password, bukan password akun biasa.
- Port 587 biasanya `SMTP_TLS=starttls`; port 465 biasanya `SMTP_TLS=tls`.
- Tanpa SMTP, endpoint OTP akan gagal. OTP di database berupa hash sehingga tidak bisa dibaca manual.
- Untuk pengembangan, gunakan Google SSO bila tersedia.

### Google SSO gagal

- Pastikan `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, dan `GOOGLE_REDIRECT_URL` terisi.
- Redirect URI di Google Cloud Console harus sama persis, termasuk scheme, host, port, dan path.
- Vite dev: `http://localhost:5173/api/v1/auth/google/callback`.
- Compose: `http://localhost:3000/api/v1/auth/google/callback`.
- `APP_BASE_URL` harus mengarah ke origin dashboard yang benar.
- Kode error di halaman login: `sso_not_configured`, `sso_failed`, `sso_denied`, `sso_email`, `account_suspended`.

### Device tertahan di `pending`/`connecting`

- Pastikan `engine` berjalan dan dapat terhubung ke WhatsApp.
- Buka WebSocket device; QR harus muncul.
- Pairing timeout default 5 menit; jika habis, status kembali `pending` dan event `PAIRING_TIMEOUT` dikirim.
- Cek log engine untuk error koneksi, lease, atau sesi.
- Pastikan device belum diklaim instance engine lain dan `ENGINE_LEASE_TTL` wajar.

### `409 DEVICE_NOT_CONNECTED`

- Device harus berstatus `connected` saat pesan di-enqueue.
- Jalankan connect/pairing dan tunggu event `connected`.
- Jika device terputus, lakukan reconnect.
- Pastikan worker dan engine berjalan.
- Device `suspended` harus diaktifkan lewat `activate`.

### Pesan tetap `queued`

- Worker tidak berjalan, atau tidak bisa mengklaim job.
- Engine tidak berjalan sehingga job menunggu device.
- Device tidak `connected`.
- Antrean penuh atau job gagal; cek `GET /messages/{id}` dan log worker.
- Worker menunggu hasil engine hingga 60 detik; setelah itu pesan bisa menjadi `OUTCOME_UNKNOWN`.

### Media 404 atau 503

- Pastikan `MEDIA_DIR` sama untuk api/worker/engine.
- Pastikan direktori ada, dapat ditulis API, dan dapat dibaca engine.
- Di Compose, pastikan volume `media_data` terpasang; jangan menghapus volume saat data masih dibutuhkan.
- Path di message harus berada di subdirektori tenant.
- File yang hilang menghasilkan `404`; storage bermasalah menghasilkan `503 MEDIA_STORAGE_UNAVAILABLE`.

### Siaran gagal dibuat

- Minimal satu penerima valid.
- Maksimum 500 penerima setelah deduplikasi.
- CSV maksimum 2 MB dan memakai kolom pertama.
- Nomor tidak valid menjadi `skipped`, bukan selalu menggagalkan seluruh siaran.
- Untuk media/CSV gunakan multipart, bukan JSON.
- Periksa `QUEUE_LIMIT_EXCEEDED` bila antrean tenant penuh.

### Port bentrok

- API default `:8080`; Vite `5173`; web Compose `3000`.
- Ubah `HTTP_ADDR` untuk API langsung.
- Ubah `API_PORT`/`WEB_PORT` untuk Compose, lalu sesuaikan `APP_BASE_URL` dan `CORS_ORIGINS`.
- Contoh: `API_PORT=18080 WEB_PORT=13000 docker compose up -d --build`.

### Database dari Docker/WSL

- Docker Desktop di Windows dapat memakai `host.docker.internal` untuk database di host.
- Docker native di WSL harus memakai hostname/IP yang dapat dijangkau container.
- Untuk Neon atau database terkelola, gunakan DSN dengan `sslmode=require`.
- Jangan mengandalkan `localhost` di dalam container untuk menjangkau host.

### WebSocket tidak terhubung

- Gunakan cookie sesi yang valid dan origin yang diizinkan.
- Di balik Nginx, pastikan header `Upgrade` dan `Connection` diteruskan; konfigurasi repo sudah menanganinya.
- Vite dev sudah mengaktifkan `ws: true` untuk proxy.
- Untuk device WS, pastikan device milik tenant.
- Untuk tenant WS, pastikan email sudah diverifikasi.
- Reconnect dengan backoff setelah jaringan putus.

## Keamanan

- Jangan commit `.env`, password, App Password, token, atau `OTP_PEPPER`.
- Password disimpan dengan Argon2id.
- Access/refresh token disimpan sebagai hash di database.
- OTP disimpan sebagai HMAC dengan `OTP_PEPPER`; jangan mencetak OTP ke log.
- Refresh token berotasi; reuse terdeteksi dan sesi dicabut.
- Cookie HttpOnly, SameSite=Lax, dan Secure di production.
- CSRF double-submit dan validasi Origin melindungi mutasi dari cross-site request.
- Rate limit tersedia untuk endpoint auth, tetapi masih in-memory per proses.
- Semua query bisnis dibatasi tenant; akses lintas tenant menghasilkan `404`.
- Media diverifikasi berada di direktori tenant; symlink/path traversal ditolak.
- SVG/HTML tidak di-inline untuk mengurangi risiko XSS.
- Pesan error 5xx memakai pesan generik; detail internal masuk log.
- `TRUSTED_PROXIES` harus dibatasi; jika tidak, penyerang dapat memalsukan IP untuk rate limit/audit.
- Gunakan HTTPS di production dan jangan mengekspos API langsung ke internet tanpa proxy.
- Batasi akses database, gunakan user database dengan hak minimum, dan backup terenkripsi.
- Engine WhatsApp menggunakan protokol tidak resmi; risiko banned dan kewajiban kepatuhan ada pada operator.
- Job retensi sudah berjalan di `worker` (env `RETENTION_*`); enkripsi media at-rest dan penghapusan/ekspor akun (plan 20) belum diimplementasikan. Jangan menyimpan data sensitif yang tidak boleh lama tersimpan.

## Batasan dan Roadmap

### Batasan Saat Ini

- Belum ada siaran terjadwal.
- Konsol Admin (`/admin`, khusus `super_admin` dari `SUPER_ADMIN_EMAILS`) tersedia untuk tenant/device/antrean/webhook/audit/pengaturan; admin tidak dapat membaca isi pesan tenant.
- Belum ada multi-user tenant/role.
- Belum ada unduhan media masuk (file masuk baru dicatat sebagai metadata/placeholder).
- Belum ada dashboard operasional; metrik Prometheus tersedia di `/internal/metrics` (OpenTelemetry belum ada).
- Belum ada CI dan test frontend.
- Rate limit belum terdistribusi dan hilang saat restart.
- Harga per pesan outbound adalah `price_per_message_idr` (default Rp500) dari `system_settings` (plan 03); kuota harian dibatalkan. Kartu Total Pengeluaran (plan 04) menampilkan estimasi pesan outbound berhasil bulan ini × `price_per_message_idr` dari `GET /usage`, bukan tagihan final.
- Belum ada HA; deployment MVP mengasumsikan satu VPS.
- Belum ada file LICENSE di repo ini; tentukan lisensi sebelum distribusi.

### Roadmap Backlog

Sumber: [`docs/plan/README.md`](./docs/plan/README.md) (antrian aktif; plan 07 Swagger **sudah selesai/diimplementasikan** — lihat `docs/feat/20-API-DOCS.md` — dan file plan-nya dipertahankan sebagai acuan historis).

| No | Plan | Fokus |
|---|---|---|
| 02 | Message reports | Laporan sent/delivered/read/failed + ekspor CSV |
| 03 | Usage limits | Limit paket, rate limit terdistribusi, konfigurasi harga Rp500/pesan |
| 04 | Dashboard cost card | Total Pengeluaran = pesan outbound × Rp500 |
| 05 | Admin console | Super admin: tenant, device, antrean, limit, harga, audit |
| 06 | Audit code | Audit keamanan, performa, standardisasi |
| 07 | Swagger | **Selesai** — OpenAPI 3.1 + Swagger UI sudah tersedia (`/swagger/`, `SWAGGER_ENABLED`) |
| 08 | Broadcast scheduler | Siaran terjadwal |
| 09 | Anti-ban pacing | Pacing per device + jitter, `run_at`, circuit breaker, cache WA-check & upload media |
| 10 | Known-recipient gate | Siaran & `POST /messages` hanya ke kontak yang pernah chat; compose manual dikecualikan |
| 11 | Opt-out | Keyword STOP/BERHENTI → `do_not_contact` |
| 12 | Contact management | Kontak: CRUD, CSV import/export, groups/tags/custom fields |
| 13 | Campaign drip | Campaign builder, drip, follow-up, segmentasi |
| 14 | Automation chatbot | Autoreply keyword, jadwal aktif, offline reply |
| 15 | Multi-user tenant | Anggota tenant, undangan, role |
| 16 | Multi-CS | Assignment, transfer, departemen, internal notes, performa CS |
| 17 | Chat widget | Widget website (fase 1: click-to-chat + analytics) |
| 18 | In-app notifications | Notifikasi in-app + badge realtime |
| 19 | App shell enhancements | Global search, sidebar collapsed, dark mode, **tautan Dokumentasi API di sidebar (belum dikerjakan** — Swagger UI-nya sudah ada di `/swagger/`, tetapi item menunya belum ditambahkan ke `Sidebar.tsx`) |
| 20 | Account privacy | Ekspor dan hapus akun |
| 21 | Billing & subscription | Metering → paket & pembayaran (fase 2 menunggu keputusan bisnis) |

Detail prioritas dan ketergantungan ada di [`docs/plan/README.md`](./docs/plan/README.md); peta modul kompetitor ada di [`docs/plan/22-feature-map.md`](./docs/plan/22-feature-map.md).

## Dokumentasi

- [PRD](./docs/PRD.md) — tujuan produk, persona, fitur, flow.
- [TRD](./docs/TRD.md) — arsitektur, kontrak API, logic teknis, NFR.
- [ERD](./docs/ERD.md) — tabel, relasi, indeks.
- [DESIGN](./docs/DESIGN.md) — design system Notify.
- [AGENT](./docs/AGENT.md) — perintah operasional dan alur kerja.
- [CLAUDE](./docs/CLAUDE.md) — aturan coding dan batasan perubahan.
- [Catatan fitur](./docs/feat/) — status implementasi per modul (termasuk `20-API-DOCS.md` untuk OpenAPI/Swagger UI yang sudah tersedia).
- [Plan](./docs/plan/) — backlog yang belum dikerjakan.
- [Integration tests](./backend/tests/README.md) — tujuan folder dan daftar test.

Dokumen PRD/TRD memuat visi dan rencana yang belum tentu sudah diimplementasikan. README dan `docs/feat/` adalah acuan yang lebih dekat ke kondisi kode saat ini; plan adalah backlog.

## Kontribusi

- Baca [`docs/CLAUDE.md`](./docs/CLAUDE.md) dan [`docs/AGENT.md`](./docs/AGENT.md) sebelum mengubah kode.
- Jaga isolasi tenant di setiap query dan endpoint baru.
- Jangan mengubah skema database tanpa persetujuan eksplisit; tambahkan migrasi baru, jangan edit migrasi yang sudah diterapkan.
- Tambahkan unit test di package terkait dan integration test di `backend/tests/` untuk alur lintas package.
- Perbarui README/docs saat perilaku, endpoint, atau konfigurasi berubah.
- Jangan commit `.env` atau kredensial.
- Bila `backend/go.mod` berubah, jalankan `scripts/vendor-go.sh` dan commit `backend/vendor/` pada commit yang sama.
- Sebelum commit jalankan `go vet ./...`, `go test ./... -count=1`, dan `npm run build`.
