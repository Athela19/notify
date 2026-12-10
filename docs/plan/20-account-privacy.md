# Rencana — Hapus dan Ekspor Akun

**Status:** Belum dikerjakan
**Revisi:** 2026-11-18
**Prasyarat:** Tidak ada. Jika multi-user tenant dikerjakan lebih dulu, lihat [15-multi-user-tenant](./15-multi-user-tenant.md).

Dokumen acuan: `docs/PRD.md`, `docs/TRD.md` (§2.2), `docs/ERD.md` (§3.1), `docs/feat/01-AUTHENTICATION.md`, `docs/feat/10-AUDIT-LOG.md`, `docs/feat/07-QUEUE.md`.

## 1. Tujuan

Memenuhi kebutuhan privasi: pengguna dapat mengekspor data akunnya dan menghapus akun beserta tenant secara aman, dengan konfirmasi dan audit.

## 2. Kondisi Saat Ini

| Area | Fakta |
|---|---|
| Hapus akun | Belum ada endpoint/UI. |
| Ekspor data | Belum ada. |
| Kepemilikan tenant | Efektif satu user per tenant; belum ada konsep owner. |
| Data terkait | Device, session WhatsApp, pesan, siaran, API key, webhook, audit, usage, media. |
| Retensi | Job retensi sudah berjalan untuk data lama. |
| Audit | Audit log append-only; tidak boleh dihapus lewat aplikasi. |

## 3. Ruang Lingkup

| Masuk | Di luar |
|---|---|
| Ekspor data akun (JSON, opsional CSV) | Ekspor media mentah |
| Hapus akun + tenant dengan konfirmasi berlapis | Anonimisasi audit log |
| Masa tenggang 7 hari sebelum hard delete | Migrasi data ke akun lain |
| Audit `account.export_requested`, `account.delete_requested`, `account.deleted` | Billing/refund |
| UI danger zone di Settings | Penghapusan tenant oleh admin (plan 05) |
| Pembersihan session WhatsApp dan job tertunda | Backfill data historis |

## 4. Keputusan yang Perlu Dikonfirmasi

| # | Keputusan | Usulan |
|---|---|---|
| 1 | Model penghapusan | Soft delete + masa tenggang 7 hari; hard delete oleh job worker setelahnya. |
| 2 | Status akun | Tambah `deleted` atau kolom `deleted_at` pada `users` dan `tenants`. |
| 3 | Konfirmasi | Ketik nama workspace + password saat ini. |
| 4 | Login selama tenggang | Ditolak; arahkan ke halaman pembatalan via token email (opsional) atau hubungi support. |
| 5 | Audit log | Tetap disimpan (append-only) tanpa isi pesan; actor tetap ID user. |
| 6 | Media | File media dihapus saat hard delete; retensi existing tetap berlaku sampai saat itu. |
| 7 | Ekspor | JSON berisi profil, tenant, device (tanpa secret), API key (prefix saja), webhook (tanpa secret), siaran, pesan teks, usage. |
| 8 | Rate limit | Ekspor maksimal 1 kali/24 jam; file kedaluwarsa setelah 24 jam. |

## 5. Migrasi Database

File baru: `backend/migrations/0012_account_privacy.sql` — nomor usulan; pakai nomor pertama yang bebas setelah `0010_message_hidden.sql` saat eksekusi (butuh izin skema).

```sql
ALTER TABLE users
    ADD COLUMN IF NOT EXISTS deleted_at timestamptz;

ALTER TABLE tenants
    ADD COLUMN IF NOT EXISTS deleted_at timestamptz;

CREATE TABLE IF NOT EXISTS data_export_jobs (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   uuid NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    status      text NOT NULL DEFAULT 'pending'
                CHECK (status IN ('pending', 'processing', 'ready', 'failed', 'expired')),
    file_path   text,
    expires_at  timestamptz,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);
```

## 6. Backend

### 6.1 Ekspor

- `POST /api/v1/account/export` → buat job, respons `202`.
- Worker membuat file JSON di direktori media/export khusus (di luar public media root).
- `GET /api/v1/account/export/:id` → status + URL unduh sesi-scoped bila `ready`.
- File dihapus job retensi setelah kedaluwarsa.
- Jangan sertakan secret API key, secret webhook, session WhatsApp, OTP, atau token.

### 6.2 Hapus akun

- `POST /api/v1/account/delete` dengan `{password, confirm_name}`.
- Set `deleted_at` pada user + tenant; cabut semua sesi, API key, dan pause device.
- Worker setelah 7 hari:
  - Hapus device + session WhatsApp dari store.
  - Hapus pesan, siaran, API key, webhook, usage, notifikasi.
  - Hapus file media dan export.
  - Hard delete tenant/user (cascade) atau anonimisasi bila diwajibkan audit.
- Batalkan job tertunda agar tidak mengirim setelah akun dihapus.
- Audit setiap tahap dengan `request_id`.

### 6.3 Middleware

- Tolak login/refresh/API key untuk user/tenant `deleted_at IS NOT NULL` dengan `403 ACCOUNT_DELETED`.
- Pastikan worker/engine berhenti memproses tenant tersebut.

## 7. Frontend

- Settings → **Zona berbahaya**:
  - Tombol “Ekspor data” + status job.
  - Tombol “Hapus akun” membuka `Dialog` konfirmasi dengan password + nama workspace.
  - Penjelasan jelas: data dihapus permanen setelah 7 hari, audit tetap disimpan.
- Respons memakai toast (sukses/gagal), error field tetap inline.
- Setelah request hapus sukses, logout dan tampilkan halaman informasi.

## 8. Verifikasi

- Unit test validasi konfirmasi dan sanitasi ekspor.
- Integration test:
  - Ekspor tidak memuat secret.
  - User lain tidak dapat mengunduh ekspor.
  - Akun terhapus tidak bisa login/API key.
  - Job tertunda dibatalkan setelah hard delete.
  - Hard delete menghapus media dan data terkait.
- Manual: alur ekspor, unduh, hapus, login setelah hapus.
- `go vet ./...`, `go test ./...`, `npm run build`.

## 9. Acceptance Criteria

- [ ] Pengguna dapat mengekspor data akunnya.
- [ ] File ekspor tidak memuat secret/token/session.
- [ ] Penghapusan akun memerlukan konfirmasi berlapis.
- [ ] Masa tenggang 7 hari berjalan dan dapat dipantau.
- [ ] Hard delete membersihkan data dan file media.
- [ ] Audit mencatat permintaan dan penyelesaian.
- [ ] `docs/feat/22-ACCOUNT-PRIVACY.md` diperbarui penuh; `docs/feat/01-AUTHENTICATION.md` diperbarui (alur hapus/ekspor akun).

## 10. Risiko

- Hard delete tidak dapat dibatalkan; uji menyeluruh di database test.
- Foreign key cascade dapat menghapus data tak terduga; petakan seluruh relasi sebelum migrasi.
- Audit append-only dapat bertentangan dengan “hapus semua data”; putuskan dan dokumentasikan dasar hukumnya.
