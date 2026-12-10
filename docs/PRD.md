# PRD — Notify (WhatsApp Notification & Messaging Gateway)

| Atribut | Nilai |
|---|---|
| **Versi** | 2.1 |
| **Status** | Implementasi bertahap — modul inti (auth, device, messaging, queue, API key, webhook, audit, dashboard) sudah berjalan; admin & scheduler masih roadmap |
| **Tipe Produk** | SaaS Platform (multi-tenant) |
| **Backend** | Go (modular monolith) |
| **Frontend** | React + Vite + TypeScript |
| **Database** | PostgreSQL |
| **Integrasi WhatsApp** | `go.mau.fi/whatsmeow` (protokol WhatsApp Web, tidak resmi) |
| **Model Bisnis** | Gratis (MVP) |
| **Deployment Awal** | Single VPS |

**Dokumen terkait:** [TRD](./TRD.md) · [ERD](./ERD.md) · [DESIGN](./DESIGN.md) · [CLAUDE](./CLAUDE.md) · [AGENT](./AGENT.md) · [Spesifikasi fitur](./feat/)

> **Status implementasi:** modul `AUTH` sudah berjalan end-to-end. Modul `DEV` (CRUD + pairing QR + lifecycle) sudah ada tanpa limit device yang ditegakkan. Modul `MSG` (chat teks & media, riwayat, detail, resend, siaran), `QUEUE` (worker + WhatsApp engine), `API` (API Key + OpenAPI/Swagger), `WEB` (webhook endpoint + delivery), `AUDIT`, dan dashboard sudah berjalan. Yang masih roadmap/spesifikasi: `ADM` (manajemen tenant oleh Super Admin), `RATE` lanjutan (header `X-RateLimit-*`), dan pesan terjadwal (scheduler). Dashboard (`frontend/src/pages`) menampilkan Overview, Devices, Messages, MessageHistory, Broadcast, ApiKeys, Webhooks, dan Settings, plus halaman auth (Login, Register, VerifyEmail, ForgotPassword, ResetPassword). Sidebar tidak memiliki link Swagger/Dokumentasi API; Swagger UI hanya tersedia di `/swagger/` dari backend (bila `SWAGGER_ENABLED`).

---

## 1. Deskripsi Singkat

WhatsApp Notification & Messaging Gateway adalah platform SaaS yang memungkinkan pengguna menghubungkan akun WhatsApp melalui **QR Code**, mengirim dan menerima pesan, serta mengintegrasikannya dengan aplikasi eksternal melalui **REST API** dan **Webhook** — tanpa perlu mengimplementasikan protokol WhatsApp sendiri.

Platform menyediakan dua jalur interaksi:

1. **Dashboard** — mengelola device, melihat percakapan, mengirim pesan, memantau status.
2. **REST API + Webhook** — integrasi terprogram dengan aplikasi eksternal.

Contoh penggunaan: notifikasi transaksi/e-commerce, ERP/CRM, sistem informasi sekolah, manajemen donasi, aplikasi internal, customer service sederhana.

> Layanan ini memakai protokol WhatsApp Web **tidak resmi**. Produk bukan produk Meta/WhatsApp dan tidak menjamin akun pengguna bebas pembatasan atau blokir.

---

## 2. Tujuan Produk

### 2.1 Visi

Menjadi platform WhatsApp Gateway yang sederhana, andal, dan mudah diintegrasikan oleh developer maupun pelaku bisnis.

### 2.2 Tujuan

1. Menyediakan WhatsApp Gateway berbasis QR Code.
2. Mendukung banyak tenant dalam satu platform dengan isolasi data yang terbukti.
3. Memungkinkan setiap tenant mengelola beberapa device WhatsApp.
4. Menyediakan REST API konsisten dan terdokumentasi.
5. Mendukung komunikasi dua arah (kirim dan terima).
6. Menyediakan antrean pengiriman yang tahan restart.
7. Menyediakan riwayat pesan dan status pengiriman.
8. Menyediakan Webhook real-time dengan signature dan retry.
9. Memiliki arsitektur yang dapat ditingkatkan kapasitasnya tanpa perombakan besar.

### 2.3 Metrik Keberhasilan (MVP)

| Area | Metrik | Target |
|---|---|---|
| Aktivasi | Tenant baru berhasil pairing device pertama dalam 24 jam | ≥ 60% |
| Aktivasi | Median waktu register → pesan pertama terkirim | < 10 menit |
| Pairing | Berhasil pada percobaan scan pertama | ≥ 90% |
| Session | Device pulih otomatis setelah restart tanpa scan ulang | ≥ 99% (session valid) |
| Pengiriman | Median `queued → sent` kondisi normal | < 5 detik |
| Webhook | Delivery sukses pada percobaan pertama | ≥ 95% |
| Keamanan | Insiden akses lintas-tenant | 0 |
| Kualitas | Job hilang akibat restart worker | 0 |

### 2.4 Prinsip Produk

- **Reliability** — pesan dan event diproses dengan mekanisme yang dapat dipulihkan.
- **Security** — data, API Key, dan session WhatsApp dilindungi.
- **Tenant Isolation** — pengguna hanya mengakses resource miliknya.
- **Scalability** — arsitektur memungkinkan penambahan worker dan WhatsApp Engine.
- **Maintainability** — business logic tidak bergantung langsung pada library WhatsApp.
- **Developer Experience** — API konsisten, terdokumentasi, mudah dicoba.
- **Honesty about guarantees** — tidak menjanjikan exactly-once delivery, akun bebas banned, atau status resmi Meta.

---

## 3. Target User

### 3.1 Persona

**A. Software Developer** — mengintegrasikan WhatsApp ke aplikasi yang sedang dibangun.

- Membuat API Key untuk mengirim pesan terprogram.
- Mengulang request dengan aman (idempotency) saat timeout.
- Menerima pesan masuk dan status pengiriman lewat Webhook yang dapat diverifikasi.
- Melihat riwayat delivery Webhook untuk debugging.
- Membaca dokumentasi API dengan contoh kode.

**B. Business Owner** — memakai WhatsApp untuk komunikasi pelanggan tanpa coding.

- Menghubungkan nomor WhatsApp via scan QR.
- Melihat pesan masuk dan membalas dari dashboard.
- Mengetahui status pesan: terkirim, diterima, atau gagal.

**C. System Administrator (Super Admin)** — mengelola platform.

- Melihat seluruh tenant dan menonaktifkan yang menyalahgunakan layanan.
- Memantau device terputus dan panjang antrean.
- Mengatur batas penggunaan tanpa deploy ulang.

### 3.2 Role

| Role | Hak Akses |
|---|---|
| Super Admin | Mengelola seluruh platform (user, tenant, monitoring, limit) |
| User | Mengelola resource milik tenant sendiri |

Pada MVP setiap akun memiliki **satu tenant utama** (1 user : 1 tenant). Struktur data tetap memungkinkan multi-user per tenant dan role tenant (owner/member) di masa depan melalui `tenant_members`.

### 3.3 Batas Free Tier

| Resource | Batas |
|---|---|
| Device | 2 per tenant |
| API Keys | 5 per tenant |
| Webhook Endpoints | 3 per tenant |
| Retensi pesan | 30 hari |
| Pesan outbound | Tidak dibatasi kuota harian (keputusan produk 2026-11-18: kuota harian dibatalkan, diganti hitungan Rp500/pesan outbound). Catatan: implementasi pricing Rp500/pesan belum terverifikasi berjalan — ini keputusan produk, bukan klaim sudah diimplementasikan |
| Antrean | 1.000 job queued per tenant |
| Siaran / Scheduler | Tidak tersedia |

Limit pada tabel di atas adalah batas desain free tier. Saat ini limit device belum ditegakkan di kode; tabel konfigurasi/`system_settings` belum ada di migrasi (lihat ERD). Tidak ada limit yang menjamin akun WhatsApp bebas pembatasan.

---

## 4. Spesifikasi Fitur

Detail setiap fitur (requirement, aturan, acceptance criteria) berada di folder [`feat/`](./feat/).

### 4.1 Daftar Fitur MVP

| Modul | Fitur | Prioritas | Detail |
|---|---|---|---|
| AUTH | Register, Login, Logout | P0 | [01-AUTHENTICATION.md](./feat/01-AUTHENTICATION.md) |
| AUTH | Verifikasi email | P0 | [01-AUTHENTICATION.md](./feat/01-AUTHENTICATION.md) |
| AUTH | Reset password | P1 | [01-AUTHENTICATION.md](./feat/01-AUTHENTICATION.md) |
| DASH | Overview dan statistik | P0 | [02-DASHBOARD.md](./feat/02-DASHBOARD.md) |
| DASH | Recent activity | P0 | [02-DASHBOARD.md](./feat/02-DASHBOARD.md) |
| DEV | Add device | P0 | [03-DEVICE.md](./feat/03-DEVICE.md) |
| DEV | QR Code pairing | P0 | [03-DEVICE.md](./feat/03-DEVICE.md) |
| DEV | Connection status & state machine | P0 | [03-DEVICE.md](./feat/03-DEVICE.md) |
| DEV | Reconnect / Disconnect / Logout / Delete | P0 | [03-DEVICE.md](./feat/03-DEVICE.md) |
| MSG | Kirim pesan teks | P0 | [04-MESSAGING.md](./feat/04-MESSAGING.md) |
| MSG | Terima pesan teks | P0 | [04-MESSAGING.md](./feat/04-MESSAGING.md) |
| MSG | Riwayat pesan | P0 | [04-MESSAGING.md](./feat/04-MESSAGING.md) |
| MSG | Conversation inbox | P0 | [04-MESSAGING.md](./feat/04-MESSAGING.md) |
| MSG | Image dan document | P1 | [04-MESSAGING.md](./feat/04-MESSAGING.md) |
| MSG | Siaran | P2 | [04-MESSAGING.md](./feat/04-MESSAGING.md) |
| MSG | Scheduled message | P2 | [04-MESSAGING.md](./feat/04-MESSAGING.md) |
| API | Create & revoke API Key | P0 | [05-API-KEY.md](./feat/05-API-KEY.md) |
| API | Send message endpoint | P0 | [05-API-KEY.md](./feat/05-API-KEY.md) |
| API | Dokumentasi API (OpenAPI) | P0 | [05-API-KEY.md](./feat/05-API-KEY.md) |
| WEB | Configure endpoint | P0 | [06-WEBHOOK.md](./feat/06-WEBHOOK.md) |
| WEB | Incoming message event | P0 | [06-WEBHOOK.md](./feat/06-WEBHOOK.md) |
| WEB | Message status event | P0 | [06-WEBHOOK.md](./feat/06-WEBHOOK.md) |
| WEB | Test endpoint | P0 | [06-WEBHOOK.md](./feat/06-WEBHOOK.md) |
| QUEUE | Message queue & worker | P0 | [07-QUEUE.md](./feat/07-QUEUE.md) |
| RATE | Rate limiting & usage limit | P0 | [08-RATE-LIMIT.md](./feat/08-RATE-LIMIT.md) |
| SYS | Tenant isolation | P0 | [TRD §1.5](./TRD.md) |
| SYS | Data retention job | P0 | [TRD §3.17](./TRD.md) |
| ADM | User/tenant management (suspend/aktifkan) | P1 | [09-ADMIN.md](./feat/09-ADMIN.md) |
| ADM | System monitoring | P1 | [09-ADMIN.md](./feat/09-ADMIN.md) |
| AUDIT | Audit log | P0 | [10-AUDIT-LOG.md](./feat/10-AUDIT-LOG.md) |

> **P0** wajib untuk MVP. **P1** setelah fitur inti stabil. **P2** pengembangan lanjutan.
>
> Implementasi saat ini mencakup seluruh baris `AUTH` (reset password P1 sudah tersedia), `DEV`, `MSG`, `QUEUE`, `API` (API Key + OpenAPI/Swagger di `/swagger/`), `WEB`, `AUDIT`, dan dashboard. Baris `ADM`, `RATE` lanjutan, dan `MSG` scheduled message masih roadmap/belum dikerjakan. Kirim pesan ke nomor baru hanya dari compose manual (keputusan produk 2026-11-18, plan 10).

### 4.2 Out of Scope (MVP)

- WhatsApp Business Cloud API resmi.
- Chatbot builder dan AI chatbot.
- Campaign management dan segmentasi siaran.
- Integrasi pembayaran dan subscription billing.
- Team-based customer service dan assignment percakapan.
- Contact CRM lanjutan.
- Aplikasi mobile.
- White-label.
- Pesan grup, newsletter/channel, dan WhatsApp Status.

Arsitektur boleh menyiapkan fitur di atas, tetapi implementasinya tidak boleh menambah kompleksitas MVP tanpa kebutuhan nyata.

---

## 5. Flow Kerja Aplikasi

### 5.1 Registrasi & Onboarding

1. Pengguna membuka website, memilih Register.
2. Mengisi nama, email, password.
3. Backend memvalidasi, membuat `tenant` aktif dan `user` berstatus `unverified` dalam satu transaksi.
4. Sistem mengirim kode OTP 6 digit ke email. OTP berlaku 10 menit, maksimum 5 percobaan, dan dapat dikirim ulang setelah 60 detik.
5. Pengguna memasukkan kode. Setelah berhasil, `email_verified_at` terisi, status menjadi `active`, dan pengguna otomatis login.
6. Akun `unverified` tidak dapat membuat device atau API Key.

### 5.1a Profil, Email, dan Password

1. Pengguna membuka Settings untuk mengubah nama.
2. Perubahan email memerlukan password saat ini. Sistem menyimpan `pending_email`, mengirim OTP ke email baru, dan email lama tetap aktif sampai kode diverifikasi.
3. Setelah email baru diverifikasi, seluruh sesi dicabut dan pengguna otomatis login dengan email baru.
4. Perubahan password memerlukan password saat ini, mencabut seluruh sesi lain, dan mempertahankan sesi yang sedang dipakai.

### 5.1b Lupa Password

1. Pengguna meminta reset dari halaman lupa password.
2. Respons selalu sama agar keberadaan email tidak bocor.
3. Jika email terdaftar, sistem mengirim OTP reset password (berlaku 10 menit).
4. Pengguna memasukkan OTP dan password baru. Seluruh sesi aktif dicabut.

### 5.2 Menghubungkan WhatsApp

1. Devices → Add Device, masukkan nama (cek limit device).
2. Pengguna menyetujui peringatan risiko penggunaan (sekali per tenant).
3. Pengguna menekan Connect; Engine memulai koneksi.
4. QR dikirim via WebSocket dan diperbarui otomatis sampai discan.
5. Pengguna scan dari WhatsApp → Perangkat Tertaut.
6. Engine menerima event pairing, menyimpan session, mencatat nomor telepon.
7. Status menjadi `connected`; event `device.connected` dikirim ke Webhook.
8. QR kedaluwarsa/gagal → pengguna dapat meminta QR baru.

### 5.3 Kirim Pesan

1. Pengguna memakai dashboard atau REST API (dengan `Idempotency-Key`).
2. Backend memvalidasi tenant, device, nomor, limit, dan ukuran pesan.
3. Backend membuat `message` + `job` dalam satu transaksi (*transactional outbox*).
4. API menjawab `202 Accepted` dengan `message_id` dan status `queued`.
5. Worker mengambil job sesuai urutan FIFO per device.
6. Engine mengirim pesan ke WhatsApp.
7. Status diperbarui `sent → delivered → read`; setiap perubahan memicu Webhook.
8. Pengguna melihat hasil di dashboard atau `GET /messages/:id`.

### 5.4 Terima Pesan

1. Kontak mengirim pesan ke nomor pengguna.
2. Engine menerima event, backend memvalidasi device dan tenant.
3. Pesan dideduplikasi berdasarkan `(device_id, provider_message_id)`.
4. Pesan disimpan; `conversation` dan `unread_count` diperbarui.
5. Event `message.received` dibuat dan dijadwalkan ke Webhook.
6. Pesan tampil real-time di inbox.

### 5.5 Device Terputus

1. Koneksi terputus → status `disconnected`, event `device.disconnected`.
2. Engine melakukan reconnect dengan exponential backoff + jitter.
3. Job outbound tertunda sampai batas waktu tunggu (default 15 menit).
4. Pulih → pengiriman dilanjutkan.
5. `logged_out` → job tertunda ditandai `failed`, event `device.logged_out`, pengguna diminta pairing ulang.

### 5.6 Alur End-to-End

```
Dashboard / API Client
        │  (cookie sesi atau Bearer API Key)
        ▼
   Go API Server ──► PostgreSQL (message + job, satu transaksi)
        │                    │
        │                    ▼
        │              Queue Worker ──► WhatsApp Engine (whatsmeow)
        │                    │                    │
        │                    │◄── status/receipt ─┘
        │                    ▼
        └──────────► Webhook Dispatcher ──► Endpoint tenant
                             │
                             ▼
                   webhook_deliveries (riwayat + retry)
```

Pembaruan real-time ke dashboard (status device, pesan baru, QR) memakai WebSocket dengan fallback polling dan reconnect otomatis.

Untuk urutan status, aturan retry, dan kontrak API, lihat [TRD](./TRD.md).
