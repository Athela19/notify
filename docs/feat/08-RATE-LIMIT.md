# 08 — Rate Limiting & Usage Limit

| Atribut | Nilai |
|---|---|
| Modul | RATE |
| Prioritas | P0 |
| Status | Sebagian — rate limit autentikasi dan API key (120/menit per key) sudah berjalan di kode; kuota harian dibatalkan (keputusan 2026-11-18) dan diganti perhitungan Rp.500/pesan, tetapi pengganti itu **belum terimplementasi di kode** (plan 23) |
| Dokumen acuan | [PRD](../PRD.md) · [TRD §3.15](../TRD.md) |

## Tujuan

Membatasi penyalahgunaan dan menjaga kapasitas platform tanpa menghambat pemakaian wajar.

## Requirement

### FR-RATE-001 Rate Limit API

Berlaku per API Key dan per IP (endpoint publik). Nilai awal, dapat dikonfigurasi:

| Cakupan | Batas awal |
|---|---|
| Per API Key (semua endpoint Bearer via `Guard.SessionOrKey`) | **120 request/menit** — terverifikasi di kode: `newKeyLimiter(120, time.Minute)` di `backend/internal/apikey/service.go`, diterapkan di `backend/internal/auth/apikey.go` (`TakeAPIKeyLimit`, header `X-RateLimit-*`, `429 RATE_LIMITED` + `Retry-After`). Anggaran awal 60/menit (tulis) dan 300/menit (baca) pada tabel lama **tidak** dipakai; yang aktif adalah satu limiter 120/menit per key |
| Login per IP + email | 5 gagal / 15 menit |
| Registrasi per IP | 10 / jam |

- Respons selalu menyertakan `X-RateLimit-Limit`, `X-RateLimit-Remaining`, `X-RateLimit-Reset`, dan `Retry-After` pada `429`.

### FR-RATE-002 Perhitungan Biaya per Pesan (revisi)

- Kuota harian **dibatalkan** (keputusan produk 2026-11-18). Tidak ada `429 DAILY_LIMIT_EXCEEDED` di kode.
- Setiap pesan `outbound` **direncanakan** dihitung **Rp.500** (`price_per_message_idr` di `system_settings`, dapat diubah tanpa deploy) — **belum terimplementasi**: tidak ada tabel `system_settings`, field `price_per_message_idr`/`cost_current_month_idr` di migrasi maupun kode backend, dan kartu Total Pengeluaran di Ringkasan masih placeholder.
- Total pengeluaran bulan berjalan akan ditampilkan di Ringkasan (plan 23). Counter di `usage_counters` (migrasi `0005_usage_counters.sql`) sudah ada dan dinaikkan saat insert pesan, menjadi basis metering rencana tersebut.
- Tidak ada pembatasan jumlah pesan per hari berdasarkan paket.

### FR-RATE-003 Konfigurasi Limit

- Limit disimpan di `system_settings` (global) dengan override per tenant.
- Perubahan berlaku tanpa deploy ulang.

## Acceptance Criteria

- [x] Rate limit per API Key ditegakkan: 120/menit per key (`internal/apikey/service.go` + `internal/auth/apikey.go`), dengan header `X-RateLimit-*` dan `Retry-After` pada `429`. Rate limit per IP berlaku pada endpoint auth publik (register/login/OTP/dll., lihat Catatan Implementasi), bukan limiter IP umum untuk semua endpoint API.
- [x] Header rate limit auth (`X-RateLimit-*` + `Retry-After`) pada `429`.
- [x] Metering pesan outbound di `usage_counters` tersedia (dipakai untuk perhitungan biaya).
- [ ] Harga Rp.500/pesan dikonfigurasi di `system_settings` (plan 16/23) — belum ada di kode/migrasi.
- [ ] Total pengeluaran bulan berjalan tampil di Ringkasan (plan 23) — belum; kartu masih placeholder (`frontend/src/pages/Overview.tsx`).
- [x] Antrean penuh → `429 QUEUE_LIMIT_EXCEEDED`.
- [ ] Limit dapat diubah lewat konfigurasi tanpa deploy.
- [ ] Rate limit konsisten antar-instance (plan 16).

## Catatan Implementasi

- Rate limit in-memory di `backend/internal/auth/ratelimit.go` dan `service.go` sudah menegakkan:
  - register 10/jam per IP,
  - login 5 gagal/15 menit per IP+email,
  - verifikasi OTP 30/15 menit per IP,
  - kirim ulang verifikasi 5/jam per IP + cooldown 60 detik,
  - ubah email 5/jam per user,
  - lupa password 10/jam per IP dan 3/jam per email,
  - reset password 20/15 menit per IP.
- Respons `429` mengirim `Retry-After` plus `X-RateLimit-Limit` / `Remaining` / `Reset` pada rate limit auth.
- Rate limit per API key (120/menit) sudah ada dan in-memory: limiter dibuat di `backend/internal/apikey/service.go` (`newKeyLimiter(120, time.Minute)`, `internal/apikey/ratelimit.go`), dipanggil `Guard.SessionOrKey` di `backend/internal/auth/apikey.go` yang menulis header `X-RateLimit-Limit`/`Remaining`/`Reset` dan membalas `429 RATE_LIMITED` + `Retry-After`. `system_settings` dan konfigurasi tanpa deploy belum ada (tidak ada tabel tersebut di migrasi `0001`–`0010`).
- Tabel `usage_counters` + `GET /usage` sudah ada (modul DASH); counter dinaikkan saat insert pesan. Kuota harian **tidak** ditegakkan (dibatalkan 2026-11-18; tidak ada `DAILY_LIMIT_EXCEEDED` di kode) — `outbound_limit`/`outbound_remaining` yang masih dikembalikan `GET /usage` adalah sisa desain lama di `internal/dashboard`, bukan penolakan pengiriman. Counter menjadi basis metering rencana biaya Rp.500/pesan (plan 23, belum terimplementasi).
- Rate limit disimpan per proses; deployment multi-instance memerlukan penyimpanan bersama.
