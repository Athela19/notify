# 09 — Admin

| Atribut | Nilai |
|---|---|
| Modul | ADM |
| Prioritas | P1 |
| Status | Diimplementasikan (plan 05, 2026-12-11): backend `internal/admin` + bootstrap role + halaman `/admin`; integration test DB-gated belum terverifikasi hijau di lingkungan `.env` saat ini (autentikasi `DATABASE_URL` gagal) |
| Dokumen acuan | [PRD](../PRD.md) · [TRD §2.2](../TRD.md) |

## Tujuan

Memberi Super Admin kendali operasional atas tenant, device, webhook, audit, dan konfigurasi limit.

## Requirement

### FR-ADM-001 Manajemen Tenant/User

- Daftar, pencarian, detail, suspend/aktifkan tenant, lihat penggunaan.
- Setiap aksi admin dicatat di audit log beserta alasan.

### FR-ADM-002 Monitoring Sistem

- Jumlah device per status.
- Kegagalan Webhook.
- Penggunaan resource.

### FR-ADM-003 Konfigurasi Limit

Mengubah limit default dan override per tenant tanpa deploy ulang.

### FR-ADM-004 Suspend Device

Menjeda device terindikasi abuse dan mengirim notifikasi ke tenant.

> Admin tidak boleh membaca isi pesan tenant secara default. Akses investigasi dibatasi, dicatat di audit log, dan dicantumkan di Terms of Service.

## Kebutuhan UI

- Wajib memakai shared `components/ui`: `PageHeader`, `DataList`/`ResponsiveDataList`, `DataTable`, `Button`, `Input`, `Dialog`, `Badge`, `EmptyState`, `Pagination`.
- Search/filter daftar tenant/device/audit di `PageHeader`, bukan di dalam card/body data list.
- Aksi destruktif memakai `Dialog` dan `Button` shared.

## Kontrak API

Prefix `/api/v1`. Semua endpoint sesi `super_admin` saja (`403 FORBIDDEN` untuk user biasa, kegagalan dicatat sebagai audit `admin.access_denied`); mutasi wajib CSRF.

| Method | Endpoint | Deskripsi |
|---|---|---|
| GET | `/admin/tenants?q=&status=&page=&per_page=` | Daftar tenant (nama; status `active`/`suspended`; pagination halaman) |
| GET | `/admin/tenants/:id` | Detail tenant + pemakaian hari ini + pesan outbound berhasil bulan ini (zona waktu tenant) + `limits` efektif |
| PATCH | `/admin/tenants/:id` | Suspend/aktifkan dengan `{status, reason}`; `reason` wajib 10–500 karakter |
| GET | `/admin/devices?q=&status=&tenant_id=&page=&per_page=` | Semua device lintas tenant |
| GET | `/admin/webhooks?q=&status=&tenant_id=&page=&per_page=` | Delivery webhook gagal/habis percobaan terbaru (`q` event/tenant, `status` failed/exhausted) |
| GET | `/admin/audit-logs?tenant_id=&action=&resource_type=&actor_type=&actor_id=&from=&to=&page=&per_page=` | Audit lintas tenant |
| GET/PATCH | `/admin/settings` | Limit global + harga per pesan (plan 03; PATCH kini wajib `reason`) |
| PATCH | `/admin/tenants/:id/settings` | Override limit per tenant (plan 03; kini wajib `reason`) |

Bootstrap: env `SUPER_ADMIN_EMAILS` (pisah koma, case-insensitive). Email cocok saat register/verifikasi email/login/refresh/Google → `role` menjadi `super_admin` dan tercatat audit `admin.role_granted` (actor `admin`, alasan `bootstrap SUPER_ADMIN_EMAILS`). Tidak ada UI penetapan role.

## Acceptance Criteria

- [x] Super Admin dapat melihat seluruh tenant dan statusnya.
- [x] Suspend tenant menghentikan pengiriman dan menjeda device/Webhook — penegakan existing di hilir (sesi/API key `403 ACCOUNT_SUSPENDED`, worker menunda job, engine melepas device); endpoint baru menyetel status.
- [x] Limit dapat diubah per tenant dan berlaku tanpa deploy (override plan 03 + halaman admin).
- [x] Setiap aksi admin tercatat di audit log dengan alasan (suspend/aktifkan, settings global/tenant; kegagalan akses tercatat `admin.access_denied`).
- [x] User biasa tidak dapat mengakses `/admin/*` (`403`).
- [x] Daftar device tampil sesuai kondisi nyata.
- [x] Tidak ada akses admin ke isi pesan tenant (kontrak API admin tidak memuat body pesan).
- [ ] FR-ADM-004 notifikasi suspend ke tenant — di luar plan 05 (mengikuti plan notifikasi in-app).

## Catatan Implementasi

- Modul backend baru: `backend/internal/admin` (`model`, `repo`, `service`, `handler`, `routes`, `middleware`, `errors`). `RequireSuperAdmin` membungkus `Guard.Session` (super admin hanya dari sesi, bukan API key); setiap penolakan menulis audit `admin.access_denied`. Mutasi suspend memakai transaksi tunggal (update status + insert audit) di `Repo.SetTenantStatus`.
- Endpoint settings plan 03 tetap di `internal/limits`, tetapi kontraknya berubah: PATCH kini mewajibkan `reason` 10–500 karakter dan menulis audit `admin.settings_update`/`admin.tenant_settings_update` (actor `admin`) dalam transaksi yang sama dengan mutasi (atomik) agar semua aksi admin beralasan dan tercatat. Suspend terhadap tenant sendiri ditolak (`422`, pesan “Tenant Anda sendiri tidak dapat ditangguhkan.”) agar super admin tidak terkunci keluar; menu titik tiga di UI menonaktifkan aksi itu untuk tenant sendiri. Di `cmd/api`, handler limits dan modul admin digabung dengan delegasi berdasarkan path.
- Efek suspend tidak diubah: sesi tenant `suspended` ditolak `auth.Guard`/`Authenticate` (`403 ACCOUNT_SUSPENDED`), API key ditolak saat autentikasi, worker menunda job, engine melepas device (lihat [03-DEVICE](./03-DEVICE.md), [07-QUEUE](./07-QUEUE.md)).
- Tidak ada migrasi baru pada plan ini: query admin memakai pagination `page`/`per_page` (default 10, maks 100) dan filter dasar; index tambahan pada plan §5 tidak dibuat karena butuh izin skema tersendiri.
- Bootstrap role: `SUPER_ADMIN_EMAILS` dibaca `config.Load`, dinormalisasi huruf kecil di `auth.New`, dan diterapkan lewat `Service.grantSuperAdmin` pada jalur register, verifikasi email, login, refresh, dan Google SSO — hanya menaikkan role dan hanya bila berubah (idempoten), disertai audit `admin.role_granted`.
- Frontend: route `/admin` dijaga `RequireSuperAdmin` (user biasa melihat halaman akses ditolak berbahasa Indonesia, bukan data); menu sidebar “Konsol Admin” hanya untuk `super_admin`. Halaman memakai shared `PageHeader` tanpa deskripsi, `ResponsiveDataList` (tabel desktop + kartu mobile + infinite scroll), `Pagination`, `StatCard`, `StatusBadge`, `Dialog`, dan toast. Tab: Tenant, Perangkat, Webhook, Audit, Pengaturan — submenu tab selalu di posisi kedua (di bawah judul, di atas kartu search/filter) agar tidak berpindah saat berganti tab; tab Webhook memiliki search (event/tenant) dan filter status. Aksi baris tenant memakai menu titik tiga (`RowActionsMenu`, label tanpa ikon: Detail/Tangguhkan/Aktifkan); “Detail” membuka modal tenant (`TenantDetailDialog`, hanya informasi detail — tanpa form limit dan tanpa tombol status; suspend/aktifkan tetap lewat menu titik tiga di baris tenant) — tidak ada route halaman detail. Perubahan harga/limit hanya ada di tab Pengaturan (global); override per tenant tersedia lewat endpoint API `PATCH /admin/tenants/:id/settings` tanpa UI. Semua modal detail (pesan, siaran, tenant) memakai komponen bersama `DetailDialog` (`components/ui/DetailDialog.tsx`: shell dialog; loading skeleton; body `dl` + `DetailRow` berpemisol hr). Modal detail tenant tanpa kartu statistik — baris DetailRow saja, form limit di tengah, tombol Tangguhkan/Aktifkan paling bawah. Tab Pengaturan menampilkan kartu read-only ala halaman Pengaturan biasa dengan tombol Edit yang membuka modal form (`SettingsForm`: hanya nilai berubah yang dikirim, alasan wajib); pola modal yang sama untuk override limit di modal detail. Ikon dekoratif/aksi di dalam modal (webhook, API key, detail pesan) dihapus — tombol modal teks saja. Semua label/pesan UI Bahasa Indonesia singkat dan jelas. Komentar kode dihapus dari seluruh source Go/TypeScript repo (dipertahankan hanya directive fungsional seperti `//go:embed` dan triple-slash reference Vite).
- Batasan: admin tidak dapat membaca isi pesan (tidak ada endpoint isi pesan admin); manajemen user per tenant dan impersonation tetap di luar scope.

### Verifikasi

```bash
cd backend
go test -count=1 ./internal/admin/... ./internal/limits/... ./internal/auth/...
go test ./tests -run TestOpenAPICoversActualRoutes
go test ./tests -run TestAdminConsoleIntegration   # butuh TEST_DATABASE_URL/DATABASE_URL valid
go vet ./...

cd ../frontend
npm run build
```

Hasil (2026-12-11): unit test validasi alasan/status, clamp pagination, guard, dan limits/auth lolos; `TestOpenAPICoversActualRoutes` lolos; `npm run build` lolos. `TestAdminConsoleIntegration` (403 user biasa, bootstrap `SUPER_ADMIN_EMAILS`, suspend + audit beralasan + sesi langsung ditolak, override limit berlaku tanpa restart, audit lintas tenant) **belum terverifikasi hijau di lingkungan ini** karena `DATABASE_URL` di `.env` gagal autentikasi Neon (SQLSTATE 28P01) — semua integration test lama gagal dengan error yang sama. Jalankan ulang setelah kredensial DB diperbaiki.

Manual: set `SUPER_ADMIN_EMAILS` ke email akun uji → login → menu Konsol Admin muncul → tab Tenant/Device/Webhook/Audit/Pengaturan tampil; buka Detail tenant (modal) → suspend dari dialog (alasan <10 karakter ditolak) → sesi tenant tersebut ditolak; aktifkan kembali; tab Pengaturan read-only, Edit membuka modal.
