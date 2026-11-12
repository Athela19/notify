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

- Shell dashboard:
  - `Layout.tsx` — sidebar desktop fixed 248px (tidak bisa ditutup), drawer mobile, header sticky.
  - `Sidebar.tsx` — menu penuh saja (Utama, Developer, Akun/Settings); tanpa profil/logout.
  - `UserMenu.tsx` — navbar: foto (inisial), nama, role; dropdown hanya Pengaturan profil + Keluar.
  - `Logo.tsx` — `/logo.png`.
- Breakpoint: sidebar fixed dari `md` (768px); `<md` memakai drawer (slide, overlay, Escape, kunci scroll body).
- Header: judul halaman + user menu (tanpa notifikasi; belum ada API).
- `Overview.tsx` menampilkan status API dari `/api/v1/health/live` dan kartu statistik placeholder.
- Endpoint `/dashboard/*`, `/usage`, serta agregasi database belum ada. Tabel `usage_counters` belum dibuat.
