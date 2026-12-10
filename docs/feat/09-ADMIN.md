# 09 — Admin

| Atribut | Nilai |
|---|---|
| Modul | ADM |
| Prioritas | P1 |
| Status | Belum diimplementasikan |
| Dokumen acuan | [PRD](../PRD.md) · [TRD §2.2](../TRD.md) |

## Tujuan

Memberi Super Admin kendali operasional atas tenant, device, antrean, dan konfigurasi limit.

## Requirement

### FR-ADM-001 Manajemen Tenant/User

- Daftar, pencarian, detail, suspend/aktifkan tenant, lihat penggunaan.
- Setiap aksi admin dicatat di audit log beserta alasan.

### FR-ADM-002 Monitoring Sistem

- Jumlah device per status.
- Panjang dan umur antrean.
- Job gagal dan kegagalan Webhook.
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

| Method | Endpoint | Deskripsi |
|---|---|---|
| GET | `/admin/tenants` | Daftar tenant |
| PATCH | `/admin/tenants/:id` | Suspend/aktifkan, override limit |
| GET | `/admin/devices` | Semua device & status |
| GET | `/admin/queue` | Statistik antrean |
| GET | `/admin/audit-logs` | Audit log |

Akses hanya untuk sesi `super_admin`.

## Acceptance Criteria

- [ ] Super Admin dapat melihat seluruh tenant dan statusnya.
- [ ] Suspend tenant menghentikan pengiriman dan menjeda device/Webhook.
- [ ] Limit dapat diubah per tenant dan berlaku tanpa deploy.
- [ ] Setiap aksi admin tercatat di audit log dengan alasan.
- [ ] User biasa tidak dapat mengakses `/admin/*` (`403`).
- [ ] Statistik antrean dan device tampil sesuai kondisi nyata.

## Catatan Implementasi

- Belum ada endpoint `/admin/*`, halaman admin, atau middleware role `super_admin`. **Verifikasi khusus (kode terkini):** tidak ada modul admin — `backend/internal/` hanya berisi `apikey, audit, auditapi, auth, broadcast, dashboard, device, media, messaging, platform/{app,auditmeta,config,db,httpapi,httpdocs,logger,metrics,realtime}, queue, retention, tenant, webhook, whatsapp`; router `backend/internal/platform/httpapi/router.go` tidak memasang route `/admin/*`; dan `frontend/src/pages/` tidak punya page admin (hanya `Overview, Devices, Messages, MessageHistory, Broadcast, ApiKeys, Webhooks, Settings`). Satu-satunya penyebutan "admin" di frontend adalah label filter aktor audit (`frontend/src/lib/audit.ts`, `AuditCard.tsx`), bukan console super-admin.
- Skema `users.role` sudah mendukung `super_admin` (`backend/migrations/0001_auth.sql`: `CHECK (role IN ('user', 'super_admin'))`), tetapi tidak ada kode di `backend/internal/` yang menetapkan/memakai role tersebut, dan belum ada cara menetapkannya lewat aplikasi.
- Mekanisme status tenant `suspended` sendiri ditegakkan di hilir (worker/engine membaca status tenant — lihat [03-DEVICE](./03-DEVICE.md) dan [07-QUEUE](./07-QUEUE.md)), tetapi **tidak ada** endpoint/UI admin untuk menyetelnya; pengujian fitur ini tetap hanya bisa lewat perubahan data langsung di database.
