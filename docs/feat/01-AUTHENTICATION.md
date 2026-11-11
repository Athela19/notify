# 01 — Authentication

| Atribut | Nilai |
|---|---|
| Modul | AUTH |
| Prioritas | P0 (reset password: P1) |
| Status | Selesai — backend dan frontend |
| Dokumen acuan | [PRD](../PRD.md) · [TRD](../TRD.md) · [ERD](../ERD.md) · [DESIGN](../DESIGN.md) |

## Tujuan

Mengelola identitas pengguna: registrasi, verifikasi email, login/logout, profil, dan reset password. Setiap akun baru otomatis memiliki satu tenant.

## Requirement

### FR-AUTH-001 Registrasi

- Input: `name`, `email`, `password`.
- Email valid dan unik (case-insensitive).
- Password minimal 10 karakter dan tidak ada di daftar password umum; disimpan dengan Argon2id.
- Setiap akun baru otomatis memiliki satu tenant. Client **tidak boleh** mengirim `tenant_id`.
- Akun berstatus `unverified` sampai email diverifikasi; akun `unverified` tidak dapat membuat device atau API Key.

### FR-AUTH-002 Login

- Validasi kredensial lalu buat sesi: cookie `HttpOnly`, `Secure`, `SameSite=Lax`, disimpan server-side agar dapat dicabut.
- Pesan error tidak membedakan "email tidak ada" dan "password salah".
- Rate limit login per kombinasi IP + email: 5 gagal / 15 menit.
- Perlindungan CSRF untuk endpoint berbasis cookie.

### FR-AUTH-003 Logout

Sesi dicabut di server (`revoked_at`), bukan hanya menghapus cookie.

### FR-AUTH-004 Profil

- Pengguna dapat melihat dan memperbarui nama.
- Perubahan email dan password memerlukan konfirmasi password saat ini.

### FR-AUTH-005 Verifikasi Email

- Token sekali pakai, disimpan sebagai hash, masa berlaku terbatas.
- Dapat meminta kirim ulang dengan rate limit.
- Setelah verifikasi: `email_verified_at` terisi, status `active`.

### FR-AUTH-006 Reset Password (P1)

- Token sekali pakai, masa berlaku singkat.
- Mencabut seluruh sesi aktif setelah password diganti.
- Respons permintaan reset tidak membocorkan keberadaan email.

### FR-AUTH-007 Status Akun

Akun/tenant dapat berstatus `active`, `suspended`, `unverified`. Tenant `suspended` tidak dapat mengirim pesan; Webhook dan device-nya dijeda.

## Kontrak API

| Method | Endpoint | Auth |
|---|---|---|
| POST | `/auth/register` | publik |
| POST | `/auth/login` | publik |
| POST | `/auth/refresh` | publik (refresh cookie) |
| POST | `/auth/logout` | sesi |
| GET | `/auth/me` | sesi |
| PATCH | `/auth/me` | sesi |
| POST | `/auth/verify-email` | publik |
| POST | `/auth/resend-verification` | publik |
| POST | `/auth/forgot-password` | publik (P1) |
| POST | `/auth/reset-password` | publik (P1) |

Error terkait: `VALIDATION_ERROR`, `INVALID_BODY`, `INVALID_CREDENTIALS`, `EMAIL_ALREADY_USED`, `INVALID_OTP`, `OTP_TOO_MANY_ATTEMPTS`, `UNAUTHORIZED`, `FORBIDDEN`, `ACCOUNT_SUSPENDED`, `EMAIL_NOT_VERIFIED`, `RATE_LIMITED`, `EMAIL_UNAVAILABLE`.

## Acceptance Criteria

- [x] Register, verifikasi email, login, logout berfungsi.
- [x] Tenant dibuat otomatis dalam transaksi yang sama dengan user; `tenant_id` dari klien diabaikan.
- [x] Password tersimpan sebagai hash Argon2id, tidak pernah di log.
- [x] Login gagal berulang dibatasi dan respons tidak membocorkan keberadaan email.
- [ ] Akun `unverified` ditolak saat membuat device/API Key. *(Menunggu modul devices/API keys.)*
- [x] Reset password mencabut seluruh sesi aktif (P1).

## Catatan Implementasi

### Backend

- Migrasi: `backend/migrations/0001_auth.sql` (tenants, users, auth_sessions, auth_tokens, audit_logs) dijalankan lewat `cmd/migrate up`. Sudah diterapkan ke database Neon.
- Modul: `backend/internal/auth` (`service.go`, `handler.go`, `middleware.go`, `routes.go`, `repo.go`, `password.go`, `otp.go`, `policy.go`, `ratelimit.go`).
- Token akses **opaque** (32 byte acak, disimpan SHA-256), bukan JWT. Cookie:
  - `wanot_at` — 15 menit, `Path=/`, HttpOnly.
  - `wanot_rt` — 30 hari, `Path=/api/v1/auth`, HttpOnly, rotasi setiap refresh.
  - `wanot_csrf` — non-HttpOnly untuk double-submit (`X-CSRF-Token`).
- Refresh token reuse terdeteksi lewat baris sesi yang sudah `revoked_at`/`replaced_by`; seluruh `family_id` dicabut dan dicatat sebagai `auth.refresh_reuse`.
- Argon2id: memory 64 MiB, time 3, threads 2, salt 16 byte, key 32 byte (PHC string).
- OTP 6 digit, HMAC-SHA256 dengan `OTP_PEPPER`, berlaku 10 menit, maksimal 5 percobaan, cooldown kirim ulang 60 detik. Percobaan melebihi batas membalas `429 OTP_TOO_MANY_ATTEMPTS`. OTP tidak pernah dicatat di log.
- Rate limit in-memory: register 10/jam per IP, login 5 gagal/15 menit per IP+email, verifikasi OTP 30/15 menit per IP, resend 5/jam per IP, email change 5/jam per user, forgot 10/jam per IP dan 3/jam per email, reset 20/15 menit per IP.
- Perubahan email: `PATCH /auth/me` menyimpan `pending_email`, mengirim OTP ke email baru, dan email lama tetap aktif sampai `POST /auth/verify-email` berhasil. Verifikasi email baru mencabut semua sesi lalu auto-login.
- Reset password mencabut semua sesi. Permintaan reset selalu membalas `202` agar tidak membocorkan keberadaan email.
- SMTP memakai `net/smtp` (STARTTLS port 587 atau implicit TLS port 465). Jika `SMTP_*` kosong atau pengiriman gagal, endpoint OTP membalas `503 EMAIL_UNAVAILABLE` dengan pesan generik `Ada gangguan server, silakan hubungi admin.` dan API tetap berjalan. Penyebab asli (mis. koneksi/auth SMTP) dicatat di log bersama request ID dan operasi, tanpa OTP atau kredensial.
- Kegagalan request dicatat terpusat oleh `Handler.fail`: 5xx level `error`, 401/403/429 level `warn`, 4xx lain level `info`. Detail validasi masuk field `details`.
- Semua aksi penting ditulis ke `audit_logs` (`auth.register`, `auth.login`, `auth.logout`, `auth.email_changed`, `auth.password_reset`, `auth.refresh_reuse`, dll).

### Frontend

- Token desain Wanot di `tailwind.config.js` + `src/index.css`; font Inter/JetBrains Mono; ikon Lucide.
- Komponen UI: `Button`, `Input`, `Card`, `Alert`, `Badge`, `AuthLayout`, `Layout` (sidebar 248px, collapsed 72px, drawer mobile), `RequireAuth`.
- Halaman: `/login`, `/register`, `/verify-email`, `/forgot-password`, `/reset-password`, `/settings`.
- `services/http.ts` menangani refresh single-flight, retry 401 sekali, dan header CSRF otomatis.
- Settings mencakup ubah nama, ubah email (dengan OTP), ubah password, dan info workspace.

### Verifikasi

```bash
cd backend
go vet ./...
go test ./...

# integrasi memakai database terpisah/Neon (membuat lalu membersihkan data uji)
# PowerShell: $env:TEST_DATABASE_URL="postgresql://..."
TEST_DATABASE_URL="postgresql://..." go test ./internal/auth -run TestAuthFlowIntegration -v

cd ../frontend
npm run build
```

Integrasi diuji end-to-end: register → OTP → verifikasi → login → rotasi refresh → deteksi reuse → ubah nama → ubah email → reset password → logout.
