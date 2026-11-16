# Rencana — Pagination dan Pencarian Broadcast

Dokumen acuan: `docs/CLAUDE.md`, `docs/TRD.md` (§2.2), `docs/ERD.md` (§3.9–3.10), `docs/feat/04-MESSAGING.md`.

Status: selesai — implementasi, unit/integration test, dan build lulus; verifikasi manual 200+ penerima di browser belum dijalankan.
Prasyarat: tidak ada.

## 1. Tujuan

Membuat daftar broadcast dan daftar penerima bisa ditelusuri pada data besar.

Kondisi awal:

- Detail broadcast mengambil penerima sekali dengan `per_page: 100`.
- Pencarian penerima hanya memfilter halaman yang sedang tampil di klien.
- Daftar broadcast belum mendukung pencarian nama.
- Tidak ada total, sehingga pengguna tidak tahu masih ada data lain.

## 2. Ruang Lingkup

| Masuk | Di luar |
|---|---|
| Pencarian nama broadcast di server | Retry per penerima |
| Pagination penerima + total | Ekspor CSV |
| Filter status penerima | Broadcast terjadwal |
| Pencarian nomor penerima | Perubahan skema |

## 3. Keputusan yang Perlu Dikonfirmasi

| # | Keputusan | Usulan |
|---|---|---|
| 1 | Bentuk pagination | `page`/`per_page` + `meta.total` (konsisten dengan endpoint sekarang) |
| 2 | Batas `per_page` | Maksimum 100, default 50 |
| 3 | Pencarian nama broadcast | `ILIKE '%q%'` pada nama broadcast **dan** nama device |
| 4 | Pencarian penerima | Nomor telepon, `ILIKE` dengan prefix index bila tersedia |
| 5 | Filter status penerima | `pending`, `queued`, `sent`, `failed`, `skipped` |
| 6 | `q` terlalu panjang | Ditolak `422 VALIDATION_ERROR` (maks 100 karakter), bukan dipotong |

## 4. Backend

### 4.1 Daftar broadcast

File: `backend/internal/broadcast/model.go`, `repo.go`, `handler.go`.

- Tambahkan `Q string` ke `ListFilter`.
- `Count` dan `List` menambahkan `(COALESCE(NULLIF(b.name, ''), 'Broadcast') ILIKE '%' || $n || '%' OR d.name ILIKE '%' || $n || '%')` bila `Q` tidak kosong.
- Handler membaca `q` dari query; trim; service menolak panjang >100 karakter dengan `422`.
- Tidak perlu indeks baru untuk dataset kecil; catat bila nanti perlu `pg_trgm`.

### 4.2 Penerima

File: `backend/internal/broadcast/model.go`, `repo.go`, `service.go`, `handler.go`.

- Ubah `ListRecipients(ctx, tenantID, broadcastID, limit, offset)` menjadi menerima struct:

```go
type RecipientFilter struct {
    Status string
    Q      string
    Limit  int
    Offset int
}
```

- Tambahkan `CountRecipients` dengan filter yang sama.
- `Service.Recipients` mengembalikan `([]Recipient, ListMeta, error)`; `ListMeta` berisi `page`, `per_page`, `total`, `total_pages` (dipakai shared `Pagination`).
- Handler mengembalikan `meta: { page, per_page, total, total_pages }`.
- Validasi status terhadap daftar yang diizinkan; nilai asing → `422 VALIDATION_ERROR`.
- Urutkan `created_at ASC, id ASC` agar pagination stabil saat timestamp sama.
- Pastikan query tetap menyertakan `tenant_id` dan verifikasi broadcast milik tenant.

### 4.3 Indeks

Tidak ada migrasi wajib. Bila data sudah besar dan pencarian nomor lambat, tambahkan indeks terpisah setelah diukur (butuh izin skema).

## 5. Kontrak API

| Method | Endpoint | Parameter baru | Meta |
|---|---|---|---|
| GET | `/api/v1/broadcasts` | `q` | `page`, `per_page`, `total`, `total_pages` |
| GET | `/api/v1/broadcasts/{id}/recipients` | `page`, `per_page`, `status`, `q` | `page`, `per_page`, `total`, `total_pages` |

Contoh respons penerima:

```json
{
  "success": true,
  "data": { "recipients": [] },
  "meta": { "page": 2, "per_page": 50, "total": 431, "total_pages": 9 }
}
```

## 6. Frontend

File yang diubah:

| File | Perubahan |
|---|---|
| `src/services/broadcasts.ts` | parameter `q`, `status`, `page`; tipe meta |
| `src/hooks/useBroadcasts.ts` | query key memuat filter; `placeholderData` saat pindah halaman |
| `src/pages/Broadcast.tsx` | `PageHeader` + `SearchInput`/`FilterSelect`; debounce 300 ms; parameter `q` ke server |
| `src/components/broadcast/BroadcastDetailDialog.tsx` | filter status, pencarian, pager, total memakai shared `Dialog` header + `DataTable`/`Pagination`; jangan taruh filter di body list |

Perilaku UI:

- Wajib memakai shared `components/ui`; jangan membuat input/select/list/dialog manual.
- Search/filter daftar broadcast di `PageHeader`; search/filter penerima di slot `header` `Dialog`, bukan di body list.
- Pencarian mengirim request ke server, bukan memfilter array lokal.
- Ganti halaman tidak mengosongkan dialog; tampilkan indikator loading ringan.
- Tampilkan "Menampilkan 1–50 dari 431 penerima".
- Baris gagal menampilkan `failure_reason` (tooltip atau kolom).
- Reset ke halaman 1 saat filter atau kata kunci berubah.
- State kosong membedakan "belum ada penerima" dan "tidak ada hasil untuk filter ini".

## 7. Test dan Verifikasi

- Integration: `q` pada broadcast mengembalikan subset yang benar dan total konsisten.
- Integration: filter status + pagination penerima menghasilkan total yang sama dengan hitungan manual.
- Integration: broadcast tenant lain → `404`.
- Unit: validasi status asing dan `q` terlalu panjang.
- `go vet ./...`, `go test ./...`, `npm run build`.
- Manual: broadcast 200+ penerima, uji pindah halaman, filter, dan pencarian.

## 8. Urutan Pengerjaan

1. Filter + count di repo broadcast.
2. Perubahan service/handler dan meta.
3. Service/hook frontend.
4. UI pencarian dan pager.
5. Test dan dokumentasi `docs/feat/04-MESSAGING.md`.

## 9. Risiko

- **Query ganda**: count + list menambah satu query; terima untuk ukuran sekarang, ukur bila lambat.
- **Debounce**: pastikan request lama tidak menimpa hasil baru (Gunakan `AbortSignal` atau query key yang konsisten).
- **Konsistensi total**: hitung total dengan filter yang sama, bukan total keseluruhan.

## 10. Definisi Selesai

- [x] Daftar broadcast bisa dicari dari server.
- [x] Penerima bisa dipaginasi, difilter, dan dicari.
- [x] Total dan rentang data ditampilkan.
- [x] Isolasi tenant tetap terjaga.
- [x] Test dan build lulus.
- [ ] Verifikasi manual broadcast 200+ penerima di browser (butuh API/database berjalan).

## 11. Follow-up

- Retry per penerima gagal.
- Ekspor hasil broadcast.
- Broadcast terjadwal.
