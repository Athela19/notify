# 23 — Multi User Tenant

| Atribut | Nilai |
|---|---|
| Modul | MUT |
| Prioritas | P1 (prasyarat Multi-CS) |
| Status | Belum diimplementasikan |
| Dokumen acuan | [PRD](../PRD.md) · [15-multi-user-tenant](../plan/15-multi-user-tenant.md) |

## Tujuan

Mengelola banyak user dalam satu tenant: anggota, undangan (email), peran (owner/admin/member), perubahan role, dan keluar/hapus anggota.

## Yang Sudah Ada di Kode Hari Ini

- Modul `internal/tenant` **ada**, tetapi hanya workspace settings single-user: `GET/PATCH /api/v1/tenant` (`internal/tenant/routes.go`, field nama/status/timezone/kode negara), dipakai via `frontend/src/services/tenant.ts`, `frontend/src/hooks/useTenant.ts`, dan `WorkspaceForm` di halaman Settings. Ini bukan membership/undangan/role.
- Skema `users.role` hanya mengizinkan `'user'` dan `'super_admin'` (`backend/migrations/0001_auth.sql`); peran `owner`/`admin`/`member` belum ada di skema.
- Session management sudah ada (buat/cabut sesi) — dipakai untuk isolasi sesi anggota.
- Tidak ada tabel undangan/membership di migrasi 0001–0010, tidak ada endpoint/UI anggota, tidak ada penetapan role.

## Requirement (ringkas)

- FR-MUT-001 Daftar anggota + peran; FR-MUT-002 undang via email (token, kedaluwarsa) ; FR-MUT-003 ubah/cabut peran; FR-MUT-004 keluarkan anggota.
- FR-MUT-005 Ownership transfer bila owner dihapus (koordinasi plan 20/15).
- FR-MUT-006 Batas perangkat/key/webhook tetap per tenant (plan 03).

Detail ada di plan 15.

## Acceptance Criteria

- [ ] Tidak ada satu pun di atas yang diklaim selesai sampai plan 15 tuntas.

## Catatan Implementasi

- Prasyarat untuk Multi-CS (plan 16) dan kebijakan role `super_admin` (plan 05).
- Peran `owner`/`admin`/`member` dan seed pembuat tenant belum ada di skema saat ini (hanya `user`/`super_admin`); bila diadopsi, perlu migrasi dan keputusan produk baru.
