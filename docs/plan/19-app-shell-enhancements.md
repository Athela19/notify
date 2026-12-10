# Rencana — App Shell Enhancements (Search, Sidebar, Tema)

**Status:** Belum dikerjakan
**Revisi:** 2026-11-18
**Prasyarat:** Tidak ada. Prasyarat tautan dokumentasi API **sudah terpenuhi**: Swagger UI dari [07-swagger](./07-swagger.md) sudah diimplementasikan (route `/swagger/` bila `SWAGGER_ENABLED=true`; lihat `docs/feat/20-API-DOCS.md`). Yang belum dikerjakan adalah item navigasi "Dokumentasi API" di sidebar frontend — terverifikasi belum ada di `frontend/src/components/layout/Sidebar.tsx`.

Dokumen acuan: `docs/DESIGN.md`, `docs/feat/11-APP-SHELL.md`, `docs/feat/02-DASHBOARD.md`.

## 1. Tujuan

Melengkapi shell aplikasi yang masih kurang: pencarian global, sidebar desktop yang bisa diciutkan, mode gelap, dan tautan dokumentasi API di navigasi.

## 2. Kondisi Saat Ini

| Area | Fakta |
|---|---|
| Global search | Tidak ada di header; sengaja dihapus dari UI. |
| Sidebar | Desktop fixed 240px; mobile drawer dari kanan. Belum ada mode icon-only. |
| Tema | Hanya light mode; token warna ada di Tailwind config + CSS variables. |
| Dokumentasi API | Swagger UI **sudah tersedia** di `/swagger/` (plan 07 selesai, feat/20), tetapi item/nav "Dokumentasi API" **belum ada** di sidebar frontend (`Sidebar.tsx` tidak memuatnya). |
| Notifikasi | Placeholder; dikerjakan di plan 18. |

## 3. Ruang Lingkup

| Masuk | Di luar |
|---|---|
| Pencarian global lintas device, percakapan, siaran | Full-text search pesan dengan ranking lanjutan |
| Command palette / hasil pencarian dengan navigasi | Pencarian lintas tenant |
| Sidebar desktop collapsed + tooltip + persistensi | Mengubah struktur navigasi utama |
| Light/dark mode + preferensi tersimpan | Tema kustom per tenant |
| Tautan “Dokumentasi API” di sidebar frontend (menunjuk Swagger UI yang sudah ada) | Membangun OpenAPI itu sendiri (sudah selesai di plan 07) |
| Aksesibilitas keyboard untuk search dan sidebar | Animasi kompleks |

## 4. Keputusan yang Perlu Dikonfirmasi

| # | Keputusan | Usulan |
|---|---|---|
| 1 | Cakupan search | Device (nama/nomor), percakapan (nama/nomor), siaran (nama). Pesan terbaru fase berikut. |
| 2 | Endpoint search | `GET /api/v1/search?q=&limit=` mengembalikan grup hasil + `href`. |
| 3 | UI search | Command palette (`Ctrl/Cmd+K`) + input di header desktop; ikon search di mobile. |
| 4 | Debounce | 250 ms, minimal 2 karakter. |
| 5 | Sidebar collapsed | Tombol toggle di bawah logo; lebar 72px; tooltip label; simpan di `localStorage`. |
| 6 | Tema | `class="dark"` di `<html>`; ikuti `prefers-color-scheme` saat pertama, simpan pilihan user. |
| 7 | Dokumentasi API | Tampil di grup Pengembang dan menunjuk ke Swagger UI yang sudah ada di `/swagger/` (plan 07 selesai). Pertimbangkan perilaku saat `SWAGGER_ENABLED=false` (route dokumentasi mengembalikan `404`) — misalnya tampilkan item hanya bila endpoint diketahui aktif, atau terima perilaku 404 tersebut secara eksplisit. |

## 5. Backend

Tidak ada migrasi database.

### 5.1 Pencarian global

- Paket `internal/search` atau endpoint di `internal/dashboard` (pilih yang paling kecil).
- Query tenant-scoped dengan `ILIKE` dan index yang sudah ada; batasi 5 hasil per grup.
- Bentuk respons:

```json
{
  "success": true,
  "data": {
    "devices": [{ "id": "...", "label": "Nomor Utama", "href": "/devices?q=..." }],
    "conversations": [{ "id": "...", "label": "Budi", "href": "/messages?..." }],
    "broadcasts": [{ "id": "...", "label": "Promo", "href": "/siaran?..." }]
  },
  "meta": null
}
```

- Rate limit ringan (mis. 60/menit per user) memakai plan 03 bila tersedia.
- Audit tidak diperlukan untuk pencarian.

## 6. Frontend

### 6.1 Global search

- Komponen `GlobalSearch` di header (desktop) dan ikon di mobile.
- Command palette memakai `Dialog` shared; input di slot header, hasil scroll di body.
- Navigasi keyboard: panah atas/bawah, Enter, Escape.
- Empty state dan loading skeleton singkat.
- Hasil difilter berdasarkan tenant dari sesi; jangan menyimpan query sensitif di log.

### 6.2 Sidebar collapsed

- State `collapsed` di `Layout` + `localStorage`.
- Label disembunyikan, ikon tetap; tooltip saat hover/focus.
- Konten utama menyesuaikan padding (`md:pl-[72px]` vs `md:pl-sidebar`).
- Mobile tidak terpengaruh (tetap drawer).

### 6.3 Tema

- Tambah toggle di `UserMenu` atau header.
- Terapkan kelas `dark` sebelum render untuk menghindari flash (script kecil di `index.html`).
- Pastikan token DESIGN tersedia untuk dark: background, card, border, text, input, sidebar.
- Audit halaman utama (Ringkasan, Devices, Messages, Siaran, Settings, Auth) untuk kontras.

### 6.4 Navigasi dokumentasi API

- Tambah item sidebar “Dokumentasi API” (ikon sesuai, grup Pengembang) yang menunjuk ke `/swagger/` — Swagger UI-nya sudah tersedia sejak plan 07 selesai; item sidebarnya sendiri yang belum ada dan menjadi pekerjaan bagian ini.
- Jangan tampilkan item yang mengarah ke halaman kosong; bila `SWAGGER_ENABLED=false`, route akan `404` — tangani sesuai keputusan #7.

## 7. Verifikasi

- Unit test endpoint search (tenant isolation, limit, query pendek).
- Manual:
  - `Ctrl/Cmd+K`, cari device/percakapan/siaran, navigasi hasil.
  - Mobile: ikon search, keyboard tidak menutupi hasil.
  - Collapse sidebar lalu refresh; state bertahan.
  - Toggle tema di semua halaman utama; tidak ada teks/komponen yang tidak terbaca.
- `go vet ./...`, `go test ./...`, `npm run build`.

## 8. Acceptance Criteria

- [ ] Pencarian global menemukan device/percakapan/siaran milik tenant sendiri.
- [ ] Hasil pencarian dapat dinavigasi dengan keyboard dan mouse.
- [ ] Sidebar desktop dapat diciutkan dan state-nya bertahan.
- [ ] Light/dark mode berfungsi dan preferensi tersimpan.
- [ ] Tidak ada flash tema yang mengganggu saat memuat.
- [ ] Item sidebar "Dokumentasi API" ada dan menunjuk ke Swagger UI `/swagger/` yang sudah tersedia (perilaku saat `SWAGGER_ENABLED=false` sesuai keputusan #7).
- [ ] Dokumentasi `docs/feat/11-APP-SHELL.md` diperbarui.

## 9. Risiko

- Dark mode menyentuh hampir semua halaman; kerjakan bertahap dan audit kontras.
- Pencarian `ILIKE` dapat lambat pada data besar; pantau dan tambahkan index trigram bila perlu.
- Command palette bisa bentrok dengan shortcut browser; gunakan `Ctrl/Cmd+K` yang umum.
