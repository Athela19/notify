# Rencana Final — Device Management Tahap 1 (CRUD, status `pending`)

Dokumen acuan: `docs/CLAUDE.md`, `docs/PRD.md`, `docs/TRD.md`, `docs/ERD.md`, `docs/AGENT.md`, `docs/feat/03-DEVICE.md`.

## Keputusan Final Pengguna

| # | Keputusan | Nilai |
|---|---|---|
| 1 | Format ID publik | UUID polos, tanpa prefix `dev_` |
| 2 | Hapus device | Soft delete + indeks unik nomor parsial `WHERE deleted_at IS NULL` |
| 3 | Nama device | 1–64 karakter setelah trim |
| 4 | Audit action | `device.create`, `device.delete` |
| 5 | Limit device | **Tidak ada limit dulu**; keputusan di akhir, FR-DEV-001 ditunda |
| 6 | Device suspended | Tidak dihitung limit (relevan hanya saat limit diaktifkan) |
| 7 | Akun belum verifikasi | Tampilkan modal alert saat menekan Tambah Device |
| 8 | Resource tidak ditemukan | `404 NOT_FOUND` |
| 9 | Subscription/kuota | Tidak ada; produk internal. Tanpa `device_limit`, `device_count`, `/usage`, billing |
| 10 | Endpoint engine | Tidak didaftarkan pada tahap ini |
| 11 | Verifikasi | Manual + Docker; tidak perlu build lokal |
| 12 | Dokumentasi | Tulis di `docs/feat/` dulu; OpenAPI menyusul |

Konsekuensi yang disetujui:

- Tabel `system_settings` **tidak dibuat** pada migrasi ini.
- Modal alert verifikasi muncul saat tombol **Tambah Device** ditekan, bukan otomatis saat halaman dibuka.

---

## 1. Tujuan

Fondasi Device Management tanpa menunggu integrasi `whatsmeow`:

- Tenant dapat melihat, menambah, melihat detail, dan menghapus device.
- Isolasi tenant teruji.
- Aksi create/delete tercatat di audit log.
- UI Devices menggantikan placeholder.
- Tidak ada pembatasan jumlah device pada tahap ini.

## 2. Ruang Lingkup

| Masuk tahap 1 | Di luar tahap 1 |
|---|---|
| Migrasi tabel `devices` | Integrasi `whatsmeow` / `cmd/engine` |
| Endpoint list, create, detail, delete | `connect`, `disconnect`, `reconnect`, `logout` |
| Validasi nama dan isolasi tenant | QR pairing dan WebSocket `/devices/:id/ws` |
| Audit log create/delete | Pengisian `phone_number`, `last_connected_at` |
| UI daftar device, tambah, hapus, modal alert | Limit device, kuota, subscription |
| Guard keamanan (sesi, CSRF, Origin, no-store) | API Key, admin, pagination cursor |

## 3. Keputusan Teknis

1. Device baru selalu `status = 'pending'`, `phone_number = NULL`, `engine_instance_id = NULL`.
2. **Tanpa limit device.** Tidak ada pembacaan `system_settings`, tidak ada `FOR UPDATE`, tidak ada `DEVICE_LIMIT_REACHED`. FR-DEV-001 dan PRD §3.3 ditunda; deviasi dicatat di `feat/03-DEVICE.md`.
3. Semua operasi memakai `tenant_id` dari konteks sesi, tidak pernah dari body/query.
4. Akun dengan email belum diverifikasi ditolak `403 EMAIL_NOT_VERIFIED` (PRD §5.1). Tenant/user suspended sudah ditolak di `Authenticate`.
5. Delete memakai soft delete (`deleted_at`, `updated_at = now()`). Baris tetap ada untuk audit dan referensi historis.
6. Nama device: di-trim, spasi berurutan dirapikan, 1–64 karakter, unik per tenant secara case-insensitive melalui indeks parsial `WHERE deleted_at IS NULL`.
7. `phone_number` unik secara global hanya untuk baris aktif: `UNIQUE (phone_number) WHERE phone_number IS NOT NULL AND deleted_at IS NULL`. Nomor bebas dipakai ulang setelah delete. Ini menyimpang dari ERD §3.6 dan dicatat.
8. Audit log: `audit_logs`, action `device.create` dan `device.delete`, `actor_type = 'user'`, `resource_type = 'device'`, plus IP dan request ID. Insert best-effort di transaksi yang sama; kegagalan dicatat warning tanpa membatalkan operasi (pola `auth`).
9. Guard keamanan diekstrak dari `auth` agar tidak diduplikasi:
   - `Session` (cookie + konteks user/tenant),
   - `CSRF` (double-submit untuk `POST`/`DELETE`),
   - `Origin` (tolak origin asing untuk metode non-GET),
   - `NoStore` (`Cache-Control: no-store`).
   Perilaku endpoint auth tidak berubah.
10. Decoder body: maksimum 1 MB, `DisallowUnknownFields`, hanya satu objek JSON. Pelanggaran → `400 INVALID_BODY`.
11. `:id` divalidasi UUID sebelum query; format tidak valid → `404 NOT_FOUND` (hindari enumerasi).
12. Status device tidak dapat diubah lewat endpoint mana pun pada tahap ini.
13. Semua respons memakai envelope TRD §2.4; pesan 4xx berbahasa Indonesia; 5xx memakai `httpapi.GenericFailure` dengan penyebab asli hanya di log.

## 4. Migrasi Database

File baru: `backend/migrations/0002_devices.sql` (ter-embed otomatis lewat `//go:embed *.sql`). Hanya satu tabel; `system_settings` tidak dibuat.

```sql
CREATE TABLE IF NOT EXISTS devices (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants (id),
    name text NOT NULL,
    phone_number text,
    status text NOT NULL DEFAULT 'pending' CHECK (status IN (
        'pending','connecting','qr_pending','connected',
        'disconnected','logged_out','error','suspended'
    )),
    engine_instance_id text,
    lease_expires_at timestamptz,
    last_connected_at timestamptz,
    deleted_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id)
);

CREATE UNIQUE INDEX IF NOT EXISTS devices_tenant_name_uq
    ON devices (tenant_id, lower(name)) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS devices_phone_uq
    ON devices (phone_number) WHERE phone_number IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS devices_tenant_status_idx ON devices (tenant_id, status);
CREATE INDEX IF NOT EXISTS devices_status_lease_idx ON devices (status, lease_expires_at);
```

Catatan:

- `UNIQUE (tenant_id, id)` tampak redundan dengan PK, tetapi dibutuhkan untuk FK komposit tabel anak nanti.
- Tidak ada trigger `updated_at`; nilai diisi manual oleh query.
- Runner migrasi hanya `up`/`status`, tidak ada `down`.

## 5. Backend

Modul baru `backend/internal/device/`:

| File | Isi |
|---|---|
| `model.go` | `Device`, `CreateInput`, `Meta`, mapping JSON |
| `errors.go` | `ErrNotFound`, `ErrEmailNotVerified`, `ValidationError`/`FieldError` |
| `repo.go` | list/create/find/soft-delete, insert audit |
| `service.go` | validasi, cek status akun, transaksi, audit, mapping unique violation |
| `handler.go` | decode body, envelope, pemetaan error, logging |
| `routes.go` | registrasi endpoint + guard |
| `handler_test.go` | unit test validasi dan pemetaan error |
| `integration_test.go` | test DB (`TEST_DATABASE_URL`) |

Perubahan file existing:

| File | Perubahan |
|---|---|
| `internal/auth/middleware.go` | Ekstrak guard sesi/CSRF/Origin/no-store agar bisa dipakai modul lain; auth tetap memakai implementasi yang sama |
| `internal/platform/httpapi/router.go` | Tambah `Devices http.Handler` di `Deps`; daftarkan `/api/v1/devices` dan `/api/v1/devices/` |
| `cmd/api/main.go` | Buat service + handler device; kirim ke `httpapi.Deps` |

### Alur service

**Create**

1. Ambil user/tenant dari konteks; tolak bila `EmailVerifiedAt == nil`.
2. Validasi dan normalisasi nama.
3. Mulai transaksi.
4. `INSERT` device status `pending`.
5. Insert audit `device.create`.
6. Commit; kembalikan device.

**List**

- `SELECT ... WHERE tenant_id = $1 AND deleted_at IS NULL ORDER BY created_at DESC`.

**Get**

- `WHERE tenant_id = $1 AND id = $2 AND deleted_at IS NULL`; tidak ada baris → `ErrNotFound`.

**Delete**

1. Mulai transaksi.
2. `UPDATE devices SET deleted_at = now(), updated_at = now() WHERE tenant_id = $1 AND id = $2 AND deleted_at IS NULL RETURNING id`.
3. Tidak ada baris → `ErrNotFound`.
4. Insert audit `device.delete`.
5. Commit; balas `204`.

### Guard yang diekspor

```go
// internal/auth/middleware.go
type Guard struct { /* svc, log, origins */ }

func NewGuard(svc *Service, log *slog.Logger, origins []string) *Guard
func (g *Guard) Session(next http.HandlerFunc) http.HandlerFunc
func (g *Guard) CSRF(next http.HandlerFunc) http.HandlerFunc
func (g *Guard) Wrap(next http.Handler) http.Handler // origin + no-store
```

`auth.Handler` dan `device.Handler` memakai guard yang sama.

## 6. Kontrak API

Semua di bawah `/api/v1`, hanya sesi dashboard (API Key belum ada).

| Method | Endpoint | Sukses | Error |
|---|---|---|---|
| GET | `/devices` | `200` daftar device tenant | `401` |
| POST | `/devices` | `201` device dibuat | `422 VALIDATION_ERROR`, `403 EMAIL_NOT_VERIFIED`, `403 FORBIDDEN` |
| GET | `/devices/:id` | `200` detail | `404 NOT_FOUND` |
| DELETE | `/devices/:id` | `204` | `404 NOT_FOUND`, `403 FORBIDDEN` |

Body create:

```json
{ "name": "Nomor Utama" }
```

Aturan: wajib, di-trim, spasi berurutan dirapikan, 1–64 karakter, unik per tenant (case-insensitive). Field tak dikenal → `400 INVALID_BODY`.

Contoh respons list:

```json
{
  "success": true,
  "data": { "devices": [
    {
      "id": "uuid",
      "name": "Nomor Utama",
      "phone_number": null,
      "status": "pending",
      "last_connected_at": null,
      "created_at": "2026-11-11T08:00:00Z",
      "updated_at": "2026-11-11T08:00:00Z"
    }
  ] },
  "meta": { "next_cursor": null }
}
```

Contoh create `201`:

```json
{ "success": true, "data": { "device": { "...": "..." } }, "meta": null }
```

Aturan respons:

- `Cache-Control: no-store` untuk semua endpoint device.
- `POST`/`DELETE` wajib CSRF valid dan Origin diizinkan.
- Pesan error:
  - `VALIDATION_ERROR` → “Periksa kembali data Anda.” + `details` per field.
  - `INVALID_BODY` → “Body permintaan tidak valid.”
  - `EMAIL_NOT_VERIFIED` → “Email belum diverifikasi. Verifikasi email terlebih dahulu.”
  - `NOT_FOUND` → “Data tidak ditemukan.”
  - `FORBIDDEN` → “Permintaan tidak valid.”
  - `INTERNAL_ERROR` → “Ada gangguan server, silakan hubungi admin.”

Tidak ada `device_limit`, `device_count`, `/usage`, plan, atau billing.

## 7. Frontend

| File | Isi |
|---|---|
| `src/types/device.ts` | `Device`, `CreateDeviceInput` |
| `src/services/devices.ts` | `list`, `create`, `remove` lewat `apiRequest` |
| `src/hooks/useDevices.ts` | `useQuery(['devices'])`, mutation create/delete, invalidasi cache, `retry: false` untuk 4xx |
| `src/components/ui/Dialog.tsx` | Dialog aksesibel: fokus awal, Esc, `aria-modal`, klik backdrop |
| `src/lib/format.ts` | Format tanggal `id-ID` |
| `src/components/devices/DeviceFormDialog.tsx` | Form tambah device + error per field |
| `src/components/devices/DeleteDeviceDialog.tsx` | Konfirmasi hapus + nama device |
| `src/components/devices/VerifyEmailAlert.tsx` | Modal alert untuk akun belum verifikasi |
| `src/pages/Devices.tsx` | Halaman utama: daftar, state, aksi |
| `src/App.tsx` | Ganti route `devices` dari `Placeholder` ke `Devices` |

Kebutuhan UI:

- Header: judul, deskripsi, tombol **Tambah Device**. Tanpa indikator kuota.
- Tabel di layar besar, kartu bertumpuk di layar kecil: Nama, Nomor (`—`), Status (badge `pending` → tone `neutral`), Terakhir terhubung (`—`), Dibuat, Aksi.
- Tombol **Connect** `disabled` dengan keterangan “Pairing segera hadir”.
- Tombol **Hapus** membuka dialog konfirmasi; sukses ditampilkan sebagai `Alert` inline (belum ada toast).
- State: loading skeleton, empty state dengan ajakan tambah, error state + coba lagi.
- Form: `Input` dengan label, error per field dari `ApiError.fields`, tombol simpan `loading` untuk mencegah dobel submit.
- Akun belum verifikasi: menekan **Tambah Device** membuka modal alert verifikasi, bukan form. Modal menjelaskan bahwa email harus diverifikasi; tidak memanggil API. Backend tetap menolak sebagai lapisan kedua.
- Setelah create/delete: invalidasi `['devices']`; tanpa optimistic update.

## 8. Test dan Verifikasi

Backend:

- Unit test: normalisasi/validasi nama, pemetaan unique violation ke `VALIDATION_ERROR`.
- Integration test (`TEST_DATABASE_URL`, pola `auth/integration_test.go`):
  - create → list → detail → delete;
  - nama duplikat beda kapital → `422 VALIDATION_ERROR`;
  - delete mengurangi daftar dan membebaskan nama;
  - akses device tenant lain → `404`;
  - id bukan UUID → `404`;
  - akun belum verifikasi → `403 EMAIL_NOT_VERIFIED`;
  - soft delete tidak menghapus baris dan tidak muncul di list;
  - body field tak dikenal → `400 INVALID_BODY`;
  - `POST` tanpa CSRF valid → `403 FORBIDDEN`;
  - respons list memuat `Cache-Control: no-store`.
- Uji handler `httptest`: pesan error berbahasa Indonesia, tidak membocorkan detail internal.
- `go vet ./...` dan `go test ./...`.

Frontend dan Docker:

- Tidak perlu `npm run build` lokal. `frontend/Dockerfile` menjalankan `npm ci && npm run build` (termasuk `tsc --noEmit`) saat image dibangun.
- `docker compose build web` untuk memvalidasi build frontend.
- Uji manual: `docker compose up -d --build`, login → Devices → tambah → lihat daftar → hapus. Ulangi dengan akun belum verifikasi untuk memastikan modal alert.

Migrasi:

```powershell
cd backend
go run ./cmd/migrate up
go run ./cmd/migrate status
```

Jalankan `migrate up` dua kali untuk memastikan idempotensi.

## 9. Urutan Pengerjaan

1. Migrasi `0002_devices.sql`; verifikasi `migrate up` + `status`.
2. Ekstrak guard `auth` tanpa mengubah perilaku; jalankan test auth.
3. Modul `device` backend + wiring `cmd/api` dan `httpapi.Deps`.
4. Unit test dan integration test backend.
5. Tipe, service, hook, komponen dialog, dan halaman `Devices` frontend.
6. Perbarui dokumentasi: `docs/feat/03-DEVICE.md` (catatan implementasi + deviasi), `README.md` (fitur + endpoint), status di `PRD.md` dan `ERD.md`, `AGENT.md` §8 bila fase berubah.
7. Verifikasi akhir dan laporan dengan format AGENT §9.

## 10. Operasional Migrasi

- Docker Compose tidak menjalankan migrasi; `migrate up` harus menjadi langkah prosedur rilis.
- Jalankan di staging lebih dulu; buat backup karena tidak ada `down`.
- Rollback aplikasi aman (tabel belum dipakai kode lama); rollback skema berarti restore/drop manual.

## 11. Risiko dan Deviasi

- **Tanpa limit device** menyimpang dari FR-DEV-001 dan PRD §3.3. Produk internal, risiko penyalahgunaan diterima sementara; keputusan limit diambil nanti. Catat di `feat/03-DEVICE.md`.
- **Indeks nomor parsial** menyimpang dari ERD §3.6; usulkan pembaruan ERD saat implementasi.
- **Unique violation nama** harus dipetakan ke `422 VALIDATION_ERROR` field `name`, bukan 500.
- **Endpoint engine belum ada** sehingga device hanya metadata `pending`; tombol Connect nonaktif.
- **API Key read-only** `GET /devices` belum bisa diuji sampai modul API Key ada.
- **Migration runner hanya `up`/`status`**; tidak ada `down`.
- **Test frontend** mengandalkan build Docker + manual; belum ada Vitest.
- **OpenAPI** menyusul; kontrak sementara di `feat/03-DEVICE.md` dan `README.md`.

## 12. Checklist Definisi Selesai

- [ ] `0002_devices.sql` applied dan `migrate status` menunjukkan `applied`.
- [ ] Endpoint list/create/detail/delete sesuai kontrak dan envelope TRD §2.4.
- [ ] Isolasi tenant diuji: resource tenant lain → `404`.
- [ ] Unique violation nama → `422 VALIDATION_ERROR`.
- [ ] CSRF, validasi Origin, dan `Cache-Control: no-store` aktif.
- [ ] Audit `device.create` dan `device.delete` tercatat dengan aktor, IP, request ID.
- [ ] UI punya loading, empty, error, dan modal alert unverified; Connect nonaktif.
- [ ] `go vet ./...`, `go test ./...`, dan `docker compose build` lulus.
- [ ] Tidak ada secret/QR/payload di log.
- [ ] Dokumentasi status dan deviasi limit diperbarui.

## 13. Di Luar Scope (Follow-up)

- Keputusan dan implementasi limit device (FR-DEV-001), termasuk `system_settings`.
- Override limit per tenant dan modul admin.
- Integrasi `whatsmeow`: pairing QR, WebSocket, reconnect, session store, lease engine.
- `phone_number` dan `last_connected_at` setelah pairing.
- Cancel job outbound dan hapus session saat delete device.
- Pagination cursor.
- Modul API Key, admin, subscription/billing (tidak relevan untuk internal).
- OpenAPI/API documentation.
