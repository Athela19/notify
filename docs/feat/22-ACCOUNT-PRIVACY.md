# 22 — Account Privacy (Ekspor & Hapus Akun)

| Atribut | Nilai |
|---|---|
| Modul | PRV |
| Prioritas | P1 |
| Status | Belum diimplementasikan |
| Dokumen acuan | [PRD](../PRD.md) · [20-account-privacy](../plan/20-account-privacy.md) |

## Tujuan

Hak subjek data: ekspor seluruh data akun (pesan, kontak, audit, pengaturan) dan menghapus akun/tenant dengan aman (retensi wajib, grace period, konfirmasi kuat).

## Yang Sudah Ada di Kode Hari Ini

- Modul auth (register/login/verify/reset/sessions) dan audit log sudah berjalan.
- Halaman Pengaturan (`frontend/src/pages/Settings.tsx`) hanya berisi profil, ganti email, ganti password, `WorkspaceForm`, sesi, dan audit log — tidak ada ekspor/hapus akun.
- Retensi pesan (job retention, default `RETENTION_MESSAGES_DAYS=30` di `internal/platform/config`) sudah berjalan.
- Tidak ada endpoint ekspor, tidak ada alur hapus akun, tidak ada job purge akun.

## Requirement (ringkas)

- FR-PRV-001 Ekspor data akun (JSON/ZIP) — termasuk pesan, kontak, audit; media disertakan atau disertai tautan.
- FR-PRV-002 Hapus akun: soft-delete + grace period (mis. 14 hari) → hard purge (tenant, device, pesan, media, audit sesuai kebijakan retensi).
- FR-PRV-003 Konfirmasi kuat (ketik ulang nama tenant / password) + pencatatan audit `account.delete`.
- FR-PRV-004 Sesuai UU PDP (Indonesia) dan praktik terbaik privasi.

Detail ada di plan 20.

## Acceptance Criteria

- [ ] Tidak ada satu pun di atas yang diklaim selesai sampai plan 20 tuntas.

## Catatan Implementasi

- Hapus akun ≠ suspend (admin plan 05). Keduanya harus dibedakan jelas di UI dan audit.
- Koordinasi dengan plan 15 (multi-user): hapus akun terakhir vs transfer ownership tenant.
