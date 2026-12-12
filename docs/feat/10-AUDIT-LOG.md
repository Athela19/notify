# 10 — Audit Log

| Atribut | Nilai |
|---|---|
| Modul | AUDIT |
| Prioritas | P0 |
| Status | Selesai — audit tulis utama, API baca cursor/filter (+`actor_id`); UI audit dihapus dari Settings (2026-12-10) |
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

- [x] Aktivitas pada daftar di atas tercatat lengkap dengan actor, tenant, resource, IP, dan request ID.
- [x] Aksi admin memuat alasan — suspend/aktifkan tenant, perubahan settings global/override tenant (`reason` wajib 10–500 karakter), penetapan role bootstrap, dan penolakan akses admin (`admin.access_denied`); FR-ADM di [09-ADMIN](./09-ADMIN.md).
- [x] Tidak ada secret atau isi pesan di audit log.
- [x] Entri tidak dapat diubah atau dihapus dari aplikasi.
- [x] ~~Audit log dapat difilter di halaman Settings~~ — UI dihapus dari Settings (2026-12-10); API baca `GET /audit-logs` (termasuk filter `actor_id`) tetap tersedia.
- [x] Retensi 12 bulan dijalankan oleh job retensi di worker (`internal/retention/cleanupAudit`, `AuditDays` default 365; env `RETENTION_*`).

## Kebutuhan UI

- Halaman audit (P1) wajib memakai shared `components/ui`: `PageHeader`, `FilterSelect`, `DataList`/`DataTable`, `Pagination`, `Badge`, `EmptyState`.
- Filter aksi/resource/actor/rentang tanggal berada di `PageHeader`, bukan di dalam card/body data list.

## Catatan Implementasi

- Tabel `audit_logs` dibuat di `backend/migrations/0001_auth.sql`; migrasi `0008_audit_logs_read.sql` menambahkan indeks cursor `(tenant_id, created_at DESC, id DESC)` dan filter aksi per tenant.
- Migrasi `0007_webhooks.sql` dan `0008_audit_logs_read.sql` berurutan setelah migrasi webhook. API key dicatat sebagai `apikey.create`/`apikey.revoke`, webhook sebagai `webhook.*` (termasuk `webhook.rotate_secret`), messaging sebagai `message.send`/`message.resend`/`message.reply`, siaran sebagai `broadcast.create`/`broadcast.cancel`.
- Aksi autentikasi dicatat lewat `Service.audit`: `auth.register`, `auth.login`, `auth.logout`, `auth.verify_email`, `auth.email_change_requested`, `auth.email_changed`, `auth.profile_update`, `auth.password_change`, `auth.password_reset_requested`, `auth.password_reset`, `auth.refresh_reuse`.
- Setiap kegagalan request autentikasi dicatat lewat `Handler.auditFailure` dengan action `<aksi>.failed` (mis. `auth.login.failed`, `auth.register.failed`) dan `resource_type = http_request`. Entri memuat aktor (`user` bila sesi tersedia, selain itu `system`), tenant bila tersedia, IP, request ID, serta alasan `HTTP <status> <kode>`. Penyebab teknis lengkap tetap dicatat di log terstruktur, bukan di audit log.
- Entri memuat actor user/API key, tenant, resource, IP, request ID, dan reason opsional. Secret/token/OTP/isi pesan tidak dicatat. Helper `internal/platform/auditmeta` membangun entri dari request dan mengisi `actor_id` API key dengan key ID.
- Endpoint baca `GET /api/v1/audit-logs` memakai cursor `(created_at,id)` menurun, default limit 50/maksimum 100, filter `action`, `resource_type`, `actor_type`, `from`, `to` (RFC3339). Handler berada di paket `internal/auditapi` untuk menghindari import cycle `auth` ↔ `audit`.
- UI (dihapus 2026-12-10): Card audit + `AuditCard.tsx` dan pendukung frontend-nya (`hooks/useAuditLogs.ts`, `services/audit.ts`, `lib/audit.ts`, `types/audit.ts`) dihapus dari frontend. Filter backend `actor_id` divalidasi UUID di `internal/audit` dan diteruskan `internal/auditapi`.
- Retensi 12 bulan **sudah aktif** (klaim lama "belum aktif" tidak berlaku lagi): `internal/retention` berjalan sebagai goroutine di `cmd/worker` (`backend/cmd/worker/main.go` membuat `retention.New(...)` dan menjalankannya dengan konteks terpisah). Langkah audit di `backend/internal/retention/audit.go` menghapus `audit_logs` lebih tua dari cutoff `RETENTION_AUDIT_DAYS` (default **365 hari**, `internal/platform/config/config.go`); job aktif secara default (`RETENTION_ENABLED` default `true`, interval default 6 jam, `RETENTION_BATCH` default 1000, `RETENTION_DRY_RUN` untuk mode hitung saja). Penghapusan oleh job retensi ini adalah pengecualian terjadwal dari aturan append-only aplikasi.

### Audit UI � response feedback (toast)

- Catatan historis (UI sudah dihapus 2026-12-10): error query audit log ? toast `Gagal memuat audit log`; inline `Alert` diganti panel fallback dengan tombol "Coba lagi" (`refetch()`); tabel disembunyikan saat error.
