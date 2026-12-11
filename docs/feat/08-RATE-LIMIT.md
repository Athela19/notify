# 08 — Rate Limiting & Usage Limit

| Atribut | Nilai |
|---|---|
| Modul | RATE |
| Prioritas | P0 |
| Status | Selesai (plan 03) — limit paket, harga per pesan terkonfigurasi, dan rate limit terdistribusi berbasis PostgreSQL sudah berjalan di kode |
| Dokumen acuan | [PRD](../PRD.md) · [TRD §3.15](../TRD.md) · [Plan 03](../plan/03-usage-limits.md) |

## Tujuan

Membatasi penyalahgunaan dan menjaga kapasitas platform tanpa menghambat pemakaian wajar, dengan limit yang dapat diubah lewat konfigurasi tanpa deploy ulang.

## Requirement

### FR-RATE-001 Rate Limit API

Berlaku per API key, per IP (endpoint publik), dan per bucket auth. Nilai awal, dapat dikonfigurasi:

| Cakupan | Batas awal | Bucket |
|---|---|---|
| Per API Key (tulis, via `Guard.SessionOrKey`) | **120 request/menit** | `apikey:<id>` |
| Per API Key (baca: GET/HEAD) | **300 request/menit** | `apikey:<id>:read` |
| Endpoint publik per IP (handler auth) | **300 request/menit** | `ip:<ip>` |
| Login per IP + email | 5 gagal / 15 menit | `login:<ip>|<email>` |
| Registrasi per IP | 10 / jam | `register:<ip>` |
| Verifikasi OTP per IP | 30 / 15 menit | `otp:<ip>` |
| Kirim ulang verifikasi per IP | 5 / jam + cooldown 60 detik | `resend-ip:<ip>` |
| Ubah email per user | 5 / jam | `email-change:<user>` |
| Lupa password per IP / email | 10 / jam / 3 per jam | `forgot-ip:<ip>` / `forgot:<email>` |
| Reset password per IP | 20 / 15 menit | `reset:<ip>` |
| Google SSO per IP | 20 / 15 menit | `google:<ip>` |

- Respons menyertakan `X-RateLimit-Limit`, `X-RateLimit-Remaining`, `X-RateLimit-Reset`, dan `Retry-After` pada `429`.
- Frontend menampilkan waktu tunggu dari header `Retry-After` pada error 429.

### FR-RATE-002 Perhitungan Biaya per Pesan

- Kuota harian **dibatalkan** (keputusan produk 2026-11-18). Tidak ada `429 DAILY_LIMIT_EXCEEDED` di kode maupun kontrak API.
- Harga per pesan outbound disimpan sebagai `price_per_message_idr` di `system_settings` (default **500**) dan dapat dioverride per tenant. Resolver: `limits.Service.PricePerMessageIDR(ctx)` / `PricePerMessageIDRForTenant(ctx, tenantID)`.
- `GET /api/v1/usage` mengembalikan `price_per_message_idr` (dan tidak lagi `outbound_limit`/`outbound_remaining`). Perhitungan total pengeluaran bulan berjalan dikerjakan di plan 04.
- Counter di `usage_counters` tetap dinaikkan saat enqueue/pesan masuk untuk counter harian di `GET /usage`; estimasi biaya bulan berjalan (plan 04) dihitung dari pesan outbound berhasil (`sent`/`delivered`/`read`) di `messages`, bukan dari counter ini.

### FR-RATE-003 Konfigurasi Limit

- Limit disimpan di `system_settings` (global) dengan override per tenant di `tenant_settings` (migrasi `0011_limits.sql`). Resolver `internal/limits` memakai cache 30 detik per proses dan invalidasi setelah update lewat service.
- Endpoint konfigurasi (khusus role `super_admin`; mutasi wajib CSRF): `GET /api/v1/admin/settings`, `PATCH /api/v1/admin/settings`, `PATCH /api/v1/admin/tenants/:id/settings`. UI admin dikerjakan di plan 05.

### FR-RATE-004 Limit Paket

Ditegakkan di service masing-masing sebelum insert, dengan advisory lock per tenant agar request paralel tidak melewati batas:

| Resource | Batas awal | Kunci |
|---|---|---|
| Device per tenant | 10 | `device_limit` |
| API key aktif per tenant | 5 | `apikey_active_limit` |
| Endpoint webhook aktif per tenant | 3 | `webhook_endpoint_limit` |

- Melebihi batas → `422 LIMIT_REACHED` dengan pesan yang menyebut batas dan cara menghapus/me-nonaktifkan data lama. Webhook: pengaktifan kembali endpoint non-aktif juga ditegakkan.

## Acceptance Criteria

- [x] Rate limit per API key ditegakkan: tulis 120/menit, baca 300/menit, dengan header `X-RateLimit-*` dan `Retry-After` pada `429`.
- [x] Rate limit per IP pada endpoint publik (300/menit) dengan header yang sama.
- [x] Header rate limit auth (`X-RateLimit-*` + `Retry-After`) pada `429`.
- [x] Limit device (10), API key aktif (5), dan webhook aktif (3) per tenant ditegakkan dengan `422 LIMIT_REACHED`.
- [x] Harga Rp500/pesan tersimpan di `system_settings.price_per_message_idr` dan diekspos lewat `GET /usage`.
- [x] Limit dapat diubah lewat konfigurasi (`system_settings`/`tenant_settings`, endpoint admin) tanpa deploy.
- [x] Counter rate limit tidak dapat dilewati request paralel (upsert atomik PostgreSQL; diuji dengan goroutine paralel).
- [x] Rate limit konsisten antar-instance (storage bersama di PostgreSQL, tanpa Redis).
- [x] Metering pesan outbound di `usage_counters` tersedia (dipakai untuk perhitungan biaya plan 04).
- [x] Tidak ada referensi `DAILY_LIMIT_EXCEEDED` atau `outbound_limit`/`outbound_remaining` di kode, OpenAPI, maupun respons API.
- [x] Antrean penuh → `429 QUEUE_LIMIT_EXCEEDED` (tetap).
- [ ] Total pengeluaran bulan berjalan tampil di Ringkasan (plan 04).

## Catatan Implementasi

- Paket `internal/limits`: `model.go` (`Limits`, `Key`, default, `LimitReachedError`), `store.go` (baca/tulis `system_settings`/`tenant_settings`), `service.go` (resolusi tenant override → global → default, cache 30 detik, `PricePerMessageIDR`), `ratelimit.go` (fixed window terdistribusi via upsert atomik ke `rate_limit_counters`), `middleware.go` (rate limit per IP publik + header), `handler.go` (endpoint admin settings).
- Limiter in-memory auth (`internal/auth/ratelimit.go`) dan API key (`internal/apikey/ratelimit.go`) sudah dihapus dan diganti `limits.RateLimiter`. Semantik login tetap: hanya kegagalan yang dihitung, reset setelah login berhasil.
- Fixed window sejajar jam (menit/15 menit/jam, UTC) untuk bucket umum. Bucket login memakai sliding window 15 menit yang dihitung dari sub-bucket per menit (`RecordHit`/`SlidingCount`), sehingga tidak ada lonjakan batas di tepi window. Upsert menaikkan `count` dalam satu statement sehingga lock baris per bucket menserialisasi pemanggil paralel antar-instance.
- Fail-open hanya jika database rate limit error (log `warn`); resolusi konfigurasi gagal baca jatuh ke nilai default ter-bundle.
- `rate_limit_counters` dibersihkan job retensi di worker (jendela > 24 jam, batch).
- Zona waktu tanggal di `usage_counters` tetap mengikuti `tenants.timezone` (perilaku lama); window rate limit memakai UTC.
- Frontend: `services/http.ts` membaca `Retry-After` dan menyertakan waktu tunggu pada pesan error 429; form device/API key/webhook menampilkan pesan `LIMIT_REACHED` dari backend lewat toast yang sudah ada.
