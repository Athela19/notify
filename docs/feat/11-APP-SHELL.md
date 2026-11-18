# 11 — App Shell & DESIGN Follow-ups

| Atribut | Nilai |
|---|---|
| Modul | SHELL |
| Prioritas | P1 |
| Status | Sebagian — toast untuk semua response aksi + skeleton Ringkasan/Messages/Broadcast/Settings/Devices |
| Dokumen acuan | [DESIGN](../DESIGN.md) · [02-DASHBOARD](./02-DASHBOARD.md) · [03-DEVICE](./03-DEVICE.md) |

Menyelaraskan shell aplikasi (sidebar, header, token, komponen `ui/*`) dengan [DESIGN.md](../DESIGN.md), dan mencatat backlog fitur yang masih UI placeholder atau belum dikerjakan.

## Sudah ada (fase ini)

- Token warna/spacing/radius di `tailwind.config.js` + `index.css` sesuai DESIGN §2 / §12.
- Sidebar navy `#14233F` (240px), item 42px, active primary blue; **label Indonesia** (Utama: Ringkasan, Perangkat, Percakapan, Riwayat Pesan, Siaran; Pengembang: Kunci API, Webhook; Akun: Pengaturan).
- Desktop sidebar tetap kiri (`fixed` + `md:pl-sidebar`); drawer mobile **dibuka dari kanan**, ditutup lewat tombol `X`, overlay, atau `Escape`.
- Header 72px: **notifikasi placeholder** + `UserMenu` (tanpa search global di header). Profil hanya menampilkan nama (tanpa role). Di mobile: logo kiri; notifikasi placeholder + tombol burger kanan; profil hanya tampil di desktop.
- Layout content bg `#F7F8FA`; max content 1600px.
- Primitive shared di `components/ui`: `PageHeader`, `PageTitle`, `SectionHeader`, `SearchInput`, `FilterSelect`, `SearchFilterBar`, `ListToolbar`, `Button`, `ButtonLink`, `IconButton`, `MenuItem`, `ListRow`, `ListRowButton`, `Pressable`, `DataList`, `ResponsiveDataList`, `DataTable`, `EmptyState`, `Input`, `Select`, `Textarea`, `FileInput`, `Card`, `Dialog`, `Toast`, `Badge`, `Pagination`, `Skeleton`.
- Standar halaman (baru):
  1. Judul halaman + `actions` berada **di luar card**, di atas card search/filter.
  2. Search/filter berada di card tersendiri (`PageHeader`): search di kiri, filter dimulai dari kanan (`SearchFilterBar`); `ListToolbar variant="header"` mengisi lebar card.
  3. Header kolom datagrid (`DataListHeader`) dan footer pagination (`Pagination`) **sama persis**: tinggi `h-11`, font `text-xs font-semibold`, warna `text-neutral-500`. Hal yang sama di dialog: `DataTable` header ↔ pagination `compact`.
  4. Pagination desain standar: **10 data per page** (`PER_PAGE = 10`) untuk semua daftar berpaginasi halaman. Mobile yang memakai infinite scroll (Devices) memuat 10 data per fetch dan tidak menampilkan footer pagination.
  5. Kolom aksi Devices memakai ikon tiga titik **vertikal** (`MoreVertical`) yang membuka dropdown menu.
- Shell `h-full`: main mengisi sisa viewport setelah header; Devices datagrid `flex-1` + skeleton/empty + pagination footer.
- **Aturan wajib:** semua halaman/dialog memakai komponen shared di atas. Search/filter halaman berada di `PageHeader` (card search/filter) atau `ListToolbar variant="header"`; tidak boleh di dalam card/body data list. Dialog dengan list memakai slot `header` untuk search/filter. Detail di [DESIGN §6.0](../DESIGN.md).

## Backlog — belum dibuat

Centang saat fitur benar-benar selesai (UI + perilaku/API bila relevan).

### Header & navigasi

- [ ] **Global search di header** — sengaja belum ada di header (dihapus dari UI). Follow-up bila dibutuhkan: input + API search + navigasi.
- [ ] **Notifikasi in-app** — bell + dropdown kosong. Follow-up: API notifikasi, unread badge, realtime.
- [ ] **Collapsed sidebar desktop** — saat ini hanya drawer mobile. Follow-up: toggle icon-only + tooltip.

### Feedback & loading (DESIGN §9)

- [x] **Toast system** — `ToastProvider` + `useToast`; semua response aksi (sukses/error) memakai toast: desktop kanan bawah, mobile kanan atas. Tidak ada lagi modal feedback.
- [x] **Skeleton datagrid Devices** — memakai `DataListSkeleton` bersama dengan Broadcast (baris tabel di desktop, kartu di mobile; lihat [03-DEVICE](./03-DEVICE.md)).
- [x] **Skeleton loaders halaman lain** — Ringkasan KPI, Messages, Broadcast, Settings.

### Restyle halaman lain ke DESIGN

- [x] Ringkasan (Overview) — KPI 2×2 di mobile + label Indonesia, grafik periode (tanpa subheadline), aktivitas terbaru (headline saja, infinite scroll, scrollbar internal card), kuota (data API)
- [x] Devices — standar halaman baru: header di luar card, card search/filter (search kiri, filter kanan), header kolom & footer pagination identik, pagination 10/page di desktop, mobile infinite scroll (10/fetch) tanpa footer, aksi `MoreVertical` dropdown
- [x] Messages — toolbar `Input`/`Select`/`Button`; search/filter di `PageHeader`; modal pilih nomor menaruh device/search di slot `header` `Dialog`, terpisah dari data list
- [x] Broadcast — datagrid seperti Devices; wizard tambah 3 step (Penerima → Konten → Konfirmasi)
- [x] Tenant realtime WS (`/api/v1/realtime/ws`) untuk Devices + Broadcast; polling jadi fallback
- [x] Settings — skeleton loading + Card/Input token
- [x] Auth pages — AuthLayout background `bg-background` + card shadow
- [ ] API Keys / Webhooks (saat halaman ada)

### Fitur produk terkait shell (cross-link)

| Fitur | Status | File |
|---|---|---|
| Dashboard overview + stats API | Selesai MVP | [02-DASHBOARD](./02-DASHBOARD.md) |
| API Documentation di nav | Belum | [02-DASHBOARD](./02-DASHBOARD.md) |
| Admin (Super Admin) | Belum | [09-ADMIN](./09-ADMIN.md) |
| Light/dark mode | Belum (P1) | [02-DASHBOARD](./02-DASHBOARD.md) |

## Catatan implementasi

| File | Peran |
|---|---|
| `Layout.tsx` | Shell: sidebar fixed kiri (desktop) + drawer mobile dari kanan + Header + main |
| `Sidebar.tsx` | Nav navy; label Indonesia (Utama/Pengembang/Akun); tutup via `X`/overlay/Escape |
| `Header.tsx` | Mobile: logo kiri; notifikasi placeholder + burger kanan (profil desktop-only) |
| `UserMenu.tsx` | Avatar + nama (tanpa role) + dropdown Pengaturan profil/Keluar |
| `components/ui/PageHeader.tsx` | Header (judul + `actions`) di luar card; card search/filter di bawahnya |
| `components/ui/DataList.tsx` | `DataListHeader` — header kolom `h-11`, `text-xs font-semibold text-neutral-500` |
| `components/ui/Pagination.tsx` | Footer `h-11`, `text-xs font-semibold text-neutral-500`; 10 data/page |
| `components/ui/DataTable.tsx` | Header dialog `h-11`, `text-xs font-semibold text-neutral-500` |
| `Logo.tsx` | Variant `dark` untuk sidebar (invert) |
| `components/ui/Input.tsx` | Field teks standar (`hideLabel`, `leading`) |
| `components/ui/Select.tsx` | Select standar (bukan native default styling) |
| `components/ui/*` | Primitive standar — jangan buat tampilan one-off |

## Verifikasi

```bash
cd frontend
npm run build
```

Manual: sidebar navy + label Indonesia + active; drawer mobile dari kanan (tutup via X/overlay/Escape); header notif/burger (profil desktop-only); Ringkasan; Devices datagrid fixed + skeleton/empty + pagination 10/page (desktop) dengan footer identik header kolom, dan mobile infinite scroll 10/fetch tanpa footer.
