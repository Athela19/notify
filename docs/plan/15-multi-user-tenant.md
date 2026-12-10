# Rencana — Multi-User Tenant dan Role

**Status:** Belum dikerjakan
**Revisi:** 2026-11-18
**Prasyarat:** [05-admin-console](./05-admin-console.md) untuk penetapan role, bila diperlukan. Dapat dikerjakan paralel.

Dokumen acuan: `docs/PRD.md` (§5.1a), `docs/TRD.md` (§2.2), `docs/ERD.md` (§3.1, §3.3), `docs/feat/01-AUTHENTICATION.md`, `docs/feat/09-ADMIN.md`.

## 1. Tujuan

Memungkinkan satu tenant dipakai beberapa user dengan role berbeda, tanpa mengubah isolasi data antar-tenant.

## 2. Kondisi Saat Ini

| Area | Fakta |
|---|---|
| Relasi | `users.tenant_id` langsung ke tenant; efektif satu user per tenant. |
| Registrasi | Setiap akun baru otomatis membuat tenant sendiri. |
| Role | `users.role` hanya `user` dan `super_admin`; belum ada role tenant. |
| Undangan | Belum ada. |
| Session | Session terikat user; belum ada pemilihan tenant. |

## 3. Ruang Lingkup

| Masuk | Di luar |
|---|---|
| Tabel `tenant_members` + role owner/admin/member | Multi-tenant per user (switch tenant) |
| Undangan via email + token | SSO/OAuth |
| Daftar anggota, ubah role, keluarkan anggota | Permission granular per resource |
| Guard role tenant | Billing per seat |
| Audit aksi anggota | Notifikasi undangan (dapat memakai plan 18) |
| Migrasi data user existing menjadi `owner` | Penggabungan tenant |

## 4. Keputusan yang Perlu Dikonfirmasi

| # | Keputusan | Usulan |
|---|---|---|
| 1 | Model | `tenant_members(tenant_id, user_id, role)`; hapus ketergantungan `users.tenant_id` secara bertahap. |
| 2 | Role | `owner` (semua + hapus tenant), `admin` (kelola device/pesan/webhook/anggota), `member` (kirim pesan, lihat data). |
| 3 | Satu user banyak tenant | Tidak untuk fase ini; `users.tenant_id` tetap sebagai tenant aktif. |
| 4 | Undangan | Token acak 32 byte, berlaku 7 hari, sekali pakai. Email berisi tautan `/accept-invite?token=...`. |
| 5 | Batas anggota | Usulan 5 per tenant; dapat diubah di plan 03. |
| 6 | Owner terakhir | Tidak boleh keluar/dihapus; harus transfer ownership. |
| 7 | Registrasi | Tetap membuat tenant baru; untuk join tenant gunakan undangan. |
| 8 | API key | Milik tenant, bukan user; audit mencatat key ID. |

## 5. Migrasi Database

File baru: `backend/migrations/0013_tenant_members.sql` — nomor usulan; pakai nomor pertama yang bebas setelah `0010_message_hidden.sql` saat eksekusi (butuh izin skema). `internal/tenant` sudah ada sebagai paket workspace (profil tenant) dan diperluas oleh plan ini.

```sql
CREATE TABLE IF NOT EXISTS tenant_members (
    tenant_id  uuid NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    user_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role       text NOT NULL DEFAULT 'member'
               CHECK (role IN ('owner', 'admin', 'member')),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, user_id)
);

CREATE TABLE IF NOT EXISTS tenant_invites (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id  uuid NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    email      text NOT NULL,
    role       text NOT NULL DEFAULT 'member'
               CHECK (role IN ('admin', 'member')),
    token_hash text NOT NULL,
    invited_by uuid NOT NULL REFERENCES users (id),
    expires_at timestamptz NOT NULL,
    accepted_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS tenant_invites_token_uq ON tenant_invites (token_hash);
CREATE UNIQUE INDEX IF NOT EXISTS tenant_invites_pending_uq
    ON tenant_invites (tenant_id, lower(email))
    WHERE accepted_at IS NULL;
```

Backfill: setiap `users.tenant_id` existing menjadi baris `tenant_members` dengan role `owner`.

## 6. Backend

### 6.1 Paket `internal/tenant` (perluas yang ada)

| File | Isi |
|---|---|
| `member_model.go` | `Member`, `Invite`, `Role` |
| `member_repo.go` | CRUD anggota + invite |
| `member_service.go` | Aturan role, owner terakhir, validasi email |
| `member_handler.go` | Endpoint anggota + undangan |
| `role.go` | Helper `CanManageDevices`, `CanSend`, `CanManageMembers`, `CanDeleteTenant` |

### 6.2 Guard role

- Middleware `RequireTenantRole(min Role)` membaca membership user pada tenant aktif.
- Terapkan:
  - Device/API key/webhook mutation → `admin`.
  - Kirim pesan/siaran → `member`.
  - Kelola anggota → `admin`.
  - Hapus tenant/transfer ownership → `owner`.
- `super_admin` tetap dapat mengakses semua (plan 05).

### 6.3 Endpoint

| Method | Endpoint | Role |
|---|---|---|
| GET | `/api/v1/tenant/members` | member |
| POST | `/api/v1/tenant/invites` | admin |
| GET | `/api/v1/tenant/invites` | admin |
| DELETE | `/api/v1/tenant/invites/:id` | admin |
| POST | `/api/v1/tenant/invites/accept` | publik + login |
| PATCH | `/api/v1/tenant/members/:userId` | admin/owner |
| DELETE | `/api/v1/tenant/members/:userId` | admin/owner |
| POST | `/api/v1/tenant/transfer-owner` | owner |

### 6.4 Audit

- `tenant.invite_created`, `tenant.invite_accepted`, `tenant.member_role_changed`, `tenant.member_removed`, `tenant.owner_transferred`.
- Jangan catat token undangan di audit/log.

## 7. Frontend

- Settings → tab **Anggota**:
  - Daftar anggota + role badge.
  - Undang anggota (email + role) via `Dialog`.
  - Ubah role/keluarkan anggota dengan konfirmasi.
  - Daftar undangan pending + batalkan.
- Halaman `/accept-invite` untuk menerima undangan; jika belum login, arahkan ke login lalu kembali.
- Sembunyikan aksi berdasarkan role; backend tetap sumber kebenaran.
- Toast untuk semua respons aksi.

## 8. Verifikasi

- Unit test aturan role dan owner terakhir.
- Integration test:
  - Undangan diterima sekali, token kedaluwarsa ditolak.
  - Member tidak bisa membuat device/webhook.
  - Admin tidak bisa menghapus tenant/transfer owner.
  - Owner terakhir tidak bisa keluar.
  - Isolasi data antar-tenant tetap.
  - Backfill user existing menjadi owner.
- Manual: undang anggota, terima, ubah role, keluarkan.
- `go vet ./...`, `go test ./...`, `npm run build`.

## 9. Acceptance Criteria

- [ ] Satu tenant dapat memiliki beberapa user.
- [ ] Undangan bekerja dan kedaluwarsa dengan benar.
- [ ] Role owner/admin/member membatasi aksi sesuai aturan.
- [ ] Owner terakhir tidak dapat dihapus tanpa transfer.
- [ ] Semua aksi anggota tercatat di audit.
- [ ] Data existing dimigrasikan menjadi owner.
- [ ] Isolasi antar-tenant tetap terjaga.
- [ ] `docs/feat/23-MULTI-USER.md` diperbarui penuh; `docs/feat/01-AUTHENTICATION.md` diperbarui (role & keanggotaan).

## 10. Risiko

- Migrasi dari `users.tenant_id` ke membership harus hati-hati; jaga kompatibilitas selama transisi.
- Perubahan guard dapat memblokir alur existing; uji semua route mutation.
- Undangan lewat email memerlukan konfigurasi SMTP yang sudah ada.
