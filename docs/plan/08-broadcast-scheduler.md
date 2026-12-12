# Rencana — Siaran Terjadwal

**Status:** Selesai (2026-12-12) — migrasi `0012_broadcast_schedule.sql` (nomor bebas setelah `0011_limits.sql`), status `scheduled`, scheduler worker 30 detik dengan klaim `SKIP LOCKED`, `PATCH /broadcasts/:id`, UI wizard jadwal + dialog edit jadwal; integration test scheduler lolos di Docker lawan DB asli (lihat `docs/feat/04-MESSAGING.md`)
**Revisi:** 2026-11-18; keputusan §4 diterapkan
**Prasyarat:** Tidak ada.

Dokumen acuan: `docs/PRD.md`, `docs/TRD.md` (§3.9–3.10), `docs/ERD.md` (§3.9–3.10), `docs/feat/04-MESSAGING.md`, `docs/feat/07-QUEUE.md`.

## 1. Tujuan

Memungkinkan tenant menjadwalkan siaran pada waktu tertentu, melihat status terjadwal, dan membatalkannya sebelum mulai dikirim.

## 2. Kondisi Saat Ini

| Area | Fakta |
|---|---|
| Pengiriman | Siaran langsung di-expand menjadi `messages` + job `send_message` saat dibuat. |
| Status | `draft`, `queued`, `running`, `completed`, `cancelled`, `failed`. |
| Scheduler | Belum ada kolom waktu kirim dan belum ada proses yang memulai siaran terjadwal. |
| Cancel | Best-effort membatalkan sisa `pending`/`queued`. |
| Segmentasi | Hanya daftar nomor manual/CSV; belum ada segmentasi kontak lanjutan. |

## 3. Ruang Lingkup

| Masuk | Di luar |
|---|---|
| Kolom `scheduled_at` + status `scheduled` | Segmentasi kontak lanjutan |
| Pembuatan siaran terjadwal via UI/API | Pengulangan otomatis (recurring siaran) |
| Proses di `worker` yang memulai siaran jatuh tempo (`dispatcher` hanya untuk delivery webhook, bukan siaran) | Template pesan |
| Edit jadwal dan cancel sebelum mulai | A/B testing |
| Zona waktu tenant pada tampilan dan validasi | Penjadwalan per penerima |
| Notifikasi/toast status terjadwal | Billing |

## 4. Keputusan yang Perlu Dikonfirmasi

| # | Keputusan | Usulan |
|---|---|---|
| 1 | Status baru | Tambah `scheduled` ke constraint `broadcasts.status`. |
| 2 | Kapan expand penerima | Saat jatuh tempo, bukan saat dibuat, agar kondisi device terbaru dipakai. |
| 3 | Sumber waktu | `scheduled_at timestamptz` (UTC); input UI memakai zona waktu tenant. |
| 4 | Toleransi | Siaran yang terlewat (worker mati) dijalankan segera setelah worker hidup, maksimal 24 jam; lebih dari itu ditandai `failed` dengan alasan `MISSED_SCHEDULE`. |
| 5 | Edit | Hanya boleh mengubah `scheduled_at` dan konten selama status `scheduled`. |
| 6 | Cancel | `cancelled` tanpa mengirim apa pun. |
| 7 | Concurrency | Klaim siaran dengan `SELECT … FOR UPDATE SKIP LOCKED` agar tidak dobel. |
| 8 | Batas | Tetap 500 penerima/siaran. Tidak ada kuota harian; setiap pesan dihitung Rp.500/pesan (plan 04). |

## 5. Migrasi Database

File baru: `backend/migrations/0011_broadcast_schedule.sql` — nomor adalah usulan; `0010_message_hidden.sql` sudah ada, jadi pakai nomor pertama yang bebas setelah `0010` saat eksekusi. Butuh izin skema saat eksekusi.

```sql
ALTER TABLE broadcasts
    ADD COLUMN IF NOT EXISTS scheduled_at timestamptz;

ALTER TABLE broadcasts
    DROP CONSTRAINT IF EXISTS broadcasts_status_check;

ALTER TABLE broadcasts
    ADD CONSTRAINT broadcasts_status_check
    CHECK (status IN ('draft', 'scheduled', 'queued', 'running', 'completed', 'cancelled', 'failed'));

CREATE INDEX IF NOT EXISTS broadcasts_due_idx
    ON broadcasts (scheduled_at)
    WHERE status = 'scheduled';
```

## 6. Backend

### 6.1 Pembuatan

- `POST /api/v1/broadcasts` menerima `scheduled_at` opsional (RFC3339).
- Jika kosong → perilaku sekarang (`queued` dan langsung expand).
- Jika diisi dan > sekarang → simpan `status = scheduled`, penerima boleh disimpan sebagai `pending` tanpa job.
- Validasi: tidak boleh lebih dari 1 tahun ke depan; tidak boleh kurang dari 1 menit dari sekarang (hindari race).

### 6.2 Worker scheduler

- Tambah ticker di `cmd/worker` (atau worker khusus) setiap 30 detik.
- Query:

```sql
SELECT id
FROM broadcasts
WHERE status = 'scheduled' AND scheduled_at <= now()
ORDER BY scheduled_at
FOR UPDATE SKIP LOCKED
LIMIT 10;
```

- Untuk setiap siaran: set `running`, expand penerima, enqueue pesan/job, lalu lanjutkan alur yang sudah ada.
- Jika device tidak valid atau workspace dihapus, tandai penerima `failed`/`skipped` dengan alasan yang sesuai.
- Job scheduler harus idempoten dan aman saat multi-instance.

### 6.3 API

| Method | Endpoint | Perubahan |
|---|---|---|
| POST | `/api/v1/broadcasts` | Tambah field `scheduled_at` |
| PATCH | `/api/v1/broadcasts/:id` | Baru: ubah jadwal/konten selama `scheduled` |
| POST | `/api/v1/broadcasts/:id/cancel` | Boleh untuk `scheduled` |
| GET | `/api/v1/broadcasts` | Filter status `scheduled` |

### 6.4 Audit dan realtime

- Audit `broadcast.schedule` dan `broadcast.schedule_update`.
- Kirim event realtime `broadcast.scheduled` agar daftar ter-refresh.
- Webhook siaran belum ada; tetap di luar scope.

## 7. Frontend

- Wizard siaran menambah langkah/opsi **Kirim sekarang** vs **Jadwalkan**.
- Input tanggal + waktu memakai zona waktu tenant; tampilkan ringkasan “Akan dikirim 20 Nov 2026, 09.00 WIB”.
- Daftar siaran menampilkan badge `Terjadwal` dan waktu kirim.
- Aksi **Batalkan jadwal** memakai dialog konfirmasi; respons via toast.
- Detail siaran terjadwal menampilkan penerima dan jadwal, belum ada progress pengiriman.

## 8. Verifikasi

- Unit test validasi waktu dan transisi status.
- Integration test:
  - Siaran `scheduled_at` di masa depan tidak langsung mengirim.
  - Setelah waktu lewat, worker mengirim dan status berubah.
  - Dua worker tidak memproses siaran yang sama.
  - Cancel sebelum jatuh tempo tidak mengirim apa pun.
  - Siaran terlewat > 24 jam ditandai gagal.
  - Perhitungan Rp.500/pesan dihormati saat eksekusi (plan 04).
- Manual: buat jadwal, ubah jadwal, cancel, lihat badge dan toast.
- `go vet ./...`, `go test ./...`, `npm run build`.

## 9. Acceptance Criteria

- [x] Siaran dapat dijadwalkan pada waktu tertentu.
- [x] Siaran terjadwal tidak mengirim sebelum waktunya.
- [x] Worker memproses siaran jatuh tempo secara idempoten.
- [x] Jadwal dapat diubah/dibatalkan selama status `scheduled`.
- [x] Zona waktu tenant ditampilkan dan divalidasi dengan benar.
- [x] Siaran terlewat memiliki status akhir yang jelas.
- [x] Dokumentasi `docs/feat/04-MESSAGING.md` diperbarui (bagian siaran terjadwal).
- [x] `docs/feat/07-QUEUE.md` diperbarui bila perilaku worker/queue berubah.

## 10. Risiko

- Worker mati lama dapat menyebabkan pengiriman tertunda; kebijakan 24 jam harus jelas.
- Perubahan constraint status dapat memengaruhi query lama; audit semua pemakaian status.
- Expand saat jatuh tempo menambah beban mendadak; pacing per device tetap dipertahankan.
