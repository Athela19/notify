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

- Navigasi utama: Overview, Devices, Percakapan, Riwayat, Broadcast, API Keys, Webhooks, API Documentation, Settings, Admin (Super Admin).
- Overview UI: Total Devices, Failed Messages, Received Messages, Total Pengeluaran (placeholder), statistik periode, aktivitas terbaru (preview + modal scroll).
- Banner peringatan Overview sengaja tidak ditampilkan (menyusul di notifikasi).
- Light/dark mode (P1).

## Kontrak API

Prefix `/api/v1`. Auth: session saja (bukan API key).

| Method | Endpoint | Deskripsi |
|---|---|---|
| GET | `/dashboard/overview` | Angka ringkasan |
| GET | `/dashboard/stats?period=today\|7d\|30d` | Statistik periode + series harian |
| GET | `/dashboard/activities?limit=` | Aktivitas terbaru (default 20, max 50) |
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

## Acceptance Criteria

- [x] Angka overview konsisten dengan isi database.
- [x] Periode dihitung berdasarkan zona waktu tenant.
- [x] Grafik dan recent activity tampil untuk rentang 1/7/30 hari.
- [x] Indikator kuota harian tampil dan sesuai `usage_counters`.
- [x] Loading, empty, dan error state tersedia.

## Catatan Implementasi

- Modul backend: `backend/internal/dashboard` (repo agregasi tenant-scoped).
- Migrasi: `0005_usage_counters.sql`. Counter dinaikkan atomik saat insert pesan outbound/inbound di `messaging` (`BumpUsage`).
- Limit outbound harian hardcode 500 (TRD §3.15). Override via `system_settings` dan enforce `429 DAILY_LIMIT_EXCEEDED` belum (lihat [08-RATE-LIMIT](./08-RATE-LIMIT.md)).
- Frontend: `Overview.tsx` + `services/dashboard.ts` + `hooks/useDashboard.ts`; UI memakai shared `PageHeader`, `SectionHeader`, `Card`, `Badge`, `Button`, `FilterSelect`, `EmptyState`, `ListRow`, `Dialog`. Jangan membuat card/title/filter one-off.
- Halaman Overview tanpa scroll halaman; scroll hanya di modal aktivitas.
- Grafik periode: bar SVG/CSS tanpa library chart baru.
- Kartu Total Pengeluaran masih placeholder (`—` / Belum tersedia).

### Verifikasi

```bash
cd backend
go test ./internal/dashboard/...
go vet ./...
go run ./cmd/migrate up

cd ../frontend
npm run build
```

Manual: login → Overview menampilkan KPI dari DB; ganti periode; kirim/terima pesan → kuota dan aktivitas berubah.
