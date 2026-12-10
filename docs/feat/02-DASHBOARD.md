# 02 — Dashboard

| Atribut | Nilai |
|---|---|
| Modul | DASH |
| Prioritas | P0 |
| Status | Diimplementasikan (MVP) |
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
- Ringkasan UI: Total Perangkat, Pesan Gagal, Pesan Diterima, Total Pengeluaran (placeholder), statistik periode, aktivitas terbaru (judul + waktu, scroll internal + infinite scroll).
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
| GET | `/usage` | Penggunaan dan sisa kuota outbound harian |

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

`GET /usage` → `data.usage`: `date`, `timezone`, `outbound_count`, `inbound_count`, `outbound_limit` (500), `outbound_remaining`.

**Revisi 2026-11-18:** kuota harian dibatalkan; `outbound_limit`/`outbound_remaining` akan dihapus, dan `GET /usage` akan menambahkan `price_per_message_idr` serta `cost_current_month_idr` (jumlah outbound bulan berjalan × 500). Diimplementasikan di plan 16/23.

## Acceptance Criteria

- [x] Angka overview konsisten dengan isi database.
- [x] Periode dihitung berdasarkan zona waktu tenant.
- [x] Grafik dan recent activity tampil untuk rentang 1/7/30 hari.
- [x] Indikator kuota harian tampil dan sesuai `usage_counters`.
  - *Revisi 2026-11-18: indikator kuota diganti perhitungan biaya Rp.500/pesan (plan 23).*
- [x] Loading, empty, dan error state tersedia.

## Catatan Implementasi

- Modul backend: `backend/internal/dashboard` (repo agregasi tenant-scoped).
- Migrasi: `0005_usage_counters.sql`. Counter dinaikkan atomik saat insert pesan outbound/inbound di `messaging` (`BumpUsage`).
- Limit outbound harian hardcode 500 (TRD §3.15). **Dibatalkan (revisi 2026-11-18):** tidak ada enforce `429 DAILY_LIMIT_EXCEEDED`; counter dipakai untuk perhitungan Rp.500/pesan (lihat [08-RATE-LIMIT](./08-RATE-LIMIT.md) dan plan 23).
- Frontend: `Overview.tsx` + `services/dashboard.ts` + `hooks/useDashboard.ts`; UI memakai shared `PageHeader`, `SectionHeader`, `Card`, `StatCard`, `Badge`, `Button`, `FilterSelect`, `EmptyState`, `ListEmptyState`, `ListErrorState`, `ListRow`. Jangan membuat card/title/filter one-off.
- KPI memakai `StatCard` (ikon bertone token, nilai 1.875rem, hint); overview, stats, dan activities memakai `ListErrorState` dengan `refetch()` masing-masing.
- Aktivitas terbaru: headline saja (judul + waktu), tanpa badge/deskripsi/tombol "Lihat semua"; `useInfiniteQuery` memakai `limit=20` + `offset` (dedup by `id`), scroll di dalam card (`.card-content-scroll`) dengan sentinel `IntersectionObserver` untuk memuat halaman berikutnya.
- Halaman Ringkasan tanpa scroll halaman; scroll hanya di card aktivitas.
- Grafik periode: bar SVG/CSS tanpa library chart baru; tinggi tetap `h-48 sm:h-56 xl:h-72 2xl:h-80` agar diagram batang selalu punya ruang.
- Kartu Total Pengeluaran masih placeholder (`—` / Belum tersedia). *Revisi 2026-11-18: akan menampilkan Rp.500 × pesan outbound bulan berjalan (plan 23).*

### Verifikasi

```bash
cd backend
go test ./internal/dashboard/...
go vet ./...
go run ./cmd/migrate up

cd ../frontend
npm run build
```

Manual: login → Ringkasan menampilkan KPI dari DB; ganti periode; kirim/terima pesan → kuota dan aktivitas berubah.
