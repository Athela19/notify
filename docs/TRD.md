# TRD — Notify (WhatsApp Notification & Messaging Gateway)

| Atribut | Nilai |
|---|---|
| **Versi** | 1.1 |
| **Status** | Implementasi bertahap — modul inti sudah berjalan; admin/scheduler/rate-limit lanjutan masih roadmap |
| **Backend** | Go 1.26 (modular monolith) |
| **Frontend** | React 19.3 + Vite 8.3 + TypeScript 7 |
| **Database** | PostgreSQL 15+ |
| **Antrean** | PostgreSQL (`jobs`), tanpa Redis di MVP |
| **Integrasi WhatsApp** | `go.mau.fi/whatsmeow` (protokol tidak resmi) |

**Dokumen terkait:** [PRD](./PRD.md) · [ERD](./ERD.md) · [DESIGN](./DESIGN.md) · [CLAUDE](./CLAUDE.md) · [AGENT](./AGENT.md)

> **Status implementasi:** API autentikasi, health check, Devices (CRUD + pairing + lifecycle), Messaging teks & media MVP (enqueue + worker + engine send/inbound/receipt + Messages chat + riwayat + detail/resend + media + Siaran), API Key, Webhook (termasuk dispatcher), audit, dashboard, dan OpenAPI/Swagger (`/swagger/`) sudah berjalan. Semua binary di `backend/cmd/` nyata: `api`, `worker` (queue + retention), `engine` (WhatsApp), `dispatcher` (webhook delivery), `migrate`. Yang masih roadmap: rate limit lanjutan (header `X-RateLimit-*`) dan pesan terjadwal. Modul admin (`/admin/*`, plan 05) sudah terimplementasi. Bagian dokumen yang bersifat kontrak masa depan tetap acuan saat dikerjakan.

---

## 1. Arsitektur

### 1.1 Gambaran Komponen

```mermaid
flowchart TB
    UI[React Dashboard] -->|HTTPS + cookie sesi| API[Go API Server]
    EXT[Aplikasi Eksternal] -->|HTTPS + Bearer API Key| API
    UI <-->|WebSocket: QR, status, pesan| API

    API --> DB[(PostgreSQL)]
    API -->|insert message + job| DB

    WORKER[Queue Worker] -->|klaim job SKIP LOCKED| DB
    WORKER --> ENGINE[WhatsApp Engine]
    ENGINE -->|whatsmeow / WhatsApp Web| WA[(WhatsApp)]

    ENGINE -->|event: pesan, receipt, status| WORKER
    WORKER --> DB
    DISP[Webhook Dispatcher] -->|HMAC signed POST| HOOK[Endpoint Tenant]
    DISP --> DB

    ENGINE --> STORE[(wa_store schema)]
```

Proses yang dapat dijalankan terpisah: `api`, `worker`, `engine`, `dispatcher` (dari `backend/cmd/`), plus `migrate` untuk migrasi.

### 1.2 Frontend

**Stack wajib:** React, Vite, TypeScript, React Router, TanStack Query, Tailwind CSS, arsitektur berbasis komponen.

Tanggung jawab: Authentication UI, Dashboard, Device Management, QR Display, Inbox, Message History, API Key Management, Webhook Management, API Documentation.

- Tidak mengakses database maupun WhatsApp Engine secara langsung; semua operasi melalui Go Backend.
- Pembaruan real-time (status device, QR, pesan baru) melalui WebSocket dengan fallback polling dan reconnect otomatis.
- Setiap halaman wajib menangani loading (skeleton), empty state, error state (dengan retry), dan kondisi tanpa device terhubung.
- Semua elemen UI wajib memakai komponen shared di `frontend/src/components/ui` (lihat [DESIGN §6.0](./DESIGN.md)); dilarang membuat button, input, select, search, filter, title, data list, table, dialog, menu, atau pagination manual di page/komponen fitur.
- Search/filter halaman berada di `PageHeader` atau `ListToolbar variant="header"` di atas data list, bukan di dalam card/body data list. Dialog dengan list memakai slot `header` untuk search/filter.

### 1.3 Backend

**Stack wajib:** Go, REST API, PostgreSQL, SQL migration, WebSocket, structured logging.

Modul: `auth`, `tenant`, `device`, `messaging`, `conversation`, `queue`, `webhook`, `apikey`, `admin`, `audit`, `whatsapp` (adapter), `platform` (config, logging, http).

Semua modul tersebut sudah ada di kode: `apikey`, `audit`, `auditapi`, `auth`, `broadcast`, `dashboard`, `device`, `media`, `messaging`, `queue`, `retention`, `tenant`, `webhook`, `whatsapp`, dan `platform/{app,auditmeta,config,db,httpapi,httpdocs,logger,metrics,realtime}`. Migrasi yang ada: `0001_auth` (`tenants`, `users`, `auth_sessions`, `auth_tokens`, `audit_logs`), `0002_devices`, `0003_messaging` (`contacts`, `conversations`, `messages`, `message_status_events`, `idempotency_keys`, `jobs`), `0004_broadcasts`, `0005_usage_counters`, `0006_api_keys`, `0007_webhooks`, `0008_audit_logs_read` (indeks audit), `0009_contact_avatars`, `0010_message_hidden` (`messages.hidden_at`), `0011_limits`, `0012_broadcast_schedule`, `0013_merge_duplicate_contacts`, `0014_send_pacing` (`contacts.is_on_wa`/`wa_checked_at`, `devices.send_paused_until`), plus `embed.go`.

Aturan dependensi:

- Modul berinteraksi lewat interface/service, bukan membaca tabel modul lain langsung.
- Hanya modul `whatsapp` yang boleh mengimpor `whatsmeow`.
- Business logic tidak boleh bergantung pada tipe library WhatsApp.

### 1.4 Integrasi WhatsApp

```go
type WhatsAppGateway interface {
    StartPairing(ctx context.Context, deviceID DeviceID) (<-chan PairingEvent, error)
    Connect(ctx context.Context, deviceID DeviceID) error
    Disconnect(ctx context.Context, deviceID DeviceID) error
    Logout(ctx context.Context, deviceID DeviceID) error
    SendText(ctx context.Context, deviceID DeviceID, to Recipient, text string) (ProviderMessageID, error)
    Events() <-chan Event // connected, disconnected, logged_out, message, receipt, ...
}
```

Engine mengelola: QR pairing, session persistence, connection lifecycle, pengiriman, event masuk, receipt, dan reconnect. Versi `whatsmeow` di-*pin*; pembaruan hanya melalui proses pengujian integrasi.

Loop engine terpisah dua: loop command mempoll `device_bus_events` untuk command kirim dengan interval `ENGINE_POLL_INTERVAL` (default `1s`, rentang 100ms–30s), sedangkan loop maintenance (lease, pairing, reconnect, purge) tetap 5 detik. Command ditangani serial oleh loop command; pengiriman untuk satu client WhatsApp memang diserialkan oleh `messageSendLock` di whatsmeow. Setiap pengiriman mencatat durasi per fase (`pickup_ms`, `tenant_ms`, `ensure_ms`, `isonwa_ms`, `build_ms`, `send_ms`, `finish_ms`, dan `DebugTimings` whatsmeow) ke log terstruktur tanpa nomor telepon/isi pesan. Hasil `IsOnWhatsApp` positif di-cache in-memory per `(device_id, nomor)` selama 1 jam (maksimum 4096 entri, dibuang saat client device di-drop); hasil negatif tidak di-cache di memori. Selain itu engine menyimpan hasil positif & negatif ke `contacts.is_on_wa`/`wa_checked_at` (migrasi `0014_send_pacing`, plan 09) dan melewati panggilan `IsOnWhatsApp` bila cek terakhir < 30 hari. Upload media per `(device, path, size, mtime)` di-cache in-memory di engine selama 1 jam (maksimum 128 entri, dibuang saat client device di-drop).

Batasan produk: integrasi tidak resmi, tidak boleh mengklaim sebagai layanan resmi Meta, dan tidak menjamin akun bebas pembatasan.

### 1.5 Isolasi Multi-Tenant

Struktur kepemilikan:

```
Tenant
 ├── Users (1 pada MVP; N di masa depan)
 ├── API Keys
 ├── Devices ── WhatsApp Sessions
 ├── Contacts / Conversations / Messages
 ├── Webhook Endpoints / Deliveries
 └── Usage Counters & Limits
```

Dua lapis proteksi:

1. **Aplikasi** — repository selalu menerima `tenant_id` dari konteks autentikasi (bukan input klien), ditambah authorization middleware.
2. **Database** — FK komposit `(tenant_id, id)` dan RLS PostgreSQL sebagai lapisan tambahan (`SET LOCAL app.tenant_id` per transaksi), diterapkan bila overhead dapat diterima.

Aturan tambahan:

- Akses ke resource tenant lain mengembalikan `404`, bukan `403`, untuk mencegah enumerasi.
- Satu device hanya dimiliki satu tenant; satu nomor WhatsApp hanya aktif pada satu device dalam platform.
- Wajib ada automated test lintas-tenant untuk setiap endpoint yang menerima ID resource.

### 1.6 Infrastruktur & Deployment

- Docker + Docker Compose pada single VPS. Compose menjalankan `api`, `worker`, `engine`, `dispatcher`, dan `web`; database **tidak** dikontainerisasi.
- PostgreSQL terkelola/eksternal (pengembangan memakai Neon PostgreSQL 18) dengan backup terjadwal.
- Reverse proxy Nginx (sudah ada di image web) atau Caddy dengan TLS otomatis.
- Redis tidak diperlukan pada MVP (opsional untuk rate limiting/pub-sub di masa depan).
- Dependensi Go di-vendor: `backend/vendor/` ter-commit, dihasilkan `scripts/vendor-go.sh` (Docker `golang:1.26-alpine`: `go mod download && go mod vendor`); `backend/Dockerfile` memakai `COPY vendor` + `go build -mod=vendor`. Setelah `backend/go.mod` berubah, wajib menjalankan `scripts/vendor-go.sh` dan meng-commit hasilnya.
- Migrasi dijalankan manual dan terkontrol lewat `go run ./cmd/migrate up` sebelum deploy; runner memakai advisory lock.
- Konfigurasi lewat environment variable; `.env` dibaca Compose, sedangkan binary Go membaca environment proses.
- CI minimal: `go vet`, `go test`, dan `npm run build`, lalu build image.

Single VPS berarti downtime saat maintenance atau kegagalan host. Diterima pada MVP (target 99,5%) dan harus tercantum di halaman status/ToS.

### 1.7 Keputusan Produk & Arsitektur

| Keputusan | Nilai |
|---|---|
| Model produk | SaaS multi-tenant |
| Komunikasi | Dua arah |
| Koneksi WhatsApp | QR Code (whatsmeow) |
| Backend / Frontend | Go / React + Vite + TypeScript |
| Database | PostgreSQL |
| Volume awal | 1.000–10.000 pesan/hari |
| Model bisnis | Gratis |
| Deployment awal | Single VPS |
| Arsitektur | Modular monolith |
| Pengiriman | Asynchronous |
| Integrasi | REST API + Webhook |
| Queue | PostgreSQL-based, tanpa Redis |
| Semantik pengiriman | At-most-once untuk hasil ambigu; Webhook at-least-once |
| Cakupan chat | Hanya 1:1; grup & Status diabaikan |

Parameter awal yang dapat ditinjau: device 2/tenant (target desain; belum ditegakkan di kode saat ini), API key 5/tenant, webhook 3/tenant, retensi pesan 30 hari, harga pesan Rp500/pesan (keputusan produk 2026-11-18: tanpa kuota harian — implementasi pricing-nya belum terverifikasi berjalan di kode dan tidak boleh diklaim sudah jalan), siaran sudah ada, scheduler fase lanjutan.

### 1.8 Open Questions

| ID | Pertanyaan | Dampak | Usulan |
|---|---|---|---|
| OQ-01 | Registrasi publik atau invite-only saat pilot? | Risiko abuse | **Saat ini publik** dengan verifikasi email OTP dan rate limit; invite-only dapat ditambahkan saat pilot |
| OQ-02 | Layanan email verifikasi/reset (SMTP, Resend, SES)? | Biaya & deliverability | **Diputuskan:** SMTP Gmail dengan App Password untuk pengembangan; dapat diganti SMTP lain |
| OQ-03 | Device `disconnected`: tolak pesan (`409`) atau tahan di antrean? | UX & kompleksitas | MVP: tolak; tahan bila spike membuktikan reconnect stabil |
| OQ-04 | Kirim read receipt ke WhatsApp saat inbox dibuka? | Privasi & perilaku akun | Tidak pada MVP |
| OQ-05 | Admin boleh akses isi pesan untuk investigasi abuse? | Privasi & hukum | Tidak default; akses ber-audit, tercantum di ToS |
| OQ-06 | Enkripsi level-aplikasi untuk session store `whatsmeow`? | Keamanan vs kompleksitas | Evaluasi pada spike; minimum enkripsi disk/backup |
| OQ-07 | RLS PostgreSQL sejak MVP? | Isolasi vs kompleksitas | Terapkan bila overhead diterima; minimal FK komposit + test |
| OQ-08 | Nomor lokal (`08…`) dinormalisasi otomatis? | DX | Normalisasi via `default_country_code` tenant (default `62`) |
| OQ-09 | Zona waktu default statistik? | Akurasi laporan | `Asia/Jakarta`, dapat diubah per tenant |
| OQ-10 | Nama produk, domain, dan basis hukum penyelenggara? | Branding & kepatuhan | **Nama diputuskan:** Notify; domain dan badan hukum belum |
| OQ-11 | Monetisasi setelah fase gratis? | Desain limit & billing | Tinjau setelah pilot |
| OQ-12 | Pesan dari ponsel utama diteruskan ke Webhook? | Kelengkapan data | Ya, sebagai `message.sent` dengan `source=external_device` |

---

## 2. API Contracts

### 2.1 Base URL, Autentikasi, Versioning

Base URL: `https://api.example.com/api/v1`

| Klien | Autentikasi |
|---|---|
| Dashboard | Access token opaque (15 menit) + refresh token (30 hari, rotasi) disimpan sebagai hash di `auth_sessions`; cookie `notify_at` (Path `/`) dan `notify_rt` (Path `/api/v1/auth`) bersifat `HttpOnly`, `Secure`, `SameSite=Lax`; CSRF double-submit via cookie `notify_csrf` + header `X-CSRF-Token` dan validasi `Origin` |
| Integrasi eksternal | `Authorization: Bearer sk_live_<prefix>_<secret>` |

Matriks akses:

| Endpoint | Sesi | API Key |
|---|---|---|
| `/auth/*` | ya | tidak |
| `/devices/*` (manajemen) | ya | tidak |
| `GET /devices` (read-only) | ya | ya |
| `/api-keys` | ya | tidak |
| `/webhooks` | ya | tidak |
| `/messages*` | ya | ya (scope sesuai) |
| `/conversations*` | ya | ya (scope sesuai) |
| `/usage`, `/dashboard/*` | ya | tidak |
| `/admin/*` | ya (Super Admin) | tidak |

Versioning: versi mayor pada path (`/v1`). Breaking change hanya pada versi baru; penambahan field bersifat non-breaking dan klien harus mengabaikan field tak dikenal. Deprecation diumumkan minimal 90 hari sebelumnya.

### 2.2 Daftar Endpoint

**Authentication**

| Method | Endpoint | Deskripsi |
|---|---|---|
| POST | `/auth/register` | Register |
| POST | `/auth/login` | Login |
| POST | `/auth/refresh` | Rotasi access + refresh token |
| POST | `/auth/logout` | Logout |
| GET | `/auth/me` | Profil saat ini |
| PATCH | `/auth/me` | Update profil |
| POST | `/auth/verify-email` | Verifikasi email |
| POST | `/auth/resend-verification` | Kirim ulang verifikasi |
| POST | `/auth/forgot-password` | Minta reset password (P1) |
| POST | `/auth/reset-password` | Setel password baru (P1) |

**Devices**

| Method | Endpoint | Deskripsi |
|---|---|---|
| GET | `/devices` | Daftar device |
| POST | `/devices` | Buat device |
| GET | `/devices/:id` | Detail device |
| POST | `/devices/:id/connect` | Mulai koneksi / pairing |
| POST | `/devices/:id/disconnect` | Putus sementara (session dipertahankan) |
| POST | `/devices/:id/reconnect` | Hubungkan ulang dari disconnected |
| POST | `/devices/:id/logout` | Logout dari WhatsApp (session dihapus) |
| POST | `/devices/:id/deactivate` | Nonaktifkan device → suspended |
| POST | `/devices/:id/activate` | Aktifkan kembali dari suspended |
| DELETE | `/devices/:id` | Hapus device |
| GET | `/devices/:id/ws` | WebSocket QR & status |

**Messaging**

| Method | Endpoint | Deskripsi |
|---|---|---|
| POST | `/messages` | Kirim pesan (`202`) |
| GET | `/messages` | Riwayat pesan (cursor pagination) |
| GET | `/messages/page` | Riwayat pesan (page pagination, filter + `q`) |
| GET | `/messages/:id` | Detail pesan + riwayat status |
| POST | `/messages/:id/resend` | Kirim ulang pesan `failed` (membuat pesan baru yang merujuk yang lama) |
| GET | `/broadcasts` | List siaran (page) |
| POST | `/broadcasts` | Buat siaran + enqueue (`202`); opsional `scheduled_at` (RFC3339, 1 menit–1 tahun) untuk siaran terjadwal |
| PATCH | `/broadcasts/:id` | Ubah jadwal/konten siaran berstatus `scheduled` |
| GET | `/broadcasts/:id` | Detail + counter |
| GET | `/broadcasts/:id/recipients` | Penerima siaran |
| POST | `/broadcasts/:id/cancel` | Batalkan sisa antrean |
| GET | `/conversations` | Daftar percakapan |
| GET | `/conversations/page` | Daftar percakapan (page pagination, filter + `q`) |
| GET | `/conversations/:id/messages` | Pesan dalam percakapan |
| POST | `/conversations/:id/messages` | Balas percakapan |
| POST | `/conversations/:id/read` | Tandai sudah dibaca |

**API Keys**

| Method | Endpoint | Deskripsi |
|---|---|---|
| GET | `/api-keys` | Daftar key (masked) |
| POST | `/api-keys` | Buat key (secret ditampilkan sekali) |
| DELETE | `/api-keys/:id` | Cabut key |

**Webhooks**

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

**Usage & Sistem**

| Method | Endpoint | Deskripsi |
|---|---|---|
| GET | `/usage` | Penggunaan dan sisa kuota tenant |
| GET | `/dashboard/overview` | Data overview |
| GET | `/dashboard/stats?period=` | Statistik periode |
| GET | `/dashboard/activities?limit=&offset=` | Aktivitas terbaru (default 20, max 50; `offset` untuk infinite scroll) |
| GET | `/tenant` | Profil tenant saat ini |
| GET | `/audit-logs` | Log audit tenant (read, lihat migrasi `0008_audit_logs_read`) |
| GET | `/realtime/ws` | WebSocket realtime tenant (lihat §2.8) |
| GET | `/health/live` | Liveness (alias `/api/v1/health/live`) |
| GET | `/health/ready` | Readiness (alias `/api/v1/health/ready`) |
| GET | `/internal/metrics` | Metrics Prometheus (di luar `/api/v1`; token/loopback) |
| GET | `/swagger/` | Swagger UI + spec OpenAPI, hanya bila `SWAGGER_ENABLED` (spec di `backend/docs/openapi/`) |

**Admin (P1, hanya Super Admin)**

| Method | Endpoint | Deskripsi |
|---|---|---|
| GET | `/admin/tenants` | Daftar tenant (`q`, `status`, pagination halaman) |
| GET | `/admin/tenants/:id` | Detail tenant + pemakaian + limit efektif |
| PATCH | `/admin/tenants/:id` | Suspend/aktifkan; wajib `reason` 10–500 karakter (CSRF, audit) |
| GET | `/admin/devices` | Semua device & status (`q`, `status`, `tenant_id`) |
| GET | `/admin/webhooks` | Delivery webhook gagal/habis percobaan terbaru |
| GET | `/admin/audit-logs` | Audit log lintas tenant dengan filter yang sama seperti audit tenant |
| GET/PATCH | `/admin/settings` | Limit global + harga per pesan (PATCH wajib `reason`) |
| PATCH | `/admin/tenants/:id/settings` | Override limit tenant (wajib `reason`) |

Role `super_admin` ditetapkan lewat bootstrap env `SUPER_ADMIN_EMAILS` (register/verifikasi/login/refresh/Google, tercatat audit `admin.role_granted`); tidak ada UI penetapan role. Guard `RequireSuperAdmin` setelah `Guard.Session`; user biasa menerima `403 FORBIDDEN` dan kegagalan dicatat `admin.access_denied`. Admin tidak pernah menerima isi pesan tenant.

### 2.3 Contoh: Kirim Pesan

Request:

```http
POST /api/v1/messages
Authorization: Bearer sk_live_xxxxx
Idempotency-Key: 7c9e6679-7425-40de-944b-e07fc1f90ae7
Content-Type: application/json

{
  "device_id": "dev_01HZX...",
  "to": "6281234567890",
  "type": "text",
  "text": "Pesanan #1234 sedang dikirim.",
  "client_reference": "order-1234"
}
```

Response `202 Accepted`:

```json
{
  "success": true,
  "data": {
    "message_id": "msg_01HZX...",
    "status": "queued",
    "device_id": "dev_01HZX...",
    "to": "6281234567890",
    "client_reference": "order-1234",
    "created_at": "2026-11-10T08:00:00Z"
  },
  "meta": null
}
```

### 2.4 Format Respons

Sukses:

```json
{ "success": true, "data": {}, "meta": { "next_cursor": null } }
```

Error:

```json
{
  "success": false,
  "error": {
    "code": "DEVICE_NOT_CONNECTED",
    "message": "Perangkat yang dipilih belum terhubung.",
    "details": []
  },
  "request_id": "req_01HZX..."
}
```

Pagination memakai cursor: `meta.next_cursor` bernilai `null` pada halaman terakhir; `limit` maksimum ditetapkan server.

### 2.4a Error Handling & Logging

Prinsip: semua pesan respons yang ditampilkan ke pengguna memakai Bahasa Indonesia yang ramah, singkat, dan actionable; detail internal tidak boleh dibocorkan dan penyebab sebenarnya wajib dicatat di log server.

| Kondisi | Respons klien | Log server |
|---|---|---|
| Validasi 400/422 | Pesan spesifik + `details` per field | `info`, code, request ID, field errors |
| 401/403/429 | Pesan spesifik dan actionable; `Retry-After` bila relevan | `warn`, code, request ID, path, IP |
| 5xx / kegagalan operasional (SMTP, DB, internal) | `Ada gangguan server, silakan hubungi admin.` | `error`, code, request ID, method, path, IP, dan error cause lengkap |

Aturan:

- Jangan pernah mengirim stack trace, hostname, DSN, nama tabel, detail SMTP, atau pesan error library ke client.
- `EMAIL_UNAVAILABLE` (503) memakai pesan generik di atas. Penyebab SMTP asli dibungkus pada error server dan dicatat di log.
- Log tidak boleh memuat password, token, OTP, secret, API key, session WhatsApp, QR payload, atau isi pesan.
- Setiap kegagalan minimal mencatat `request_id`, `method`, `path`, `status`, `code`, dan `error`. Detail validasi boleh dicatat sebagai `details`.

### 2.5 Status HTTP

| Kode | Arti |
|---|---|
| 200 | Berhasil |
| 201 | Resource dibuat |
| 202 | Diterima untuk pemrosesan asynchronous |
| 400 | Request tidak valid / malformed |
| 401 | Tidak terautentikasi |
| 403 | Tidak diizinkan (akun suspended, scope kurang) |
| 404 | Tidak ditemukan (termasuk resource tenant lain) |
| 409 | Konflik (device tidak connected, idempotency in progress) |
| 422 | Validasi gagal |
| 429 | Rate limit / kuota terlampaui |
| 500 | Kesalahan internal |
| 503 | Layanan tidak siap |

### 2.6 Katalog Error Code

| Code | HTTP | Keterangan |
|---|---|---|
| `VALIDATION_ERROR` | 422 | Input tidak valid |
| `INVALID_BODY` | 400 | Body JSON tidak valid |
| `INVALID_PHONE_NUMBER` | 422 | Format nomor tidak valid |
| `INVALID_CREDENTIALS` | 401 | Email atau password salah |
| `EMAIL_ALREADY_USED` | 422 | Email sudah terdaftar |
| `INVALID_OTP` | 422 | Kode OTP salah atau kedaluwarsa |
| `OTP_TOO_MANY_ATTEMPTS` | 429 | Percobaan OTP melebihi batas |
| `UNAUTHORIZED` | 401 | Kredensial tidak valid |
| `FORBIDDEN` | 403 | Akses ditolak |
| `ACCOUNT_SUSPENDED` | 403 | Tenant dijeda |
| `EMAIL_NOT_VERIFIED` | 403 | Email belum diverifikasi |
| `NOT_FOUND` | 404 | Resource tidak ditemukan |
| `DEVICE_NOT_CONNECTED` | 409 | Device belum terhubung |
| `DEVICE_LIMIT_REACHED` | 422 | Batas device tercapai |
| `IDEMPOTENCY_IN_PROGRESS` | 409 | Request dengan key sama masih diproses |
| `IDEMPOTENCY_KEY_REUSED` | 422 | Key sama dengan payload berbeda |
| `RATE_LIMITED` | 429 | Terlalu banyak request |
| `LIMIT_REACHED` | 422 | Batas paket tercapai (device/API key/webhook) |
| `QUEUE_LIMIT_EXCEEDED` | 429 | Antrean penuh |
| `EMAIL_UNAVAILABLE` | 503 | SMTP belum dikonfigurasi / gagal kirim; client menerima pesan generik |
| `INTERNAL_ERROR` | 500 | Kesalahan internal |

Failure code pesan (`failure_code`, tampil di detail pesan dan Webhook): `RECIPIENT_NOT_ON_WHATSAPP`, `DEVICE_UNAVAILABLE`, `DEVICE_LOGGED_OUT`, `DEVICE_DELETED`, `OUTCOME_UNKNOWN`, `PROVIDER_ERROR`, `MESSAGE_TOO_LONG`, `ACCOUNT_SUSPENDED`.

Rate limit autentikasi saat ini mengirim `Retry-After` pada `429`. Header `X-RateLimit-Limit`, `X-RateLimit-Remaining`, dan `X-RateLimit-Reset` belum diterapkan dan menjadi target modul [08-RATE-LIMIT](./feat/08-RATE-LIMIT.md).

### 2.7 Kontrak Webhook

**Envelope event:**

```json
{
  "id": "evt_01HZX...",
  "type": "message.received",
  "created_at": "2026-11-10T08:00:05Z",
  "tenant_id": "tnt_01HZX...",
  "data": {
    "message_id": "msg_01HZX...",
    "device_id": "dev_01HZX...",
    "from": "6281234567890",
    "to": "6289876543210",
    "type": "text",
    "text": "Halo, pesanan saya sudah sampai?",
    "timestamp": "2026-11-10T08:00:04Z"
  }
}
```

Untuk `message.delivered`/`message.failed`, `data` memuat `message_id`, `client_reference`, `status`, `occurred_at`, dan `failure_code` bila gagal.

**Event yang didukung:** `device.connected`, `device.disconnected`, `device.logged_out`, `device.temporary_ban`, `message.received`, `message.sent`, `message.delivered`, `message.read`, `message.failed`, `webhook.test`. Event `device.*` sudah di-emit WhatsApp engine; delivery dijalankan binary `dispatcher`.

**Header request:**

| Header | Isi |
|---|---|
| `Content-Type` | `application/json` |
| `User-Agent` | `<ProductName>-Webhook/1.0` |
| `X-Webhook-Id` | ID endpoint |
| `X-Webhook-Event-Id` | `event.id` |
| `X-Webhook-Timestamp` | Unix timestamp (detik) |
| `X-Webhook-Signature` | `v1=<hex(HMAC_SHA256(secret, timestamp + "." + raw_body))>` |
| `X-Webhook-Attempt` | Nomor percobaan |

**Verifikasi penerima:**

1. Ambil `raw_body` sebelum parsing JSON.
2. Hitung HMAC-SHA256 atas `timestamp + "." + raw_body`.
3. Bandingkan constant-time dengan `X-Webhook-Signature`.
4. Tolak bila selisih timestamp melebihi toleransi (default 5 menit).
5. Deduplikasi berdasarkan `X-Webhook-Event-Id` (pengiriman at-least-once).
6. Balas `2xx` secepat mungkin, proses secara asynchronous.

**Rotasi secret:** secret lama valid 24 jam; header dapat memuat dua signature (`v1=<baru>,v1=<lama>`).

**Ordering:** urutan antar event tidak dijamin; payload menyertakan `occurred_at` dan `sequence` (per message) bila tersedia.

### 2.8 Kontrak WebSocket

#### Device (pairing)

Endpoint: `GET /devices/:id/ws`

- Autentikasi saat handshake (cookie sesi), validasi `Origin`, dan otorisasi per device.
- Koneksi ditutup bila device bukan milik tenant pemanggil.
- Event server: `qr` (`payload`, `expires_at`), `status` (`status`, `occurred_at`), `error` (`code`, `message`).
- Heartbeat ping/pong; klien wajib reconnect dengan backoff bila koneksi terputus.
- QR tidak pernah disimpan permanen dan tidak ditulis ke log.

#### Tenant (dashboard)

Endpoint: `GET /api/v1/realtime/ws`

- Autentikasi cookie sesi + email terverifikasi; validasi `Origin`; subscribe per `tenant_id`.
- Event server:
  - `device.status` (`device_id`, `status`, `occurred_at`)
  - `device.error` (`device_id`, `code`, `message`)
  - `broadcast.updated` (`broadcast_id`, `device_id`, `status`, `total`, `queued`, `sent`, `failed`, `skipped`)
- Tidak berisi isi pesan atau path media.
- Heartbeat ping/pong; klien reconnect dengan backoff. UI memakai React Query polling jarang hanya sebagai fallback saat WS putus.
- Event `message` (chat) masih ditunda.

---

## 3. Technical Logic

### 3.1 State Machine Device

```
pending ──connect──► connecting ──► qr_pending ──scan──► connected
connected ──network lost──► disconnected ──reconnect──► connecting ──► connected
connected / disconnected ──logout event──► logged_out ──connect──► qr_pending
any ──unrecoverable──► error
any (non-deleted) ◄──► suspended (oleh admin)
```

Status hanya berubah berdasarkan event Engine atau aksi eksplisit pengguna/admin; setiap perubahan dicatat ke audit log dan memicu Webhook yang relevan.

### 3.2 Pairing

1. Backend membuat instance WhatsApp client untuk device.
2. Engine memulai koneksi dan menghasilkan QR.
3. QR dikirim ke frontend via WebSocket terautentikasi.
4. Engine menerima event pairing, menyimpan session, mencatat nomor telepon.
5. Status `qr_pending` → `connected`; event `device.connected` dibuat.

Ketentuan: QR tidak permanen dan tidak masuk log; sesi pairing memiliki timeout total lalu kembali ke `pending`; hanya satu proses pairing aktif per device.

### 3.3 Reconnect & Pemulihan Session

- Memakai session tersimpan; tidak meminta scan ulang bila session valid.
- Exponential backoff + jitter: 5s → 15s → 45s → … maksimum 10 menit.
- Batas percobaan beruntun dapat dikonfigurasi; setelah terlampaui status menjadi `error` dan tenant dinotifikasi.
- Sinyal `logged_out` menghentikan reconnect dan menetapkan status `logged_out`.
- Saat server start, device `connected`/`disconnected` dengan session valid dipulihkan bertahap (staggered) untuk menghindari lonjakan koneksi.
- Kepemilikan session memakai lease per device (`engine_instance_id`, `lease_expires_at`) sehingga satu device hanya dijalankan satu instance Engine pada satu waktu.

### 3.4 Enqueue: Transactional Outbox

- Pembuatan `message` dan `job` terjadi dalam **satu transaksi**.
- API hanya menjawab `202` setelah commit berhasil.
- Tidak ada jalur yang membuat pesan tanpa job, atau sebaliknya.
- Setelah commit, worker dapat mengambil job; kegagalan setelah commit tetap dapat dipulihkan.

### 3.5 Worker & Job Lifecycle

1. Klaim job: `SELECT … FOR UPDATE SKIP LOCKED` dengan lease `locked_by`, `locked_until`.
2. Validasi device dan tenant (aktif, tidak suspended).
3. Pastikan session aktif.
4. Tandai stage `dispatching` sebelum memanggil adapter WhatsApp.
5. Kirim melalui adapter.
6. Simpan hasil, perbarui status pesan, tandai `done`.
7. Lease kedaluwarsa → reaper memulihkan (lihat 3.7).

### 3.6 Klasifikasi Error & Retry

| Kondisi | Tindakan |
|---|---|
| Gagal jaringan sebelum request terkirim ke WhatsApp | Retry dengan backoff |
| Device `disconnected` | Tunda hingga reconnect, batas tunggu default 15 menit lalu `failed` (`DEVICE_UNAVAILABLE`) |
| Device `logged_out` / `suspended` | Hentikan; `failed` |
| Penerima tidak valid / tidak terdaftar | Tidak di-retry; `failed` |
| Rate limited oleh pacing internal | Tunda tanpa menghitung kegagalan |
| **Hasil tidak diketahui** (timeout/crash setelah request mungkin terkirim) | **Tidak di-retry otomatis**; `failed` dengan `OUTCOME_UNKNOWN`; pengguna mengirim ulang manual |

Prinsip: lebih baik gagal eksplisit daripada mengirim pesan ganda ke pelanggan (*at-most-once* untuk kasus ambigu).

### 3.7 Reaper & Pemulihan Job

- Reaper memindai job `processing` dengan lease kedaluwarsa.
- Stage belum mencapai `dispatching` → kembali ke `queued`.
- Stage sudah `dispatching` → diperlakukan `OUTCOME_UNKNOWN`.
- Job melewati batas retry → `failed`, terlihat di dashboard (alasan, jumlah percobaan, waktu), dapat dikirim ulang manual.

### 3.8 Serialisasi & Pacing per Device

- Satu pengirim aktif per device pada satu waktu.
- Urutan FIFO per device kecuali job ditunda.
- Pacing per device: jeda minimum antar-pesan + variasi acak kecil, dapat dikonfigurasi. Default plan 09: `SEND_PACE_MIN_MS=4000` + `SEND_PACE_JITTER_MS=4000` (4–8 detik/pesan/device), dicatat per instance worker sebagai waktu kirim berikutnya per device; job yang belum waktunya di-`Delay` ke waktu tersebut.
- Device berbeda diproses paralel.
- Siaran menyebar lewat `jobs.run_at` saat expand: penerima ke-i mendapat `base + i × paceMin + rand(jitter)` (pesan tunggal tetap langsung; pacing worker tetap menegakkan jeda antar-kirim aktual).
- Circuit breaker (plan 09): ≥ `SEND_PAUSE_FAILS` (default 5) kegagalan device-side beruntun (`PROVIDER_ERROR`/`DEVICE_UNAVAILABLE`) menjeda device lewat `devices.send_paused_until = now + SEND_PAUSE_MINUTES` (default 15 menit), mencatat audit `device.send_paused` (actor `system`) dan event realtime `device.send_paused`. `Claim` melewati job device yang sedang terjeda. Counter di memori per instance worker (reset saat sukses/trip); database hanya menyimpan batas jeda.

### 3.9 Backpressure

Panjang antrean `queued` per tenant dibatasi (default 1.000). Melebihi batas → `429 QUEUE_LIMIT_EXCEEDED`. Pemeriksaan dilakukan dalam transaksi enqueue agar tidak terjadi race.

### 3.10 Status Pesan & Receipt

- Status hanya bergerak maju: `queued → processing → sent → delivered → read`.
- `failed` dan `cancelled` terminal.
- Receipt tidak berurutan (mis. `read` sebelum `delivered`) diterima dan status melompat ke tertinggi tanpa mundur.
- Inbound memakai status `received`, bukan lifecycle outbound.
- HTTP `200/202` bukan bukti pesan diterima penerima; `delivered`/`read` tidak dijamin datang.
- Setiap perubahan status menulis baris ke `message_status_events` dan membuat event Webhook.

### 3.11 Idempotency

- Header `Idempotency-Key` (atau field body) pada `POST /messages`.
- Cakupan unik per tenant; masa berlaku minimal 24 jam.
- Key sama + payload sama → kembalikan respons/pesan yang sama tanpa job baru.
- Key sama + payload berbeda → `422 IDEMPOTENCY_KEY_REUSED`.
- Key sama saat request pertama masih diproses → `409 IDEMPOTENCY_IN_PROGRESS`.
- Idempotency hanya mencegah duplikasi job di sisi platform, bukan jaminan exactly-once delivery WhatsApp.

### 3.12 Pipeline Inbound

1. Engine menerima event pesan.
2. Filter: hanya chat 1:1; grup, newsletter/channel, dan Status diabaikan (tidak disimpan, tidak memicu Webhook).
3. Validasi device dan tenant.
4. Deduplikasi `(device_id, provider_message_id)`.
5. Upsert contact (simpan `jid` dan `lid` apa adanya).
6. Upsert conversation; increment `unread_count`.
7. Simpan message sebelum ack ke proses berikutnya.
8. Buat `webhook_events` dalam transaksi yang sama (outbox).

Pesan dari ponsel utama pengguna (bukan via platform) tetap disimpan sebagai `outbound` dengan `source = external_device`.

### 3.13 Identitas Kontak (JID/LID)

- Identitas utama adalah `jid`; `lid` disimpan bila ada.
- Nomor telepon hanya diisi bila pemetaan aman; jangan menebak dari LID.
- Jangan menggabungkan dua kontak hanya karena nomor sama tanpa verifikasi.
- Penggabungan kontak otomatis ditunda sampai ada bukti dari spike.

### 3.14 Webhook Dispatcher

- Event ditulis ke `webhook_events` (outbox), delivery dibuat per endpoint aktif yang berlangganan.
- Signature HMAC-SHA256 atas `timestamp + "." + raw_body`.
- Retry: exponential backoff + jitter, maksimum 5 percobaan (contoh: 30 dtk, 2 mnt, 10 mnt, 1 jam, 6 jam), timeout 10 detik.
- Sukses = `2xx`. `410 Gone` dapat menonaktifkan endpoint. `4xx` lain tetap di-retry, kecuali `400/401/403/404` berulang yang memicu penjedaan setelah ambang.
- Auto-pause setelah 50 delivery gagal beruntun + notifikasi tenant.
- Response body disimpan terpotong 2 KB; riwayat 30 hari; redeliver manual tersedia.
- At-least-once: penerima wajib idempoten via `event_id`.

Proteksi SSRF:

- HTTPS wajib di produksi.
- Resolusi DNS lalu blokir IP privat/loopback/link-local/metadata (RFC1918, 127.0.0.0/8, 169.254.0.0/16, ::1, fc00::/7) **pada saat koneksi** untuk mencegah DNS rebinding.
- Redirect dinonaktifkan atau dibatasi maksimal 3 dengan validasi ulang tiap hop.
- Batasi ukuran response dan port non-standar.
- Secret endpoint tidak pernah muncul di log.

### 3.15 Rate Limiting & Usage

| Cakupan | Batas awal |
|---|---|
| Per API Key (tulis) | 120 request/menit |
| Endpoint baca per API Key | 300 request/menit |
| Endpoint publik per IP | 300 request/menit |
| Login per IP + email | 5 gagal / 15 menit |
| Registrasi per IP | 10 / jam |
| Verifikasi OTP per IP | 30 / 15 menit |
| Kirim ulang verifikasi per IP | 5 / jam + cooldown 60 detik |
| Ubah email per user | 5 / jam |
| Lupa password per IP / email | 10 / jam / 3 per jam |
| Reset password per IP | 20 / 15 menit |
| Device per tenant | 10 |
| API key aktif per tenant | 5 |
| Endpoint webhook aktif per tenant | 3 |
| Harga pesan outbound | Rp500 per pesan (`price_per_message_idr`) |

- Limit dan harga disimpan di `system_settings` (global) dengan override per tenant di `tenant_settings` (migrasi `0011_limits.sql`), diresolusi oleh `internal/limits` (cache 30 detik per proses). Perubahan berlaku tanpa deploy; endpoint admin pada `GET/PATCH /api/v1/admin/settings` dan `PATCH /api/v1/admin/tenants/:id/settings` khusus role `super_admin` (mutasi wajib CSRF dan `reason` 10–500 yang diaudit; UI di Konsol Admin plan 05).
- Limit paket ditegakkan di service device/API key/webhook sebelum insert; melebihi batas → `422 LIMIT_REACHED` dengan pesan berisi batas dan cara menghapus data lama.
- Rate limit terdistribusi: fixed window di PostgreSQL (`rate_limit_counters`, upsert atomik) lewat `internal/limits.RateLimiter`, dipakai untuk auth, API key (bucket `apikey:<id>` tulis, `apikey:<id>:read` baca), dan IP publik (bucket `ip:<ip>`). Bucket login memakai sliding window 15 menit berbasis sub-bucket per menit. Fail-open hanya saat database limiter error (log `warn`).
- Respons limit menyertakan `X-RateLimit-Limit`, `X-RateLimit-Remaining`, `X-RateLimit-Reset`, dan `Retry-After` pada `429`. Frontend menampilkan waktu tunggu dari `Retry-After`.
- Kuota harian outbound (§revisi 2026-11-18) dibatalkan secara keputusan produk (plan 03/04). Tidak ada `DAILY_LIMIT_EXCEEDED`; `GET /usage` tidak lagi mengembalikan `outbound_limit`/`outbound_remaining`, melainkan `price_per_message_idr` ditambah estimasi biaya bulan berjalan (`outbound_month_count` = pesan outbound berhasil berstatus `sent`/`delivered`/`read` di `messages`, `cost_current_month_idr` = outbound berhasil bulan ini × harga per pesan, `month_start`) menurut zona waktu tenant; pesan `queued`/`failed` tidak termasuk. `usage_counters` tetap hanya untuk counter harian. Nilai biaya adalah estimasi pemakaian, bukan tagihan final (billing penuh plan 21).
- `rate_limit_counters` dibersihkan job retensi (jendela lebih lama dari 24 jam).

### 3.16 Normalisasi Nomor

- Target internal: E.164 tanpa `+` (contoh `6281234567890`).
- Input lokal (`08…`) dinormalisasi memakai `default_country_code` tenant (default `62`).
- Nomor yang tidak dapat dinormalisasi → `422 INVALID_PHONE_NUMBER`.
- "Tidak terdaftar di WhatsApp" bukan error HTTP, tetapi `failure_code = RECIPIENT_NOT_ON_WHATSAPP` pada pesan.

### 3.17 Retensi

Job terjadwal menghapus data sesuai tabel retensi di [ERD §9](./ERD.md). Penghapusan berjalan per batch dengan batas waktu agar tidak mengunci tabel. Metadata agregat tanpa konten dan tanpa identitas dapat dipertahankan. Implementasi: job retensi aktif dijalankan binary `worker` (`backend/internal/retention`, dikontrol `RETENTION_*`).

### 3.18 Graceful Shutdown

- API berhenti menerima request baru, menyelesaikan request berjalan.
- Worker menyelesaikan atau melepaskan job yang sedang dipegang (reset lease).
- Engine menutup koneksi WhatsApp dengan benar dan melepas lease device.
- Dispatcher menyelesaikan pengiriman aktif atau mengembalikannya ke antrean.

### 3.19 Keamanan Operasional

- Password: Argon2id, memory 64 MiB, time 3, threads 2, salt 16 byte, key 32 byte.
- Sesi login: token acak 32 byte, disimpan sebagai SHA-256; refresh rotation per `family_id`; reuse token lama mencabut seluruh family.
- OTP: 6 digit, HMAC-SHA256 dengan `OTP_PEPPER`, tidak pernah disimpan/di-log sebagai plaintext.
- Rate limit autentikasi disimpan in-memory per proses. Untuk deployment multi-instance, pindahkan ke penyimpanan bersama agar batas konsisten.
- API Key: format `sk_live_<prefix>_<secret>`, prefix disimpan polos, secret di-hash SHA-256 (entropi ≥ 128 bit) dan dibandingkan constant-time; tidak dapat ditampilkan ulang; pencabutan berlaku ≤ 1 menit.
- Session WhatsApp: skema `wa_store` dengan role berbeda, enkripsi disk/backup, akses produksi minimal, tidak pernah masuk log.
- Audit log append-only, tanpa secret, memuat actor, tenant, resource, aksi, IP, request ID.
- Webhook: validasi URL, proteksi SSRF, signature + replay protection, secret terenkripsi.

---

## 4. Non-Functional Requirements

### 4.1 Performance

| ID | Metrik | Target |
|---|---|---|
| NFR-PERF-001 | API non-pengiriman | P95 < 300 ms |
| NFR-PERF-002 | `POST /messages` hingga job tersimpan | P95 < 300 ms |
| NFR-PERF-003 | Dashboard API | P95 < 500 ms |
| NFR-PERF-004 | Webhook processing | Asynchronous |
| NFR-PERF-005 | Kapasitas awal | 1.000–10.000 pesan/hari, ± 20 device aktif |
| NFR-PERF-006 | Beban puncak desain | Burst 10× rata-rata selama 5 menit tanpa kehilangan job |

Angka adalah target desain dan harus divalidasi melalui load test. Waktu respons API tidak termasuk waktu pengiriman aktual ke WhatsApp.

### 4.2 Reliability

- NFR-REL-001: Pemulihan otomatis setelah restart (session, job, webhook delivery).
- NFR-REL-002: Status job dan pesan disimpan persisten.
- NFR-REL-003: Tidak ada kehilangan event yang sudah diterima (disimpan sebelum ack).
- NFR-REL-004: Deduplication inbound dan idempotency outbound.
- NFR-REL-005: Backup PostgreSQL harian + uji restore berkala; RPO ≤ 24 jam (turunkan dengan WAL archiving bila memungkinkan), RTO ≤ 4 jam.
- NFR-REL-006: Availability internal 99,5%/bulan, tidak termasuk gangguan WhatsApp.
- NFR-REL-007: Graceful shutdown untuk worker dan engine.

### 4.3 Security

| ID | Requirement |
|---|---|
| NFR-SEC-001 | Password hashing Argon2id |
| NFR-SEC-002 | Session aman: cookie HttpOnly/Secure/SameSite=Lax, token opaque, rotasi refresh, pencabutan server-side |
| NFR-SEC-003 | HTTPS wajib; HSTS aktif |
| NFR-SEC-004 | API Key disimpan sebagai hash |
| NFR-SEC-005 | Rate limiting dan proteksi brute force |
| NFR-SEC-006 | Webhook HMAC signature + replay protection |
| NFR-SEC-007 | Otorisasi tenant-level pada setiap query |
| NFR-SEC-008 | Validasi input dan parameterized SQL |
| NFR-SEC-009 | Secret management (tidak di repositori; environment/secret store) |
| NFR-SEC-010 | Perlindungan data session WhatsApp |
| NFR-SEC-011 | Audit logging |
| NFR-SEC-012 | Proteksi SSRF pada Webhook |
| NFR-SEC-013 | Security headers dan CORS terbatas ke origin dashboard |
| NFR-SEC-014 | Dependency scanning dan pembaruan rutin (terutama `whatsmeow`) |
| NFR-SEC-015 | WebSocket: autentikasi handshake, validasi Origin, otorisasi per device |

Session WhatsApp menyimpan kunci kriptografi yang memberi kendali penuh atas akun. Minimum: skema database terpisah dengan role berbeda, enkripsi disk/volume dan backup, akses produksi dibatasi, dan tidak pernah dicatat di log. Session, QR payload, dan kredensial tidak boleh muncul di application log.

### 4.4 Scalability

Arsitektur harus memungkinkan:

- Menambah worker.
- Memisahkan WhatsApp Engine dari API Server.
- Menjalankan beberapa instance Engine dengan lease per device (satu device = satu instance).
- Menambah Redis bila diperlukan.
- Meningkatkan kapasitas database (read replica, pooling).

MVP: satu instance Engine. Kolom `engine_instance_id` dan `lease_expires_at` sudah disiapkan agar multi-instance tidak memerlukan perubahan skema besar.

### 4.5 Maintainability

- Modular architecture dan separation of concerns.
- Interface untuk integrasi WhatsApp.
- Automated tests; migrasi database terversi.
- Dokumentasi OpenAPI dan structured logging.
- Konfigurasi melalui environment dan tabel konfigurasi.

### 4.6 Retensi Data

| Data | Retensi |
|---|---|
| Pesan | 30 hari |
| Webhook delivery history | 30 hari |
| Job selesai | 7 hari |
| Audit log | 12 bulan |
| Session login | Sesuai masa berlaku sesi |
| Data akun setelah penghapusan | Dihapus/anonymize dalam 30 hari |

Pesan yang melewati retensi dihapus permanen, termasuk dari backup sesuai siklus rotasi.

### 4.7 Compatibility & Accessibility

- Dashboard mendukung dua versi mayor terakhir Chrome, Firefox, Safari, Edge; responsif untuk tablet dan ponsel.
- WCAG 2.1 AA untuk alur utama (login, device, inbox).
- Antarmuka awal: Bahasa Indonesia dan Inggris; struktur i18n disiapkan sejak awal.

### 4.8 Privasi & Kepatuhan

- Harus tersedia Terms of Service, Acceptable Use Policy, dan Privacy Policy sebelum rilis publik: larangan spam/pesan tanpa opt-in/penipuan/konten ilegal, tanggung jawab pengguna, pernyataan bukan produk resmi Meta, hak suspend, batasan layanan gratis.
- Kepatuhan UU No. 27/2022 (PDP) dan regulasi terkait bila ada pengguna lintas negara. Konsultasi penasihat hukum.
- Platform berperan sebagai *prosesor data*; tenant sebagai *pengendali data*. Sediakan data processing terms bila diperlukan.
- Hak pengguna: ekspor data dan penghapusan akun.
- Minimisasi data; retensi sesuai 4.6; prosedur notifikasi insiden keamanan.
- Anti-abuse: rate limit, pacing, deteksi pola abuse (lonjakan pengiriman, rasio gagal tinggi, banyak penerima unik baru) dengan alert ke admin, suspend tenant/device, kanal pelaporan abuse.
- Admin tidak boleh membaca isi pesan tenant secara default; akses investigasi dibatasi, diaudit, dan tercantum di ToS.

### 4.9 Risiko & Mitigasi

| Risiko | Mitigasi |
|---|---|
| Perubahan protokol WhatsApp | Adapter berinterface, dependency di-pin, integration test akun uji, monitor rilis `whatsmeow`, prosedur update cepat |
| Pembatasan/pemblokiran akun | Rate limit per device/tenant, pacing, anti-spam policy, monitoring, suspend, peringatan saat pairing |
| Kehilangan session | Penyimpanan persisten, backup, prosedur recovery, rekonsiliasi status, notifikasi `device.logged_out` |
| Pesan ganda / hasil tidak pasti | Idempotency, stage job, dedup event, tanpa auto-retry pada hasil ambigu, kirim ulang manual dengan peringatan |
| Kebocoran data lintas-tenant | Query ber-scope tenant, FK komposit, RLS, middleware otorisasi, test lintas-tenant di CI, audit keamanan |
| Ketidakstabilan identitas JID/LID | Simpan JID dan LID asli, normalisasi hati-hati, uji pada spike, penggabungan kontak di masa depan |
| Penyalahgunaan platform (spam/phishing) | Verifikasi email, limit rendah, monitoring anti-abuse, ToS, suspend cepat, kanal laporan |
| Single VPS / single point of failure | Backup luar VPS + restore teruji, monitoring/alert, runbook, desain siap multi-instance |
| Eksposur kredensial session | Pemisahan skema/role, enkripsi disk/backup, akses minimal, tidak masuk log, evaluasi enkripsi kolom |
| Risiko hukum & kepatuhan | ToS/Privacy, konsultasi hukum, retensi, mekanisme penghapusan, disclaimer |
| Biaya operasional model gratis | Batas ketat free tier, kuota, monitoring biaya, struktur data siap paket berbayar |

---

## 5. Observability & Testing

### 5.1 Logging

Structured logging (JSON). Setiap request mencatat timestamp, level, service, request ID, method, path, status, durasi, dan IP. Setiap kegagalan juga mencatat `code` dan `error`; kegagalan 5xx/operasional memakai level `error`, sedangkan 401/403/429 memakai `warn`. Detail validasi dicatat pada field `details`. Log hanya untuk server; client tetap menerima pesan ramah pengguna sesuai [§2.4a](#24a-error-handling--logging).

Dilarang dicatat: password, API Key asli, session credentials, QR payload, secret Webhook, token verifikasi/reset, OTP, isi pesan pelanggan (kecuali diaktifkan eksplisit untuk debugging jangka pendek).

### 5.2 Metrics

Minimal: HTTP request count, error rate, latency, panjang antrean dan umur job tertua, waktu proses job, jumlah job gagal, session WhatsApp aktif, device terputus, pairing success/failure, webhook failure rate, DB connection pool, worker health, jumlah reconnect per device.

Diekspos dalam format Prometheus dan divisualisasikan (Grafana) atau minimal lewat halaman monitoring admin.

### 5.3 Alerting

Minimum: antrean menumpuk (umur job tertua > ambang), lonjakan job gagal, banyak device terputus bersamaan, error rate tinggi, kegagalan backup, disk hampir penuh, sertifikat TLS mendekati kedaluwarsa.

### 5.4 Health Check

- `/health/live` — proses berjalan.
- `/health/ready` — dependensi (database) siap menerima pekerjaan; saat ini melakukan ping database.
- Keduanya juga tersedia di `/api/v1/health/live` dan `/api/v1/health/ready` agar dapat diakses lewat proxy frontend.

### 5.5 Tracing

Request ID diteruskan API → job → worker → webhook agar satu pesan dapat ditelusuri end-to-end.

### 5.6 Strategi Testing

| Lapis | Cakupan |
|---|---|
| Unit | Validasi input, normalisasi nomor, state machine, klasifikasi error, signature |
| Integration | Repositori + PostgreSQL, enqueue transaksional, klaim `SKIP LOCKED`, reaper, webhook dispatcher |
| Contract | Keselarasan handler dengan OpenAPI; envelope dan error code |
| Tenant isolation | Setiap endpoint ber-ID resource diuji lintas-tenant → `404` |
| Failure recovery | `kill -9` worker saat memproses, lease kedaluwarsa, restart engine, session recovery |
| Load | Burst 10× rata-rata 5 menit tanpa kehilangan job; P95 sesuai §4.1 |
| Security | Secret tidak muncul di log, SSRF ditolak, rate limit, brute force, CSRF, otorisasi WebSocket |
| Manual | Pairing end-to-end dengan akun uji, receipt `sent`/`delivered`/`read`, inbox real-time |

Integration test WhatsApp memakai akun uji terpisah; test yang memerlukan protokol nyata ditandai dan tidak dijalankan di CI default.

### 5.7 Acceptance Criteria (Gate MVP)

**Authentication**

- [x] Register, verifikasi email OTP, login, refresh, logout berfungsi.
- [x] Tenant dibuat otomatis; klien tidak dapat menentukan `tenant_id`.
- [x] Password tersimpan sebagai hash Argon2id.
- [x] Login gagal berulang dibatasi.
- [x] Akun belum terverifikasi tidak dapat membuat device/API Key (`EMAIL_NOT_VERIFIED`).

**Device**

- [x] Membuat device. *(Batas device per tenant belum ditegakkan di kode saat ini.)*
- [x] QR tampil, diperbarui otomatis, pairing berhasil.
- [x] Status koneksi mengikuti event engine.
- [x] Session pulih setelah restart tanpa scan ulang.
- [x] Disconnect mempertahankan session; Logout menghapusnya.
- [x] Delete device membatalkan job tertunda dan menghapus kredensial session.
- [ ] Akses device tenant lain → `404` (diuji). *(Belum dicentang: bukti test lintas-tenant per endpoint belum diaudit di dokumen ini.)*

**Messaging**

- [x] Kirim pesan teks via dashboard dan REST API.
- [x] API mengembalikan `202` + `message_id`; pemrosesan asynchronous.
- [x] Pesan masuk 1:1 diterima, dideduplikasi, disimpan.
- [x] Status bergerak sesuai receipt dan tidak pernah mundur.
- [ ] Riwayat dapat difilter dan dipaginasi cursor. *(Paginasi page + cursor tersedia di route; status acceptance per filter belum diaudit ulang.)*
- [x] Messages (chat) menampilkan percakapan, unread count, dan dapat membalas.
- [x] Siaran multi-penerima dengan progress dan cancel.
- [ ] Request ulang dengan key sama tidak membuat pesan ganda; payload berbeda ditolak. *(Mekanisme idempotency ada di `idempotency_keys`; verifikasi acceptance belum diaudit ulang.)*

**API Key**

- [x] Key ditampilkan sekali dan dapat dipakai mengirim pesan.
- [x] Key yang dicabut langsung ditolak.
- [ ] Key tidak dapat mengakses tenant lain. *(Belum dicentang: bukti test lintas-tenant belum diaudit ulang.)*

**Webhook**

- [x] Membuat endpoint dan mengirim event uji.
- [x] `message.received` dan event status diteruskan.
- [ ] Signature + timestamp dapat diverifikasi dengan contoh kode. *(Mekanisme HMAC ada; contoh kode di dokumen ini belum ditambah.)*
- [x] Retry sesuai kebijakan (maks. 5 percobaan, backoff).
- [x] Delivery history tersedia dan redeliver manual berfungsi.
- [ ] URL internal/privat (SSRF) ditolak. *(Belum dicentang: bukti acceptance belum diaudit ulang.)*

**Rate Limit**

- [x] Rate limit API ditegakkan dengan header `X-RateLimit-*` yang benar, terdistribusi via PostgreSQL (§3.15).
- [x] Limit dapat diubah lewat konfigurasi tanpa deploy (`system_settings`/`tenant_settings`).

**Reliability**

- [ ] Job tidak hilang saat worker restart (uji `kill -9`).
- [ ] `OUTCOME_UNKNOWN` tidak menghasilkan pengiriman ganda otomatis.
- [ ] Tidak ada pengiriman paralel pada satu device.
- [ ] Backup berjalan dan restore berhasil diuji.

**Security & Observability**

- [ ] Tidak ada secret/credential/QR di log.
- [ ] Health endpoint, metrics dasar, dan alert minimum aktif.
- [ ] Security review dasar tanpa temuan kritis terbuka.

### 5.8 Definition of Done

1. Functional requirements terpenuhi.
2. Input validation tersedia.
3. Authorization dan tenant isolation diuji (termasuk lintas-tenant).
4. Error handling tersedia dengan error code terdokumentasi.
5. Logging tersedia tanpa membocorkan data sensitif.
6. Automated tests sesuai risiko fitur (unit, integration, failure path).
7. Dokumentasi OpenAPI diperbarui bila API berubah.
8. Migrasi database tersedia, dapat diulang, dan punya rencana rollback.
9. Tidak ada regresi pada fitur berjalan.
10. Fitur berjalan di lingkungan Docker.
11. Metrics/alert relevan ditambahkan untuk fitur berdampak operasional.
12. Review kode oleh minimal satu orang lain.
13. Catatan implementasi ditambahkan ke `docs/feat/`.

---

## Lampiran: Glosarium

| Istilah | Arti |
|---|---|
| Tenant | Ruang kepemilikan data satu pelanggan platform |
| Device | Satu sesi akun WhatsApp yang terhubung ke platform |
| Session | Kredensial kriptografi hasil pairing untuk koneksi ulang tanpa QR |
| Pairing | Proses menautkan WhatsApp via scan QR (Perangkat Tertaut) |
| JID / LID | Identitas pengguna WhatsApp (JID berbasis nomor; LID identitas alternatif) |
| Idempotency | Sifat request yang aman diulang tanpa efek ganda di sisi platform |
| At-least-once | Pengiriman dapat terjadi lebih dari sekali; penerima harus deduplikasi |
| At-most-once | Pengiriman maksimal sekali; lebih baik gagal daripada ganda |
| Outbox | Menyimpan event/job dalam transaksi yang sama dengan data utama agar tidak hilang |
| SSRF | Serangan yang memaksa server mengakses alamat internal melalui URL buatan penyerang |
| RLS | Row-Level Security PostgreSQL |
| RPO / RTO | Batas kehilangan data / waktu pemulihan yang dapat diterima |
| Pacing | Pengaturan jeda antar-pengiriman untuk menghindari pola tidak wajar |
