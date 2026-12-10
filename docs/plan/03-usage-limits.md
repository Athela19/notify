# Rencana — Tarif per Pesan, Limit Paket, dan Rate Limit Terdistribusi

**Status:** Selesai (2026-12-10)
**Revisi:** 2026-11-18 (revisi harga: kuota harian dibatalkan, diganti perhitungan Rp.500/pesan di plan 04)
**Prasyarat:** Tidak ada. Menjadi prasyarat [05-admin-console](./05-admin-console.md) dan [04-dashboard-cost-card](./04-dashboard-cost-card.md).

Dokumen acuan: `docs/PRD.md`, `docs/TRD.md` (§3.15), `docs/feat/08-RATE-LIMIT.md`, `docs/feat/05-API-KEY.md`, `docs/feat/03-DEVICE.md`, `docs/feat/06-WEBHOOK.md`.

## 1. Tujuan

Menegakkan batas pemakaian yang saat ini baru ditampilkan atau masih hardcode:

- Limit jumlah device, API key aktif, dan endpoint webhook per tenant.
- Rate limit per IP untuk endpoint publik dan per API key yang konsisten antar-instance.
- Konfigurasi harga per pesan dan limit dapat diubah lewat konfigurasi tanpa deploy ulang.

**Catatan revisi:** kuota harian outbound (500/hari) dibatalkan. Tidak ada `DAILY_LIMIT_EXCEEDED`. Pemakaian dihitung sebagai biaya per pesan; lihat [04-dashboard-cost-card](./04-dashboard-cost-card.md).

## 2. Kondisi Saat Ini

| Area | Fakta |
|---|---|
| Metering | Tabel `usage_counters` sudah ada; `BumpUsage` dipanggil di jalur enqueue dan pesan masuk. |
| Konstanta | `dashboard.OutboundDailyLimit = 500` masih konstanta dan hanya dipakai untuk menampilkan sisa kuota di Ringkasan. |
| Rate limit auth | In-memory per proses, header `X-RateLimit-*` + `Retry-After` sudah benar. |
| Rate limit API key | 120 request/menit per key, in-memory (`internal/apikey`). |
| Rate limit per IP | Hanya pada endpoint auth; belum ada untuk endpoint publik/API. |
| Konfigurasi limit | Belum ada tabel `system_settings` atau override per tenant. |
| Limit paket | Device tanpa batas; API key aktif dan webhook belum ditegakkan. |

## 3. Ruang Lingkup

| Masuk | Di luar |
|---|---|
| Tabel `system_settings` + override per tenant | Halaman admin untuk mengubah limit/harga (dikerjakan di plan 05) |
| Konfigurasi `price_per_message_idr` (default 500) | Perhitungan dan tampilan biaya (dikerjakan di plan 04) |
| Limit device, API key aktif, webhook per tenant | Kuota harian / paket berbayar |
| Rate limit per IP dan per API key dengan storage bersama | Redis atau komponen baru di luar PostgreSQL |
| Header `X-RateLimit-*` + `Retry-After` untuk semua limit | Rate limit per user untuk endpoint non-auth |
| UI pesan error limit yang jelas | Analitik pemakaian historis |

## 4. Keputusan yang Perlu Dikonfirmasi

| # | Keputusan | Usulan |
|---|---|---|
| 1 | Storage limit | Tabel `system_settings(key, value jsonb)` dan `tenant_settings(tenant_id, key, value jsonb)`. |
| 2 | Storage rate limit terdistribusi | Tabel `rate_limit_counters(bucket, window_start, count)` + upsert atomik. Tidak menambah Redis. |
| 3 | Nilai awal | API key 120/menit; baca per key 300/menit; per IP 300/menit; device 10; API key aktif 5; webhook 3; harga pesan Rp.500 (`price_per_message_idr`). |
| 4 | Zona waktu | Mengikuti `tenants.timezone`; window rate limit dan tanggal di `usage_counters` mengikuti zona waktu tenant. |
| 5 | Cache konfigurasi | Cache 30 detik per proses; invalidasi setelah update admin. |
| 6 | Scope rate limit | API key per key; endpoint publik per IP; endpoint baca per key. |
| 7 | Konstanta 500/hari dihapus | `dashboard.OutboundDailyLimit` dihapus; tampilan Ringkasan diganti biaya (plan 04). |

## 5. Migrasi Database

File baru: `backend/migrations/0011_limits.sql` — nomor adalah usulan; migrasi `0009_contact_avatars.sql` dan `0010_message_hidden.sql` sudah ada, jadi pakai nomor pertama yang bebas setelah `0010` saat eksekusi (dan jangan pakai ulang `0009`/`0010`). Butuh izin skema saat eksekusi.

```sql
CREATE TABLE IF NOT EXISTS system_settings (
    key        text PRIMARY KEY,
    value      jsonb NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS tenant_settings (
    tenant_id  uuid NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    key        text NOT NULL,
    value      jsonb NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, key)
);

CREATE TABLE IF NOT EXISTS rate_limit_counters (
    bucket       text NOT NULL,
    window_start timestamptz NOT NULL,
    count        integer NOT NULL DEFAULT 0,
    PRIMARY KEY (bucket, window_start)
);

CREATE INDEX IF NOT EXISTS rate_limit_counters_window_idx
    ON rate_limit_counters (window_start);
```

Seed di migrasi yang sama:

```sql
INSERT INTO system_settings (key, value) VALUES
    ('price_per_message_idr', '500'),
    ('apikey_rate_limit_per_minute', '120'),
    ('apikey_read_rate_limit_per_minute', '300'),
    ('public_rate_limit_per_minute', '300'),
    ('device_limit', '10'),
    ('apikey_active_limit', '5'),
    ('webhook_endpoint_limit', '3')
ON CONFLICT (key) DO NOTHING;
```

`rate_limit_counters` dibersihkan oleh job retensi (tambahkan di `internal/retention` — paket dan job retensi di `worker` sudah berjalan saat sinkronisasi ini).

## 6. Backend

### 6.1 Paket `internal/limits`

| File | Isi |
|---|---|
| `model.go` | `Limits`, `Key`, konstanta default |
| `store.go` | baca/tulis `system_settings` dan `tenant_settings` |
| `service.go` | resolusi limit efektif (tenant override → global → default), cache, `PricePerMessageIDR(ctx)` |
| `ratelimit.go` | fixed-window terdistribusi berbasis PostgreSQL |
| `middleware.go` | rate limit per IP/API key + header respons |

### 6.2 Hapus kuota harian

- Hapus `OutboundDailyLimit` dan seluruh respons “sisa kuota harian”.
- `BumpUsage` tetap dipakai sebagai metering untuk perhitungan biaya (plan 04).
- Tidak ada `429 DAILY_LIMIT_EXCEEDED` di kode maupun kontrak API.

### 6.3 Limit paket

Tegakkan di service masing-masing sebelum insert:

- `internal/device`: jumlah device per tenant.
- `internal/apikey`: jumlah key `active`.
- `internal/webhook`: jumlah endpoint aktif.

Error: `422 LIMIT_REACHED` dengan pesan yang menyebut batas dan cara menghapus data lama. Dokumentasikan kode di TRD.

### 6.4 Rate limit

- Ganti limiter in-memory auth/API key dengan `internal/limits` agar konsisten multi-instance.
- Middleware API key: bucket `apikey:<id>`; endpoint baca bucket `apikey:<id>:read`.
- Middleware publik: bucket `ip:<ip>` untuk endpoint yang tidak memakai sesi.
- Header wajib: `X-RateLimit-Limit`, `X-RateLimit-Remaining`, `X-RateLimit-Reset`; `Retry-After` pada `429`.
- Fail-open hanya jika database rate limit error; catat log `warn`.

### 6.5 Endpoint konfigurasi

Untuk sementara cukup internal (dipakai plan 05):

- `GET /api/v1/admin/settings` — limit global + harga pesan.
- `PATCH /api/v1/admin/settings` — ubah limit global/harga.
- `PATCH /api/v1/admin/tenants/:id/settings` — override tenant.

Jika plan 05 belum dikerjakan, endpoint dapat ditunda; enforce memakai nilai default.

## 7. Frontend

- `Overview` tidak lagi menampilkan “sisa kuota harian”; tampilkan perhitungan biaya (plan 04).
- Toast error `429` menampilkan waktu tunggu bila tersedia.
- Form device/API key/webhook menampilkan pesan limit dari backend; tombol tetap aktif agar pengguna mendapat pesan resmi.
- Tidak ada halaman pengaturan limit/harga baru di plan ini (menunggu plan 05).

## 8. Verifikasi

- Unit test resolusi limit, `PricePerMessageIDR`, dan fixed-window limiter.
- Integration test:
  - Override tenant mengubah batas tanpa restart.
  - Device/API key/webhook melebihi batas ditolak.
  - Header `X-RateLimit-*` dan `Retry-After` benar.
  - Kuota harian benar-benar tidak ada di respons API.
- `go vet ./...`, `go test ./...`, `npm run build`.

## 9. Acceptance Criteria

- [x] Limit device, API key aktif, dan webhook ditegakkan.
- [x] Limit dapat diubah lewat konfigurasi tanpa deploy.
- [x] Harga per pesan tersimpan di `system_settings` dengan default Rp.500.
- [x] Counter rate limit tidak dapat dilewati dengan request paralel.
- [x] Rate limit konsisten untuk deployment multi-instance.
- [x] Header rate limit tersedia pada respons yang relevan.
- [x] Tidak ada referensi `DAILY_LIMIT_EXCEEDED` tersisa.
- [x] `docs/feat/08-RATE-LIMIT.md` diperbarui penuh (FR baru, acceptance, catatan implementasi).

## 10. Risiko

- Tabel rate limit menjadi hotspot pada trafik tinggi; pantau index dan ukuran tabel.
- Perubahan limiter auth berisiko mengunci pengguna; sediakan bypass terkontrol untuk development.
- Penghapusan tampilan sisa kuota harus diikuti perubahan plan 04 agar kartu Ringkasan tidak kosong.
