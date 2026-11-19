# 11 — App Shell & DESIGN Follow-ups

| Atribut | Nilai |
|---|---|
| Modul | SHELL |
| Prioritas | P1 |
| Status | Selesai — shell `components/layout`, list state, skeleton, empty/error, status badge, dan row actions shared |
| Dokumen acuan | [DESIGN](../DESIGN.md) · [02-DASHBOARD](./02-DASHBOARD.md) · [03-DEVICE](./03-DEVICE.md) |

Menyelaraskan shell aplikasi (sidebar, header, token, komponen `ui/*`) dengan [DESIGN.md](../DESIGN.md), dan mencatat backlog fitur yang masih UI placeholder atau belum dikerjakan.

## Sudah ada (fase ini)

- Token warna/spacing/radius di `tailwind.config.js` + `index.css` sesuai DESIGN §2 / §12.
- Sidebar navy `#14233F` (240px), item 42px, active primary blue; **label Indonesia** (Utama: Ringkasan, Perangkat, Percakapan, Riwayat Pesan, Siaran; Pengembang: Kunci API, Webhook; Akun: Pengaturan).
- Desktop sidebar tetap kiri (`fixed` + `md:pl-sidebar`); drawer mobile **dibuka dari kanan**, ditutup lewat tombol `X`, overlay, atau `Escape`.
- Header 72px: **notifikasi placeholder** + `UserMenu` (tanpa search global di header). Profil hanya menampilkan nama (tanpa role). Di mobile: logo kiri; notifikasi placeholder + tombol burger kanan; profil hanya tampil di desktop.
- Layout content bg `#F7F8FA`; max content 1600px.
- Shell shared di `components/layout`: `Layout`, `Header`, `Sidebar`, `UserMenu`, `Logo`. Header memakai `DropdownMenu` shared untuk notifikasi dan menu akun.
- Primitive shared di `components/ui`: `PageHeader`, `PageTitle`, `SectionHeader`, `SearchInput`, `FilterSelect`, `SearchFilterBar`, `ListToolbar`, `Button`, `ButtonLink`, `IconButton`, `MenuItem`, `DropdownMenu`, `RowActionsMenu`, `ListRow`, `ListRowButton`, `Pressable`, `DataList`, `ResponsiveDataList`, `DataTable`, `EmptyState`, `ListEmptyState`, `ListErrorState`, `Input`, `Select`, `Textarea`, `FileInput`, `Card`, `Dialog`, `Toast`, `Badge`, `StatusBadge`, `Pagination`, `Skeleton`, `DataListSkeleton`.
- State list shared di `hooks/useListState.ts`: debounce search 300ms, filter, reset page, dan akumulasi baris mobile.
- Standar halaman (baru):
  1. Judul halaman + `actions` berada **di luar card**, di atas card search/filter.
  2. Search/filter berada di card tersendiri (`PageHeader`): search di kiri, filter dimulai dari kanan (`SearchFilterBar`); `ListToolbar variant="header"` mengisi lebar card.
  3. Header kolom datagrid (`DataListHeader`) dan footer pagination (`Pagination`) **sama persis**: tinggi `h-11`, font `text-xs font-semibold`, warna `text-neutral-500`. Hal yang sama di dialog: `DataTable` header ↔ pagination `compact`.
  4. Pagination desain standar: **10 data per page** (`PER_PAGE = 10`) di desktop untuk semua daftar. Mobile memakai infinite scroll 10 data per fetch dan tidak menampilkan footer pagination.
  5. Semua kolom aksi memakai `RowActionsMenu` dengan ikon tiga titik **vertikal** (`MoreVertical`), termasuk Webhooks, Sesi aktif, Audit, dan dialog delivery.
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
- [x] **Skeleton datagrid** — semua menu memakai `ResponsiveDataList` (baris tabel desktop, kartu mobile), `DataTable` `loading`, dan `Skeleton` Ringkasan/Messages/Settings.
- [x] **Empty/error state shared** — `ListEmptyState` (belum ada data vs filter tidak cocok) dan `ListErrorState` (dengan Coba lagi) di semua daftar.
- [x] **Status badge shared** — `StatusBadge` + mapping status per domain di `lib/deviceStatus.ts`, `lib/apikeyStatus.ts`, `lib/broadcastStatus.ts`, `lib/messageStatus.ts`, `lib/webhooks.ts`.

### Restyle halaman lain ke DESIGN

- [x] Ringkasan (Overview) — KPI 2×2 di mobile + label Indonesia, grafik periode (tanpa subheadline), aktivitas terbaru (headline saja, infinite scroll, scrollbar internal card), kuota (data API)
- [x] Devices — `PageHeader` search/filter, `ResponsiveDataList`, pagination 10/page desktop, infinite scroll mobile, aksi `RowActionsMenu`
- [x] Messages — search/filter di panel percakapan (khusus layout chat); modal pilih nomor menaruh device/search di slot `header` `Dialog`, terpisah dari data list
- [x] Riwayat Pesan — `ResponsiveDataList`, mobile infinite scroll, status `StatusBadge`, aksi `RowActionsMenu`
- [x] Siaran — datagrid `ResponsiveDataList`, wizard tambah 3 step (Penerima → Konten → Konfirmasi), mobile infinite scroll
- [x] Kunci API / Webhooks — `PageHeader` search/filter, `ResponsiveDataList`, status `StatusBadge`, kolom aksi `RowActionsMenu`
- [x] Settings — Sesi aktif dan Audit log memakai list/table shared, skeleton, empty/error, dan aksi 3 titik
- [x] Tenant realtime WS (`/api/v1/realtime/ws`) untuk Devices + Siaran; polling jadi fallback
- [x] Settings — skeleton loading + Card/Input token
- [x] Auth pages — AuthLayout background `bg-background` + card shadow
- [x] API Keys / Webhooks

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
| `components/layout/Layout.tsx` | Shell: sidebar fixed kiri (desktop) + drawer mobile dari kanan + Header + main |
| `components/layout/Sidebar.tsx` | Nav navy; label Indonesia (Utama/Pengembang/Akun); tutup via `X`/overlay/Escape |
| `components/layout/Header.tsx` | Topbar shared: logo mobile; notifikasi + burger; `DropdownMenu` |
| `components/layout/UserMenu.tsx` | Avatar + nama + dropdown Pengaturan profil/Keluar memakai `DropdownMenu` |
| `components/ui/PageHeader.tsx` | Header (judul + `actions` + `search`/`filters`) dan card search/filter |
| `components/ui/ResponsiveDataList.tsx` | Desktop tabel + pagination, mobile card + infinite scroll, skeleton/empty/error |
| `components/ui/RowActionsMenu.tsx` | Menu aksi 3 titik shared; `DropdownMenu` menangani posisi/portal/Escape |
| `components/ui/ListEmptyState.tsx` / `ListErrorState.tsx` | Empty/error state seragam |
| `components/ui/StatusBadge.tsx` | Tampilan status standar |
| `hooks/useListState.ts` | Debounce search, filter, page reset, akumulasi baris mobile |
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
