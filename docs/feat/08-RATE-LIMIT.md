# 08 — Rate Limiting & Usage Limit

| Atribut | Nilai |
|---|---|
| Modul | RATE |
| Prioritas | P0 |
| Status | Sebagian — rate limit autentikasi sudah berjalan |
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

### FR-RATE-002 Usage Limit Tenant

- Batas harian pesan outbound per tenant (fair-use, awal 500/hari/tenant; divalidasi terhadap kapasitas 10.000/hari total).
- Melebihi batas → `429 DAILY_LIMIT_EXCEEDED`.
- Tanggal mengikuti zona waktu tenant; counter disimpan di `usage_counters`.
- Pemeriksaan kuota dilakukan atomik bersama enqueue.

### FR-RATE-003 Konfigurasi Limit

- Limit disimpan di `system_settings` (global) dengan override per tenant.
- Perubahan berlaku tanpa deploy ulang.

## Acceptance Criteria

- [ ] Rate limit per API Key dan per IP ditegakkan.
- [x] Header rate limit auth (`X-RateLimit-*` + `Retry-After`) pada `429`.
- [ ] Kuota harian dihitung per zona waktu tenant (tampil di `/usage`; enforce ditunda).
- [ ] Melebihi kuota → `429 DAILY_LIMIT_EXCEEDED` (ditunda).
- [x] Antrean penuh → `429 QUEUE_LIMIT_EXCEEDED`.
- [ ] Limit dapat diubah lewat konfigurasi tanpa deploy.
- [ ] Counter tidak dapat dilewati dengan request paralel (atomic).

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
- Rate limit per API Key, enforce kuota (`429 DAILY_LIMIT_EXCEEDED`), `system_settings`, dan konfigurasi tanpa deploy belum ada.
- Tabel `usage_counters` + `GET /usage` sudah ada (modul DASH); counter dinaikkan saat insert pesan. Enforce batas 500 outbound/hari belum ditegakkan di jalur kirim.
- Rate limit disimpan per proses; deployment multi-instance memerlukan penyimpanan bersama.
