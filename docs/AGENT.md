# AGENT.md — Panduan Operasional Agent

Panduan kerja untuk AI agent/engineer yang mengeksekusi task di repositori ini.

## 1. Dokumen Wajib Dibaca

| Urutan | Dokumen | Tujuan |
|---|---|---|
| 1 | [CLAUDE](./CLAUDE.md) | Aturan coding yang mengikat |
| 2 | [PRD](./PRD.md) | Kenapa fitur ini ada dan flow-nya |
| 3 | [TRD](./TRD.md) | Bagaimana dibangun: arsitektur, API, logic |
| 4 | [ERD](./ERD.md) | Struktur data dan relasi |
| 5 | [DESIGN](./DESIGN.md) | Acuan tunggal desain UI/UX: layout, komponen bersama, modal, label, dan copy |
| 6 | [feat](./feat/) | Status dan catatan implementasi per fitur |

Jika dokumen bertentangan, urutan prioritas: `CLAUDE` → `TRD` → `PRD` → `ERD`. Laporkan konflik, jangan memilih sendiri. Khusus hal tampilan (layout, komponen, modal, ikon, label, pesan UI), acuan satu-satunya adalah `DESIGN.md` — kode yang sudah ada bukan acuan desain dan tidak boleh disalin polanya bila bertentangan dengan `DESIGN.md`; perbaiki kode mengikuti `DESIGN.md`, atau revisi `DESIGN.md` lebih dulu dalam perubahan yang sama bila pola barunya memang disengaja.

## 2. Struktur Repositori

```
notif-wa/
├── backend/
│   ├── cmd/
│   │   ├── api/             # HTTP API
│   │   ├── migrate/         # runner migrasi SQL
│   │   ├── worker/          # queue worker + retention job (aktif, internal/retention)
│   │   ├── engine/          # WhatsApp engine (whatsmeow; emit event device.*)
│   │   └── dispatcher/      # webhook delivery (aktif)
│   ├── vendor/              # dependensi Go ter-vendor (ter-commit, lihat §4)
│   ├── internal/
│   │   ├── apikey/ audit/ auditapi/ auth/ broadcast/ dashboard/ device/
│   │   ├── media/ messaging/ queue/ retention/ tenant/ webhook/ whatsapp/
│   │   └── platform/        # app, auditmeta, config, db, httpapi, httpdocs, logger, metrics, realtime
│   ├── docs/openapi/         # OpenAPI 3.1 yang di-embed (components/, paths/)
│   └── migrations/          # SQL di-embed lewat migrations/embed.go
├── frontend/
│   └── src/                 # pages, components, hooks, services, types
├── docs/
│   ├── PRD.md  TRD.md  ERD.md  DESIGN.md  CLAUDE.md  AGENT.md
│   └── feat/                # catatan + spesifikasi per fitur
├── docker-compose.yml
└── README.md
```

Modul yang sudah diimplementasikan: `admin`, `apikey`, `audit`, `auditapi`, `auth`, `broadcast`, `dashboard`, `device`, `media`, `messaging`, `platform`, `queue`, `retention`, `tenant`, `webhook`, dan `whatsapp` (engine/session). Hanya `whatsapp` yang boleh mengimpor `whatsmeow`.

## 3. Prasyarat

- Go sesuai `backend/go.mod` (1.26)
- Node.js 22 LTS (minimal 20.19) + npm
- PostgreSQL 15+ eksternal (lokal, Neon, atau server lain)
- Docker + Docker Compose (opsional)
- `golangci-lint` (opsional)

Database tidak dijalankan oleh Compose. Compose hanya menjalankan aplikasi dan menghubungkannya ke database eksternal.

## 4. Perintah Standar

`cmd/migrate` dan `cmd/api` membaca environment, bukan file `.env`. Muat `.env` ke shell lebih dulu atau set variabel yang diperlukan.

```bash
# backend
cd backend
go run ./cmd/api             # API server
go run ./cmd/worker          # queue worker + retention
go run ./cmd/engine          # WhatsApp engine
go run ./cmd/dispatcher      # webhook delivery
go test ./...
go vet ./...

# migrasi (DATABASE_URL harus tersedia di environment)
go run ./cmd/migrate up
go run ./cmd/migrate status

# frontend
cd frontend
npm install
npm run dev
npm run build
```

Dependensi Go di-vendor: `backend/vendor/` ter-commit dan `backend/Dockerfile` build dengan `-mod=vendor`. Setelah `backend/go.mod` berubah (tambah/ubah/hapus dependency), dari root repo jalankan `scripts/vendor-go.sh` (Docker `golang:1.26-alpine`: `go mod download && go mod vendor`) lalu commit hasil `backend/vendor/`. Jangan build dengan asumsi network tersedia di Docker.

Contoh memuat `.env` di PowerShell:

```powershell
Get-Content ..\.env |
  Where-Object { $_ -match '^[A-Za-z_][A-Za-z0-9_]*=' } |
  ForEach-Object {
    $name, $value = $_ -split '=', 2
    [Environment]::SetEnvironmentVariable($name, $value.Trim().Trim("'").Trim('"'), 'Process')
  }
```

Docker Compose (dari root, `DATABASE_URL` dan `OTP_PEPPER` wajib ada di `.env`):

```bash
docker compose up -d --build
API_PORT=18080 WEB_PORT=13000 docker compose up -d --build
docker compose down
```

## 5. Environment

| Variable | Default | Keterangan |
|---|---|---|
| `APP_ENV` | `development` | `production` mengaktifkan cookie Secure secara default |
| `API_PORT` | — | Port host untuk service `api` di Compose (bukan dibaca binary Go langsung) |
| `WEB_PORT` | — | Port host untuk service `web` di Compose |
| `HTTP_ADDR` | `:8080` | Alamat listen API |
| `APP_BASE_URL` | `http://localhost:5173` | Base URL dashboard; ikut diizinkan CORS; basis URL logo email (`/logo.png`) |
| `DATABASE_URL` | — | Wajib, DSN PostgreSQL |
| `CORS_ORIGINS` | `http://localhost:5173,http://localhost:3000` | Origin dipisah koma |
| `TRUSTED_PROXIES` | kosong | CIDR/IP yang boleh set `X-Forwarded-For`; kosong = abaikan header (anti-spoof) |
| `WA_STORE_DSN` | ikut `DATABASE_URL` | DSN Postgres store `whatsmeow` (skema `wa_store`); kosong = `DATABASE_URL` |
| `MEDIA_DIR` | `data/media` (Compose `/app/data/media`) | Direktori media keluar/masuk; **harus sama** untuk api, worker, engine |
| `ENGINE_INSTANCE_ID` | hostname-pid | Identitas instance engine untuk lease device |
| `ENGINE_LEASE_TTL` | `60s` | Umur lease sebelum bisa diklaim ulang |
| `ENGINE_POLL_INTERVAL` | `1s` | Interval engine mempoll command kirim dari `device_bus_events` (100ms–30s); loop maintenance/lease/pairing tetap 5s |
| `ENGINE_SMOKE_DEVICE_IDS` | kosong | UUID device untuk smoke claim (tanpa `connect` API); ditolak jika `APP_ENV=production` |
| `PAIRING_TIMEOUT` | `5m` | Batas total sesi pairing QR sebelum kembali `pending` |
| `SEND_PACE_MIN_MS` | `4000` | Jeda minimum antar-kirim per device di worker (anti-ban, plan 09) |
| `SEND_PACE_JITTER_MS` | `4000` | Jitter acak tambahan pacing per device (plan 09) |
| `SEND_PAUSE_FAILS` | `5` | Kegagalan device-side beruntun sebelum device dijeda circuit breaker |
| `SEND_PAUSE_MINUTES` | `15` | Durasi jeda circuit breaker device (`send_paused_until`) |
| `BROADCAST_MAX_RECIPIENTS` | `500` | Maksimum penerima per siaran |
| `QUEUE_LIMIT` | `1000` | Maksimum job `queued` per tenant |
| `WEBHOOK_SECRET_KEY` | — | Wajib untuk API/dispatcher/worker/engine; AES-256-GCM 32 byte hex (64 karakter) |
| `METRICS_TOKEN` | kosong | Bearer token `GET /internal/metrics`; kosong = hanya loopback saat production |
| `SUPER_ADMIN_EMAILS` | kosong | Daftar email (pisah koma, case-insensitive) yang otomatis menjadi `super_admin` saat register/verifikasi/login/refresh/Google; tercatat audit `admin.role_granted` |
| `SWAGGER_ENABLED` | `false` | Menyajikan Swagger UI + spec di `/swagger/`; jangan aktifkan di production tanpa proteksi tambahan |
| `RETENTION_ENABLED` | `true` | Mematikan seluruh job retensi worker |
| `RETENTION_DRY_RUN` | `false` | Hanya hitung kandidat, tidak menghapus |
| `RETENTION_INTERVAL` | `6h` | Jarak antar siklus retensi |
| `RETENTION_BATCH` | `1000` | Baris per batch (maksimum 10000) |
| `RETENTION_MESSAGES_DAYS` | `30` | Retensi pesan + media |
| `RETENTION_JOBS_DAYS` | `7` | Retensi job terminal |
| `RETENTION_DELIVERIES_DAYS` | `30` | Retensi delivery/event webhook |
| `RETENTION_AUDIT_DAYS` | `365` | Retensi audit |
| `RETENTION_SESSIONS_DAYS` | `7` | Tambahan setelah sesi kedaluwarsa/dicabut |
| `RETENTION_TOKENS_DAYS` | `7` | Retensi token auth terpakai/kedaluwarsa |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |
| `SHUTDOWN_TIMEOUT` | `10s` | Batas graceful shutdown |
| `COOKIE_SECURE` | mengikuti `APP_ENV` | Set `false` untuk HTTP lokal |
| `COOKIE_DOMAIN` | kosong | Isi bila memakai subdomain |
| `ACCESS_TTL` | `15m` | Umur access token |
| `REFRESH_TTL` | `720h` | Umur refresh token |
| `OTP_PEPPER` | — | Wajib, kunci HMAC OTP |
| `OTP_TTL` | `10m` | Masa berlaku OTP |
| `OTP_MAX_ATTEMPTS` | `5` | Percobaan OTP maksimum |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_TLS` | kosong, `587`, `starttls` | SMTP; `SMTP_TLS=tls` untuk port 465 |
| `SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM` | kosong | Kredensial dan alamat pengirim |
| `GOOGLE_CLIENT_ID` | kosong | Client ID OAuth Google (opsional) |
| `GOOGLE_CLIENT_SECRET` | kosong | Client Secret OAuth Google (opsional) |
| `GOOGLE_REDIRECT_URL` | `{APP_BASE_URL}/api/v1/auth/google/callback` | Authorized redirect URI di Google Cloud Console |
| `VITE_API_URL` | `/api/v1` | Base URL API frontend |
| `VITE_APP_NAME` | `notify` | Nama aplikasi (UI, `aria-label` logo, subject email OTP) |

Tidak ada secret di repositori. Jangan pernah mencetak secret, token, OTP, session WhatsApp, QR payload, atau isi pesan ke log.

## 6. Alur Kerja Agent

1. Baca task dan tentukan fitur terkait di `docs/feat/`.
2. Baca requirement di file fitur + bagian TRD/ERD yang relevan. Untuk pekerjaan frontend/UI, baca juga `docs/DESIGN.md` dan ikuti komponen bersama di `frontend/src/components/ui` — jangan meniru pola tampilan dari kode lama bila bertentangan dengan `DESIGN.md`.
3. Jika ada ambiguitas (skema, kontrak, perilaku error), **tanya dulu**.
4. Buat perubahan sekecil mungkin yang memenuhi requirement.
5. Verifikasi:
   - `go vet ./...` dan `go test ./...` untuk backend. Bila `backend/go.mod` berubah, jalankan `scripts/vendor-go.sh` dari root repo agar `backend/vendor/` ikut ter-commit.
   - Test HTTP/integration lintas-package ada di `backend/tests/` dan memakai `TEST_DATABASE_URL` atau `DATABASE_URL` (fallback otomatis ke `.env` di root repo); tanpa keduanya test di-skip di lokal, tetapi CI selalu mengisinya dari service Postgres sehingga skip di CI berarti konfigurasi salah.
   - `npm test` dan `npm run build` untuk frontend (`build` sudah mencakup `tsc --noEmit`).
   - Saat mengubah route/handler, jalankan `go test ./tests -run TestOpenAPICoversActualRoutes` dan perbarui `backend/docs/openapi/`; jangan biarkan spec menyimpang dari route aktual.
   - Test manual jalur utama bila menyentuh device, queue, atau webhook.

   **Aturan pembuatan test (wajib):**
   - **Lokasi:** semua integration test lintas-package berada di `backend/tests/` dan hanya memakai API publik package. Unit test white-box yang membutuhkan akses ke fungsi/internal yang tidak diekspor tetap berada di samping kode (`internal/<paket>/*_test.go`, package yang sama dengan kode produksi) — pengecualian ini disengaja karena konvensi Go; jangan membuat folder test baru di tempat lain. Unit test frontend berada di samping sumbernya (`src/**/*.test.ts`).
   - **Cakupan minimum per fitur:** happy path, negative (input tidak valid, tanpa auth, tanpa izin), isolasi tenant untuk setiap endpoint yang menerima ID resource (harus `404`), dan edge case pada batas nilai (kosong/maks/min). Fitur destruktif (retensi, wipe sesi) dan proses latar (queue, dispatcher, scheduler) wajib menguji jalur gagal dan pemulihannya, bukan hanya sukses.
   - **Kualitas assertion:** assertion wajib memvalidasi hasil akhir (status **dan** body/keadaan DB), bukan hanya status HTTP. Dilarang membuat test tautologis yang menyalin logika produksi ke dalam test atau hanya menegaskan nilai yang baru saja ditulis test itu sendiri — test harus memanggil kode produksi asli.
   - **Determinisme waktu:** jangan mengandalkan loop waktu nyata terhadap jendela fixed-window (rate limit 1 menit) atau `time.Sleep` panjang. Bekukan jam (`SetNowFunc`, fake timers), seed counter pada jendela berjalan + berikutnya, atau manipulasi `created_at`/`updated_at` secara eksplisit.
   - **Isolasi data:** DB uji adalah DB bersama — setiap test membuat tenant/data sendiri dengan email dan bucket unik per run, membersihkannya di akhir, dan **kegagalan cleanup harus menggagalkan test** (panic/`t.Errorf`), tidak ditelan diam-diam. Ingat sejumlah query produksi bersifat global lintas-tenant (mis. `Lease.Claim`, `Dispatcher Claim`): test yang bergantung pada urutan global wajib menguras/mengarantina kandidat lain secara eksplisit, bukan mengasumsikan DB bersih.
   - **DB-gated test:** test yang butuh DB di luar `backend/tests/` memakai pola skip yang sama (`TEST_DATABASE_URL` kosong → `t.Skip` dengan alasan yang jelas). Jangan menonaktifkan atau menambah skip pada test yang gagal; perbaiki penyebabnya. Di CI, `TEST_DATABASE_URL` selalu diisi dan skema dibuat dari migrasi.
   - **Test baru mengikuti pola yang ada:** harness di `backend/tests/helpers_test.go`, penamaan `TestXxxIntegration`, timeout konteks eksplisit, dan tanpa `t.Parallel` pada integration test DB bersama (kecuali bila isolasi terbukti).
6. Pastikan tidak ada regresi dan tidak ada kebocoran data lintas-tenant. Periksa juga bahwa kegagalan 5xx memakai pesan generik dan penyebab teknisnya tercatat di log.
7. Catat hasil ke `docs/feat/<fitur>.md`: apa yang berubah, keputusan, endpoint, cara verifikasi.
8. Laporkan file yang diubah dan hal yang belum selesai.

## 7. Aturan Keras

- Jangan mengubah skema/migrasi database tanpa izin eksplisit.
- Jangan menambah dependency baru tanpa alasan jelas; utamakan standard library.
- Jangan mengimpor `whatsmeow` di luar modul `whatsapp`.
- Jangan menonaktifkan test atau lint agar build lolos.
- **Logika selalu di backend; frontend hanya tampilan.** Semua logika bisnis (validasi final, otorisasi, state machine, `allowed_actions`, perhitungan harga/biaya, normalisasi nomor, daftar enum status/event) wajib di backend dan disediakan lewat API (`allowed_actions` pada respons resource, `GET /api/v1/meta` untuk daftar referensi). Frontend hanya presentasi: render, label/tone, format, state form/modal. Jangan menambah logika bisnis, tebakan aksi dari `status`, perhitungan biaya, atau hardcode enum/normalisasi di FE; bila tampilan membutuhkan data/keputusan baru, tambahkan di backend lebih dulu. Validasi FE hanya hint UX dan wajib ditegakkan ulang backend. Aturan mengikat ada di [CLAUDE.md](./CLAUDE.md) aturan 10.
- Semua pesan respons yang tampil ke pengguna memakai Bahasa Indonesia yang ramah dan actionable, baik sukses maupun gagal.
- Jangan membocorkan error internal (stack trace, hostname, DSN, detail SMTP/DB) ke client. Kegagalan 5xx/operasional dibalas dengan `Ada gangguan server, silakan hubungi admin.` dan penyebab lengkap dicatat di log. Error 4xx tetap spesifik dan actionable.
- Jangan mencatat password, token, OTP, secret, API key, session WhatsApp, QR payload, atau isi pesan di log.
- Jangan meninggalkan kode mati, debug print, atau `TODO` tanpa catatan di `feat/`.
- Jangan melakukan aksi destruktif (force push, reset, hapus data) tanpa konfirmasi.
- **Wajib memakai komponen shared `frontend/src/components/ui`** untuk judul, search, filter, button, form control, data list, dialog, menu, empty state, badge, dan pagination. Jangan membuat markup native/one-off di page atau komponen fitur bila primitive shared sudah tersedia.
- **Selalu menjadikan `docs/DESIGN.md` acuan desain** untuk semua pekerjaan UI — bukan kode yang sudah ada. Bila implementasi lama menyimpang, ikuti `DESIGN.md` dan perbaiki kodenya; pola baru yang dipakai ulang wajib menjadi komponen bersama di `components/ui` dan didokumentasikan di `DESIGN.md` (§6.0/§13.1). Patuhi khususnya: header halaman tanpa deskripsi, tab submenu selalu di posisi kedua, aksi baris selalu menu titik tiga (`RowActionsMenu`) dengan label teks singkat tanpa ikon, semua modal detail memakai `DetailDialog`, tombol di modal aksi tanpa ikon, dan semua label/pesan Bahasa Indonesia singkat dan jelas.
- Search dan filter halaman wajib berada di `PageHeader` atau `ListToolbar variant="header"` di atas data list. Jangan menaruhnya di dalam `DataList`, `DataTable`, card list, atau body list di dialog.
- Dialog dengan data list yang perlu search/filter wajib memakai slot `header` pada `Dialog`, terpisah dari body list yang scrollable.

## 8. Fase Kerja

| Fase | Fokus | Exit Criteria | Status |
|---|---|---|---|
| 1 | Foundation | Register, verifikasi email OTP, login, refresh/logout, profil, reset password, dashboard shell | Selesai: auth + device CRUD; overview KPI/stats/usage dari DB; dashboard (Overview, Devices, Messages, MessageHistory, Broadcast, ApiKeys, Webhooks, Settings) |
| 2 | WhatsApp Integration | Pairing, session persistence, reconnect, WebSocket, pulih setelah restart | Selesai: store + lease + pairing + lifecycle + auto-reclaim `disconnected` (bukan user-paused) |
| 3 | Messaging Engine | Kirim/terima, queue, status, riwayat, chat, siaran | Selesai MVP teks 1:1 + siaran (+ media); retention job aktif di `worker` |
| 4 | Developer Integration | API Key, OpenAPI docs, Webhook + signature + retry, idempotency, rate limit | Sebagian besar selesai: API Key, OpenAPI/Swagger UI (`backend/docs/openapi`, `/swagger/`), webhook + dispatcher, idempotency, audit. Rate limit lanjutan (header `X-RateLimit-*`, per API Key) masih roadmap |
| 5 | Stabilization | Security review, tenant-isolation test, load test, backup/restore, monitoring | Belum |
| 6 | Pilot Terbatas | Beta tertutup, metrik PRD §2.3 dipantau | Belum |
| 7 | Future | Scheduler, analytics, multi-user tenant, billing, segmentasi siaran lanjutan | Belum (media dan siaran dasar sudah jalan sejak Fase 3) |

**Spike sebelum Fase 2:** prototipe 1–3 hari untuk memvalidasi pairing, reconnect, pengiriman, receipt, dan perilaku identitas LID dengan `whatsmeow` + PostgreSQL.

## 9. Format Laporan Selesai

```
Fitur      : <nama fitur / ID>
File       : <daftar file yang diubah>
Verifikasi : <perintah test/lint + hasil>
Catatan    : <keputusan, batasan, follow-up>
feat/      : <file catatan yang diperbarui>
```
