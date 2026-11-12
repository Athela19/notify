# 02 — Dashboard

| Atribut | Nilai |
|---|---|
| Modul | DASH |
| Prioritas | P0 |
| Status | Belum diimplementasikan — UI shell tersedia |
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

- Navigasi utama: Overview, Devices, Messages, Broadcast, API Keys, Webhooks, API Documentation, Settings, Admin (Super Admin).
- Overview: kartu statistik, grafik periode, recent activities, indikator kuota harian.
- Setiap halaman menangani loading (skeleton), empty state (dengan ajakan tindakan), error state (dengan retry), dan kondisi tanpa device terhubung.
- Light/dark mode (P1).

## Kontrak API

| Method | Endpoint | Deskripsi |
|---|---|---|
| GET | `/dashboard/overview` | Angka ringkasan |
| GET | `/dashboard/stats?period=` | Statistik periode |
| GET | `/dashboard/activities` | Aktivitas terbaru |
| GET | `/usage` | Penggunaan dan sisa kuota |

## Acceptance Criteria

- [ ] Angka overview konsisten dengan isi database.
- [ ] Periode dihitung berdasarkan zona waktu tenant.
- [ ] Grafik dan recent activity tampil untuk rentang 1/7/30 hari.
- [ ] Indikator kuota harian tampil dan sesuai `usage_counters`.
- [ ] Loading, empty, dan error state tersedia.

## Catatan Implementasi

- Shell dashboard (DESIGN.md):
  - `Layout.tsx` — sidebar desktop fixed **240px**, drawer mobile, content bg `#F7F8FA`.
  - `Sidebar.tsx` — navy `#14233F`; menu Utama / Developer / Akun; tanpa profil/logout.
  - `Header.tsx` — tinggi 72px; **notifikasi placeholder** + `UserMenu` di kanan (tanpa search global).
  - `UserMenu.tsx` — avatar inisial, nama, role; dropdown Pengaturan profil + Keluar.
  - `Logo.tsx` — `/logo.png` (+ variant `dark` di sidebar).
- Breakpoint: sidebar fixed dari `md` (768px); `<md` memakai drawer (slide, overlay, Escape, kunci scroll body).
- Backlog shell (search header, notifikasi real, toast, restyle halaman lain): lihat [11-APP-SHELL](./11-APP-SHELL.md).
- `Overview.tsx` menampilkan status API dari `/api/v1/health/live` dan kartu statistik placeholder — **belum** KPI/grafik DESIGN.
- Endpoint `/dashboard/*`, `/usage`, serta agregasi database belum ada. Tabel `usage_counters` belum dibuat.
