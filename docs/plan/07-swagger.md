# Rencana — Dokumentasi API dengan OpenAPI 3.1 dan Swagger UI

> **Catatan status — SUDAH DIIMPLEMENTASIKAN (file ini TIDAK dihapus):** Swagger/OpenAPI dari rencana ini sudah dikerjakan sebelum plan 03/04 selesai, diverifikasi ke kode saat sinkronisasi docs/plan: spec OpenAPI 3.1 di `backend/docs/openapi/` (di-embed), Swagger UI + aset di `backend/internal/platform/httpdocs`, route `/swagger/` hanya bila `SWAGGER_ENABLED=true` (default `false`), dan test cakupan route `backend/tests/openapi_coverage_test.go`. Rujukan implementasi: `docs/feat/20-API-DOCS.md`. Isi di bawah dipertahankan sebagai acuan/rekaman rencana historis dan **bukan lagi antrian aktif**; jangan mengutipnya sebagai bukti Swagger "belum tersedia". Sisa yang belum dikerjakan hanya item menu "Dokumentasi API" di sidebar frontend (plan 19) dan pembaruan spec bila plan 03/04 mengubah kontrak `GET /usage`.

**Status:** Selesai — diimplementasikan (lihat catatan di atas; `docs/feat/20-API-DOCS.md`)  
**Revisi:** 2026-11-17; 2026-11-18 (review: multipart, urutan eksekusi, embed satu sumber, route-coverage sebagai test, header rate limit, `Notify API`)  
**Prasyarat:** Kontrak response/error sudah mengikuti [TRD §2.4–§2.6](../TRD.md). Audit menyeluruh ada di [06-audit-code](./06-audit-code.md), tetapi tidak perlu menunggu seluruh audit selesai. ~~Kerjakan setelah [03-usage-limits](./03-usage-limits.md) dan [04-dashboard-cost-card](./04-dashboard-cost-card.md)~~ — **sudah tidak berlaku:** rencana ini sudah diimplementasikan mendahului 03/04 (lihat catatan status di atas). Konsekuensinya: field lama `outbound_limit`/`outbound_remaining` pada `GET /usage` masih menjadi kontrak spec saat ini; bila 03/04 mengubah kontrak tersebut, spec wajib diperbarui pada perubahan yang sama.

## 1. Tujuan

Membuat dokumentasi API yang akurat dan dapat diverifikasi terhadap implementasi sebenarnya, bukan dokumentasi contoh yang terpisah dari kode.

Hasil yang diharapkan:

- Kontrak API terdokumentasi dalam OpenAPI 3.1.
- Swagger UI tersedia untuk development dan staging.
- Setiap endpoint aktual tercakup, termasuk autentikasi, status code, error code, pagination, media, dan WebSocket.
- Dokumentasi tidak pernah membocorkan secret dan tidak mendokumentasikan endpoint internal sebagai API publik.
- Dokumentasi dapat divalidasi secara lokal dan, bila pipeline tersedia, di CI.

### 1.1 Non-goals

- Tidak mengubah perilaku endpoint, response, atau status code.
- Tidak membuat endpoint baru hanya agar dokumentasi “lengkap”.
- Tidak mendokumentasikan endpoint yang belum ada di route, termasuk endpoint admin P1 yang belum diimplementasikan.
- Tidak memakai generator server/client sebagai sumber kontrak.
- Tidak mengekspos `/internal/metrics` sebagai API publik.

## 2. Sumber Kebenaran

Urutan acuan:

1. Implementasi route dan handler di `backend/internal/*/routes.go` dan `handler.go`.
2. `backend/internal/platform/httpapi/response.go` untuk envelope response.
3. [TRD §2.1](../TRD.md) untuk autentikasi, [§2.4](../TRD.md) format respons, [§2.4a](../TRD.md) error/logging, [§2.5](../TRD.md) status HTTP, [§2.6](../TRD.md) katalog error, dan [§2.8](../TRD.md) WebSocket.
4. [CLAUDE.md](../CLAUDE.md) untuk aturan pesan pengguna dan keamanan.
5. Kode frontend `frontend/src/services/http.ts` untuk memastikan bentuk response yang benar-benar dikonsumsi.

OpenAPI tidak boleh mendefinisikan ulang format response dengan contoh generik. Format yang berlaku adalah implementasi berikut.

### 2.1 Success Response

```json
{
  "success": true,
  "data": {},
  "meta": null
}
```

Ketentuan:

- Tidak ada field top-level `message`.
- `data` boleh object, array, atau `null` sesuai endpoint.
- `meta` wajib ada dan boleh `null`. Untuk list, `meta` berisi metadata pagination.
- `204 No Content` tidak memiliki body JSON.
- `202 Accepted` tetap memakai envelope sukses karena request diterima untuk diproses asynchronous.

### 2.2 Error Response

```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Periksa kembali data Anda.",
    "details": [
      { "field": "email", "message": "Format email tidak valid." }
    ]
  },
  "request_id": "req_..."
}
```

Ketentuan:

- Tidak ada field top-level `message`.
- Tidak ada field top-level `meta`.
- `details` selalu array; gunakan `[]` bila tidak ada detail.
- `request_id` di body harus sama dengan header `X-Request-Id`.
- `message` untuk 5xx wajib generik: `Ada gangguan server, silakan hubungi admin.`
- Detail internal (stack trace, DSN, nama tabel, error SMTP/library) tidak boleh muncul di dokumentasi contoh.
- Route ber-guard mengirim `Cache-Control: no-store`; dokumentasikan header ini pada response yang relevan.

### 2.3 Status dan Pagination

Gunakan status yang benar-benar dikembalikan handler: `200`, `201`, `202`, `204`, `400`, `401`, `403`, `404`, `409`, `422`, `429`, `500`, `503`.

Repository memakai dua bentuk pagination. Jangan memaksa semua endpoint list memakai cursor.

```json
{ "next_cursor": "string|null", "limit": 50 }
```

```json
{ "page": 1, "per_page": 10, "total": 100, "total_pages": 10 }
```

Schema harus dibedakan sebagai `CursorMeta` dan `PageMeta`.

### 2.4 Exception yang Bukan Envelope JSON

Dokumentasikan secara eksplisit, jangan dipaksa menjadi `SuccessResponse`/`ErrorResponse`:

- `GET /api/v1/messages/{id}/media`: response biner; dokumentasikan content type aktual dan error JSON bila gagal.
- `GET /api/v1/devices/{id}/ws` dan `GET /api/v1/realtime/ws`: handshake WebSocket dan event, bukan response JSON biasa.
- `GET /internal/metrics`: endpoint internal, text Prometheus, tidak masuk daftar API publik.
- `204 No Content`: tidak ada body.
- Redirect OAuth Google: dokumentasikan `302` dan cookie yang di-set, bukan response body.
- `413 Payload Too Large`: dapat berasal dari reverse proxy/nginx; frontend sudah memetakannya. Dokumentasikan bila relevan untuk upload.

## 3. Inventaris Endpoint Aktual

Ambil daftar final dari route files. Baseline saat revisi ini:

| Tag | Endpoint aktual | Autentikasi |
|---|---|---|
| Auth | `POST /api/v1/auth/register` | Public |
| Auth | `POST /api/v1/auth/verify-email` | Public |
| Auth | `POST /api/v1/auth/resend-verification` | Public |
| Auth | `POST /api/v1/auth/login` | Public |
| Auth | `GET /api/v1/auth/google` | Public redirect |
| Auth | `GET /api/v1/auth/google/callback` | Public redirect |
| Auth | `POST /api/v1/auth/refresh` | Refresh cookie |
| Auth | `POST /api/v1/auth/logout` | CSRF cookie; sesi tidak wajib aktif |
| Auth | `POST /api/v1/auth/forgot-password` | Public |
| Auth | `POST /api/v1/auth/reset-password` | Public |
| Auth | `GET /api/v1/auth/me` | Session |
| Auth | `PATCH /api/v1/auth/me` | Session + CSRF |
| Auth | `GET /api/v1/auth/sessions` | Session |
| Auth | `DELETE /api/v1/auth/sessions/{id}` | Session + CSRF |
| Tenant | `GET /api/v1/tenant` | Session |
| Tenant | `PATCH /api/v1/tenant` | Session + CSRF |
| Devices | `GET /api/v1/devices` | Session atau API key |
| Devices | `POST /api/v1/devices` | Session + CSRF |
| Devices | `GET /api/v1/devices/{id}` | Session |
| Devices | `DELETE /api/v1/devices/{id}` | Session + CSRF |
| Devices | `POST /api/v1/devices/{id}/connect` | Session + CSRF |
| Devices | `POST /api/v1/devices/{id}/disconnect` | Session + CSRF |
| Devices | `POST /api/v1/devices/{id}/reconnect` | Session + CSRF |
| Devices | `POST /api/v1/devices/{id}/logout` | Session + CSRF |
| Devices | `POST /api/v1/devices/{id}/deactivate` | Session + CSRF |
| Devices | `POST /api/v1/devices/{id}/activate` | Session + CSRF |
| Devices | `GET /api/v1/devices/{id}/ws` | Session (WebSocket) |
| Messages | `POST /api/v1/messages` | Session + CSRF atau API key scope `messages:send` |
| Messages | `GET /api/v1/messages` | Session atau API key scope `messages:read` |
| Messages | `GET /api/v1/messages/page` | Session atau API key scope `messages:read` |
| Messages | `GET /api/v1/messages/{id}` | Session atau API key scope `messages:read` |
| Messages | `GET /api/v1/messages/{id}/media` | Session atau API key scope `messages:read`; response biner |
| Messages | `POST /api/v1/messages/{id}/resend` | Session + CSRF |
| Conversations | `GET /api/v1/conversations` | Session atau API key scope `messages:read` |
| Conversations | `GET /api/v1/conversations/page` | Session atau API key scope `messages:read` |
| Conversations | `GET /api/v1/conversations/{id}/messages` | Session atau API key scope `messages:read` |
| Conversations | `POST /api/v1/conversations/{id}/messages` | Session + CSRF atau API key scope `messages:send` |
| Conversations | `POST /api/v1/conversations/{id}/read` | Session + CSRF |
| Broadcasts | `GET /api/v1/broadcasts` | Session |
| Broadcasts | `POST /api/v1/broadcasts` | Session + CSRF |
| Broadcasts | `GET /api/v1/broadcasts/{id}` | Session |
| Broadcasts | `GET /api/v1/broadcasts/{id}/recipients` | Session |
| Broadcasts | `POST /api/v1/broadcasts/{id}/cancel` | Session + CSRF |
| API Keys | `GET /api/v1/api-keys` | Session |
| API Keys | `POST /api/v1/api-keys` | Session + CSRF |
| API Keys | `DELETE /api/v1/api-keys/{id}` | Session + CSRF |
| Webhooks | `GET /api/v1/webhooks` | Session |
| Webhooks | `POST /api/v1/webhooks` | Session + CSRF |
| Webhooks | `PUT /api/v1/webhooks/{id}` | Session + CSRF |
| Webhooks | `DELETE /api/v1/webhooks/{id}` | Session + CSRF |
| Webhooks | `POST /api/v1/webhooks/{id}/rotate-secret` | Session + CSRF |
| Webhooks | `POST /api/v1/webhooks/{id}/test` | Session + CSRF |
| Webhooks | `GET /api/v1/webhooks/{id}/deliveries` | Session |
| Webhooks | `POST /api/v1/webhooks/deliveries/{id}/redeliver` | Session + CSRF |
| Dashboard | `GET /api/v1/dashboard/overview` | Session |
| Dashboard | `GET /api/v1/dashboard/stats` | Session |
| Dashboard | `GET /api/v1/dashboard/activities` | Session |
| Usage | `GET /api/v1/usage` | Session |
| Audit | `GET /api/v1/audit-logs` | Session |
| Realtime | `GET /api/v1/realtime/ws` | Session (WebSocket) |
| Health | `GET /health/live`, `GET /api/v1/health/live` | Public |
| Health | `GET /health/ready`, `GET /api/v1/health/ready` | Public |
| Internal | `GET /internal/metrics` | Internal; **tidak** didokumentasikan sebagai API publik |

Catatan:

- Endpoint admin di TRD §2.2 belum memiliki route; jangan didokumentasikan sampai diimplementasikan.
- Verifikasi ulang daftar ini dengan route files sebelum menulis spec. Jika route berubah, spec harus berubah pada perubahan yang sama.
- Jangan memakai ID contoh seperti `dev_...` atau `msg_...` jika implementasi memakai UUID. Gunakan UUID fiktif yang valid atau placeholder `<uuid>`, dan pastikan formatnya sesuai model aktual.
- Semua request non-GET tanpa Bearer API key juga mewajibkan `Origin` yang diizinkan melalui guard `origin`, termasuk endpoint auth yang bersifat publik. Tuliskan ini di deskripsi operasi; `security: []` hanya berarti tidak memerlukan sesi/API key.
- `GET /api/v1/devices` dengan API key **tidak** memerlukan scope khusus (berbeda dari messages, yang mewajibkan `messages:read`). Dokumentasikan sebagai pengecualian agar integrator tidak berasumsi ada scope `devices:read`.
- `POST /api/v1/messages`, `POST /api/v1/conversations/{id}/messages`, dan `POST /api/v1/broadcasts` menerima `application/json` **atau** `multipart/form-data`. Dokumentasikan sebagai `requestBody` dengan dua `content` (JSON dan multipart), field file, dan batas ukuran media (16 MiB, lihat `backend/internal/media`; batas proxy 20 MiB).
- `GET /api/v1/usage` berubah setelah plan 04 (`outbound_limit`/`outbound_remaining` dihapus; `price_per_message_idr` dan `cost_current_month_idr` ditambahkan). Verifikasi kontraknya setelah 03+04 mendarat.

## 4. Keamanan OpenAPI

### 4.1 Security Scheme yang Benar

Gunakan empat scheme berikut. Jangan memakai `bearerFormat: JWT` karena access token dashboard adalah token opaque yang disimpan di cookie, sedangkan API key adalah `sk_live_<prefix>_<secret>`.

```yaml
components:
  securitySchemes:
    sessionCookie:
      type: apiKey
      in: cookie
      name: notify_at
      description: Access token sesi dashboard (HttpOnly).
    refreshCookie:
      type: apiKey
      in: cookie
      name: notify_rt
      description: Refresh token dashboard; cookie dibatasi pada Path /api/v1/auth.
    csrfToken:
      type: apiKey
      in: header
      name: X-CSRF-Token
      description: Wajib untuk request non-GET yang memakai cookie sesi.
    apiKeyAuth:
      type: http
      scheme: bearer
      bearerFormat: sk_live_<prefix>_<secret>
      description: API key tenant untuk endpoint integrasi.
```

Terjemahkan guard aktual ke `security`:

- Public: `security: []`.
- Session read: `security: [{ sessionCookie: [] }]`.
- Session mutation: `security: [{ sessionCookie: [], csrfToken: [] }]`.
- CSRF-only (logout): `security: [{ csrfToken: [] }]`; sesi tidak wajib aktif.
- Refresh: `security: [{ refreshCookie: [] }]`.
- API key atau session read: `security: [{ apiKeyAuth: [] }, { sessionCookie: [] }]`.
- API key atau session mutation: `security: [{ apiKeyAuth: [] }, { sessionCookie: [], csrfToken: [] }]`.
- Refresh token memakai cookie dengan path `/api/v1/auth`; dokumentasikan sebagai alur browser, bukan bearer token.
- `Origin` juga divalidasi untuk semua request non-GET tanpa Bearer API key, termasuk endpoint auth publik. Catat ini di deskripsi endpoint mutation dan di autentikasi.

Jangan menaruh cookie, token, OTP, atau secret nyata di `example`.

### 4.2 Swagger UI dan Cookie/CSRF

Swagger UI harus berada pada origin yang sama dengan API agar cookie `HttpOnly` dan `SameSite` bekerja. Rekomendasi:

- Dokumentasi diakses melalui web/reverse proxy: `http://localhost:3000/swagger/`.
- Nginx meneruskan `/swagger/` dan spesifikasi ke API, atau menyajikan aset statis yang di-vendor.
- Jika memakai CDN, hanya untuk development; production memakai aset yang di-vendor. Jangan memuat skrip tanpa versi pin.
- Tambahkan request interceptor Swagger UI yang membaca cookie `notify_csrf` dan mengirim `X-CSRF-Token` untuk request non-GET. Tanpa ini, Try It Out untuk endpoint mutation akan gagal `403 FORBIDDEN`.
- Fallback yang tetap didokumentasikan: skema `csrfToken` (apiKey header) dapat di-Authorize manual dengan nilai `notify_csrf` bila interceptor tidak tersedia. Interceptor adalah UX utama, bukan satu-satunya cara.
- Login melalui `POST /api/v1/auth/login` di Swagger UI sebelum mencoba endpoint session.
- Untuk API key, gunakan tombol Authorize dengan format `sk_live_<prefix>_<secret>`. API key tidak memerlukan CSRF.
- Interceptor adalah aset JS yang di-vendor dan di-maintain; pin versinya dan review saat upgrade Swagger UI. Nginx tidak perlu CSP tambahan untuk `/swagger/` selama aset dan interceptor sama-sama di-vendor sendiri (tanpa CDN di production).

### 4.3 Akses Environment

| Environment | Dokumentasi | Ketentuan |
|---|---|---|
| Development | `/swagger/` | Boleh aktif |
| Staging | `/swagger/` | Boleh aktif, tetap memakai autentikasi environment |
| Production | Default nonaktif | Jika diaktifkan, wajib di balik autentikasi/allowlist; jangan pernah publish spec sebagai API publik tanpa keputusan |

Tambahkan flag konfigurasi eksplisit, misalnya `SWAGGER_ENABLED` (default `false`), dan jangan mengandalkan `APP_ENV` saja. Endpoint dokumentasi tidak boleh mengekspos secret environment, token default, atau data tenant.

- Flag harus masuk ke `.env.example` (terdokumentasi) dan ke dokumentasi variabel environment (`docs/AGENT.md` / `README.md` backend), bukan hanya dibaca dari config.
- Dengan `SWAGGER_ENABLED=false`, `/swagger/` dan spec mengembalikan `404` (bukan `403`), agar keberadaan dokumentasi tidak terdeteksi.

## 5. Struktur File dan Implementasi

### 5.1 Struktur yang Diusulkan

```text
backend/
├── docs/
│   └── openapi/
│       ├── openapi.yaml
│       ├── paths/
│       │   ├── auth.yaml
│       │   ├── tenant.yaml
│       │   ├── devices.yaml
│       │   ├── messaging.yaml
│       │   ├── broadcasts.yaml
│       │   ├── dashboard.yaml
│       │   ├── api-keys.yaml
│       │   ├── webhooks.yaml
│       │   ├── audit.yaml
│       │   └── internal.yaml   # hanya referensi internal, tidak dimount publik
│       └── components/
│           ├── responses.yaml
│           ├── schemas.yaml
│           └── security.yaml
└── internal/
```

**Preferensi: embed satu sumber.** Sajikan aset Swagger UI dan spec dari package Go (misalnya `backend/internal/platform/httpdocs/`) via `go:embed`, mount hanya saat `SWAGGER_ENABLED=true`; Nginx cukup menambahkan `location /swagger/` yang mem-proxy ke API (sama seperti pola `/api/` dan `/health/` di `frontend/nginx.conf`). Jangan menyalin spec ke image web/frontend — dua salinan pasti drift.

Alternatif (hanya jika embed tidak memungkinkan): spec tetap di repository backend dan disalin ke image web **pada build** dari sumber yang sama; jangan menyimpan dua salinan statis yang bisa berbeda. Aset Swagger UI boleh disajikan oleh Nginx, spec tidak.

### 5.2 Metadata Spec

Gunakan server relatif agar spec bekerja di balik reverse proxy:

```yaml
openapi: 3.1.0
info:
  title: Notify API
  version: 1.0.0
  description: Kontrak API berdasarkan TRD §2 dan implementasi backend.
servers:
  - url: /
    description: Same-origin melalui reverse proxy; path menyertakan prefix /api/v1.
tags:
  - name: Auth
  - name: Tenant
  - name: Devices
  - name: Messages
  - name: Conversations
  - name: Broadcasts
  - name: Dashboard
  - name: API Keys
  - name: Webhooks
  - name: Audit
  - name: Health
```

Jangan memakai URL absolut yang mengunci spec ke `localhost` atau satu environment. Jika perlu server development eksplisit, tambahkan sebagai server kedua, bukan mengganti server relatif. Pertahankan prefix `/api/v1` pada path key agar health root `/health/live` dan `/health/ready` tetap dapat didokumentasikan dengan server yang sama.

### 5.3 Schema Wajib

| Schema | Isi |
|---|---|
| `SuccessResponse` | `success`, `data`, `meta`; `success` const `true` |
| `ErrorResponse` | `success`, `error`, `request_id`; `success` const `false` |
| `ErrorBody` | `code`, `message`, `details` |
| `FieldError` | `field`, `message` |
| `CursorMeta` | `next_cursor`, `limit` |
| `PageMeta` | `page`, `per_page`, `total`, `total_pages` |
| `NoContent` | tanpa body |
| `ApiKeyAuth` | Bearer opaque `sk_live_...` |

Ketentuan schema:

- Gunakan `$ref`, jangan duplikasi definisi envelope.
- `required` harus mengikuti JSON tag dan perilaku handler, termasuk field yang selalu ada tetapi nullable.
- Jangan menandai semua field `nullable` hanya untuk menghindari error validasi.
- Gunakan `format: date-time` untuk timestamp dan jelaskan bahwa nilainya UTC.
- Gunakan `format: uuid` hanya jika model memang UUID.
- Dokumentasikan `Idempotency-Key` pada `POST /api/v1/messages` sesuai implementasi.
- Dokumentasikan `X-Request-Id` sebagai header opsional request dan selalu ada di response error.

## 6. Aturan Dokumentasi per Endpoint

Setiap operation minimal memuat:

- `summary` singkat dan `description` yang menjelaskan efek samping.
- Tag yang sesuai dengan domain aktual.
- Seluruh path/query/header parameter, termasuk `Idempotency-Key`, `X-CSRF-Token`, dan filter pagination.
- Request body dan `Content-Type`. Untuk `POST /api/v1/messages`, `POST /api/v1/conversations/{id}/messages`, dan `POST /api/v1/broadcasts`, dokumentasikan `requestBody` dengan dua `content`: `application/json` dan `multipart/form-data` (field file + batas 16 MiB, selaras dengan `backend/internal/media`).
- Semua status code yang mungkin, bukan hanya happy path. Endpoint auth yang rate-limited harus mendokumentasikan `Retry-After` dan `X-RateLimit-Limit` / `X-RateLimit-Remaining` / `X-RateLimit-Reset` pada respons `429 RATE_LIMITED`.
- Schema success dan error yang mengarah ke komponen bersama.
- Contoh request/response yang aman dan sesuai bentuk aktual.
- Requirement autentikasi, scope API key, dan CSRF.
- Catatan 202/204 dan response non-JSON.

Khusus:

- WebSocket: dokumentasikan URL, handshake, auth, event, heartbeat, dan penutupan koneksi. Jangan memaksakan schema JSON request/response biasa.
- Media: dokumentasikan `GET /api/v1/messages/{id}/media` sebagai binary response dan error JSON.
- Webhook delivery: dokumentasikan HMAC, retry, dan event payload di halaman terpisah atau schema webhook, bukan sebagai endpoint API publik.
- Metrics: jangan cantumkan `/internal/metrics` di `paths` publik. Jika perlu referensi internal, pisahkan file dan jangan dimuat Swagger UI publik.

## 7. Validasi dan Contract Consistency

### 7.1 Validasi Spec

Jalankan minimal:

```bash
npx --yes @redocly/cli lint backend/docs/openapi/openapi.yaml
```

Periksa:

- YAML valid dan OpenAPI 3.1 valid.
- Tidak ada `$ref` yang rusak.
- Tidak ada operation duplikat.
- Semua operation memiliki response sukses dan error.
- Security scheme sesuai guard aktual.
- Tidak ada token/secret nyata di contoh.

### 7.2 Cek Cakupan Route

Bandingkan operation OpenAPI dengan route `net/http` aktual:

- Setiap pola `METHOD /api/v1/...` di route files harus punya operation.
- Setiap operation di spec harus punya route aktual.
- Route internal, WebSocket, media, dan health diperlakukan sesuai kategori, bukan diabaikan tanpa catatan.
- Route admin yang belum ada tidak boleh muncul.

Implementasikan sebagai test Go yang tetap ada di repository (misalnya `backend/tests/openapi_coverage_test.go`), bukan script satu kali atau checklist review. Test tersebut membaca registrasi route di `internal/*/routes.go` (pola `METHOD /path`), mencocokkannya dengan path+operation di `openapi.yaml`, dan memakai **daftar pengecualian eksplisit** (misalnya `/internal/metrics` dan handshake WebSocket) yang terdokumentasi alasannya. Test ini harus ikut dijalankan oleh `go test ./...` sehingga spec yang menyimpang dari route menggagalkan build, bukan sekadar ketinggalan saat review.

### 7.3 CI

Repo saat ini **belum memiliki** `.github/workflows`. Karena itu:

- Jangan mengklaim CI sudah ada.
- Minimal dokumentasikan perintah validasi lokal di README/AGENT.
- Jika CI akan ditambahkan, workflow harus menjalankan `go vet ./...`, `go test ./...`, `npm run build`, dan OpenAPI lint. Perubahan pipeline adalah pekerjaan terpisah yang perlu disetujui.

## 8. Verifikasi Manual

- [ ] Spec dapat dibuka dan lolos lint.
- [ ] Test cakupan route (`openapi_coverage_test.go`) hijau bersama `go test ./...`.
- [ ] Swagger UI dapat diakses di `/swagger/` pada development.
- [ ] Dengan `SWAGGER_ENABLED=false`, `/swagger/` dan spec mengembalikan `404`.
- [ ] Semua endpoint aktual muncul dan tidak ada endpoint fiktif.
- [ ] Login berhasil dan cookie sesi digunakan.
- [ ] Endpoint mutation mengirim `X-CSRF-Token`; tanpa token menghasilkan `403 FORBIDDEN`.
- [ ] Upload multipart (`POST /api/v1/messages` dengan file) berhasil melalui Try It Out dan terdokumentasi dua content-type.
- [ ] Endpoint auth yang rate-limited menampilkan `Retry-After`/`X-RateLimit-*` saat `429`.
- [ ] API key dapat dipakai pada endpoint yang mendukung `SessionOrKey`.
- [ ] Scope API key yang salah menghasilkan `403` dan terdokumentasi.
- [ ] Response sukses memakai `success/data/meta` tanpa `message`.
- [ ] Response error memakai `success/error/request_id` tanpa `message`/`meta` top-level.
- [ ] `204` tidak menampilkan body JSON.
- [ ] WebSocket dan media terdokumentasi sebagai pengecualian yang benar.
- [ ] `/internal/metrics` tidak muncul sebagai API publik.
- [ ] Tidak ada secret/token nyata di file spec atau contoh.

## 9. Urutan Pengerjaan

**Mulai setelah [03-usage-limits](./03-usage-limits.md) dan [04-dashboard-cost-card](./04-dashboard-cost-card.md) mendarat**, agar kontrak `GET /usage` final saat didokumentasikan. Kerjakan dalam dua tahap (boleh dua PR agar review masuk akal):

**Tahap A — Spec + kontrak (tanpa UI):**
1. Bekukan baseline route dan response dari kode aktual.
2. Buat komponen envelope, error, pagination, security scheme.
3. Dokumentasikan auth dan tenant.
4. Dokumentasikan devices, messaging, conversations, broadcasts.
5. Dokumentasikan dashboard, usage, API keys, webhooks, audit.
6. Dokumentasikan health, WebSocket, media, dan endpoint internal secara terpisah.
7. Validasi lint dan buat test cakupan route (`backend/tests/openapi_coverage_test.go`).

**Tahap B — Swagger UI + verifikasi:**
8. Integrasikan Swagger UI same-origin (embed `go:embed` dari `httpdocs/`) dan interceptor CSRF; tambahkan `SWAGGER_ENABLED` ke `.env.example` dan dokumentasinya.
9. Verifikasi manual alur login, mutation, multipart upload, rate limit `429`, API key, dan error.
10. Perbarui README/AGENT dan **perbarui `docs/feat/20-API-DOCS.md`** (status, acceptance, dan kontrak aktual).

## 10. Risiko

| Risiko | Mitigasi |
|---|---|
| Spec menyimpang dari handler | Cek cakupan route dan review terhadap kode aktual |
| Format response generik kembali muncul | Gunakan komponen dari `response.go` dan TRD §2.4 |
| Auth scheme salah | Uji login cookie, CSRF, API key, dan scope |
| Endpoint internal bocor | Pisahkan `/internal/metrics` dari spec publik |
| WebSocket/media tidak terdokumentasi | Perlakukan sebagai response/flow khusus |
| Contoh membocorkan secret | Gunakan placeholder dan review diff |
| CI tidak tersedia | Sediakan lint lokal; tambahkan CI hanya jika disetujui |

## 11. Definisi Selesai

- [ ] OpenAPI 3.1 tersedia dan lolos validasi.
- [ ] Seluruh route aktual terdokumentasi; tidak ada route fiktif (dicakup test `openapi_coverage_test.go`, hijau di `go test ./...`).
- [ ] Envelope success/error, status, error code, dan pagination sesuai implementasi.
- [ ] Session cookie, CSRF, API key, dan scope terdokumentasi benar.
- [ ] Request body multipart terdokumentasi untuk endpoint kirim/penerusan pesan dan siaran.
- [ ] WebSocket, media, health, dan endpoint internal ditangani sebagai pengecualian yang jelas.
- [ ] Swagger UI same-origin dapat dipakai dan Try It Out mutation berfungsi dengan CSRF.
- [ ] `SWAGGER_ENABLED=false` → `/swagger/` dan spec `404`; production default nonaktif.
- [ ] Tidak ada secret/token nyata di dokumentasi.
- [ ] README/AGENT diperbarui dan `docs/feat/20-API-DOCS.md` diperbarui penuh (bukan hanya dicentang).

## 12. Follow-up

- Contract test yang membandingkan response aktual dengan schema.
- API changelog dan deprecation policy.
- Generate client hanya setelah spec stabil.
- Integrasi OpenAPI lint ke CI jika pipeline sudah ada.
- Saat plan 05 (admin) diimplementasikan, tambahkan path admin ke spec pada perubahan yang sama (bukan rilis terpisah).
