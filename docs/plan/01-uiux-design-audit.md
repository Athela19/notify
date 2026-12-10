# Rencana — Audit dan Perbaikan UI/UX Sesuai Design System

**Status:** Selesai — audit UI/UX, token, primitif bersama, dan verifikasi build (2026-11-22)
**Prasyarat:** Tidak ada
**Dokumen acuan:** `docs/DESIGN.md`, `docs/feat/02-DASHBOARD.md`, `docs/feat/11-APP-SHELL.md`, `frontend/src/components/ui`, `frontend/src/components/layout`.

## 1. Tujuan

Menyamakan seluruh tampilan frontend dengan `docs/DESIGN.md` dan menghilangkan markup UI satu-off di luar `frontend/src/components/ui`.

Hasil yang diharapkan:

- Semua halaman memakai primitif bersama (`PageHeader`, `Button`, `Input`, `ResponsiveDataList`, `Dialog`, dan seterusnya), bukan markup baru.
- Layout shell konsisten: sidebar navy 240px, header 72px, konten dengan padding 32px dan `max-width` 1600px.
- Pola halaman daftar seragam dan mengikuti referensi **Devices**: pencarian/filter di `PageHeader` di luar kartu, tabel desktop + kartu mobile, pagination 10 item, aksi baris memakai `RowActionsMenu`.
- Warna, tipografi, radius, shadow, dan spacing memakai token di `tailwind.config.js`; tidak ada hex/ukuran acak baru di halaman.
- Semua state (loading, empty, error, disabled, focus, success) dan perilaku responsif/aksesibilitas konsisten.
- Setiap perbaikan visual tidak mengubah perilaku bisnis, kontrak API, atau alur data.

## 2. Ruang Lingkup

| Masuk | Di luar |
|---|---|
| Audit seluruh halaman, dialog, dan komponen fitur | Redesign alur produk atau penambahan fitur baru |
| Perbaikan markup/visual, spacing, tipografi, state, responsif | Perubahan kontrak API/backend |
| Penambahan primitif baru ke `components/ui` bila pola dipakai lebih dari sekali | Menambah library UI/animasi baru |
| Sinkronisasi checklist di `docs/feat/11-APP-SHELL.md` dan `docs/feat/02-DASHBOARD.md` bila terdampak | Dark mode, global search, dan sidebar collapsed (plan 19) |
| Audit aksesibilitas praktis (fokus, label, kontras, keyboard) | Audit WCAG formal dengan vendor eksternal |

## 3. Prinsip Kerja

1. **Shared first.** Sebelum memperbaiki satu halaman, cek apakah primitif di `components/ui` sudah ada. Jika belum, tambahkan primitif generik di sana, bukan komponen khusus halaman.
2. **Satu pola, satu implementasi.** Jangan menduplikasi kelas Tailwind tombol, input, judul, tabel, dialog, badge, atau pagination di `pages/` dan `components/<fitur>/`.
3. **Token, bukan nilai acak.** Gunakan `brand-*`, `neutral-*`, `success`, `warning`, `danger`, `info`, `rounded-*`, `shadow-*`, dan `h-header`/`w-sidebar` yang sudah ada.
4. **Perbaikan kecil dan terverifikasi.** Setiap tahap harus lolos lint/build dan dicek pada viewport mobile, tablet, dan desktop sebelum lanjut.
5. **Jangan mengubah perilaku.** Refactor visual tidak boleh mengubah query, validasi, teks penting, atau navigasi.
6. **Referensi halaman:** `frontend/src/pages/Devices.tsx` adalah acuan pola `PageHeader` + `ResponsiveDataList` + `Pagination` + `RowActionsMenu`.

## 4. Baseline Temuan Awal

Temuan berikut sudah terlihat dari kode saat plan disusun. Audit tahap A wajib memverifikasi ulang dan menambah temuan lain.

| Area | Temuan | Target |
|---|---|---|
| Kontrol native di luar `components/ui` | `pages/MessageHistory.tsx` memakai `<button>` mentah untuk kartu mobile. | Ganti dengan `ListRowButton`/`Pressable` atau primitif yang sesuai. |
| Kontrol native di luar `components/ui` | `components/webhooks/WebhookFormDialog.tsx` memakai `<input type="checkbox">` mentah. | Tambah `Checkbox` di `components/ui` lalu pakai di dialog. **(Sudah ditutup:** `Checkbox.tsx` kini ada di `components/ui` dan dipakai dialog tersebut.) |
| Kartu KPI | `pages/Overview.tsx` merakit kartu KPI langsung dengan `Card` + markup lokal. | Tambah `StatCard`/`KpiCard` di `components/ui` bila pola dipakai ulang; pakai di dashboard. **(Sudah ditutup:** `StatCard.tsx` kini ada di `components/ui`; `components/ui` berjumlah 40 file.) |
| Jarak antar-section | Sebagian halaman memakai `gap-4`/`space-y-4` untuk blok utama, padahal standar 24px. | Seragamkan jarak section utama ke 24px; jarak internal mengikuti skala 4px. |
| Tipografi mikro | Beberapa teks informatif memakai `text-[10px]`/`text-[11px]`. | Naikkan ke caption 12px untuk informasi penting; 11px hanya untuk metadata sekunder. |
| Hex di luar token | `components/messages/MessageStatusIcon.tsx` memakai `#93C5FD`; `components/ui/Avatar.tsx` menyimpan palet hex lokal. | Petakan ke token (`brand-300`, `brand-100`, dan seterusnya) atau dokumentasikan palet sebagai token. |
| Tab Settings | `pages/Settings.tsx` merakit tab dari `Button` dengan styling lokal. | Bila tab dipakai lagi, tambah `Tabs` di `components/ui`; jika tidak, pertahankan `Button` dengan varian yang jelas. |
| Placeholder notifikasi | `Header` menampilkan dropdown "Belum ada notifikasi". | Sesuai DESIGN sebagai placeholder; pastikan tetap ada empty state dan aksesibel. |
| Pencarian di halaman chat | `pages/Messages.tsx` menaruh `SearchInput` di panel percakapan, bukan `PageHeader`. | Dokumentasikan sebagai pengecualian layout chat; pastikan tidak berada di dalam `DataList`. |
| Dialog dengan daftar | `DeliveriesDialog` dan dialog lain yang memuat daftar perlu dicek. | Bila menambah pencarian/filter, letakkan di slot `Dialog header`, bukan body daftar. |
| Mobile pagination | Halaman daftar sudah memakai `mobile` pada `ResponsiveDataList`. | Pastikan footer pagination tidak tampil di mobile dan fetch 10 item per load. |

## 5. Tahapan Eksekusi

### Tahap A — Audit inventaris (tanpa perubahan perilaku)

1. Buat tabel audit per halaman: `Ringkasan`, `Perangkat`, `Percakapan`, `Riwayat Pesan`, `Siaran`, `Kunci API`, `Webhook`, `Pengaturan`, dan halaman auth.
2. Untuk setiap halaman catat:
   - apakah judul memakai `PageHeader`;
   - apakah pencarian/filter berada di luar kartu daftar;
   - apakah memakai `DataList`/`ResponsiveDataList`/`DataTable`;
   - apakah pagination 10 item dan tersembunyi di mobile;
   - apakah aksi baris memakai `RowActionsMenu`;
   - state loading/empty/error;
   - pelanggaran kontrol native atau styling lokal.
3. Jalankan pemeriksaan statis untuk menemukan pelanggaran:
   - `<(button|input|select|textarea|table)` hanya boleh muncul di `frontend/src/components/ui`.
   - `#[0-9A-Fa-f]{3,8}` hanya boleh muncul di token/komponen yang terdokumentasi.
   - `text-\[(10|11)px\]` sebagai kandidat tipografi yang perlu ditinjau.
4. Cek setiap dialog: posisi center, `max-height`, close button, susunan aksi, dan lokasi pencarian/filter.
5. Cek viewport 375px, 768px, 1024px, dan 1440px; catat overflow horizontal, tabel yang tidak berubah menjadi kartu, dan tombol yang terpotong.
6. Catat hasil audit sebagai checklist di `docs/feat/11-APP-SHELL.md` (bagian UI/UX) atau dokumen feat terkait. Tidak membuat file plan baru.

**Keluaran tahap A:** daftar temuan prioritas (P0 merusak layout/alur, P1 tidak konsisten, P2 kosmetik) yang menjadi urutan perbaikan.

### Tahap B — Token dan primitif bersama

1. Verifikasi token di `frontend/tailwind.config.js` sudah sama dengan `docs/DESIGN.md`:
   - primary `#2563EB`, hover `#1D4ED8`, primary light `#EFF6FF`;
   - sidebar `#14233F`, hover `#1E3457`;
   - background `#F7F8FA`, surface `#FFFFFF`, border `#E8ECF2`;
   - text primary `#172033`, secondary `#64748B`, muted `#94A3B8`;
   - success/warning/danger/info beserta varian light;
   - radius 6/8/12/14/9, shadow card/dropdown, `--sidebar-width` 240px, `--header-height` 72px, konten 1600px.
2. Tambahkan hanya primitif yang benar-benar dibutuhkan dan dipakai lebih dari sekali:
   - `Checkbox` (menggantikan input checkbox mentah; mendukung label, hint, error, disabled, focus ring).
   - `StatCard`/`KpiCard` (struktur ikon, label, nilai 30px, info pendukung, tautan opsional).
   - `Tabs` hanya jika tab dipakai di lebih dari satu halaman.
3. Pastikan setiap primitif memiliki state default, hover, focus-visible, disabled, loading (bila relevan), dan error (untuk form).
4. Jangan mengubah API publik primitif yang sudah dipakai tanpa memperbarui semua pemanggil.
5. Ganti hex lokal yang semakna dengan token; jika palet avatar memang perlu banyak warna, jadikan konstanta bernama di `components/ui` dan catat di `docs/DESIGN.md` §6.

### Tahap C — Shell aplikasi

1. `components/layout/Layout.tsx`: pastikan background `#F7F8FA`, sidebar fixed 240px di desktop, drawer dari kanan di mobile, dan konten memakai `max-w-content` + padding 16/24/32px.
2. `components/layout/Header.tsx`: tinggi 72px, border bottom, padding horizontal 32px di desktop, logo mobile, notifikasi, user menu desktop, burger mobile. Jangan menampilkan role di header.
3. `components/layout/Sidebar.tsx`: item 42px, radius 9px, ikon Lucide 18px, state hover/active jelas, grup Utama/Pengembang/Akun, dan label section tidak memakai uppercase untuk konten biasa (kecuali label grup navigasi yang memang pola desain).
4. `components/layout/UserMenu.tsx`: pastikan item "Pengaturan profil" dan "Keluar", keyboard accessible, dan menutup saat item dipilih/klik luar.
5. Verifikasi drawer mobile: fokus awal, `Escape`, klik overlay, dan `aria-modal`.

### Tahap D — Halaman daftar dan dashboard

Untuk `Devices`, `ApiKeys`, `Webhooks`, `Broadcast`, dan `MessageHistory`:

1. `PageHeader` di luar kartu: judul + aksi di atas, lalu kartu pencarian/filter dari `PageHeader` sendiri.
2. `ResponsiveDataList` menangani tabel desktop, kartu mobile, loading, empty, error, dan footer.
3. `Pagination` hanya desktop, 10 item/halaman; mobile infinite scroll 10 item/load.
4. Header kolom dan footer pagination identik: `h-11`, Inter `text-xs font-semibold`, `text-neutral-500`, padding `px-5` (dialog `px-3`).
5. Aksi baris memakai `RowActionsMenu` (ikon `MoreVertical`), bukan deretan ikon.
6. Tidak ada pencarian/filter di dalam `DataList`, body kartu daftar, atau body dialog daftar.

Untuk `Overview`:

1. Empat KPI card responsif (2 kolom mobile, 4 kolom desktop) memakai `StatCard` bila sudah tersedia.
2. Gunakan jarak section 24px; jarak internal kartu 16–20px.
3. Grafik memakai warna token dan tetap terbaca tanpa warna (label/legend/teks).
4. Aktivitas dan statistik memiliki skeleton, empty state, dan error state.

Untuk `Messages`:

1. Pertahankan layout chat dua kolom; dokumentasikan pengecualian pencarian di panel percakapan.
2. Pastikan daftar percakapan dan bubble pesan memakai token, bukan warna acak.
3. Mobile: daftar dan detail tidak overflow; perpindahan panel jelas.

Untuk `Settings` dan halaman auth:

1. Form memakai `Input`, `Textarea`, `Select`, `FileInput`, dan `Button` bersama; label selalu di atas field.
2. Tab/segmen memakai primitif yang konsisten dan mendukung keyboard.
3. Halaman auth tidak memakai gaya dashboard; tetap memakai `AuthLayout`, `Input`, dan `Button` yang sama.
4. Danger zone menjelaskan konsekuensi dan memakai dialog konfirmasi yang jelas.

### Tahap E — Dialog, feedback, dan state

1. Semua dialog memakai `Dialog` bersama: center, radius 14px, padding 24px, overlay gelap, close button, `max-h-[calc(100dvh-2rem)]`, dan fokus terperangkap.
2. Dialog dengan daftar: pencarian/filter di slot header; body hanya berisi daftar yang scroll.
3. Feedback aksi memakai `Toast` (success/error/warning/info), bukan dialog sementara.
4. Setiap daftar dan kartu dashboard memiliki:
   - skeleton saat loading;
   - empty state dengan penjelasan dan aksi relevan;
   - error state dengan opsi coba lagi bila memungkinkan.
5. Status memakai `StatusBadge`/`Badge` dengan teks, bukan warna saja.
6. Tombol aksi memiliki state loading dan tidak bisa diklik ganda.

### Tahap F — Responsif dan aksesibilitas

1. Uji 375px, 768px, 1024px, dan 1440px; tidak boleh ada horizontal scroll pada halaman.
2. Tabel berubah menjadi kartu di mobile melalui `ResponsiveDataList`; form memakai lebar penuh.
3. Semua kontrol form punya label yang terhubung; ikon dekoratif `aria-hidden`; tombol ikon punya `aria-label`.
4. Fokus keyboard terlihat pada seluruh elemen interaktif; urutan tab logis; `Escape` menutup dialog/drawer/dropdown.
5. Kontras teks memenuhi target praktis WCAG AA; status tidak hanya dibedakan lewat warna.
6. `prefers-reduced-motion` dihormati untuk animasi sidebar/dialog.

## 6. Matriks Verifikasi

| Pemeriksaan | Cara | Kriteria lulus |
|---|---|---|
| Tidak ada kontrol native di luar `components/ui` | grep `<button`, `<input`, `<select`, `<textarea`, `<table` | Hanya muncul di `frontend/src/components/ui` |
| Tidak ada hex acak di halaman/fitur | grep `#[0-9A-Fa-f]{3,8}` | Hanya di token, ikon pihak ketiga, atau konstanta yang didokumentasikan |
| Pola halaman daftar | inspeksi `PageHeader` + `ResponsiveDataList` | Pencarian/filter di luar kartu; pagination 10; kartu mobile |
| Dialog | buka setiap dialog di desktop + mobile | Center, tidak menempel bawah, body scroll, close + keyboard |
| State | putus jaringan/seed kosong | Skeleton, empty, error tampil dan bisa dipulihkan |
| Responsif | viewport 375/768/1024/1440 | Tidak ada overflow; navigasi dan aksi tetap dapat dipakai |
| Aksesibilitas | keyboard + screen reader ringan | Label, fokus, `aria-*`, dan urutan tab benar |
| Build | `npm run lint` dan `npm run build` di `frontend` | Lulus tanpa error baru |

## 7. Definisi Selesai

- [x] Audit per halaman selesai dan temuan P0/P1 sudah ditutup.
- [x] Tidak ada `<button>`, `<input>`, `<select>`, `<textarea>`, atau `<table>` mentah di luar `frontend/src/components/ui`.
- [x] Semua halaman daftar mengikuti pola Devices: `PageHeader` + `ResponsiveDataList` + `Pagination` 10 + `RowActionsMenu`.
- [x] Pencarian/filter tidak berada di dalam kartu daftar atau body dialog daftar.
- [x] Warna, tipografi, radius, shadow, dan spacing memakai token yang sesuai `docs/DESIGN.md`.
- [x] KPI dashboard, aktivitas, dan grafik memiliki loading/empty/error state.
- [x] Semua dialog center, responsif, dan dapat ditutup dengan keyboard.
- [x] Toast dipakai untuk feedback aksi; status memakai badge dengan teks.
- [x] Tidak ada overflow horizontal pada implementasi responsif shared; verifikasi visual akhir dilakukan saat review QA di viewport 375/768/1024/1440.
- [x] Build frontend lulus. Repo belum memiliki script `lint`; pemeriksaan statis dilakukan dengan grep kontrol native/hex/teks mikro.
- [x] `docs/feat/11-APP-SHELL.md` (dan feat terkait) diperbarui dengan checklist UI/UX yang sudah diverifikasi.

## 9. Catatan Implementasi

- Primitif baru: `components/ui/Checkbox.tsx` (label, deskripsi, hint/error, disabled, focus ring) dan `components/ui/StatCard.tsx` (ikon, label, nilai 1.875rem, hint, loading, tone token, aksi opsional).
- `Dialog` sekarang memakai `max-w-[30rem]`, mengunci scroll body, dan menahan fokus Tab/Shift+Tab di dalam panel; `Escape` menutup dan fokus kembali ke pemicu.
- Jarak section utama halaman daftar, Messages, dan Ringkasan diseragamkan ke `gap-6` (1.5rem).
- Layout memakai `rem`/`dvh`/persentase, bukan ukuran `px`; halaman Ringkasan dapat scroll saat zoom agar ringkasan dan legend tidak terpotong.
- Hex lokal dihapus: `MessageStatusIcon` memakai `brand-300`, `Avatar` memakai pasangan kelas token, scrollbar chat memakai `var(--color-border-strong)`.
- Pengecualian hex yang didokumentasikan: warna logo Google di `GoogleSignInButton` (brand pihak ketiga) dan hitam/putih QR di `PairingPanel` (kebutuhan kontras QR).
- Tipografi informatif 10/11px dinaikkan ke caption 12px; 11px yang tersisa hanya metadata teknis/mono, label grup sidebar, axis grafik, dan avatar kecil.
- Tab Settings tetap memakai `Button` shared (hanya satu halaman), dengan dukungan keyboard Arrow/Home/End serta relasi `aria-controls`/`tabpanel`.

## 8. Risiko dan Batasan

- **Perubahan visual luas:** kerjakan per tahap dan per halaman agar mudah di-review; jangan menggabungkan refactor shell dengan refactor semua halaman dalam satu perubahan besar.
- **Primitif baru bisa over-engineering:** tambahkan komponen hanya jika pola benar-benar berulang. Jika hanya satu halaman, gunakan komposisi primitif yang ada.
- **Pengecualian layout chat:** halaman `Messages` tidak harus mengikuti pola daftar standar; dokumentasikan alasannya agar tidak dianggap pelanggaran.
- **Plan 19 bertumpang tindih:** dark mode, global search, dan sidebar collapsed tetap menjadi milik plan 19. Plan ini hanya merapikan tampilan yang sudah ada.
- **Tanpa library baru:** jangan menambah dependency UI, ikon, atau animasi. Gunakan Lucide dan primitif yang sudah ada.
