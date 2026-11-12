# Wanot

WhatsApp Notification & Messaging Gateway berbasis SaaS: hubungkan akun WhatsApp, kirim dan terima pesan, lalu integrasikan lewat REST API dan Webhook.

> Status: **Authentication selesai**; **Devices** (CRUD + pairing QR + lifecycle disconnect/logout/nonaktifkan) selesai. Messaging, API key, webhook, queue, admin masih plan/spesifikasi di [`docs/feat/`](./docs/feat/) dan [`docs/plan/`](./docs/plan/). Integrasi WhatsApp memakai protokol WhatsApp Web tidak resmi, bukan produk Meta.

## Fitur Saat Ini

- Registrasi dengan pembuatan tenant otomatis.
- Verifikasi email dan perubahan email memakai OTP 6 digit.
- Login, refresh token rotasi, deteksi reuse, logout server-side.
- Profil, ganti nama, ganti email, ganti password.
- Lupa dan reset password.
- Cookie HttpOnly + proteksi CSRF double-submit + validasi Origin.
- Rate limit in-memory untuk register, login, OTP, dan reset password.
- Audit log untuk aksi autentikasi.
- UI dashboard Wanot: halaman auth, settings, overview, devices (CRUD), sidebar responsif, dan placeholder modul berikutnya.
- Device management: daftar / tambah / hapus, pairing QR, disconnect, logout, nonaktifkan/aktifkan, soft delete, tanpa limit.
- Engine WhatsApp: store Postgres (`wa_store`), lease, pairing QR, restore session, event logout/disconnect/ban.

## Stack

| Bagian | Teknologi |
|---|---|
| Backend | Go 1.26, `net/http`, pgx v5 |
| Database | PostgreSQL 15+ (dikembangkan dengan Neon PostgreSQL 18) |
| Frontend | React 19, Vite, TypeScript, TanStack Query, Tailwind CSS 3 |
| Email | SMTP (Gmail App Password, STARTTLS atau implicit TLS) |
| Deployment | Docker Compose (API, worker, engine, dispatcher, web) |

## Struktur

```
notif-wa/
├── backend/
│   ├── cmd/
│   │   ├── api/          # HTTP API
│   │   ├── migrate/      # runner migrasi SQL
│   │   ├── worker/       # placeholder queue worker
│   │   ├── engine/       # placeholder WhatsApp engine
│   │   └── dispatcher/   # placeholder webhook dispatcher
│   ├── internal/
│   │   ├── auth/         # autentikasi, sesi, OTP, rate limit, mailer
│   │   └── platform/     # app, config, db, httpapi, logger
│   └── migrations/       # migrasi SQL yang di-embed ke binary
├── frontend/
│   └── src/              # pages, components, hooks, services, types
├── docs/                 # PRD, TRD, ERD, design system, catatan fitur
├── docker-compose.yml
└── .env.example
```

## Prasyarat

- Go sesuai `backend/go.mod` (1.26).
- Node.js 22 LTS (minimal 20.19) dan npm.
- PostgreSQL 15+ yang dapat diakses dari mesin pengembangan (lokal, Neon, atau server lain).
- Docker + Docker Compose (opsional, untuk menjalankan stack).
- Akun Gmail dengan App Password bila ingin menguji pengiriman OTP.

Database **tidak** dijalankan oleh Docker Compose. Compose hanya menjalankan aplikasi dan menghubungkannya ke database eksternal.

## Setup

```bash
cp .env.example .env
```

Isi variabel wajib di `.env`:

```dotenv
DATABASE_URL=postgres://USER:PASSWORD@HOST:5432/DBNAME?sslmode=require
OTP_PEPPER=<hasil openssl rand -base64 32>
```

Untuk Gmail:

```dotenv
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_TLS=starttls
SMTP_USERNAME=akun@gmail.com
SMTP_PASSWORD=app-password-16-digit
SMTP_FROM=Wanot <akun@gmail.com>
```

Tanpa konfigurasi SMTP, API tetap berjalan tetapi endpoint yang mengirim OTP membalas `503 EMAIL_UNAVAILABLE` dengan pesan generik `Ada gangguan server, silakan hubungi admin.`. Biarkan `SMTP_*` kosong bila belum ingin mengaktifkan email.

### Migrasi Database

`cmd/migrate` membaca `DATABASE_URL` dari environment, bukan otomatis dari `.env`.

PowerShell:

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

Bash:

```bash
cd backend
export DATABASE_URL='postgres://USER:PASSWORD@HOST:5432/DBNAME?sslmode=require'
go run ./cmd/migrate up
go run ./cmd/migrate status
```

Perintah yang tersedia: `up` dan `status`. Migrasi memakai advisory lock dan mencatat versi di `schema_migrations`.

### Menjalankan Development

Backend (terminal 1):

```powershell
cd backend
# muat variabel .env seperti pada langkah migrasi
go run ./cmd/api
```

API tersedia di `http://localhost:8080`. Health check: `GET /health/live` dan `GET /health/ready` (juga tersedia di bawah `/api/v1`).

Frontend (terminal 2):

```bash
cd frontend
npm install
npm run dev
```

Frontend berjalan di `http://localhost:5173` dan mem-proxy `/api` serta `/health` ke `http://localhost:8080`.

### Menjalankan dengan Docker Compose

```bash
docker compose up -d --build
```

- Web: `http://localhost:3000`
- API: `http://localhost:8080`
- Port dapat diubah lewat `API_PORT` dan `WEB_PORT`. Jika `WEB_PORT` berubah, sesuaikan juga `APP_BASE_URL` dan `CORS_ORIGINS`.
- Compose membaca `.env` di root. `DATABASE_URL` dan `OTP_PEPPER` wajib diisi.
- Bila database berada di host Windows dan Docker berjalan di WSL, gunakan `host.docker.internal` pada `DATABASE_URL`.
- Untuk akses HTTP lokal dengan `APP_ENV=production`, set `COOKIE_SECURE=false`.
- Untuk produksi, set `APP_ENV=production`, `COOKIE_SECURE=true`, dan `CORS_ORIGINS` ke domain asli.

Untuk menguji tanpa bentrok port:

```bash
API_PORT=18080 WEB_PORT=13000 docker compose up -d --build
```

## Endpoint Autentikasi

Semua path berada di bawah `/api/v1`.

| Method | Endpoint | Akses |
|---|---|---|
| POST | `/auth/register` | publik |
| POST | `/auth/verify-email` | publik |
| POST | `/auth/resend-verification` | publik |
| POST | `/auth/login` | publik |
| POST | `/auth/refresh` | refresh cookie |
| POST | `/auth/logout` | sesi + CSRF |
| GET | `/auth/me` | sesi |
| PATCH | `/auth/me` | sesi + CSRF |
| POST | `/auth/forgot-password` | publik |
| POST | `/auth/reset-password` | publik |

## Endpoint Devices

Prefix: `/api/v1`. Semua memakai sesi dashboard + `Cache-Control: no-store`. Mutasi wajib CSRF + Origin.

| Method | Endpoint | Akses |
|---|---|---|
| GET | `/devices` | sesi (`q`, `status`, `page`, `per_page`) |
| POST | `/devices` | sesi + CSRF (email terverifikasi) |
| GET | `/devices/:id` | sesi |
| POST | `/devices/:id/connect` | sesi + CSRF |
| POST | `/devices/:id/disconnect` | sesi + CSRF |
| POST | `/devices/:id/reconnect` | sesi + CSRF |
| POST | `/devices/:id/logout` | sesi + CSRF |
| POST | `/devices/:id/deactivate` | sesi + CSRF |
| POST | `/devices/:id/activate` | sesi + CSRF |
| DELETE | `/devices/:id` | sesi + CSRF |
| GET | `/devices/:id/ws` | sesi (WebSocket) |

Cookie:

| Cookie | Masa berlaku | Path | HttpOnly |
|---|---|---|---|
| `wanot_at` | 15 menit | `/` | ya |
| `wanot_rt` | 30 hari | `/api/v1/auth` | ya |
| `wanot_csrf` | 30 hari | `/` | tidak |

Request yang mengubah data wajib mengirim header `X-CSRF-Token` yang nilainya sama dengan cookie `wanot_csrf`.

## Testing

```bash
cd backend
go vet ./...
go test ./...
```

Integration test memerlukan database terpisah:

```bash
TEST_DATABASE_URL='postgres://...' go test ./internal/auth -run TestAuthFlowIntegration -v
```

Test membuat dan membersihkan datanya sendiri. Jangan arahkan ke database produksi.

Frontend:

```bash
cd frontend
npm run build
```

## Environment Penting

| Variabel | Default | Keterangan |
|---|---|---|
| `APP_ENV` | `development` | `production` membuat cookie Secure secara default |
| `HTTP_ADDR` | `:8080` | Alamat listen API |
| `APP_BASE_URL` | `http://localhost:5173` | Origin aplikasi; ikut diizinkan CORS; basis URL logo email |
| `DATABASE_URL` | — | Wajib |
| `CORS_ORIGINS` | `http://localhost:5173,http://localhost:3000` | Dipisah koma |
| `COOKIE_SECURE` | mengikuti `APP_ENV` | Set `false` untuk HTTP lokal |
| `COOKIE_DOMAIN` | kosong | Isi bila memakai subdomain |
| `ACCESS_TTL` | `15m` | Umur access token |
| `REFRESH_TTL` | `720h` | Umur refresh token |
| `OTP_PEPPER` | — | Wajib, jangan diubah setelah ada token aktif |
| `OTP_TTL` | `10m` | Masa berlaku OTP |
| `OTP_MAX_ATTEMPTS` | `5` | Percobaan OTP maksimum |
| `SMTP_*` | kosong | Konfigurasi pengiriman OTP |
| `GOOGLE_CLIENT_ID` | kosong | Client ID OAuth Google (opsional) |
| `GOOGLE_CLIENT_SECRET` | kosong | Client Secret OAuth Google (opsional) |
| `GOOGLE_REDIRECT_URL` | `{APP_BASE_URL}/api/v1/auth/google/callback` | Redirect URI di Google Cloud Console |
| `VITE_API_URL` | `/api/v1` | Base URL API untuk frontend |
| `VITE_APP_NAME` | `wanot` | Nama aplikasi di UI dan subject email OTP |

## Dokumen

- [PRD](./docs/PRD.md) — tujuan produk, pengguna, fitur, flow.
- [TRD](./docs/TRD.md) — arsitektur, kontrak API, logic teknis, NFR.
- [ERD](./docs/ERD.md) — tabel, relasi, indeks.
- [DESIGN](./docs/DESIGN.md) — design system Wanot.
- [AGENT](./docs/AGENT.md) — perintah operasional dan alur kerja.
- [CLAUDE](./docs/CLAUDE.md) — aturan coding.
- [Catatan fitur](./docs/feat/) — status implementasi per modul.

## Keamanan

- Jangan commit `.env`, password, App Password, atau `OTP_PEPPER`.
- Password disimpan dengan Argon2id; token disimpan sebagai hash.
- Jangan mencetak token, OTP, isi pesan, atau kredensial sesi ke log.
- Semua pesan respons untuk pengguna memakai Bahasa Indonesia yang ramah. Detail error internal hanya masuk log; kegagalan 5xx memakai pesan generik, sedangkan error 4xx tetap spesifik dan actionable.
- Gunakan HTTPS dan `COOKIE_SECURE=true` di produksi.
- Ganti `OTP_PEPPER` hanya dengan rencana migrasi karena token lama tidak akan valid.
