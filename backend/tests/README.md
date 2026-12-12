# Integration Tests

Folder ini berisi test HTTP/integration yang memakai beberapa package sekaligus.

- Unit test tetap berada di samping kode (`internal/<paket>/*_test.go`) karena banyak yang mengakses fungsi internal yang tidak diekspor.
- Test di folder ini hanya memakai API publik package (`auth`, `messaging`, `httpapi`, dst.).
- Setiap test membuat tenant dan datanya sendiri, lalu membersihkannya di akhir.
- DSN diambil dari `TEST_DATABASE_URL`, lalu `DATABASE_URL`. Jika keduanya kosong, helper membaca `.env` di root repo otomatis. Jadi integration test memakai database yang sama dengan aplikasi di `.env`.

Menjalankan:

Go tidak membaca `.env` otomatis, tetapi helper test di folder ini sudah membacanya. Cukup jalankan dari folder `backend`:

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

Tanpa `TEST_DATABASE_URL`/`DATABASE_URL` dan tanpa `.env`, semua test di folder ini di-skip.

Test yang tersedia:

- `TestAuthFlowIntegration` — register, verifikasi OTP, login, rotasi refresh token, ubah profil/email, reset password, dan logout (level service).
- `TestAuthHTTPIntegration` — seluruh endpoint auth via HTTP: origin/CSRF/cookie sesi, lockout login, OTP attempts & kedaluwarsa, sesi (list/revoke/logout-all), lupa/reset password, dan redirect Google saat SSO tidak terkonfigurasi.
- `TestDeviceHTTPIntegration` — CRUD perangkat, isolasi tenant, CSRF/origin, connect, soft delete, dan audit log.
- `TestDeviceWSIsolation` — penolakan origin asing dan akses WebSocket lintas-tenant.
- `TestMessagingMediaHTTPIntegration` — kirim media lewat `POST /api/v1/messages` (multipart); `media_path` relatif di `messages.content` dan absolut di payload job; akses media sendiri, isolasi tenant lain, path traversal, dan file hilang; filter riwayat, detail + status event; resend hanya untuk pesan `failed`, termasuk media; balasan percakapan dengan lampiran.
- `TestMessagingSendIdempotencyIntegration` — `Idempotency-Key` (replay identik, reuse payload berbeda, dua pengiriman konkuren), batas antrean, device tidak terhubung, teks/nomor tidak valid, device lintas tenant.
- `TestBroadcastRecipientFiltersIntegration` — filter/pencarian/paginasi penerima siaran dan isolasi tenant.
- `TestBroadcastScheduleIntegration` — siaran terjadwal (create/update/cancel, `ProcessDue`, balapan dua proses tanpa kirim ganda, terjadwal terlewat) pada level service.
- `TestSendPacingIntegration` — penyebaran `run_at` job siaran dan penahanan `Claim` saat device di-pause circuit breaker.
- `TestAPIKeyHTTPIntegration` — siklus hidup API key, scope, bearer lintas tenant, header rate limit, revoke.
- `TestWebhookHTTPIntegration` — CRUD endpoint webhook, validasi URL/event, secret sekali tampil, test event, deliveries, redeliver, rotasi secret, isolasi tenant semua route ber-ID, batas endpoint aktif, audit.
- `TestAdminConsoleIntegration` — konsol super admin: bootstrap, suspend tenant beralasan, override limit, audit lintas tenant.
- `TestTenantAndSessionIntegration` — profil tenant dan manajemen sesi pada level service.
- `TestDashboardUsageIntegration` — biaya bulan berjalan `GET /usage` pada level service (timezone tenant, status terhitung, decoy counter).
- `TestMarkReadPublishesConversationUpdatedIntegration` — mark-read: unread→0, event `conversation.updated`, command `mark_read`, dan idempotensi panggilan kedua.
- `TestMetaIntegration` — referensi statis `GET /api/v1/meta`.
- `TestOpenAPICoversActualRoutes` — spec OpenAPI memuat seluruh route aktual tanpa route fiktif (statis, tidak butuh DB).

DB-gated unit test di samping kode (`internal/<paket>/*_test.go`, mis. dispatcher webhook, worker/queue, retensi, lease engine, Google SSO, cancel-on-delete device) memakai `TEST_DATABASE_URL` dari environment dan di-skip bila kosong — lihat aturan di bawah.

## Aturan pembuatan test

Aturan lengkap ada di `docs/AGENT.md` §6 ("Aturan pembuatan test"). Ringkasannya untuk folder ini:

- Integration test **baru selalu berada di folder ini** dan hanya memakai API publik package. Unit test white-box yang membutuhkan akses internal tetap di samping kode produksi (`internal/<paket>/*_test.go`) — jangan membuat folder test baru di tempat lain.
- Setiap test membuat tenant dan datanya sendiri (email/bucket unik per run) dan membersihkannya lewat `cleanupTenant`; kegagalan cleanup harus menggagalkan test, tidak boleh ditelan.
- Wajib menguji isolasi tenant (`404`) untuk setiap endpoint ber-ID, jalur negatif dan kondisi batas, bukan hanya happy path.
- Hindari ketergantungan pada waktu nyata (jendela fixed-window rate limit, kedaluwarsa): bekukan jam, seed counter, atau geser timestamp secara eksplisit — jangan memutar ratusan request dalam satu test.
- Assertion harus memvalidasi body dan keadaan DB, bukan hanya status HTTP; jangan membuat test tautologis yang menyalin logika produksi.
- CI (`.github/workflows/ci.yml`) selalu menyediakan `TEST_DATABASE_URL` dari service Postgres dan menjalankan migrasi terlebih dahulu, sehingga test di folder ini tidak pernah di-skip di CI.
