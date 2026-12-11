# 02 — Dashboard

| Atribut | Nilai |
|---|---|
| Modul | DASH |
| Prioritas | P0 |
| Status | Diimplementasikan (MVP); revisi kuota harian → biaya Rp500/pesan (keputusan 2026-11-18) **terimplementasi** (plan 03 harga + plan 04 kartu Total Pengeluaran, 2026-12-11) |
| Dokumen acuan | [PRD](../PRD.md) · [TRD](../TRD.md) · [DESIGN](../DESIGN.md) |

## Tujuan

Memberi gambaran kondisi akun: jumlah device, status koneksi, volume pesan, kualitas pengiriman, dan aktivitas terbaru.

## Requirement

### FR-DASH-001 Overview

Menampilkan Total Devices, Connected, Disconnected, Total Messages, Sent, Failed, Received. Seluruh angka berasal dari database, bukan cache yang tidak konsisten.

### FR-DASH-002 Statistik Periode

Today, Last 7 Days, Last 30 Days. Batas hari mengikuti **zona waktu tenant** (default `Asia/Jakarta`); semua timestamp disimpan UTC.

### FR-DASH-003 Recent Activity

Device connected/disconnected, message sent/received/failed.

## Kebutuhan UI

- Navigasi utama: Ringkasan, Perangkat, Percakapan, Riwayat Pesan, Siaran, Pengembang (Kunci API, Webhook), Pengaturan.
- Ringkasan UI: Total Perangkat, Pesan Gagal, Pesan Diterima, Total Pengeluaran (estimasi bulan berjalan dari `GET /usage`, tanpa sublabel breakdown), statistik periode, aktivitas terbaru (judul + waktu, scroll internal + infinite scroll).
- KPI memakai `StatCard` shared; jarak section 1.5rem (`gap-6`), jarak internal 1–1.25rem.
- KPI, statistik periode, dan aktivitas masing-masing memiliki skeleton, empty state, serta error state dengan tombol Coba lagi.
- Banner peringatan Ringkasan sengaja tidak ditampilkan (menyusul di notifikasi).
- Light/dark mode (P1).

## Kontrak API

Prefix `/api/v1`. Auth: session saja (bukan API key).

| Method | Endpoint | Deskripsi |
|---|---|---|
| GET | `/dashboard/overview` | Angka ringkasan |
| GET | `/dashboard/stats?period=today\|7d\|30d` | Statistik periode + series harian |
| GET | `/dashboard/activities?limit=&offset=` | Aktivitas terbaru (default 20, max 50; `offset` untuk infinite scroll) |
| GET | `/usage` | Penggunaan outbound/inbound hari berjalan + harga per pesan + estimasi biaya bulan berjalan (zona waktu tenant) |

### Response shapes

`GET /dashboard/overview` → `data.overview`:

```json
{
  "total_devices": 0,
  "connected_devices": 0,
  "disconnected_devices": 0,
  "total_messages": 0,
  "sent_messages": 0,
  "failed_messages": 0,
  "received_messages": 0
}
```

Definisi: Connected = `status = connected`; Disconnected = `status = disconnected`; Sent = outbound dengan status `sent|delivered|read`; Failed = `status = failed`; Received = inbound.

`GET /dashboard/stats` → `data.stats`: `period`, `timezone`, `from`, `to`, `series[]` (`date`, `sent`, `failed`, `received`), plus total `sent`/`failed`/`received`.

`GET /dashboard/activities` → `data.activities[]`: `id`, `type`, `title`, `description?`, `resource_id?`, `occurred_at`.

`GET /usage` → `data.usage`: `date`, `timezone`, `outbound_count`/`inbound_count` (hari berjalan), `price_per_message_idr`, `outbound_month_count`, `cost_current_month_idr`, `month_start`.

**Revisi 2026-11-18 (keputusan produk, menggantikan desain lama) — terimplementasi plan 03+04 (2026-12-11):** kuota harian outbound **dibatalkan** — tidak ada `429 DAILY_LIMIT_EXCEEDED`, tidak ada `outbound_limit`/`outbound_remaining` — diganti biaya per pesan outbound. Plan 03 menghapus konstanta `dashboard.OutboundDailyLimit` dan menyimpan harga di `system_settings.price_per_message_idr` (default 500, migrasi `0011_limits.sql`, resolver `limits.Service.PricePerMessageIDRForTenant`). Plan 04 menambah `outbound_month_count` = jumlah pesan outbound **berhasil** (`direction = outbound` AND status `sent`/`delivered`/`read` di `messages`, termasuk siaran yang berhasil per penerima) pada bulan kalender berjalan menurut zona waktu tenant (`created_at >= month_start AND created_at < bulan depan`), `cost_current_month_idr = outbound_month_count × price_per_message_idr`, dan `month_start` (tanggal pertama bulan berjalan, format `YYYY-MM-DD`). Pesan `queued`/`failed` tidak termasuk — keputusan produk 2026-12-11 (menggantikan asumsi plan 04 §4.7 berbasis enqueue). Field harian lama (`outbound_count`/`inbound_count`/`date` dari `usage_counters`) dipertahankan untuk kompatibilitas; tidak ada renames.

## Acceptance Criteria

- [x] Angka overview konsisten dengan isi database.
- [x] Periode dihitung berdasarkan zona waktu tenant.
- [x] Grafik dan recent activity tampil untuk rentang 1/7/30 hari.
- [x] *(Desain lama)* Indikator kuota harian tampil dan sesuai `usage_counters` — perilaku ini **digantikan** keputusan 2026-11-18 (kuota dibatalkan); field `outbound_limit`/`outbound_remaining` dihapus plan 03.
- [x] Perhitungan biaya Rp500/pesan outbound (`price_per_message_idr`, `outbound_month_count`, `cost_current_month_idr`, `month_start`) tampil di kartu Total Pengeluaran Ringkasan (plan 04). Tanpa data bulan ini tampil `Rp0`; placeholder “Belum tersedia” dihapus.
- [x] Loading, empty, dan error state tersedia.

## Catatan Implementasi

- Modul backend: `backend/internal/dashboard` (repo agregasi tenant-scoped).
- Migrasi: `0005_usage_counters.sql`. Counter dinaikkan atomik saat insert pesan outbound/inbound di `messaging` (`BumpUsage`).
- Limit outbound harian hardcode 500 ([TRD](../TRD.md) §3.15, desain lama) **dibatalkan oleh keputusan produk 2026-11-18**. Plan 03 menghapus konstanta `OutboundDailyLimit` dan field kuota dari `GET /usage` serta menyimpan harga di `system_settings.price_per_message_idr` (default 500, resolver `limits.Service.PricePerMessageIDRForTenant`, cache 30 detik). Plan 04 (2026-12-11): `Service.Usage` menghitung `monthRange` menurut zona waktu tenant dan `Repo.SuccessfulOutboundMonthCount` menghitung pesan outbound berhasil (`sent`/`delivered`/`read`) pada `[month_start, bulan depan)` berdasarkan `created_at`; `costCurrentMonth` = jumlah berhasil × harga (0 bila jumlah/harga ≤ 0). Tidak ada enforce `429 DAILY_LIMIT_EXCEEDED`; `usage_counters` tetap dinaikkan saat enqueue hanya untuk counter harian (lihat [08-RATE-LIMIT](./08-RATE-LIMIT.md) dan [18-BILLING](./18-BILLING.md)).
- Frontend: `Overview.tsx` + `services/dashboard.ts` + `hooks/useDashboard.ts`; UI memakai shared `PageHeader`, `SectionHeader`, `Card`, `StatCard`, `Badge`, `Button`, `FilterSelect`, `EmptyState`, `ListEmptyState`, `ListErrorState`, `ListRow`. Jangan membuat card/title/filter one-off.
- KPI memakai `StatCard` (ikon bertone token, nilai 1.875rem, hint); overview, stats, dan activities memakai `ListErrorState` dengan `refetch()` masing-masing.
- Aktivitas terbaru: headline saja (judul + waktu), tanpa badge/deskripsi/tombol "Lihat semua"; `useInfiniteQuery` memakai `limit=20` + `offset` (dedup by `id`), scroll di dalam card (`.card-content-scroll`) dengan sentinel `IntersectionObserver` untuk memuat halaman berikutnya.
- Halaman Ringkasan tanpa scroll halaman; scroll hanya di card aktivitas.
- Grafik periode: bar SVG/CSS tanpa library chart baru; tinggi tetap `h-48 sm:h-56 xl:h-72 2xl:h-80` agar diagram batang selalu punya ruang.
- Kartu Total Pengeluaran (plan 04): nilai `formatRupiah(cost_current_month_idr)` (format id-ID, mis. `Rp617.000`, `Rp0` bila belum ada pesan) tanpa sublabel breakdown; harga dan biaya selalu dari API (tidak pernah hardcode di frontend). Sumber data: hook `useUsage` (`GET /usage`, refetch 60 detik, pola sama dengan overview/stats). Loading memakai skeleton StatCard; bila `GET /usage` gagal, kartu menampilkan `—` dengan hint “Biaya bulan ini belum bisa dimuat. Coba muat ulang halaman.” (bukan angka palsu). Ikon `Wallet` tone `brand` pada shared `StatCard` (DESIGN §6.2), tanpa komponen one-off.

### Verifikasi

```bash
cd backend
go test ./internal/dashboard/... ./internal/limits/...
go test ./tests -run TestOpenAPICoversActualRoutes
go test ./tests -run TestUsageCurrentMonthCostIntegration   # butuh TEST_DATABASE_URL/DATABASE_URL valid
go vet ./...

cd ../frontend
npm run build
```

Hasil plan 04 (2026-12-11): unit test `TestMonthRangeTenantTimezone` (batas bulan Jakarta vs UTC, rollover Desember) dan `TestCostCurrentMonth` (100×500=50000, 0) lolos; `TestOpenAPICoversActualRoutes` lolos; `npm run build` lolos. Integration test `TestUsageCurrentMonthCostIntegration` (60 sent + 30 delivered + 10 read bulan ini → `outbound_month_count=100`, `cost_current_month_idr=50000`; 25 failed + 7 queued dan pesan bulan sebelum/sesudah tidak terhitung; decoy `usage_counters` 555 tidak memengaruhi biaya; tenant lain 42 → 21000; zona waktu `Asia/Makassar`) **belum bisa dijalankan di lingkungan ini**: `DATABASE_URL` di `.env` gagal autentikasi Neon (SQLSTATE 28P01) — semua integration test lama gagal dengan error yang sama. Jalankan ulang setelah kredensial DB diperbaiki.

Manual: login → Ringkasan menampilkan KPI dari DB; ganti periode; kirim/terima pesan → counter `usage_counters` dan aktivitas berubah (bukan penegakan kuota harian); kartu Total Pengeluaran berubah mengikuti jumlah outbound bulan berjalan zona waktu tenant.
