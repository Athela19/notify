# 07 — Queue & Worker

| Atribut | Nilai |
|---|---|
| Modul | QUEUE |
| Prioritas | P0 |
| Status | Belum diimplementasikan — worker placeholder |
| Dokumen acuan | [PRD](../PRD.md) · [TRD §3.4–3.9](../TRD.md) · [ERD §3.12](../ERD.md) |

## Tujuan

Memproses pengiriman pesan secara asynchronous, durabel, dan serial per device, tanpa komponen tambahan di luar PostgreSQL.

## Keputusan Arsitektur

Antrean memakai tabel `jobs` di PostgreSQL dengan `SELECT … FOR UPDATE SKIP LOCKED`.

Alasan: kapasitas awal (1.000–10.000 pesan/hari ≈ < 0,2 pesan/detik) jauh di bawah batas PostgreSQL; durabilitas dan transaksional dengan data pesan (enqueue dalam transaksi yang sama); menghindari komponen tambahan. Redis opsional untuk rate limiting/pub-sub di masa depan.

## Requirement

### FR-QUEUE-001 Enqueue

Pembuatan `message` dan `job` terjadi dalam **satu transaksi database**. API hanya menjawab `202` setelah commit.

### FR-QUEUE-002 Worker

1. Klaim job (lease `locked_by`, `locked_until`).
2. Validasi device dan tenant (aktif, tidak suspended).
3. Pastikan session aktif.
4. Kirim melalui adapter WhatsApp.
5. Simpan hasil dan perbarui status.
6. Lease kedaluwarsa dipulihkan reaper (FR-QUEUE-006).

### FR-QUEUE-003 Klasifikasi Error & Retry

| Kondisi | Tindakan |
|---|---|
| Gagal jaringan sebelum request terkirim | Retry dengan backoff |
| Device `disconnected` | Tunda hingga reconnect; batas tunggu default 15 menit lalu `failed` (`DEVICE_UNAVAILABLE`) |
| Device `logged_out` / `suspended` | Hentikan; `failed` |
| Penerima tidak valid / tidak terdaftar | Tidak di-retry; `failed` |
| Rate limited oleh pacing internal | Tunda tanpa menghitung kegagalan |
| Hasil tidak diketahui (timeout/crash setelah kirim mungkin terkirim) | Tidak di-retry otomatis; `failed` dengan `OUTCOME_UNKNOWN` |

Prinsip: *at-most-once* untuk kasus ambigu.

### FR-QUEUE-004 Failed Job

Job melewati batas retry → `failed`; terlihat di dashboard (alasan, jumlah percobaan, waktu) dan dapat dikirim ulang manual.

### FR-QUEUE-005 Pemrosesan Per-Device

- Satu pengirim aktif per device pada satu waktu.
- FIFO per device kecuali job ditunda.
- Pacing per device yang dapat dikonfigurasi (jeda minimum + variasi kecil).
- Device berbeda diproses paralel.

### FR-QUEUE-006 Pemulihan

- Reaper memindai job `processing` dengan lease kedaluwarsa.
- Belum mencapai tahap "request dikirim" → kembali `queued`.
- Sudah mencapai tahap kirim → `OUTCOME_UNKNOWN`.
- Worker menandai stage `claimed` → `dispatching` → `done`.

### FR-QUEUE-007 Backpressure

Panjang antrean `queued` per tenant dibatasi (default 1.000). Melebihi batas → `429 QUEUE_LIMIT_EXCEEDED`.

## Acceptance Criteria

- [ ] Message dan job selalu dibuat dalam satu transaksi.
- [ ] Job tidak hilang saat worker restart (uji `kill -9`).
- [ ] Tidak ada pengiriman paralel pada satu device.
- [ ] Job `dispatching` yang crash tidak di-retry otomatis.
- [ ] Backpressure menolak enqueue saat antrean penuh.
- [ ] Urutan FIFO per device terjaga.
- [ ] Pacing dapat dikonfigurasi dan tidak dihitung sebagai kegagalan.

## Catatan Implementasi

- Tabel `jobs` belum dibuat dan belum ada enqueue/claim/reaper.
- `backend/cmd/worker/main.go` baru membuka pool PostgreSQL dan melakukan ping setiap 30 detik.
- `backend/cmd/engine/main.go` dan `backend/cmd/dispatcher/main.go` masih heartbeat placeholder.
