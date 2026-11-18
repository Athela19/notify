# 08 — Rate Limiting & Usage Limit

| Atribut | Nilai |
|---|---|
| Modul | RATE |
| Prioritas | P0 |
| Status | Sebagian — rate limit autentikasi dan API key (120/menit) sudah berjalan; kuota harian dibatalkan (revisi 2026-11-18), diganti perhitungan Rp.500/pesan — lihat plan 23 |
| Dokumen acuan | [PRD](../PRD.md) · [TRD §3.15](../TRD.md) |

## Tujuan

Membatasi penyalahgunaan dan menjaga kapasitas platform tanpa menghambat pemakaian wajar.

## Requirement

### FR-RATE-001 Rate Limit API

Berlaku per API Key dan per IP (endpoint publik). Nilai awal, dapat dikonfigurasi:

| Cakupan | Batas awal |
|---|---|
| `POST /messages` per API Key | 60 request/menit |
| Endpoint baca per API Key | 300 request/menit |
| Login per IP + email | 5 gagal / 15 menit |
| Registrasi per IP | 10 / jam |

- Respons selalu menyertakan `X-RateLimit-Limit`, `X-RateLimit-Remaining`, `X-RateLimit-Reset`, dan `Retry-After` pada `429`.

### FR-RATE-002 Perhitungan Biaya per Pesan (revisi)

- Kuota harian **dibatalkan**. Tidak ada `429 DAILY_LIMIT_EXCEEDED`.
- Setiap pesan `outbound` dihitung **Rp.500** (`price_per_message_idr` di `system_settings`, dapat diubah tanpa deploy).
- Total pengeluaran bulan berjalan ditampilkan di Ringkasan (plan 23). Counter di `usage_counters` menjadi basis metering.
- Tidak ada pembatasan jumlah pesan per hari berdasarkan paket.

### FR-RATE-003 Konfigurasi Limit

- Limit disimpan di `system_settings` (global) dengan override per tenant.
- Perubahan berlaku tanpa deploy ulang.

## Acceptance Criteria

- [ ] Rate limit per API Key dan per IP ditegakkan.
- [x] Header rate limit auth (`X-RateLimit-*` + `Retry-After`) pada `429`.
- [x] Metering pesan outbound di `usage_counters` tersedia (dipakai untuk perhitungan biaya).
- [ ] Harga Rp.500/pesan dikonfigurasi di `system_settings` (plan 16/23).
- [ ] Total pengeluaran bulan berjalan tampil di Ringkasan (plan 23).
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
- Rate limit per API key (120/menit) sudah ada dan in-memory; `system_settings` dan konfigurasi tanpa deploy belum ada.
- Tabel `usage_counters` + `GET /usage` sudah ada (modul DASH); counter dinaikkan saat insert pesan. Kuota harian **tidak** ditegakkan (dibatalkan); counter dipakai untuk biaya Rp.500/pesan di plan 23.
- Rate limit disimpan per proses; deployment multi-instance memerlukan penyimpanan bersama.
