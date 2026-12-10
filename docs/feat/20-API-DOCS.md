# 20 — API Documentation (OpenAPI + Swagger UI)

| Atribut | Nilai |
|---|---|
| Modul | APIDOC |
| Prioritas | P0 |
| Status | Diimplementasikan |
| Dokumen acuan | [05-API-KEY](./05-API-KEY.md) · [TRD §2](../TRD.md) · [07-swagger](../plan/07-swagger.md) |

## Tujuan

Dokumentasi API interaktif berbasis OpenAPI 3.1 yang akurat terhadap implementasi: spec yang di-embed satu sumber + Swagger UI same-origin, Try It Out dengan CSRF, dapat divalidasi lint dan dicakup test terhadap route aktual.

## Yang Sudah Ada di Kode

- Spec OpenAPI 3.1 di [`backend/docs/openapi/openapi.yaml`](../../backend/docs/openapi/openapi.yaml), dipecah ke `components/` dan `paths/` per domain (auth, tenant, devices, messaging, broadcasts, dashboard, health, api-keys, webhooks, audit).
- Package [`backend/docs/openapi`](../../backend/docs/openapi/embed.go) meng-embed spec, sehingga Swagger UI dan sumber dokumentasi memakai satu file yang sama.
- Handler [`backend/internal/platform/httpdocs`](../../backend/internal/platform/httpdocs/handler.go) menyajikan UI di `/swagger/` dan spec di `/swagger/openapi/…`.
- Swagger UI `5.35.1` di-vendor di `httpdocs/assets` (bundle, standalone preset, CSS, lisensi/NOTICE). Tidak ada aset yang disalin ke frontend.
- `SWAGGER_ENABLED` sudah ada di config dan `.env.example`; default `false`.
- Handler hanya dipasang saat flag `true`. Saat nonaktif, `/swagger/` jatuh ke catch-all dan dibalas envelope JSON `404 NOT_FOUND`.
- Spec memuat **65 operasi publik**. `/internal/metrics` sengaja tidak didokumentasikan sebagai API publik.
- Coverage test [`backend/tests/openapi_coverage_test.go`](../../backend/tests/openapi_coverage_test.go) membandingkan route literal di `internal/**/routes.go` + `internal/platform/httpapi/router.go` dengan spec, dan gagal bila ada route yang hilang atau route fiktif.
- Nginx frontend mem-proxy `/swagger/` ke API dan mengarahkan `/swagger` ke `/swagger/`.
- Sidebar frontend **tidak** punya link Dokumentasi API (`frontend/src/components/layout/Sidebar.tsx` hanya berisi Ringkasan, Perangkat, Percakapan, Riwayat Pesan, Siaran, Kunci API, Webhook, Pengaturan); Swagger hanya dapat diakses via `/swagger/` di backend.

## Requirement

- FR-APIDOC-001 Spec OpenAPI 3.1 mencakup seluruh route aktual; tidak ada route fiktif.
- FR-APIDOC-002 Swagger UI same-origin (`/swagger/`), `SWAGGER_ENABLED` default `false`; saat nonaktif → `404`.
- FR-APIDOC-003 Try It Out mutation berfungsi (interceptor `notify_csrf` → `X-CSRF-Token`).
- FR-APIDOC-004 Test cakupan route (`backend/tests/openapi_coverage_test.go`) ikut `go test ./...`.

Detail ada di plan 07.

## Acceptance Criteria

- [x] Spec OpenAPI 3.1 valid dan dapat di-lint tanpa error.
- [x] Seluruh route aktual terdokumentasi, termasuk route yang mudah terlewat seperti `DELETE /api/v1/messages/{id}`, `/api/v1/auth/sessions`, `POST /api/v1/conversations/{id}/messages`, dan `POST /api/v1/webhooks/deliveries/{id}/redeliver`.
- [x] Envelope sukses/error, `PageMeta`, `CursorMeta`, dan `AuditCursorMeta` dibedakan sesuai handler aktual.
- [x] Media, WebSocket, health, OAuth redirect, dan `204` didokumentasikan sebagai pengecualian yang memang bukan envelope JSON biasa.
- [x] Route coverage test lulus dan menolak route fiktif maupun `/internal/metrics`.
- [x] Swagger UI same-origin tersedia di `/swagger/` dan spec dilayani dari hasil embed.
- [x] `SWAGGER_ENABLED=false` (default) tidak memasang handler dan menghasilkan `404`.
- [x] Interceptor menambahkan `X-CSRF-Token` dari cookie `notify_csrf` untuk POST/PUT/PATCH/DELETE, dengan credential same-origin.
- [x] Unit test handler, router, config, dan coverage test lulus.

## Cara Mengakses

1. Set `SWAGGER_ENABLED=true` pada environment API.
2. Jalankan API, lalu buka:
   - `http://localhost:8080/swagger/` bila API diakses langsung.
   - `http://localhost:3000/swagger/` bila melalui web Compose/Nginx.
3. Login ke dashboard pada origin yang sama agar cookie sesi tersedia, lalu gunakan **Authorize**/Try It Out. Mutation otomatis membaca `notify_csrf`.
4. Spesifikasi mentah tersedia di `/swagger/openapi/openapi.yaml` (cache `no-store`).

## Verifikasi

```bash
npx --yes @redocly/cli lint backend/docs/openapi/openapi.yaml
cd backend
go test ./internal/platform/httpdocs ./internal/platform/httpapi ./internal/platform/config ./docs/openapi -count=1
go test ./tests -run TestOpenAPICoversActualRoutes -count=1
cd ../frontend
npm run build
```

Lint menghasilkan peringatan non-blocking untuk license tanpa URL, server `localhost` (server development), serta operasi redirect/WebSocket/health yang tidak punya response 2XX/4XX biasa. Validasi tetap lolos.

## Catatan Implementasi

- Dokumentasi admin (`/admin/*`) ditambahkan saat plan 05 mendarat, pada perubahan yang sama. Saat ini belum ada route admin di `router.go`.
- `/internal/metrics` tidak pernah didokumentasikan sebagai API publik.
- Webhook memakai API utama `/api/v1/webhooks`; `cmd/dispatcher` adalah worker pengiriman keluar, bukan HTTP API mandiri.
- `GET /api/v1/usage` masih memakai kontrak `outbound_limit`/`outbound_remaining` sampai plan 03/04 diterapkan.
- Integration test `backend/tests/*_integration_test.go` membutuhkan database valid. Kegagalan kredensial database bukan kegagalan fitur dokumentasi ini.
