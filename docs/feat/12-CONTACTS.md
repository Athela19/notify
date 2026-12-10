# 12 — Contact Management

| Atribut | Nilai |
|---|---|
| Modul | CON |
| Prioritas | P1 |
| Status | Belum diimplementasikan (modul manajemen kontak; tabel `contacts` otomatis sudah ada) |
| Dokumen acuan | [PRD](../PRD.md) · [12-contact-management](../plan/12-contact-management.md) |

## Tujuan

Mengelola database kontak/pelanggan WhatsApp secara manual: daftar, tambah, impor/ekspor CSV, grup, tag, custom fields, validasi, deduplikasi, dan segmentasi.

## Yang Sudah Ada di Kode Hari Ini

- Tabel `contacts` (`backend/migrations/0003_messaging.sql`): `tenant_id`, `device_id`, `jid`, `lid`, `phone_number`, `display_name`; dibuat/diperbarui otomatis via `UpsertContact` di `internal/messaging/store.go` (jalur pesan masuk maupun pengiriman keluar di `internal/messaging/service.go`).
- Unique `(device_id, jid)`; index biasa `(tenant_id, phone_number)` dan `(tenant_id, lid)`.
- Tidak ada UI, tidak ada modul `internal/contacts`, tidak ada endpoint `/contacts*`, tidak ada grup/tag/custom fields.

## Requirement (ringkas)

- FR-CON-001 Daftar kontak (pencarian + filter grup/tag, pagination 10/halaman).
- FR-CON-002 Tambah/edit/hapus kontak.
- FR-CON-003 Impor CSV/Excel + ekspor CSV (dengan laporan baris gagal).
- FR-CON-004 Group & Tag; FR-CON-005 Custom fields; FR-CON-006 Segmentation.
- FR-CON-007 Validasi nomor + deteksi duplikat.

Detail requirement dan acceptance ada di plan 12.

## Acceptance Criteria

- [ ] Tidak ada satu pun di atas yang diklaim selesai sampai plan 12 tuntas.

## Catatan Implementasi

- Tabel `contacts` diisi otomatis dari jalur inbound; jangan dihapus saat pembangunan modul ini.
- Migrasi `0009_contact_avatars.sql` sudah ter-commit (`contact_avatars`); jangan pakai ulang nomornya, migrasi kontak berikutnya mulai dari nomor tertinggi yang ada.
