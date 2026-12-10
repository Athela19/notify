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
| GET | `/auth/google` | publik (redirect OAuth) |
| GET | `/auth/google/callback` | publik (callback Google) |
| POST | `/auth/refresh` | publik (refresh cookie) |
| POST | `/auth/logout` | sesi |
| GET | `/auth/me` | sesi |
| PATCH | `/auth/me` | sesi |
| GET | `/auth/sessions` | sesi |
| DELETE | `/auth/sessions/:id` | sesi + CSRF |
| GET | `/tenant` | sesi |
| PATCH | `/tenant` | sesi + CSRF, email terverifikasi |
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
- [x] Akun `unverified` ditolak saat membuat device/API Key. Ditegakkan lewat `requireVerified` di `backend/internal/device/service.go` dan `backend/internal/apikey/service.go` (membalas `403 EMAIL_NOT_VERIFIED`); modul devices/API keys sudah terimplementasi.
- [x] Reset password mencabut seluruh sesi aktif (P1).
- [x] Endpoint sesi aktif dan `POST /auth/logout-all` (cabut semua sesi lain) tetap tersedia di backend; UI sesi dihapus dari Settings (keputusan 2026-12-10).
- [x] Nama workspace, timezone, dan kode negara dapat diubah dari Settings lewat modal Edit (`GET/PATCH /tenant`).

## Catatan Implementasi

### Backend

- Migrasi: `backend/migrations/0001_auth.sql` (tenants, users, auth_sessions, auth_tokens, audit_logs) dijalankan lewat `cmd/migrate up`. Sudah diterapkan ke database Neon.
- Modul: `backend/internal/auth` (`service.go`, `handler.go`, `middleware.go`, `routes.go`, `repo.go`, `password.go`, `otp.go`, `policy.go`, `ratelimit.go`, `google.go`).
- Google SSO (opsional): `GET /auth/google` → Google → `GET /auth/google/callback`. Env: `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, `GOOGLE_REDIRECT_URL` (default `{APP_BASE_URL}/api/v1/auth/google/callback`). State di cookie `notify_oauth_state`. Akun baru lewat `createUser(..., verified=true)` dengan password acak; akun lama dengan email sama di-login. Bila akun masih `unverified` saat Google claim: email diverifikasi, **password dirotasi ke nilai acak**, semua sesi dicabut, audit `auth.google_claim` (cegah squatting password). Error redirect ke `/login?error=...`. Audit: `auth.google_register`, `auth.google_login`, `auth.google_claim`.
- `auth.Guard`: mutasi tanpa `Origin` yang diizinkan ditolak; kegagalan CSRF/sesi/Origin ditulis ke `audit_logs`. `TRUSTED_PROXIES` membatasi kepercayaan `X-Forwarded-For`.
- Token akses **opaque** (32 byte acak, disimpan SHA-256), bukan JWT. Cookie:
  - `notify_at` — 15 menit, `Path=/`, HttpOnly.
  - `notify_rt` — 30 hari, `Path=/api/v1/auth`, HttpOnly, rotasi setiap refresh.
  - `notify_csrf` — non-HttpOnly untuk double-submit (`X-CSRF-Token`).
- Refresh token reuse terdeteksi lewat baris sesi yang sudah `revoked_at`/`replaced_by`; seluruh `family_id` dicabut dan dicatat sebagai `auth.refresh_reuse`.
- Argon2id: memory 64 MiB, time 3, threads 2, salt 16 byte, key 32 byte (PHC string).
- OTP 6 digit, HMAC-SHA256 dengan `OTP_PEPPER`, berlaku 10 menit, maksimal 5 percobaan, cooldown kirim ulang 60 detik. Percobaan melebihi batas membalas `429 OTP_TOO_MANY_ATTEMPTS`. OTP tidak pernah dicatat di log.
- Rate limit in-memory: register 10/jam per IP, login 5 gagal/15 menit per IP+email, verifikasi OTP 30/15 menit per IP, resend 5/jam per IP, email change 5/jam per user, forgot 10/jam per IP dan 3/jam per email, reset 20/15 menit per IP.
- Perubahan email: `PATCH /auth/me` menyimpan `pending_email`, mengirim OTP ke email baru, dan email lama tetap aktif sampai `POST /auth/verify-email` berhasil. Verifikasi email baru mencabut semua sesi lalu auto-login.
- Response `PATCH /auth/me` memuat `user`, `email_change_pending`, dan `message` yang sesuai dengan perubahan (profil, password, atau email). Frontend menampilkan `message` tersebut tanpa menggantinya dengan teks lokal.
- Reset password mencabut semua sesi. Permintaan reset selalu membalas `202` agar tidak membocorkan keberadaan email.
- SMTP memakai `net/smtp` (STARTTLS port 587 atau implicit TLS port 465) dengan timeout pengiriman 15 detik. Format `SMTP_FROM` yang disarankan adalah `Nama <email>`; bila hanya berisi nama tampilan, mailer memakai `SMTP_USERNAME` sebagai alamat pengirim.
- Template email OTP (HTML + plain text): header hanya logo gambar `{APP_BASE_URL}/logo.png` (tanpa tautan), heading + deskripsi rata kiri, kotak OTP abu-abu di tengah, teks masa berlaku + disclaimer rata kiri, tanpa tombol CTA dan tanpa garis pemisah. Footer alasan penerimaan di luar card dan rata tengah. Subject memakai `VITE_APP_NAME`. Konten menyesuaikan jenis: registrasi, ubah email, atau reset password.
- Registrasi mengirim OTP sebelum transaksi di-commit. Jika pengiriman email gagal, tenant/user/token di-rollback sehingga tidak ada akun `unverified` yang tertinggal saat response `503 EMAIL_UNAVAILABLE`. Percobaan register ulang dengan email dan password yang sama pada akun `unverified` akan mengirim ulang OTP, bukan ditolak `EMAIL_ALREADY_USED`.
- Jika `SMTP_*` kosong atau pengiriman gagal, endpoint OTP membalas `503 EMAIL_UNAVAILABLE` dengan pesan generik `Ada gangguan server, silakan hubungi admin.` dan API tetap berjalan. Penyebab asli (mis. koneksi/auth SMTP) dicatat di log bersama request ID dan operasi, tanpa OTP atau kredensial.
- Kegagalan request dicatat terpusat oleh `Handler.fail`: 5xx level `error`, 401/403/429 level `warn`, 4xx lain level `info`. Detail validasi masuk field `details`.
- Semua aksi penting ditulis ke `audit_logs` (`auth.register`, `auth.login`, `auth.logout`, `auth.email_changed`, `auth.password_reset`, `auth.refresh_reuse`, `auth.session_revoke`, `tenant.update`, dll).
- Insert audit dipusatkan di `backend/internal/audit` (`Insert`/`BestEffort`) dan dipakai oleh auth, device, whatsapp, serta tenant.
- Manajemen sesi: `GET /auth/sessions` hanya mengembalikan sesi aktif (`revoked_at IS NULL`, `refresh_expires_at > now()`) berurutan `last_used_at DESC`, dengan field `id`, `ip`, `user_agent`, `created_at`, `last_used_at`, `current`. Hash token tidak pernah dikirim. `DELETE /auth/sessions/:id` hanya mencabut baris milik user tersebut, mengembalikan `204`, dan menghapus cookie bila sesi yang dicabut adalah sesi saat ini.
- Modul `backend/internal/tenant`: `GET/PATCH /tenant`. `tenant_id` selalu diambil dari konteks sesi. Nama dinormalisasi (trim + rapikan spasi, 1–80 karakter), timezone divalidasi dengan `time.LoadLocation`, kode negara `^[0-9]{1,4}$`. PATCH tanpa perubahan menghasilkan `422 VALIDATION_ERROR`, membutuhkan email terverifikasi (`403 EMAIL_NOT_VERIFIED`), dan menulis audit `tenant.update` dengan `reason` berisi field yang berubah.
- Setiap kegagalan request autentikasi juga ditulis ke `audit_logs` dengan action `auth.<operasi>.failed`, actor `user` bila sesi tersedia atau `system` untuk request publik, serta reason `HTTP <status> <kode>`. Contoh: kegagalan SMTP saat register menghasilkan `auth.register.failed` dengan reason `HTTP 503 EMAIL_UNAVAILABLE`. Detail teknis lengkap tetap hanya ada di log terstruktur.

### Frontend

- Token desain Notify di `tailwind.config.js` + `src/index.css`; font Inter/JetBrains Mono; ikon Lucide.
- Komponen UI: shared `components/ui` (`PageTitle`, `PageHeader`, `Card`, `Input`, `Button`, `ButtonLink`, `Alert`, `Badge`, `AuthLayout`, `Layout`, `RequireAuth`). Halaman auth tidak membuat button/input/title manual.
- Halaman: `/login`, `/register`, `/verify-email`, `/forgot-password`, `/reset-password`, `/settings`.
- `AuthLayout` hanya menampilkan judul halaman di header card (Masuk, Daftar, dll). Tidak ada logo, subheader, atau elemen di luar modal. Footer tautan (mis. "Kembali ke halaman masuk") berada di dalam card. Penjelasan singkat diletakkan di atas tombol aksi.
- Login/Register menyediakan tombol Google SSO (`GoogleSignInButton`) yang mengarah ke `/api/v1/auth/google`.
- Nama aplikasi tetap dari env build-time `VITE_APP_NAME` (fallback `notify`) melalui `src/lib/env.ts` untuk logo sidebar dan teks lain di luar auth modal.
- `Input` mendukung prop `reveal` untuk tombol lihat/sembunyikan password. Dipakai di login, register, reset password, dan form password Settings.
- Placeholder email diseragamkan menjadi `nama@email.com`.
- Tidak ada teks hint di bawah input autentikasi. Instruksi singkat hanya di atas tombol, atau lewat pesan error dari backend.
- Tombol submit dinonaktifkan sampai seluruh field wajib terisi: login (email + password), register (nama + email + password), verifikasi (kode 6 digit + email dari query), lupa password (email), reset password (email + OTP + password + konfirmasi), serta form profil/email/password di Settings.
- Setelah register berhasil, pengguna diarahkan ke `/verify-email` memakai email dari response backend. Halaman verifikasi hanya menampilkan input kode OTP; email dibaca dari query dan disebutkan langsung pada deskripsi, misalnya `Masukkan 6 digit kode yang kami kirim ke email nama@email.com`. Jika login memakai akun yang belum terverifikasi (`EMAIL_NOT_VERIFIED`), pengguna juga diarahkan ke halaman verifikasi dengan konteks login dan tujuan awal (`state.next`).
- Pesan sukses/notifikasi diambil dari field `message` response backend, bukan teks yang dibuat ulang di frontend: kirim ulang verifikasi, lupa password, reset password, serta update profil/password. Pesan reset password diteruskan ke halaman login lewat state router.
- Setelah login/verifikasi berhasil, cache `me` dihapus agar data sesi diambil ulang dari `GET /auth/me`. Perubahan profil memicu refetch `me`, bukan menimpa cache dengan objek buatan frontend.
- Lupa password memakai alur yang sama: kirim kode OTP ke email, lalu atur password baru di `/reset-password`.
- `services/http.ts` menangani refresh single-flight, retry 401 sekali, dan header CSRF otomatis.
- Settings (redesign 2026-12-10): satu Card profil lebar penuh (`w-full`) hanya menampilkan 7 baris terpisah: Nama, Email, Password (tersamarkan), Bergabung sejak, Workspace, Zona waktu, dan Kode negara (baris terakhir bergaris bawah). Satu tombol "Edit" biru (`primary`) di pojok kanan bawah Card membuka satu modal (Dialog shared) berisi satu form: Nama, Email, Password baru, Password lama (wajib bila email/password berubah), Nama workspace, Zona waktu, Kode negara — dengan satu tombol "Simpan" (submit gabungan: `PATCH /auth/me` dalam satu payload bila ada perubahan profil, lalu `PATCH /tenant` bila workspace berubah); perubahan hanya lewat modal, tidak ada form simpan inline maupun tombol edit per-field. Scrollbar panel Dialog dibuat tipis.
- Sesi aktif dan audit log dihapus dari UI Settings beserta pendukung frontend-nya (`SessionsCard`, `AuditCard`, `useAuditLogs`, `services/audit`, `lib/audit`, `types/audit`, `authApi.listSessions/revokeSession/logoutAll`, `SessionInfo`, `authKeys.sessions`). Endpoint backend terkait tidak diubah: `GET/DELETE /auth/sessions`, `POST /api/v1/auth/logout-all` (`revokeOtherSessions` + audit `auth.logout_all_devices`), dan `GET /audit-logs?actor_id=`.
- `formatDateTime(value, timeZone)` di `src/lib/format.ts` memakai cache `Intl.DateTimeFormat` per timezone. `useFormatDateTime()` membaca timezone tenant dari `useMe`, sehingga tanggal di Overview, Devices, Messages, dan Siaran mengikuti workspace, bukan zona waktu browser.

### Verifikasi

```bash
cd backend
go vet ./...
go test ./...

# integrasi memakai database terpisah/Neon (membuat lalu membersihkan data uji)
# PowerShell: $env:TEST_DATABASE_URL="postgresql://..."
TEST_DATABASE_URL="postgresql://..." go test ./tests/... -run TestAuthFlowIntegration -v

cd ../frontend
npm run build
```

Integrasi diuji end-to-end: register → OTP → verifikasi → login → rotasi refresh → deteksi reuse → ubah nama → ubah email → reset password → logout.

### Audit UI � response feedback (toast)

- Response aksi tidak lagi tampil di Alert inline: gagal login/daftar/lupa-password/reset-password/verifikasi email, serta `notice` (redirect pasca-reset) dan `ssoError` (gagal SSO Google) kini tampil sebagai toast.
- Field error validasi tetap inline di input (bukan toast). Halaman `/settings` (modal Edit nama/email/password/workspace): error mutation ? toast.
