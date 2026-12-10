# 02 — Dashboard

| Atribut | Nilai |
|---|---|
| Modul | DASH |
| Prioritas | P0 |
| Status | Diimplementasikan (MVP); revisi kuota harian → biaya Rp.500/pesan (keputusan 2026-11-18) **belum terimplementasi di kode** |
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
| GET | `/usage` | Penggunaan outbound/inbound hari berjalan (field kuota lama masih dikembalikan; lihat revisi di bawah) |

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

**Revisi 2026-11-18 (keputusan produk, menggantikan desain lama):** kuota harian outbound **dibatalkan** — tidak ada `429 DAILY_LIMIT_EXCEEDED` — dan diganti perhitungan biaya Rp.500/pesan outbound. Status implementasi saat ini (hasil cek kode): revisi ini **belum terimplementasi**. Di `backend/internal/dashboard/model.go` masih ada `OutboundDailyLimit = 500` dan `GET /usage` (`backend/internal/dashboard/service.go`) masih mengembalikan `outbound_limit`/`outbound_remaining`; tidak ditemukan `price_per_message_idr`/`cost_current_month_idr` maupun `system_settings` di backend. Field limit `500` yang masih dikembalikan itu **bukan penegakan kuota** — jalur pengiriman di `internal/messaging` tidak menolak pesan berdasarkan sisa kuota, hanya menaikkan `usage_counters`. Rencana penghapusan field lama dan penambahan field biaya ada di plan 16/23.

## Acceptance Criteria

- [x] Angka overview konsisten dengan isi database.
- [x] Periode dihitung berdasarkan zona waktu tenant.
- [x] Grafik dan recent activity tampil untuk rentang 1/7/30 hari.
- [x] *(Desain lama)* Indikator kuota harian tampil dan sesuai `usage_counters` — perilaku ini **digantikan** keputusan 2026-11-18 (kuota dibatalkan); field `outbound_limit`/`outbound_remaining` masih dikembalikan API tetapi tidak ditegakkan sebagai penolakan pengiriman.
- [ ] Perhitungan biaya Rp.500/pesan outbound (`price_per_message_idr`, `cost_current_month_idr`) tampil di Ringkasan — **belum terimplementasi di kode** (plan 23; kartu Total Pengeluaran masih placeholder).
- [x] Loading, empty, dan error state tersedia.

## Catatan Implementasi

- Modul backend: `backend/internal/dashboard` (repo agregasi tenant-scoped).
- Migrasi: `0005_usage_counters.sql`. Counter dinaikkan atomik saat insert pesan outbound/inbound di `messaging` (`BumpUsage`).
- Limit outbound harian hardcode 500 ([TRD](../TRD.md) §3.15, desain lama) **dibatalkan oleh keputusan produk 2026-11-18** dan akan diganti perhitungan Rp.500/pesan. Status kode saat ini: konstanta `OutboundDailyLimit = 500` masih ada di `backend/internal/dashboard/model.go` dan dipakai `service.go` hanya untuk mengisi `outbound_limit`/`outbound_remaining` pada `GET /usage` — tidak ada enforce `429 DAILY_LIMIT_EXCEEDED` di jalur pengiriman. Perhitungan biaya Rp.500/pesan **belum** terimplementasi (tidak ada `system_settings`/`price_per_message_idr`/`cost_current_month_idr`); `usage_counters` tetap dinaikkan saat insert pesan dan menjadi basis metering rencana tersebut (lihat [08-RATE-LIMIT](./08-RATE-LIMIT.md) dan plan 23).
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

Manual: login → Ringkasan menampilkan KPI dari DB; ganti periode; kirim/terima pesan → counter `usage_counters` dan aktivitas berubah (bukan penegakan kuota harian).
