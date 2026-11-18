# 23 — Multi User Tenant

| Atribut | Nilai |
|---|---|
| Modul | MUT |
| Prioritas | P1 (prasyarat Multi-CS) |
| Status | Belum diimplementasikan |
| Dokumen acuan | [PRD](../PRD.md) · [22-multi-user-tenant](../plan/22-multi-user-tenant.md) |

## Tujuan

Mengelola banyak user dalam satu tenant: anggota, undangan (email), peran (owner/admin/member), perubahan role, dan keluar/hapus anggota.

## Yang Sudah Ada di Kode Hari Ini

- Skema `users` mendukung `role` (termasuk `super_admin`); saat ini tenant efektif 1:1 dengan user (MVP).
- Session management sudah ada (buat/cabut sesi) — dipakai untuk isolasi sesi anggota.
- Tidak ada tabel undangan/membership, tidak ada UI anggota, tidak ada penetapan role.

## Requirement (ringkas)

- FR-MUT-001 Daftar anggota + peran; FR-MUT-002 undang via email (token, kedaluwarsa) ; FR-MUT-003 ubah/cabut peran; FR-MUT-004 keluarkan anggota.
- FR-MUT-005 Ownership transfer bila owner dihapus (koordinasi plan 21/22).
- FR-MUT-006 Batas perangkat/key/webhook tetap per tenant (plan 16).

Detail ada di plan 22.

## Acceptance Criteria

- [ ] Tidak ada satu pun di atas yang diklaim selesai sampai plan 22 tuntas.

## Catatan Implementasi

- Prasyarat untuk Multi-CS (plan 26) dan kebijakan role `super_admin` (plan 17).
- Seed role pertama: pembuat tenant = `owner`.
