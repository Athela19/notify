# 05 — API Key & Dokumentasi API

| Atribut | Nilai |
|---|---|
| Modul | API |
| Prioritas | P0 |
| Status | Selesai — API key, Bearer auth, scope, rate limit, UI; OpenAPI/Swagger UI tersedia di `/swagger/` bila `SWAGGER_ENABLED=true` |
| Dokumen acuan | [PRD](../PRD.md) · [TRD §2](../TRD.md) |

## Tujuan

Memungkinkan integrasi eksternal memakai API Key dengan hak terbatas, serta menyediakan dokumentasi yang menjadi sumber kebenaran kontrak API.

## Requirement

### FR-API-001 Create API Key

- Atribut: Name, Key (ditampilkan sekali), Key Prefix, Created At, Last Used At, Expires At (opsional), Status (`active`/`revoked`).
- Batas 5 key aktif per tenant (free tier) belum ditegakkan pada plan 09.

### FR-API-002 Keamanan API Key

- Format `sk_live_<prefix>_<secret>`; prefix disimpan polos untuk lookup dan ditampilkan masked; secret entropi ≥ 128 bit.
- Backend hanya menyimpan hash SHA-256 (cukup untuk secret entropi tinggi) dan membandingkan constant-time.
- Key tidak pernah dapat ditampilkan ulang.
- Dapat dicabut; pencabutan berlaku segera (≤ 1 menit bila memakai cache).
- Terikat ke tenant; tidak memberi akses lintas-tenant.
- Dikirim via header `Authorization: Bearer <key>`; tidak diterima via query string.
- P1: scope (`messages:send`, `messages:read`) dan pembatasan device.
- Dokumentasikan prosedur rotasi untuk key yang bocor.

### FR-API-003 Dokumentasi API

Dashboard menyediakan: Authentication, Request Parameters, Response Format, HTTP Status Codes, katalog Error Code, Rate Limit Headers, Idempotency, Webhook Payload & verifikasi signature, serta contoh kode (cURL, Node.js, Python, PHP, Go). Spesifikasi OpenAPI menjadi sumber kebenaran dokumentasi.

## Kebutuhan UI

- Wajib memakai shared `components/ui`: `PageHeader`, `DataList`/`ResponsiveDataList`, `Button`, `Input`, `Dialog`, `Badge`, `EmptyState`, `Pagination`. Search/filter daftar key di `PageHeader`, bukan di dalam card list.
- Daftar key: nama, masked key, tanggal dibuat, terakhir digunakan, status.
- Pembuatan menampilkan secret sekali dengan tombol salin dan peringatan jelas.
- Pencabutan memerlukan konfirmasi.

## Kontrak API

| Method | Endpoint | Deskripsi |
|---|---|---|
| GET | `/api-keys` | Daftar (masked, page-based: `page`, `per_page`, `status`, `q`) |
| POST | `/api-keys` | Buat (secret sekali) |
| DELETE | `/api-keys/:id` | Cabut |

Endpoint yang dapat diakses API Key: `POST /messages`, `GET /messages*`, `GET /devices` (read-only), `GET /conversations*`.

Pemakaian:

```bash
curl -H "Authorization: Bearer sk_live_xxxxxxxx_secret" \
  https://api.example.com/api/v1/devices
```

Scope default: `messages:send`, `messages:read`. `POST /messages` dan `POST /conversations/:id/messages` memerlukan `messages:send`; endpoint baca pesan/kontak memerlukan `messages:read`. Rate limit 120 request/60 detik per key (in-memory), dengan header `X-RateLimit-Limit`, `X-RateLimit-Remaining`, `X-RateLimit-Reset`; melebihi batas → `429 RATE_LIMITED` + `Retry-After`.

## Acceptance Criteria

- [x] Key dibuat dan secret ditampilkan tepat sekali.
- [x] Key dapat dipakai mengirim pesan melalui header Bearer.
- [x] Key yang dicabut langsung ditolak (`401 UNAUTHORIZED`).
- [x] Key tidak dapat mengakses data tenant lain.
- [x] Key tidak diterima lewat query string.
- [x] Dokumentasi OpenAPI tersedia dan sesuai implementasi: spesifikasi di-embed dari `backend/docs/openapi` dan disajikan Swagger UI di `/swagger/` oleh `internal/platform/httpdocs` — hanya bila `SWAGGER_ENABLED=true` (default `false`, lihat `internal/platform/config/config.go` dan pemasangan `Docs` di `cmd/api/main.go`). Sidebar frontend tidak menautkan halaman ini (lihat [11-APP-SHELL](./11-APP-SHELL.md)).
- [x] `last_used_at` diperbarui saat key dipakai (maks. sekali per menit).

## Catatan Implementasi

- Migrasi `0006_api_keys.sql`: tabel `api_keys` dengan prefix unik, hash SHA-256, scope `text[]`, status, expiry, `last_used_at`, dan nama unik per tenant (case-insensitive).
- Modul `internal/apikey`: generate prefix base32 8 karakter + secret 32 byte base64url, verifikasi constant-time, list/create/revoke, autentikasi Bearer, serta rate limiter fixed-window in-memory.
- `auth.Actor` + `WithActor`/`ActorFrom` menyatukan sesi dan API key. `Guard.SessionOrKey` memvalidasi Bearer tanpa CSRF/origin browser; `Guard.Scope` membatasi scope hanya untuk aktor API key.
- Key yang dicabut/kedaluwarsa langsung ditolak (tanpa cache). Tenant suspended → `403 ACCOUNT_SUSPENDED`. Request Bearer tidak diwajibkan mengirim `Origin`, sehingga integrasi server-to-server bisa memakai `POST /messages`.
- Audit `apikey.create` dan `apikey.revoke` dicatat lewat `internal/audit`; request API key yang gagal di audit-guard tercatat sebagai `actor_type = api_key`.
- UI `/api-keys`: shared `PageHeader`, `SearchInput`, `FilterSelect`, `ResponsiveDataList`, `Pagination`, `Dialog`, `Badge`, `EmptyState`; secret tampil sekali di dialog terpisah dengan tombol salin, dan pencabutan memakai konfirmasi.
- Batasan: rate limit in-memory tidak konsisten antar-instance. Dokumentasi OpenAPI **sudah** dibuat dan di-embed (`backend/docs/openapi`, disajikan `internal/platform/httpdocs` di `/swagger/` hanya bila `SWAGGER_ENABLED=true`); tidak ada link ke sana dari sidebar frontend.

### Verifikasi

```bash
cd backend && go vet ./... && go test ./... -count=1
TEST_DATABASE_URL='postgres://...' go test ./tests/... -run TestAPIKeyHTTPIntegration -count=1 -v
cd frontend && npm run build
```

Manual: buat key → salin secret → `curl -H "Authorization: Bearer <key>" /api/v1/devices` → cabut key → request berikutnya `401`.

### Audit UI � response feedback (toast)

- Dialog "Buat kunci API": response server non-field ? toast; field error dari API (`fields.*`) diikat ke input Nama kunci/Kedaluwarsa lewat prop `fields` (dulu `error` string yang ditampilkan di Alert). Alert inline kini hanya untuk validasi klien + field error yang tidak terikat input.
