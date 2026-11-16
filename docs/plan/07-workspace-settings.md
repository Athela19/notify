# Rencana — Workspace Settings dan Manajemen Sesi

Dokumen acuan: `docs/CLAUDE.md`, `docs/PRD.md` (§5.1a), `docs/TRD.md` (§2.2), `docs/ERD.md` (§3.1, §3.3), `docs/feat/01-AUTHENTICATION.md`.

Status: selesai — verifikasi manual timezone di browser tertunda.
Prasyarat: tidak ada (mengekstrak audit dipakai juga oleh plan 11).

## 1. Tujuan

Membuat informasi workspace dapat diubah dan sesi login dapat dikelola.

Saat ini halaman Settings hanya menampilkan nama tenant, timezone, dan status. Padahal `tenants` sudah memiliki `name`, `timezone`, dan `default_country_code`. Tidak ada endpoint untuk mengubahnya, dan tidak ada daftar sesi aktif.

## 2. Ruang Lingkup

| Masuk | Di luar |
|---|---|
| Ubah nama tenant, timezone, kode negara | Undang anggota / multi-user |
| Daftar sesi aktif + cabut sesi | Hapus akun dan ekspor data |
| Ekstrak helper audit bersama | Role dan permission |
| Audit `tenant.update` dan `auth.session_revoke` | Billing dan kuota |

## 3. Keputusan yang Perlu Dikonfirmasi

| # | Keputusan | Usulan |
|---|---|---|
| 1 | Siapa yang boleh mengubah workspace | Semua user terverifikasi (belum ada role owner) |
| 2 | Timezone | Select dari daftar zona umum; validasi `time.LoadLocation` |
| 3 | Kode negara | 1–4 digit angka, default `62` |
| 4 | Cabut sesi sendiri | Diizinkan; frontend logout bila sesi aktif dicabut |
| 5 | Perubahan email | Tetap lewat alur verifikasi yang sudah ada |

## 4. Backend

### 4.1 Ekstrak helper audit

Saat ini ada tiga implementasi insert audit: `auth/repo.go`, `device/repo.go`, dan `whatsapp/status.go`.

- Buat `backend/internal/audit`:

```go
type Entry struct {
    TenantID     string
    ActorType    string // user, api_key, admin, system
    ActorID      string
    Action       string
    ResourceType string
    ResourceID   string
    IP           string
    RequestID    string
    Reason       string
}

func Insert(ctx context.Context, db DBTX, e Entry) error
func BestEffort(ctx context.Context, log *slog.Logger, db DBTX, e Entry)
```

- Ganti ketiga implementasi agar memakai paket ini; perilaku tidak berubah.
- Tidak ada perubahan skema.

### 4.2 Modul tenant

Paket baru `backend/internal/tenant`:

| File | Isi |
|---|---|
| `model.go` | `Tenant`, `UpdateInput` |
| `errors.go` | `ErrNotFound`, `ValidationError` |
| `repo.go` | `Get`, `Update`, insert audit |
| `service.go` | validasi, normalisasi, audit |
| `handler.go` | decode, envelope, pemetaan error |
| `routes.go` | registrasi endpoint + guard |

Aturan:

- `tenant_id` selalu dari konteks sesi, tidak dari body.
- Nama: trim, rapikan spasi, 1–80 karakter.
- Timezone: harus valid menurut `time.LoadLocation`.
- Kode negara: `^[0-9]{1,4}$`.
- Minimal satu field berubah, selain itu `422 VALIDATION_ERROR`.
- Hanya user dengan email terverifikasi (pola `requireVerified`).
- Audit `tenant.update` dengan `reason` berisi daftar field yang berubah.

### 4.3 Manajemen sesi

File: `backend/internal/auth/repo.go`, `service.go`, `handler.go`, `routes.go`.

- `ListSessions(ctx, userID)` → sesi aktif (`revoked_at IS NULL`, `refresh_expires_at > now()`), urut `last_used_at DESC`.
- Field respons: `id`, `ip`, `user_agent`, `created_at`, `last_used_at`, `current`.
- `RevokeSession(ctx, userID, sessionID)` → set `revoked_at = now()`; tidak boleh menyentuh sesi user lain.
- Sesi saat ini ditandai dengan membandingkan ID dari konteks.
- Audit `auth.session_revoke`.
- Jangan pernah mengembalikan hash token.

## 5. Kontrak API

| Method | Endpoint | Sukses | Error |
|---|---|---|---|
| GET | `/api/v1/tenant` | `200` tenant | `401` |
| PATCH | `/api/v1/tenant` | `200` tenant | `422`, `403 EMAIL_NOT_VERIFIED` |
| GET | `/api/v1/auth/sessions` | `200` daftar sesi | `401` |
| DELETE | `/api/v1/auth/sessions/{id}` | `204` | `404`, `401` |

Contoh body `PATCH /tenant`:

```json
{ "name": "Toko Sumber Rejeki", "timezone": "Asia/Jakarta", "default_country_code": "62" }
```

## 6. Frontend

File baru:

| File | Isi |
|---|---|
| `src/services/tenant.ts` | `get`, `update` |
| `src/hooks/useTenant.ts` | query + mutation, invalidasi `useMe` |
| `src/components/settings/WorkspaceForm.tsx` | form nama, timezone, kode negara |
| `src/components/settings/SessionsCard.tsx` | daftar sesi + cabut |

File yang diubah:

| File | Perubahan |
|---|---|
| `src/pages/Settings.tsx` | Workspace jadi form; tambah kartu Sesi |
| `src/types/auth.ts` | tipe `SessionInfo`, `TenantUpdateInput` |
| `src/services/auth.ts` | `listSessions`, `revokeSession` |
| `src/lib/format.ts` | fungsi menerima timezone tenant |

Perilaku UI:

- Wajib memakai shared `components/ui`: `PageHeader`, `SectionHeader`, `Input`, `Select`, `Button`, `Card`, `DataList`, `Badge`, `EmptyState`.
- Timezone memakai `Select` shared berisi: `Asia/Jakarta`, `Asia/Makassar`, `Asia/Jayapura`, `Asia/Singapore`, `UTC`.
- Setelah simpan, tampilkan alert sukses dan perbarui cache `useMe`.
- Kartu sesi menampilkan perangkat (dari `user_agent`), IP, terakhir dipakai, dan badge "Sesi ini".
- Cabut sesi memakai dialog konfirmasi; bila sesi aktif dicabut, arahkan ke `/login`.
- Format waktu di Overview, Devices, Messages, dan Broadcast memakai timezone tenant, bukan asumsi lokal.

## 7. Test dan Verifikasi

- Unit: validasi nama, timezone tidak valid, kode negara tidak valid, tidak ada perubahan.
- Integration: update tenant hanya mengubah tenant sendiri; user tenant lain tidak terpengaruh.
- Integration: daftar sesi tidak memuat hash; cabut sesi menghilangkan sesi dari daftar dan menolak refresh.
- Audit: `tenant.update` dan `auth.session_revoke` tercatat dengan aktor dan request ID.
- `go vet ./...`, `go test ./...`, `npm run build`.
- Manual: ubah timezone lalu cek format waktu di beberapa halaman.

## 8. Urutan Pengerjaan

1. Ekstrak `internal/audit` dan migrasikan pemakaian lama.
2. Modul tenant + endpoint.
3. Endpoint sesi.
4. Service, hook, dan komponen frontend.
5. Penyesuaian format waktu.
6. Dokumentasi `docs/feat/02-AUTH.md` dan `docs/feat/03-DEVICE.md` bila perlu.

## 9. Risiko

- **Timezone tidak konsisten**: bila hanya Settings yang berubah, halaman lain tetap memakai zona lokal browser. Selesaikan seluruh call site dalam plan ini.
- **Refactor audit**: sentuh tiga modul; jalankan test auth dan device sebelum lanjut.
- **Cabut sesi sendiri**: pastikan klien langsung logout dan tidak masuk loop refresh.

## 10. Definisi Selesai

- [x] Nama tenant, timezone, dan kode negara bisa diubah.
- [x] Validasi dan audit berjalan.
- [x] Daftar sesi aktif tampil dan bisa dicabut.
- [x] Format waktu mengikuti timezone tenant.
- [x] `go vet`, `go test`, unit/integration test, dan `npm run build` lulus.
- [ ] Verifikasi manual timezone di browser (butuh API + database berjalan).

## 11. Follow-up

- Undang anggota tim dan role.
- Hapus akun dan ekspor data.
- Preferensi notifikasi.
