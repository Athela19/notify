# Rencana — Retensi Data dan Pembersihan Media

Dokumen acuan: `docs/CLAUDE.md`, `docs/TRD.md` (§3.17, §4.6), `docs/ERD.md` (§9), `docs/feat/07-QUEUE.md`.

Status: selesai - job retensi worker, batch, dry run, pembersihan media, unit/build lulus; integration dan verifikasi manual menunggu environment.
Prasyarat: plan 04/06 (paket `internal/media`), plan 10 (tabel webhook).

## 1. Tujuan

Menjalankan kebijakan retensi yang sudah dirancang di ERD §9 agar data tidak tumbuh tanpa batas dan klaim retensi menjadi benar.

Saat ini tidak ada job pembersihan sama sekali.

## 2. Kebijakan

| Data | Retensi | Aksi |
|---|---|---|
| `messages` + `message_status_events` | 30 hari | Hapus permanen |
| File media terkait | Mengikuti pesan | Hapus file |
| `webhook_deliveries` | 30 hari | Hapus |
| `webhook_events` | 30 hari dan tanpa delivery | Hapus |
| `jobs` `done`/`failed`/`cancelled` | 7 hari | Hapus |
| `audit_logs` | 12 bulan | Hapus |
| `auth_sessions` kedaluwarsa/dicabut | Masa berlaku + 7 hari | Hapus |
| `auth_tokens` terpakai/kedaluwarsa | 7 hari | Hapus |
| `idempotency_keys` | Setelah `expires_at` | Hapus |

Default mengikuti ERD. Nilai dapat diubah lewat environment.

## 3. Keputusan yang Perlu Dikonfirmasi

| # | Keputusan | Usulan |
|---|---|---|
| 1 | Penjadwalan | Loop di `cmd/worker` setiap 6 jam |
| 2 | Ukuran batch | 1000 baris per iterasi |
| 3 | Dry run | `RETENTION_DRY_RUN=true` hanya menghitung |
| 4 | Pesan yang dihapus | Hapus pesan + file, pertahankan kontak dan percakapan |
| 5 | Audit | Retensi 12 bulan; bukan append-only selamanya |
| 6 | Statistik | Tidak ada agregasi tambahan pada tahap ini |

## 4. Environment

Tambahkan ke `docs/AGENT.md` §5 dan `.env.example`:

| Variable | Default | Keterangan |
|---|---|---|
| `RETENTION_ENABLED` | `true` | Mematikan seluruh job retensi |
| `RETENTION_DRY_RUN` | `false` | Hanya log jumlah, tidak menghapus |
| `RETENTION_INTERVAL` | `6h` | Jarak antar siklus |
| `RETENTION_BATCH` | `1000` | Baris per batch |
| `RETENTION_MESSAGES_DAYS` | `30` | Retensi pesan |
| `RETENTION_JOBS_DAYS` | `7` | Retensi job terminal |
| `RETENTION_DELIVERIES_DAYS` | `30` | Retensi delivery webhook |
| `RETENTION_AUDIT_DAYS` | `365` | Retensi audit |
| `RETENTION_SESSIONS_DAYS` | `7` | Tambahan setelah kedaluwarsa |
| `RETENTION_TOKENS_DAYS` | `7` | Retensi token auth |

## 5. Backend

### 5.1 Paket `internal/retention`

| File | Isi |
|---|---|
| `retention.go` | `Run(ctx)`, loop interval, orkestrasi |
| `messages.go` | hapus pesan + kumpulkan path media |
| `auth.go` | sesi dan token |
| `queue.go` | job terminal dan idempotency |
| `webhook.go` | event dan delivery |
| `audit.go` | audit lama |

Aturan umum:

- Semua cutoff memakai UTC (`now() - interval`).
- Hapus per batch dengan CTE agar tidak mengunci tabel:

```sql
WITH doomed AS (
  SELECT id FROM messages
  WHERE created_at < now() - ($1 || ' days')::interval
  ORDER BY created_at
  LIMIT $2
)
DELETE FROM messages m USING doomed d
WHERE m.id = d.id
RETURNING m.content;
```

- Ulangi sampai batch mengembalikan 0 baris.
- `RETENTION_DRY_RUN` menjalankan `SELECT count(*)` dengan kondisi yang sama.

### 5.2 Pembersihan media

- Sebelum menghapus pesan, kumpulkan `content->>'media_path'`.
- Setelah baris terhapus, panggil `media.Remove(relPath)`.
- Abaikan file yang sudah tidak ada; log warning bila gagal karena izin.
- Jangan menghapus path yang berada di luar root tenant.

### 5.3 Integrasi worker

File: `backend/cmd/worker/main.go`.

- Jalankan `retention.Run(ctx)` di goroutine terpisah dari loop pengiriman.
- Jalankan sekali saat start bila `RETENTION_DRY_RUN=false`? Usulan: tidak; cukup menunggu interval pertama, kecuali ada flag `--retention-once` untuk operator.
- Log ringkasan per siklus: tabel, jumlah kandidat, jumlah terhapus, durasi.
- Pastikan shutdown menunggu goroutine selesai (context cancel).

### 5.4 Tanpa perubahan skema

Tidak ada migrasi baru. Bila diperlukan indeks tambahan untuk `created_at` pada tabel yang belum punya, ajukan terpisah dengan izin skema.

## 6. Test dan Verifikasi

- Integration: buat data lebih tua dari cutoff untuk setiap tabel → jalankan retensi → data lama hilang, data baru tetap.
- Integration: batch kecil (mis. 2) memproses semua baris dalam beberapa iterasi.
- Integration: file media terkait terhapus; file tenant lain tidak tersentuh.
- Integration: `RETENTION_DRY_RUN` tidak menghapus apa pun.
- Unit: parsing durasi environment dan validasi nilai minimal (mis. pesan minimal 1 hari).
- Manual: jalankan worker, amati log siklus; cek ukuran tabel sebelum/sesudah.

## 7. Urutan Pengerjaan

1. Konfigurasi retensi + dokumentasi environment.
2. Paket `retention` per tabel.
3. Pembersihan media.
4. Integrasi `cmd/worker`.
5. Test integrasi dan manual.
6. Catat di `docs/feat/07-QUEUE.md` dan `docs/ERD.md` bila ada penyesuaian.

## 8. Risiko

- **Kehilangan data**: default 30 hari untuk pesan. Pastikan keputusan disetujui sebelum produksi; sediakan dry run.
- **Lock tabel**: batch + urutan `created_at` penting; jangan hapus dalam satu transaksi besar.
- **File yatim**: media yang gagal terhapus harus bisa dibersihkan pada siklus berikutnya; log path yang gagal.
- **Relasi**: `message_status_events` ikut terhapus lewat cascade; `conversations` tetap ada dengan `last_message_id` yang menunjuk pesan terhapus. Perlu keputusan: set `last_message_id = NULL` sebelum hapus, atau biarkan. Usulan: set NULL.
- **Backup**: penghapusan tidak langsung menghapus backup; dokumentasikan siklus rotasi.

## 9. Definisi Selesai

- [x] Semua tabel pada kebijakan retensi dibersihkan otomatis.
- [x] File media terkait ikut terhapus.
- [x] Dry run dan log ringkasan tersedia.
- [x] Data baru dan data tenant lain tidak tersentuh.
- [ ] Test integrasi lulus (membutuhkan `TEST_DATABASE_URL`).
- [x] Environment terdokumentasi.

## 10. Follow-up

- Arsip audit ke storage dingin sebelum dihapus.
- Agregasi statistik harian sebelum pesan dihapus.
- Penghapusan akun dan anonymize data (30 hari).
