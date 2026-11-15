# 10 — Audit Log

| Atribut | Nilai |
|---|---|
| Modul | AUDIT |
| Prioritas | P0 |
| Status | Sebagian — audit autentikasi sudah berjalan |
| Dokumen acuan | [PRD](../PRD.md) · [ERD §3.18](../ERD.md) · [TRD §4.3](../TRD.md) |

## Tujuan

Menyediakan jejak aktivitas yang tidak dapat diubah untuk investigasi keamanan dan kepatuhan.

## Requirement

### FR-AUDIT-001 Cakupan Pencatatan

Dicatat: login/logout, pembuatan/pencabutan API Key, perubahan device (create/connect/logout/delete), perubahan Webhook, aksi admin, perubahan limit.

Setiap entri memuat:

- actor (user/API Key/admin/system),
- tenant,
- resource (tipe + ID),
- aksi,
- IP,
- timestamp,
- request ID,
- alasan (wajib untuk aksi admin).

Aturan:

- Append-only (tidak ada update/delete lewat aplikasi).
- Tidak memuat secret, token, session, QR payload, atau isi pesan.
- Retensi 12 bulan.

## Acceptance Criteria

- [ ] Aktivitas pada daftar di atas tercatat lengkap dengan actor, tenant, resource, IP, dan request ID.
- [ ] Aksi admin memuat alasan.
- [ ] Tidak ada secret atau isi pesan di audit log.
- [ ] Entri tidak dapat diubah atau dihapus dari aplikasi.
- [ ] Audit log dapat difilter di halaman admin (P1).
- [ ] Retensi 12 bulan dijalankan oleh job.

## Kebutuhan UI

- Halaman audit (P1) wajib memakai shared `components/ui`: `PageHeader`, `FilterSelect`, `DataList`/`DataTable`, `Pagination`, `Badge`, `EmptyState`.
- Filter aksi/resource/actor/rentang tanggal berada di `PageHeader`, bukan di dalam card/body data list.

## Catatan Implementasi

- Tabel `audit_logs` dibuat di `backend/migrations/0001_auth.sql` dengan indeks `(tenant_id, created_at DESC)` dan `(action, created_at DESC)`.
- Aksi autentikasi dicatat lewat `Service.audit`: `auth.register`, `auth.login`, `auth.logout`, `auth.verify_email`, `auth.email_change_requested`, `auth.email_changed`, `auth.profile_update`, `auth.password_change`, `auth.password_reset_requested`, `auth.password_reset`, `auth.refresh_reuse`.
- Setiap kegagalan request autentikasi dicatat lewat `Handler.auditFailure` dengan action `<aksi>.failed` (mis. `auth.login.failed`, `auth.register.failed`) dan `resource_type = http_request`. Entri memuat aktor (`user` bila sesi tersedia, selain itu `system`), tenant bila tersedia, IP, request ID, serta alasan `HTTP <status> <kode>`. Penyebab teknis lengkap tetap dicatat di log terstruktur, bukan di audit log.
- Entri memuat actor user, tenant, resource, IP, request ID, dan reason opsional. Secret/token/OTP tidak dicatat.
- Belum ada endpoint baca audit, filter admin, job retensi, atau pencatatan aksi device/API key/Webhook/admin.
