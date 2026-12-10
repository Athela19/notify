# Rencana — Audit Keamanan, Performa, dan Standardisasi Frontend & Backend

**Status:** Belum dikerjakan  
**Revisi:** 2026-11-17  
**Prasyarat:** Tidak ada. Dokumentasi OpenAPI sudah tersedia (plan [07-swagger](./07-swagger.md) sudah diimplementasikan, lihat `docs/feat/20-API-DOCS.md`); audit ini memeriksa spec yang sudah ada terhadap implementasi dan memperbaruinya bila kontrak berubah.

## 1. Tujuan

Audit ini memastikan implementasi yang sudah ada benar-benar mematuhi standar repository, bukan mendefinisikan standar baru yang berbeda dari kode.

Fokus:

- Keamanan autentikasi, otorisasi, isolasi tenant, input, upload, dan integrasi eksternal.
- Konsistensi response, error code, HTTP status, dan logging.
- Performa query, concurrency, dan jalur panas request.
- Konsistensi komponen frontend dan service layer.
- Kesiapan dokumentasi API dan verifikasi kontrak.
- Test dan build yang tersedia benar-benar dijalankan, bukan diasumsikan.

## 2. Hubungan dengan Plan 07

- Plan 06 tidak mendefinisikan ulang format API. Format yang berlaku ada di [TRD §2.4–§2.6](../TRD.md) dan `backend/internal/platform/httpapi/response.go`.
- Plan 07 **sudah** membuat OpenAPI + Swagger UI (diimplementasikan; spec di `backend/docs/openapi/`, test cakupan di `backend/tests/openapi_coverage_test.go`). Plan 06 memeriksa apakah OpenAPI (yang sudah ada) dan implementasi benar-benar cocok.
- Temuan response/error/logging yang bersifat kode diperbaiki di plan 06; dokumentasinya diperbarui pada perubahan yang sama (tidak menunggu plan terpisah).
- Jangan membuat dua standar response yang berbeda antara plan 07 dan plan 06.

## 3. Standar yang Mengikat

### 3.1 Response API

Success:

```json
{ "success": true, "data": {}, "meta": null }
```

Error:

```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Periksa kembali data Anda.",
    "details": [{ "field": "email", "message": "Format email tidak valid." }]
  },
  "request_id": "req_..."
}
```

Aturan:

- Tidak ada field top-level `message`.
- Tidak ada field top-level `meta` pada error.
- `details` selalu array; kosongkan dengan `[]`, bukan `null`.
- `request_id` di body harus sama dengan `X-Request-Id`.
- `201` untuk resource baru, `202` untuk pekerjaan asynchronous, `204` untuk aksi tanpa body.
- `204` tidak boleh mengirim envelope JSON.
- 5xx dan kegagalan operasional memakai pesan generik `Ada gangguan server, silakan hubungi admin.`
- 4xx tetap spesifik, ramah, dan actionable dalam Bahasa Indonesia.
- Detail internal tidak boleh muncul di response.

Acuan implementasi:

- `backend/internal/platform/httpapi/response.go`: `SuccessResponse`, `ErrorResponse`, `WriteData`, `WriteError`.
- `frontend/src/services/http.ts`: parser `error.details` dengan bentuk `{ field, message }`.

Pengecualian yang disengaja:

- `GET /internal/metrics`: text Prometheus, internal, bukan API publik.
- `GET /api/v1/messages/{id}/media`: response biner.
- WebSocket `/api/v1/devices/{id}/ws` dan `/api/v1/realtime/ws`.
- `204 No Content`.
- Redirect OAuth Google.

Pengecualian harus dicatat, bukan diubah menjadi envelope palsu.

### 3.2 Logging

Acuan: [TRD §2.4a](../TRD.md) dan [CLAUDE.md](../CLAUDE.md).

| Kondisi | Level | Field minimum |
|---|---|---|
| Validasi 400/422, 4xx informasional | `info` | `request_id`, `method`, `path`, `status`, `code`, `error`, `details` bila perlu |
| 401/403/429 | `warn` | `request_id`, `method`, `path`, `ip`, `status`, `code`, `error` |
| 5xx dan kegagalan operasional | `error` | `request_id`, `method`, `path`, `ip`, `status`, `code`, `error` lengkap |

Aturan:

- Log tidak boleh memuat password, token, OTP, secret, API key, session WhatsApp, QR payload, atau isi pesan.
- Jangan mencatat body request mentah untuk endpoint sensitif.
- Access log middleware boleh tetap `info` untuk setiap request, tetapi kegagalan tetap harus memiliki log level yang benar.
- Panic wajib dicatat `error` dengan `request_id`, method, path, dan nilai panic yang aman.
- Error 5xx yang dikirim ke client harus generik; penyebab teknis lengkap hanya di log.

### 3.3 Autentikasi dan Otorisasi

- Dashboard memakai cookie `notify_at` (Path `/`), `notify_rt` (Path `/api/v1/auth`), dan `notify_csrf`.
- Cookie access/refresh bersifat `HttpOnly`; CSRF memakai double-submit `notify_csrf` + header `X-CSRF-Token`.
- Request non-GET berbasis cookie wajib memvalidasi `Origin`; implementasi guard saat ini juga mewajibkan `Origin` untuk semua non-GET tanpa Bearer API key, termasuk endpoint auth publik.
- API key memakai `Authorization: Bearer sk_live_<prefix>_<secret>`, bukan JWT.
- Scope API key aktual: `messages:read` dan `messages:send`.
- Route yang memakai `SessionOrKey` harus memeriksa scope yang sesuai.
- API key tidak memerlukan CSRF.
- `POST /api/v1/auth/logout` memerlukan CSRF, tetapi tidak memerlukan sesi aktif.
- `tenant_id` selalu berasal dari konteks autentikasi, bukan input klien.
- Resource tenant lain harus menghasilkan `404 NOT_FOUND`, bukan membocorkan keberadaan resource.

### 3.4 Frontend

- Shared primitive wajib dari `frontend/src/components/ui`.
- Search/filter halaman berada di `PageHeader` atau `ListToolbar variant="header"`, bukan di body `DataList`/`DataTable`.
- Dialog dengan list menaruh search/filter di slot header dialog.
- Gunakan `ResponsiveDataList` untuk tabel desktop + card mobile.
- Jangan menyimpan token di `localStorage`/`sessionStorage`; autentikasi memakai cookie.
- Jangan memakai `dangerouslySetInnerHTML` untuk data API.
- Semua service API harus melalui `frontend/src/services/*` dan `apiRequest`/`apiRequestWithMeta`.
- Error user-facing harus memakai `errorMessage` dan `fieldErrors`; jangan menampilkan payload mentah.

Acuan lengkap: [DESIGN §6.0](../DESIGN.md).

### 3.5 Dokumentasi API

- Spec OpenAPI yang sudah diimplementasikan (hasil plan 07) di `backend/docs/openapi/openapi.yaml` menjadi acuan kontrak; Swagger UI tersedia di `/swagger/` bila `SWAGGER_ENABLED`.
- `/internal/metrics` tidak boleh masuk daftar endpoint publik.
- Route admin yang belum diimplementasikan tidak boleh didokumentasikan.
- WebSocket, media, 204, dan redirect OAuth diperlakukan sebagai pengecualian yang eksplisit.

## 4. Ruang Lingkup

| Area | Termasuk | Tidak Termasuk |
|---|---|---|
| Backend security | Auth, authorization, tenant isolation, input, upload, webhook, SSRF | Sertifikasi keamanan formal |
| Backend quality | Response, error mapping, logging, architecture, tests | Rewrite total |
| Backend performance | Query, index, pagination, pooling, timeout, concurrency | Auto-scaling dan tuning infrastruktur |
| Frontend security | Cookie flow, CSRF, XSS, dependency, env exposure | External penetration test |
| Frontend quality | Shared components, service layer, error handling, TypeScript | Redesign UI |
| Documentation | OpenAPI, route coverage, contract consistency | SDK generation |
| CI | Evaluasi dan usulan pipeline | Perubahan pipeline tanpa persetujuan |

### 4.1 Non-goals

- Tidak mengganti format response yang sudah berlaku.
- Tidak melakukan refactor besar hanya demi preferensi arsitektur.
- Tidak mengubah skema database tanpa persetujuan.
- Tidak menambah dependency baru tanpa alasan dan persetujuan.
- Tidak mengklaim integration test lulus bila `TEST_DATABASE_URL` tidak tersedia.

## 5. Area Audit dan Checklist

### 5.1 Kontrak Response dan Error

Periksa seluruh handler di `backend/internal/*/handler.go`.

- [ ] Semua success memakai `WriteData`/`SuccessResponse`; tidak ada JSON sukses buatan sendiri.
- [ ] Semua error memakai `WriteError`/`ErrorResponse`; tidak ada error envelope manual.
- [ ] Tidak ada field top-level `message` pada success atau error.
- [ ] `meta` selalu ada pada success, termasuk `null`.
- [ ] `details` selalu array dan berisi `{field, message}` untuk validasi.
- [ ] `request_id` ada di body error dan `X-Request-Id` response.
- [ ] Route ber-guard mengirim `Cache-Control: no-store`.
- [ ] Status code sesuai semantik: `201`, `202`, `204`, `400`, `401`, `403`, `404`, `409`, `422`, `429`, `500`, `503`.
- [ ] `204` benar-benar tanpa body.
- [ ] 5xx memakai pesan generik; tidak ada stack trace/DSN/nama tabel/SMTP detail.
- [ ] Error code yang dipakai terdaftar di TRD §2.6, atau selisihnya dicatat dan disinkronkan.
- [ ] `Retry-After` pada `429` sesuai implementasi rate limit.
- [ ] Pagination `CursorMeta` dan `PageMeta` sesuai model aktual.
- [ ] Response media dan WebSocket tidak dipaksa menjadi envelope JSON.
- [ ] Frontend `http.ts` tetap dapat membaca semua bentuk sukses/error yang dikirim backend.

Titik yang perlu perhatian khusus:

- Error code seperti `NOT_READY`, `SERVICE_UNAVAILABLE`, `MEDIA_STORAGE_UNAVAILABLE`, `MEDIA_TOO_LARGE`, `DEVICE_ALREADY_CONNECTED`, dan `INVALID_STATE` perlu dicek terhadap katalog TRD.
- `/internal/metrics` memakai `text/plain` dan `http.Error`; ini pengecualian internal, bukan pelanggaran envelope API publik.

### 5.2 Logging

- [ ] Setiap `fail`/`failGuard` mencatat `request_id`, method, path, IP, status, code, dan error.
- [ ] 401/403/429 memakai level `warn`.
- [ ] 5xx memakai level `error`.
- [ ] 4xx validasi memakai level `info`.
- [ ] Panic tertangkap dan dicatat dengan aman.
- [ ] Middleware access log tidak menghapus kebutuhan failure log yang terpisah.
- [ ] Tidak ada password, token, OTP, secret, API key, QR, session WhatsApp, atau isi pesan di log.
- [ ] Error cause lengkap ada di server log, tetapi tidak di response client.
- [ ] Log tidak menduplikasi payload sensitif atau body request mentah.
- [ ] Log retention dan akses log sesuai kebijakan operasional.

**Kandidat temuan awal:** mapping level di sebagian besar `logFailure` (auth guard, messaging, device, webhook, tenant, dashboard, apikey, siaran) baru menaikkan level untuk `401/403`; `429` masih tertinggal di `info`. Auth handler sudah menangani `429`. Verifikasi dan perbaiki agar sesuai tabel TRD.

### 5.3 Autentikasi, Otorisasi, dan Tenant Isolation

- [ ] Register/login/refresh/logout memakai cookie dan TTL yang benar.
- [ ] Refresh rotation dan pencabutan sesi berfungsi.
- [ ] CSRF diuji pada semua mutation berbasis cookie.
- [ ] `Origin` ditolak bila tidak diizinkan.
- [ ] API key di-hash, tidak dapat ditampilkan ulang, dan pencabutan berlaku.
- [ ] Scope `messages:read`/`messages:send` diuji untuk API key.
- [ ] API key tidak dapat mengakses endpoint session-only.
- [ ] Setiap query resource memakai `tenant_id` dari konteks.
- [ ] IDOR diuji dengan resource milik tenant lain.
- [ ] `404` dipakai untuk resource tenant lain agar tidak membocorkan keberadaan data.
- [ ] Endpoint WebSocket memvalidasi sesi, origin, dan kepemilikan device.
- [ ] Webhook signature, timestamp tolerance, deduplikasi, dan rotasi secret diuji.
- [ ] Rate limit auth dan endpoint sensitif diuji, termasuk `Retry-After`.
- [ ] CORS tidak membuka origin wildcard bersama credentials.
- [ ] `TRUSTED_PROXIES` tidak salah menganggap header `X-Forwarded-For` dari client tak tepercaya.

### 5.4 Input, Upload, dan Integrasi Eksternal

- [ ] Semua body/query/path divalidasi sebelum business logic.
- [ ] Semua query database memakai parameter, bukan string interpolation.
- [ ] Tidak ada mass assignment; field yang boleh diubah dibatasi eksplisit.
- [ ] Upload dibatasi ukuran, MIME type, ekstensi, dan path traversal.
- [ ] Nama file/path tidak dapat keluar dari media root.
- [ ] HTTP client webhook memakai timeout, batas ukuran response, dan proteksi SSRF.
- [ ] Redirect webhook dibatasi/dinonaktifkan dan divalidasi tiap hop.
- [ ] Secret webhook dan API key tidak muncul di log atau error.
- [ ] Payload webhook tidak memuat data sensitif di luar kontrak.

### 5.5 Performa Backend

- [ ] Query list memakai pagination dan index yang sesuai.
- [ ] Tidak ada N+1 pada messages, conversations, broadcasts, devices, dashboard, audit, atau webhook deliveries.
- [ ] Query jalur panas diukur dengan `EXPLAIN` bila memungkinkan.
- [ ] Connection pool, context timeout, dan cancellation konsisten.
- [ ] Transaksi tidak menahan lock terlalu lama.
- [ ] Pekerjaan berat (webhook, media, siaran, retensi) tidak blocking request.
- [ ] Retry memakai batas dan backoff; tidak ada retry tanpa akhir.
- [ ] Metrik HTTP/queue/device tersedia dan label route tidak memiliki cardinality liar.
- [ ] Endpoint readiness melakukan ping database dengan timeout wajar.

### 5.6 Frontend Security, Performance, dan Komponen

Security:

- [ ] Tidak ada token di `localStorage`/`sessionStorage`.
- [ ] Tidak ada `dangerouslySetInnerHTML` untuk data API.
- [ ] Tidak ada log console yang memuat token, OTP, atau payload sensitif.
- [ ] `VITE_*` tidak memuat secret server.
- [ ] Redirect eksternal divalidasi.
- [ ] Error API ditampilkan lewat `errorMessage`/`fieldErrors`, bukan payload mentah.
- [ ] Request mutation mengirim `X-CSRF-Token` dan memakai `credentials: include`.

Performance:

- [ ] Build production berhasil dan ukuran bundle dievaluasi.
- [ ] Tidak ada duplicate request yang jelas.
- [ ] Search memakai debounce bila perlu.
- [ ] List besar memakai pagination atau infinite scroll yang sudah ada.
- [ ] Loading/empty/error state konsisten.
- [ ] Lazy loading/code splitting dievaluasi tanpa mengganggu alur.

Komponen:

- [ ] Page, dialog, dan feature component memakai `frontend/src/components/ui`.
- [ ] Tidak ada button/input/select/textarea/table/dialog/pagination manual di luar `components/ui`.
- [ ] Search/filter berada di `PageHeader` atau `ListToolbar variant="header"`.
- [ ] Search/filter tidak berada di body `DataList`/`DataTable`.
- [ ] Dialog dengan list memakai slot `header` untuk search/filter.
- [ ] `ResponsiveDataList` dipakai untuk list desktop + mobile.
- [ ] Tidak ada duplikasi styling yang seharusnya menjadi primitive.
- [ ] Props dan state component jelas; tidak ada abstraksi berlebihan.

**Kandidat temuan awal:**

- `frontend/src/pages/Settings.tsx:93` memakai `<button>` langsung untuk tab; pertimbangkan primitive yang sesuai atau perluas `components/ui` bila pola ini dibutuhkan. (**Sudah ditangani plan 01:** tab Settings memakai `Button` shared dengan dukungan keyboard; verifikasi ulang nomor baris saat audit berjalan.)
- `frontend/src/components/webhooks/WebhookFormDialog.tsx:125` memakai `<input type="checkbox">` langsung; perlu primitive form yang konsisten. (**Sudah ditangani plan 01:** primitif `Checkbox` kini ada di `frontend/src/components/ui/Checkbox.tsx` dan dipakai dialog tersebut.)
- Keduanya harus diverifikasi terhadap [DESIGN §6.0](../DESIGN.md) sebelum diperbaiki.

### 5.7 Dokumentasi dan Kontrak

- [ ] OpenAPI tersedia dan lolos lint.
- [ ] Seluruh route aktual tercakup; tidak ada route fiktif.
- [ ] Schema success/error sesuai `response.go`.
- [ ] Security scheme sesuai cookie/CSRF/API key.
- [ ] WebSocket, media, 204, health, dan metrics ditangani sebagai pengecualian.
- [ ] `/internal/metrics` tidak menjadi API publik.
- [ ] Contoh tidak memuat secret/token nyata.
- [ ] Perubahan route dan spec terjadi dalam perubahan yang sama.

### 5.8 Test dan Build

- [ ] `go vet ./...` dijalankan.
- [ ] `go test ./...` dijalankan.
- [ ] Test integration dijalankan bila `TEST_DATABASE_URL` tersedia; jika tidak, statusnya dicatat sebagai belum dijalankan.
- [ ] `npm run build` dijalankan; script ini sudah mencakup `tsc --noEmit`.
- [ ] Tidak ada lint frontend terpisah saat ini; jangan mengklaim lint lulus tanpa script/config yang ada.
- [ ] Smoke test Docker/health dilakukan bila perubahan menyentuh runtime.
- [ ] Regression test untuk auth, tenant isolation, response, dan logging.

## 6. Format Temuan

Setiap temuan harus dapat direproduksi dan diverifikasi.

| Field | Keterangan |
|---|---|
| ID | Contoh: `AUD-001` |
| Area | Backend / Frontend / Docs / Ops |
| Kategori | Security / Performance / Quality / Contract |
| Severity | Critical / High / Medium / Low |
| File | Path dan baris |
| Standard | Pasal TRD/CLAUDE/DESIGN yang dilanggar |
| Evidence | Perilaku aktual, log, request/response, atau perintah |
| Expected | Perilaku yang seharusnya |
| Impact | Dampak teknis/user |
| Recommendation | Perbaikan minimal |
| Status | Open / In Progress / Fixed / Verified |

Severity:

- **Critical:** pengambilalihan akun, bypass otorisasi, kebocoran lintas tenant, secret publik.
- **High:** bypass CSRF/scope, kebocoran data, 5xx tanpa log, response error membocorkan internal.
- **Medium:** inkonsistensi response/error, logging level salah, komponen shared dilanggar.
- **Low:** maintainability, duplikasi kecil, dokumentasi tidak lengkap.

## 7. Aturan Remediation

- Perbaiki akar masalah, bukan hanya gejala.
- Perubahan sekecil mungkin dan mengikuti pola repository.
- Jangan mengubah kontrak response tanpa memperbarui frontend dan dokumentasi.
- Jangan mengubah skema DB tanpa persetujuan.
- Tambahkan test yang relevan; jika test integration tidak bisa dijalankan, catat alasannya.
- Jangan menonaktifkan test, vet, atau build agar terlihat lulus.
- Setelah perbaikan, verifikasi ulang dengan request/log yang sama.
- Catat hasil di `docs/feat/<fitur>.md`.

## 8. Urutan Pengerjaan

1. **Baseline** — Inventarisasi route, handler, service, repository, komponen frontend, dan status test/build.
2. **Contract audit** — Response, error code, status, `request_id`, pagination, media/WebSocket.
3. **Logging audit** — Level, field, secret, panic, dan duplikasi.
4. **Security audit** — Auth, CSRF, API key, scope, tenant isolation, upload, webhook, CORS.
5. **Performance audit** — Query, N+1, index, timeout, concurrency, metrik.
6. **Frontend audit** — Shared components, service layer, error handling, bundle, dependency.
7. **Documentation audit** — OpenAPI/route coverage dan sinkronisasi TRD.
8. **Remediation Critical/High** — Perbaiki dan uji.
9. **Remediation Medium/Low** — Perbaiki atau catat technical debt.
10. **Final verification** — Build, test, smoke test, dan review temuan.

## 9. Perintah Verifikasi yang Tersedia

Backend:

```bash
cd backend
go vet ./...
go test ./... -count=1
```

Integration test hanya jika environment tersedia:

```bash
# TEST_DATABASE_URL harus diisi
go test ./tests -count=1
```

Frontend:

```bash
cd frontend
npm run build
```

OpenAPI (spec plan 07 sudah tersedia di `backend/docs/openapi/openapi.yaml`):

```bash
npx --yes @redocly/cli lint backend/docs/openapi/openapi.yaml
```

Catatan:

- Saat ini tidak ada `.github/workflows`; CI belum tersedia dan tidak boleh diklaim.
- Saat ini tidak ada script lint frontend terpisah; `npm run build` menjalankan TypeScript check.
- Uji manual tetap diperlukan untuk alur cookie, CSRF, API key, tenant isolation, upload, WebSocket, dan webhook.

## 10. Risiko

| Risiko | Mitigasi |
|---|---|
| Breaking response | Perbaiki handler yang menyimpang, bukan mengubah envelope standar |
| Over-refactoring | Batasi perubahan pada temuan dengan bukti |
| False positive scanner | Verifikasi manual terhadap kode dan runtime |
| Integration test tidak tersedia | Jalankan unit test dan catat batasannya |
| Logging memperbanyak noise | Pertahankan satu failure log terstruktur; access log tetap terpisah |
| Komponen shared terlalu generik | Tambah primitive hanya jika pola berulang |
| Dokumentasi drift | Cek cakupan route dan kontrak saat perubahan API |
| Regression | Uji auth, response, tenant isolation, dan frontend build |

## 11. Definisi Selesai

- [ ] Seluruh area audit memiliki status dan bukti.
- [ ] Temuan Critical/High ditutup atau memiliki mitigasi yang disetujui.
- [ ] Temuan Medium/Low ditutup atau dicatat sebagai technical debt.
- [ ] Response success/error konsisten dengan `response.go` dan TRD.
- [ ] Tidak ada field `message` top-level atau `meta` pada error.
- [ ] 5xx memakai pesan generik dan log `error` yang lengkap.
- [ ] 401/403/429 memakai log `warn`; validasi 4xx memakai `info`.
- [ ] Semua route mutation berbasis cookie memiliki CSRF dan validasi origin.
- [ ] API key dan scope diuji.
- [ ] Tenant isolation diuji, termasuk skenario lintas tenant.
- [ ] Frontend memakai shared components dan tidak menyimpan token di storage.
- [ ] `go vet`, `go test`, dan `npm run build` lulus.
- [ ] Integration test dijalankan atau keterbatasannya dicatat.
- [ ] Dokumentasi OpenAPI/route diperbarui bila kontrak berubah.
- [ ] Setiap `docs/feat/*.md` yang menyimpang dari kode ditemukan selama audit diperbarui (minimal: `05-API-KEY.md`, `06-WEBHOOK.md`, `08-RATE-LIMIT.md`, `10-AUDIT-LOG.md`).

## 12. Follow-up

- Tambahkan CI minimal (`go vet`, `go test`, `npm run build`, OpenAPI lint) setelah disetujui.
- Tambahkan lint frontend bila konfigurasi disepakati.
- Dependency vulnerability scanning.
- Contract/regression test untuk response dan auth.
- Load test berkala.
- Review logging dan error code setiap kali endpoint baru ditambahkan.
