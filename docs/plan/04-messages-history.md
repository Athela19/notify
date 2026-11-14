# Rencana — Riwayat Pesan, Detail, Resend, dan Media

Dokumen acuan: `docs/CLAUDE.md`, `docs/PRD.md`, `docs/TRD.md` (§2.2–2.3), `docs/ERD.md` (§3.4–3.6), `docs/feat/04-MESSAGING.md`.

Status: belum dikerjakan.
Prasyarat: tidak ada.

## 1. Tujuan

Menutup selisih antara backend messaging yang sudah lengkap dan UI yang baru memakai jalur percakapan.

Hasil akhir:

- Pengguna bisa melihat riwayat pesan global dengan filter dan pagination.
- Pesan gagal bisa diperiksa alasannya dan dikirim ulang dari UI.
- Media keluar dan masuk bisa dilihat kembali.
- Pesan bisa dikirim dengan lampiran langsung dari dalam percakapan.

## 2. Kondisi Saat Ini

| Bagian | Status |
|---|---|
| `GET /api/v1/messages` | Ada: cursor, filter `device_id`, `direction`, `status`, `from`, `to`, `limit` (maks 100) |
| `GET /api/v1/messages/{id}` | Ada: pesan + `status_events` |
| `POST /api/v1/messages/{id}/resend` | Ada |
| `POST /api/v1/conversations/{id}/messages` | Ada, **teks saja** |
| `POST /api/v1/messages` | Ada, mendukung multipart media |
| Penyajian media | **Tidak ada** — `content.media_path` menyimpan path disk, tidak bisa diakses klien |
| UI Messages | Hanya thread + daftar percakapan; `useMessages`, `useMessage`, `useResendMessage` tidak terpakai |
| Pagination thread | Tidak ada; `limit: 50` tetap |

## 3. Keputusan yang Perlu Dikonfirmasi

| # | Keputusan | Usulan |
|---|---|---|
| 1 | Cara akses media | Endpoint `GET /api/v1/messages/{id}/media` dengan cek tenant, bukan signed URL |
| 2 | Format path media baru | Relatif terhadap `MEDIA_DIR`; data lama yang absolut tetap dibaca |
| 3 | Tipe yang boleh `inline` | `image/jpeg`, `image/png`, `image/webp`, `image/gif`, `audio/*`, `video/mp4`, `application/pdf`; selain itu `attachment` |
| 4 | Navigasi riwayat | Tab di halaman Messages (bukan route baru) |
| 5 | Batas resend | Hanya pesan `status = failed` |
| 6 | Filter riwayat | Device, status, arah, rentang tanggal; tanpa pencarian teks |

## 4. Backend

### 4.1 Endpoint media

File: `backend/internal/messaging/handler.go`, `routes.go`, `media.go`.

- `GET /api/v1/messages/{id}/media` dengan `guard.Session`.
- Alur: ambil pesan berdasarkan `tenant_id` dari konteks → baca `content.media_path` → validasi path berada di bawah `mediaRoot()/tenantID` → buka file → set header → stream.
- Tolak `404 NOT_FOUND` bila pesan bukan milik tenant, tidak punya media, atau file hilang.
- Header wajib: `Content-Type`, `Content-Length`, `Content-Disposition`, `X-Content-Type-Options: nosniff`, `Cache-Control: private, max-age=300`.
- Jangan pernah menyajikan SVG/HTML inline.
- Batas ukuran baca mengikuti `maxMediaBytes` (16 MB).

### 4.2 Balasan dengan media

File: `backend/internal/messaging/handler.go`, `service.go`, `model.go`.

- Ubah `Service.Reply` menerima `ReplyInput{Text, MediaPath, MediaMIME, MediaName}`.
- `POST /conversations/{id}/messages` menerima `multipart/form-data` (field `text`, `file`) dan tetap menerima JSON untuk kompatibilitas.
- Validasi: minimal salah satu dari teks atau file terisi.
- Reuse `SaveUpload` dan `enqueue` yang sudah dipakai `Service.Send`.

### 4.3 Penyimpanan path

- Ekstrak logika file dari `messaging/media.go` ke paket baru `backend/internal/media`:
  - `Root()`, `SaveUpload(tenantID, fh)`, `SaveReader(tenantID, name, r)`, `Open(tenantID, relPath)`, `Remove(relPath)`.
- `messaging` memakai paket tersebut; tidak ada duplikasi path logic.
- Path baru disimpan **relatif** terhadap `MEDIA_DIR`. Data lama yang absolut tetap didukung lewat validasi prefix direktori tenant.
- `Open` menolak path yang keluar dari direktori tenant (path traversal).
- Tidak ada perubahan skema; `messages.content` sudah `jsonb`.

## 5. Kontrak API

| Method | Endpoint | Sukses | Error |
|---|---|---|---|
| GET | `/api/v1/messages` | `200` daftar + `next_cursor` | `401` |
| GET | `/api/v1/messages/{id}` | `200` pesan + `status_events` | `404` |
| GET | `/api/v1/messages/{id}/media` | `200` file | `404` |
| POST | `/api/v1/messages/{id}/resend` | `202` pesan baru | `404`, `409` bila status bukan `failed` |
| POST | `/api/v1/conversations/{id}/messages` | `202` pesan | `422 VALIDATION_ERROR` |

## 6. Frontend

File baru:

| File | Isi |
|---|---|
| `src/components/messages/MessageHistory.tsx` | Tabel riwayat + filter + infinite scroll |
| `src/components/messages/MessageDetailDialog.tsx` | Detail, timeline status, alasan gagal, tombol resend |
| `src/components/messages/MediaPreview.tsx` | Render gambar/audio/video/dokumen dari endpoint media |

File yang diubah:

| File | Perubahan |
|---|---|
| `src/pages/Messages.tsx` | Tab "Percakapan" dan "Riwayat" |
| `src/hooks/useMessages.ts` | `useInfiniteQuery` untuk riwayat dan thread; `useReply` menerima file |
| `src/services/messages.ts` | Helper URL media + `reply` multipart |
| `src/types/message.ts` | `content.media_path`, `failure_reason`, tipe status event |

Perilaku UI:

- Filter riwayat mengirim parameter ke server; tidak memfilter di klien.
- Baris menampilkan: waktu, arah, kontak, device, tipe, status badge, ringkasan konten.
- Status `failed` menampilkan `failure_reason` dan tombol **Kirim ulang**.
- Klik baris membuka detail; detail memuat timeline dari `status_events`.
- Thread percakapan memakai tombol **Muat pesan sebelumnya** dengan cursor.
- Composer punya tombol lampiran; preview file sebelum kirim.
- Media yang gagal dimuat menampilkan teks "Media tidak tersedia" tanpa merusak layout.
- State loading, kosong, dan error harus ada di kedua tab.

Realtime: `patchMessageCaches` sudah menangani `status` dan `created`; pastikan cache riwayat (`['messages', params]`) ikut ter-invalidate atau ter-patch.

## 7. Test dan Verifikasi

Backend:

- Unit: validasi `ReplyInput`, penolakan pesan tanpa teks dan tanpa file.
- Handler test: media tenant lain → `404`; path di luar root → `404`; file hilang → `404`; header `nosniff` ada.
- Integration: kirim media → ambil pesan → akses media; resend hanya untuk `failed`.
- `go vet ./...`, `go test ./...`.

Frontend:

- `npm run build` (termasuk `tsc --noEmit`).
- Manual: kirim teks + media dari chat, terima pesan masuk, buka riwayat, filter `failed`, resend, buka media.

## 8. Urutan Pengerjaan

1. Endpoint media + test keamanan path.
2. Dukungan multipart pada `Reply`.
3. Tipe, service, hook frontend.
4. Tab Riwayat + detail + resend.
5. Lampiran dan pagination thread.
6. Perbarui `docs/feat/04-MESSAGING.md` dan `README.md`.

## 9. Risiko

- **Path traversal**: jangan percaya `media_path`; selalu resolusi dan cek prefix direktori tenant.
- **XSS via file**: jangan `inline` untuk SVG/HTML; set `nosniff`.
- **Data lama**: path absolut sudah tersimpan; jangan mengubahnya, cukup dukung dua format.
- **Beban query**: riwayat memakai index `messages_tenant_device_created_idx`; filter status memakai `messages_tenant_status_idx`.

## 10. Definisi Selesai

- [ ] Riwayat global bisa difilter dan dipaginasi dari UI.
- [ ] Detail menampilkan timeline dan alasan gagal.
- [ ] Resend berfungsi dan hanya untuk pesan gagal.
- [ ] Media keluar dan masuk bisa dilihat.
- [ ] Kirim media dari dalam percakapan berfungsi.
- [ ] Isolasi tenant pada endpoint media teruji.
- [ ] `go test ./...` dan `npm run build` lulus.
- [ ] `docs/feat/04-MESSAGING.md` diperbarui.

## 11. Follow-up

- Pencarian teks penuh pada riwayat.
- Resend massal untuk broadcast penerima gagal.
- Ekspor riwayat ke CSV.
