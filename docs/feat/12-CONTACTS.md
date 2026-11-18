# 12 — Contact Management

| Atribut | Nilai |
|---|---|
| Modul | CON |
| Prioritas | P1 |
| Status | Belum diimplementasikan |
| Dokumen acuan | [PRD](../PRD.md) · [25-contact-management](../plan/25-contact-management.md) |

## Tujuan

Mengelola database kontak/pelanggan WhatsApp secara manual: daftar, tambah, impor/ekspor CSV, grup, tag, custom fields, validasi, deduplikasi, dan segmentasi.

## Yang Sudah Ada di Kode Hari Ini

- Tabel `contacts` (`backend/migrations/0003_messaging.sql`): `tenant_id`, `device_id`, `jid`, `lid`, `phone_number`, `display_name`; dibuat/diperbarui otomatis dari pesan masuk di `internal/messaging/store.go`.
- Unique index `(tenant_id, phone_number)` dan `(tenant_id, lid)`.
- Tidak ada UI, tidak ada modul `internal/contacts`, tidak ada endpoint `/contacts*`, tidak ada grup/tag/custom fields.

## Requirement (ringkas)

- FR-CON-001 Daftar kontak (pencarian + filter grup/tag, pagination 10/halaman).
- FR-CON-002 Tambah/edit/hapus kontak.
- FR-CON-003 Impor CSV/Excel + ekspor CSV (dengan laporan baris gagal).
- FR-CON-004 Group & Tag; FR-CON-005 Custom fields; FR-CON-006 Segmentation.
- FR-CON-007 Validasi nomor + deteksi duplikat.

Detail requirement dan acceptance ada di plan 25.

## Acceptance Criteria

- [ ] Tidak ada satu pun di atas yang diklaim selesai sampai plan 25 tuntas.

## Catatan Implementasi

- Tabel `contacts` diisi otomatis dari jalur inbound; jangan dihapus saat pembangunan modul ini.
- Migrasi `0009_contact_avatars.sql` (branch WIP, belum ter-commit) menambahkan avatar kontak; koordinasikan penomoran migrasi saat mulai.
