# Rencana — API Key

Dokumen acuan: `docs/CLAUDE.md`, `docs/PRD.md` (§4.1), `docs/TRD.md` (§2.1–2.2), `docs/ERD.md` (§3.13), `docs/feat/05-API-KEY.md`.

Status: selesai — unit/build lulus; integration test tersedia dan berjalan bila `TEST_DATABASE_URL` diisi.
Prasyarat: plan 07 (paket `internal/audit`).

## 1. Tujuan

Memberi akses programatik ke API tanpa cookie sesi, dengan kunci yang bisa dicabut dan dibatasi per tenant.

Saat ini seluruh endpoint hanya menerima sesi dashboard. Integrasi server-to-server tidak mungkin dilakukan.

## 2. Ruang Lingkup

| Masuk | Di luar |
|---|---|
| Tabel `api_keys` | Dokumentasi OpenAPI |
| Buat, daftar, cabut | Rotasi otomatis |
| Autentikasi Bearer + scope | Kuota pesan harian |
| Rate limit per key (in-memory) | Rate limit terdistribusi |
| Audit create/revoke | UI riwayat pemakaian per key |

## 3. Keputusan yang Perlu Dikonfirmasi

| # | Keputusan | Usulan |
|---|---|---|
| 1 | Format key | `sk_live_<prefix 8>_<secret 43 base64url>` |
| 2 | Penyimpanan | `key_prefix` polos untuk lookup, `sha256(secret)` untuk verifikasi |
| 3 | Scope awal | `messages:send`, `messages:read` |
| 4 | Endpoint yang dapat diakses | `POST /messages`, `GET /messages*`, `GET /conversations*`, `GET /devices` |
| 5 | Batas key aktif | Tidak ditegakkan sekarang (di luar scope free tier) |
| 6 | Masa berlaku | Opsional saat pembuatan |
| 7 | Update `last_used_at` | Maksimal sekali per menit per key |
| 8 | Nama key | Unik per tenant, case-insensitive (termasuk key yang sudah dicabut) |
| 9 | Origin untuk Bearer | Request dengan `Authorization: Bearer` tidak diwajibkan mengirim `Origin` |

## 4. Migrasi Database

File baru: `backend/migrations/0006_api_keys.sql` (butuh izin skema saat eksekusi).

```sql
CREATE TABLE IF NOT EXISTS api_keys (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants (id),
    name text NOT NULL,
    key_prefix text NOT NULL,
    key_hash text NOT NULL,
    scopes text[] NOT NULL DEFAULT '{messages:send,messages:read}',
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'revoked')),
    last_used_at timestamptz,
    expires_at timestamptz,
    revoked_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS api_keys_prefix_uq ON api_keys (key_prefix);
CREATE INDEX IF NOT EXISTS api_keys_tenant_idx ON api_keys (tenant_id, status);
CREATE UNIQUE INDEX IF NOT EXISTS api_keys_tenant_name_uq
    ON api_keys (tenant_id, lower(name));
```

Catatan: secret tidak pernah disimpan plaintext; tidak ada kolom untuk menampilkannya kembali.

## 5. Backend

### 5.1 Paket baru `internal/apikey`

| File | Isi |
|---|---|
| `model.go` | `Key`, `CreateInput`, `CreateResult` |
| `errors.go` | `ErrNotFound`, `ErrRevoked`, `ErrExpired`, `ErrScope` |
| `repo.go` | `Create`, `List`, `Revoke`, `FindByPrefix`, `TouchLastUsed` |
| `service.go` | generate, hash, verifikasi, validasi input |
| `handler.go` | CRUD + envelope |
| `routes.go` | `GET/POST /api/v1/api-keys`, `DELETE /api/v1/api-keys/{id}` |
| `middleware.go` | autentikasi Bearer + scope |
| `ratelimit.go` | fixed window per key |

Aturan pembuatan:

- Prefix 8 karakter acak (`crypto/rand`, base32 tanpa padding, lowercase).
- Secret 32 byte acak, `base64.RawURLEncoding` (43 karakter).
- `key_hash = sha256(secret)` hex.
- Verifikasi memakai `hmac.Equal`.
- Respons pembuatan memuat `key` sekali; list hanya `key_prefix` + `...`.
- Nama key: 1–64 karakter, unik per tenant (case-insensitive) agar tidak membingungkan.
- Expiry opsional; tolak tanggal lampau.

### 5.2 Integrasi dengan guard

File: `backend/internal/auth/guard.go`, `middleware.go`, `context.go`.

- Ekspor helper konteks agar modul lain bisa mengisi aktor:

```go
type Actor struct {
    User       User
    Tenant     Tenant
    Type       string // "user" | "api_key"
    SessionID  string
    KeyID      string
}

func WithActor(ctx context.Context, a Actor) context.Context
func ActorFrom(ctx context.Context) (Actor, bool)
```

- `Guard.Session` diubah memakai `WithActor`; perilaku tidak berubah.
- Tambahkan `Guard.SessionOrKey(next)`:
  - Jika ada `Authorization: Bearer` → validasi API key, isi `Actor{Type: "api_key"}`, tanpa CSRF.
  - Selain itu → jalur sesi seperti sekarang.
- Tambahkan `Guard.Scope(scope string, next)` yang hanya berlaku untuk aktor API key.
- `Guard.CSRF` menjadi no-op untuk aktor `api_key`.
- Cek `statusError` juga untuk tenant API key (tenant suspended → `403 ACCOUNT_SUSPENDED`).
- Untuk API key, `User` disintesis: `ID = key.ID`, `TenantID` sesuai key, `EmailVerifiedAt` diisi, `Role = "api_key"`. Ini menjaga signature service yang sudah ada tanpa mengubah semua modul.
- Audit actor_type disimpan sebagai `api_key` dengan `actor_id = key.ID`.

### 5.3 Routing

File: `backend/internal/messaging/routes.go`, `backend/internal/device/routes.go`, `backend/cmd/api/main.go`.

- Ganti `guard.Session` menjadi `guard.SessionOrKey` pada endpoint yang diizinkan.
- Tambahkan `guard.Scope("messages:send", ...)` untuk `POST /messages` dan `POST /conversations/{id}/messages`.
- Endpoint tulis lain (resend, read, device lifecycle) tetap sesi saja pada tahap ini.
- Daftarkan modul `apikey` di `httpapi.Deps`.

### 5.4 Rate limit

- Fixed window 60 detik per `key.ID`, batas 120 request.
- Simpan di map dengan mutex dan pembersihan periodik.
- Header: `X-RateLimit-Limit`, `X-RateLimit-Remaining`, `X-RateLimit-Reset`.
- Melebihi batas → `429 RATE_LIMITED` + `Retry-After`.
- Catat bahwa ini in-memory dan tidak konsisten multi-instance.

### 5.5 Audit

- `apikey.create` dan `apikey.revoke` lewat `internal/audit`.
- Jangan audit setiap request; terlalu bising.
- Request API key yang gagal di guard tercatat `actor_type = api_key` dengan `actor_id = key.ID`.

## 6. Kontrak API

| Method | Endpoint | Sukses | Error |
|---|---|---|---|
| GET | `/api/v1/api-keys` | `200` daftar masked | `401` |
| POST | `/api/v1/api-keys` | `201` + `key` sekali | `422` |
| DELETE | `/api/v1/api-keys/{id}` | `204` | `404` |

Body create:

```json
{ "name": "Integrasi Kasir", "expires_at": "2027-01-01T00:00:00Z" }
```

Error pemakaian key: `401 UNAUTHORIZED`, `403 FORBIDDEN` (scope), `429 RATE_LIMITED`.

## 7. Frontend

| File | Isi |
|---|---|
| `src/types/apikey.ts` | `ApiKey`, `CreateApiKeyInput` |
| `src/services/apikeys.ts` | list, create, revoke |
| `src/hooks/useApiKeys.ts` | query + mutation |
| `src/pages/ApiKeys.tsx` | daftar, buat, cabut |
| `src/components/apikeys/CreateKeyDialog.tsx` | form + tampilan secret sekali |
| `src/App.tsx` | ganti route placeholder |

Perilaku UI:

- Wajib memakai shared `components/ui`: `PageHeader`, `DataList`, `Button`, `Input`, `Dialog`, `Badge`, `EmptyState`, `Pagination`. Search/filter di `PageHeader`, bukan di body list.
- Tabel: nama, prefix masked, scope, dibuat, terakhir dipakai, kedaluwarsa, status.
- Setelah create, tampilkan secret di dialog terpisah dengan tombol **Salin** dan peringatan "Key tidak dapat ditampilkan lagi".
- Cabut memakai konfirmasi dan menjelaskan dampaknya.
- Empty state menjelaskan kegunaan API key dan tautan ke dokumentasi (bila sudah ada).

## 8. Test dan Verifikasi

- Unit: format key, hash, verifikasi salah, expiry, scope.
- Integration: buat → pakai Bearer untuk `POST /messages` → sukses; revoke → `401`.
- Integration: key tenant A tidak bisa membaca data tenant B.
- Integration: `last_used_at` terisi dan tidak menulis lebih dari sekali per menit.
- Integration: rate limit mengembalikan `429` dan header yang benar.
- Pastikan header `Authorization` tidak pernah masuk log.
- `go vet ./...`, `go test ./...`, `npm run build`.

Verifikasi:

```bash
cd backend && go test ./internal/apikey ./internal/auth -count=1
TEST_DATABASE_URL='postgres://...' go test ./tests/... -run TestAPIKeyHTTPIntegration -count=1 -v
cd frontend && npm run build
```

## 9. Urutan Pengerjaan

1. Migrasi `0006_api_keys.sql`.
2. Paket `apikey` (repo, service, handler).
3. Helper aktor + `SessionOrKey` + scope.
4. Rate limit dan audit.
5. UI halaman API Keys.
6. Test dan dokumentasi `docs/feat/05-API-KEY.md`.

## 10. Risiko

- **Kebocoran key**: hanya tampil sekali, jangan di log, jangan di URL.
- **Cache/verifikasi**: pencabutan harus langsung berlaku; jangan cache hasil validasi lebih dari beberapa detik.
- **Sintesis `auth.User`**: pastikan audit tetap mencatat `api_key`, bukan `user`.
- **Rate limit in-memory**: catat batasannya; siapkan abstraksi bila nanti pindah ke Redis/Postgres.

## 11. Definisi Selesai

- [x] Key dibuat dan secret tampil sekali.
- [x] Bearer key bisa memakai endpoint yang diizinkan.
- [x] Revoke langsung berlaku.
- [x] Scope dan rate limit bekerja.
- [x] Isolasi tenant teruji.
- [x] Audit create/revoke tercatat.
- [x] Test dan build lulus.
- [ ] Verifikasi manual di browser (butuh API/database berjalan).

## 12. Follow-up

- OpenAPI dan halaman dokumentasi API.
- Rotasi key dan peringatan kedaluwarsa.
- Rate limit terdistribusi.
- Pembatasan device per key.
