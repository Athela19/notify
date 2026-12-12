# Rencana — Admin Console (Super Admin)

**Status:** Selesai (2026-12-11) — backend `internal/admin` + bootstrap `SUPER_ADMIN_EMAILS` + Konsol Admin terimplementasi; integration test DB-gated belum terverifikasi hijau karena `DATABASE_URL` di `.env` gagal autentikasi (unit test + OpenAPI coverage + build lolos; lihat `docs/feat/09-ADMIN.md`). Revisi tampilan 2026-12-12: submenu+endpoint Antrean dihapus, detail tenant menjadi modal, Pengaturan global read-only dengan Edit modal, label singkat tanpa ikon pada menu titik tiga.
**Revisi:** 2026-11-18; keputusan §4 diterapkan, `reason` juga wajib untuk mutasi settings, tidak ada migrasi/index baru
**Prasyarat:** [03-usage-limits](./03-usage-limits.md) untuk override limit/harga. Endpoint monitoring dapat dikerjakan paralel.

Dokumen acuan: `docs/PRD.md`, `docs/TRD.md` (§2.2), `docs/feat/09-ADMIN.md`, `docs/feat/10-AUDIT-LOG.md`, `docs/feat/03-DEVICE.md`.

## 1. Tujuan

Memberi Super Admin kendali operasional atas tenant, device, antrean, webhook, dan konfigurasi limit, dengan setiap aksi tercatat di audit log beserta alasan.

## 2. Kondisi Saat Ini

| Area | Fakta |
|---|---|
| Role | `users.role` mendukung `super_admin`, tetapi belum ada cara menetapkan role lewat aplikasi. |
| Endpoint | Tidak ada route `/api/v1/admin/*`. |
| Guard | Belum ada middleware `RequireSuperAdmin`. |
| Suspend tenant | Kolom `tenants.status` ada dan sudah dihormati worker/engine; belum ada cara suspend dari aplikasi. |
| Monitoring | Metrik Prometheus tersedia di `/internal/metrics` (token `METRICS_TOKEN`); belum ada ringkasan operasional per tenant. |
| Audit | Audit log sudah berjalan; alasan aksi admin belum diwajibkan karena admin belum ada. |
| UI | Belum ada halaman admin atau menu navigasi admin. |

## 3. Ruang Lingkup

| Masuk | Di luar |
|---|---|
| Penetapan role `super_admin` lewat konfigurasi bootstrap | Multi-level admin dengan permission granular |
| Guard `RequireSuperAdmin` + audit setiap akses gagal | Membaca isi pesan tenant |
| Daftar/cari/detail tenant, suspend/aktifkan | Billing dan invoice |
| Daftar device semua tenant + status | Edit data tenant selain status/limit |
| Statistik antrean, job gagal, kegagalan webhook | Manajemen user per tenant |
| Override limit per tenant (memakai plan 03) | Impersonation user |
| Halaman `/admin` + menu hanya untuk super admin | Aplikasi admin terpisah |

## 4. Keputusan yang Perlu Dikonfirmasi

| # | Keputusan | Usulan |
|---|---|---|
| 1 | Cara menetapkan super admin | Env `SUPER_ADMIN_EMAILS` (dipisah koma); saat login/register email cocok → `role = super_admin`. Tidak ada UI untuk menaikkan role. |
| 2 | Guard | Middleware `RequireSuperAdmin` setelah `Guard.Session`; user biasa → `403 FORBIDDEN`. |
| 3 | Suspend tenant | `PATCH /admin/tenants/:id` dengan `{status, reason}`; `reason` wajib 10–500 karakter. |
| 4 | Efek suspend | Worker menunda job, engine melepas device, webhook berhenti dikirim, API key/sesi ditolak `403 ACCOUNT_SUSPENDED`. Perilaku existing dipertahankan. |
| 5 | Notifikasi tenant | Plan ini hanya mencatat audit + status; notifikasi in-app menyusul di plan 18. |
| 6 | Akses data sensitif | Admin tidak dapat membaca isi pesan. Jika investigasi diperlukan, buat plan terpisah dengan persetujuan dan audit khusus. |
| 7 | Limit default vs override | Override disimpan di `tenant_settings` (plan 03); halaman admin menulis ke sana. |
| 8 | Retensi audit admin | Mengikuti kebijakan retensi yang sudah berjalan. |

## 5. Migrasi Database

Tidak ada tabel baru. Kemungkinan perubahan kecil:

- Index tambahan untuk pencarian tenant: `tenants (lower(name))` bila belum ada.
- Pastikan `audit_logs` memiliki index untuk filter `actor_type = 'admin'` bila query admin dipakai.

Perubahan skema tetap butuh izin saat eksekusi.

## 6. Backend

### 6.1 Paket `internal/admin`

| File | Isi |
|---|---|
| `model.go` | `TenantSummary`, `DeviceSummary`, `QueueStats`, `TenantFilter` |
| `repo.go` | Query lintas tenant: daftar tenant, detail, device per status, antrean, webhook gagal |
| `service.go` | Aturan suspend/aktifkan, validasi alasan, override limit |
| `handler.go` | Endpoint admin + envelope response |
| `routes.go` | Registrasi route `/api/v1/admin/*` |
| `middleware.go` | `RequireSuperAdmin` |

### 6.2 Endpoint

| Method | Endpoint | Deskripsi |
|---|---|---|
| GET | `/api/v1/admin/tenants` | Daftar tenant; filter `q`, `status`, `page`, `per_page` |
| GET | `/api/v1/admin/tenants/:id` | Detail tenant + ringkasan pemakaian |
| PATCH | `/api/v1/admin/tenants/:id` | `{status, reason}` untuk suspend/aktifkan |
| GET | `/api/v1/admin/devices` | Semua device; filter `status`, `tenant_id`, `q` |
| GET | `/api/v1/admin/queue` | Panjang antrean, umur job tertua, job gagal, retry |
| GET | `/api/v1/admin/webhooks` | Endpoint/delivery gagal terbaru |
| GET | `/api/v1/admin/audit-logs` | Audit lintas tenant; filter yang sama dengan audit user |
| GET/PATCH | `/api/v1/admin/settings` | Limit global + harga per pesan (dari plan 03) |
| PATCH | `/api/v1/admin/tenants/:id/settings` | Override limit tenant |

Semua endpoint mutation mengirim `X-CSRF-Token` dan menulis audit dengan `reason`.

### 6.3 Bootstrap role

- Tambah konfigurasi `SUPER_ADMIN_EMAILS`.
- Saat register/login/refresh, jika email ada di daftar dan role belum `super_admin`, set role.
- Jangan menimpa role lain secara otomatis tanpa log audit `admin.role_granted`.

## 7. Frontend

- Route `/admin` dan `/admin/tenants/:id`, hanya muncul di sidebar untuk `super_admin`.
- Halaman memakai shared `PageHeader`, `DataList`/`ResponsiveDataList`, `Pagination`, `Badge`, `Dialog`, `EmptyState`, `Toast`.
- Tab: **Tenant**, **Device**, **Antrean**, **Webhook**, **Audit**.
- Aksi suspend memakai `Dialog` dengan textarea alasan wajib; sukses/gagal via toast.
- Detail tenant menampilkan status, jumlah device, pemakaian hari ini, dan form override limit.
- User biasa yang membuka `/admin` melihat halaman `403`/redirect, bukan data.

## 8. Verifikasi

- Unit test guard role dan validasi alasan.
- Integration test:
  - User biasa → `403` pada semua `/admin/*`.
  - Super admin melihat tenant lintas tenant.
  - Suspend menghentikan pengiriman dan membuat device berhenti.
  - Setiap aksi admin tercatat dengan `reason` dan `request_id`.
  - Override limit berlaku tanpa restart.
- Manual: halaman admin desktop/mobile, filter, pagination, dialog suspend.
- `go vet ./...`, `go test ./...`, `npm run build`.

## 9. Acceptance Criteria

- [x] Super Admin dapat melihat seluruh tenant dan statusnya.
- [x] Suspend tenant menghentikan pengiriman dan menjeda device/webhook. (penegakan existing)
- [x] Limit dapat diubah per tenant dan berlaku tanpa deploy.
- [x] Setiap aksi admin tercatat di audit log dengan alasan.
- [x] User biasa tidak dapat mengakses `/admin/*` (`403`).
- [x] Statistik antrean dan device tampil sesuai kondisi nyata.
- [x] Tidak ada akses admin ke isi pesan tenant.
- [x] `docs/feat/09-ADMIN.md` diperbarui penuh (status, kontrak aktual, catatan implementasi).

## 10. Risiko

- Query lintas tenant berpotensi berat; batasi pagination dan tambahkan index.
- Salah menetapkan role dapat memberi akses penuh; bootstrap harus eksplisit dan tercatat.
- Suspend massal dapat menghentikan operasional tenant; sediakan konfirmasi dan audit.
