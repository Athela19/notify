# 11 — App Shell & DESIGN Follow-ups

| Atribut | Nilai |
|---|---|
| Modul | SHELL |
| Prioritas | P1 |
| Status | Sebagian — toast + skeleton Overview/Messages/Broadcast/Settings; Devices sukses via toast |
| Dokumen acuan | [DESIGN](../DESIGN.md) · [02-DASHBOARD](./02-DASHBOARD.md) · [03-DEVICE](./03-DEVICE.md) |

## Tujuan

Menyelaraskan shell aplikasi (sidebar, header, token, komponen `ui/*`) dengan [DESIGN.md](../DESIGN.md), dan mencatat backlog fitur yang masih UI placeholder atau belum dikerjakan.

## Sudah ada (fase ini)

- Token warna/spacing/radius di `tailwind.config.js` + `index.css` sesuai DESIGN §2 / §12.
- Sidebar navy `#14233F` (240px), item 42px, active primary blue.
- Header 72px: **notifikasi placeholder** + `UserMenu` (tanpa search global di header).
- Layout content bg `#F7F8FA`; max content 1600px.
- Primitive shared di `components/ui`: `PageHeader`, `PageTitle`, `SectionHeader`, `SearchInput`, `FilterSelect`, `SearchFilterBar`, `ListToolbar`, `Button`, `ButtonLink`, `IconButton`, `MenuItem`, `ListRow`, `ListRowButton`, `Pressable`, `DataList`, `ResponsiveDataList`, `DataTable`, `EmptyState`, `Input`, `Select`, `Textarea`, `FileInput`, `Card`, `Dialog`, `Toast`, `Badge`, `Pagination`, `Skeleton`.
- Shell `h-full`: main mengisi sisa viewport setelah header; Devices datagrid `flex-1` + skeleton/empty + pagination footer.
- **Aturan wajib:** semua halaman/dialog memakai komponen shared di atas. Search/filter halaman berada di `PageHeader` atau `ListToolbar variant="header"`; tidak boleh di dalam card/body data list. Dialog dengan list memakai slot `header` untuk search/filter. Detail di [DESIGN §6.0](../DESIGN.md).

## Backlog — belum dibuat

Centang saat fitur benar-benar selesai (UI + perilaku/API bila relevan).

### Header & navigasi

- [ ] **Global search di header** — sengaja belum ada di header (dihapus dari UI). Follow-up bila dibutuhkan: input + API search + navigasi.
- [ ] **Notifikasi in-app** — bell + dropdown kosong. Follow-up: API notifikasi, unread badge, realtime.
- [ ] **Collapsed sidebar desktop** — saat ini hanya drawer mobile. Follow-up: toggle icon-only + tooltip.

### Feedback & loading (DESIGN §9)

- [x] **Toast system** — `ToastProvider` + `useToast`; sukses Devices memakai toast (error tetap dialog).
- [x] **Skeleton datagrid Devices** — memakai `DataListSkeleton` bersama dengan Broadcast (baris tabel di desktop, kartu di mobile; lihat [03-DEVICE](./03-DEVICE.md)).
- [x] **Skeleton loaders halaman lain** — Overview KPI, Messages, Broadcast, Settings.

### Restyle halaman lain ke DESIGN

- [x] Overview — KPI, grafik periode, aktivitas, kuota (data API)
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
| `Layout.tsx` | Shell: sidebar fixed + drawer + Header + main |
| `Sidebar.tsx` | Nav navy |
| `Header.tsx` | Notifikasi placeholder + UserMenu (kanan) |
| `UserMenu.tsx` | Avatar + dropdown Settings/Logout |
| `Logo.tsx` | Variant `dark` untuk sidebar (invert) |
| `components/ui/Input.tsx` | Field teks standar (`hideLabel`, `leading`) |
| `components/ui/Select.tsx` | Select standar (bukan native default styling) |
| `components/ui/*` | Primitive standar — jangan buat tampilan one-off |

## Verifikasi

```bash
cd frontend
npm run build
```

Manual: sidebar navy + active; drawer mobile; header notif/avatar; Devices datagrid fixed + skeleton/empty + pagination.
