# 20 — API Documentation (OpenAPI + Swagger UI)

| Atribut | Nilai |
|---|---|
| Modul | APIDOC |
| Prioritas | P0 (direncanakan) |
| Status | Belum diimplementasikan |
| Dokumen acuan | [05-API-KEY](./05-API-KEY.md) · [TRD §2](../TRD.md) · [14-swagger](../plan/14-swagger.md) |

## Tujuan

Dokumentasi API interaktif berbasis OpenAPI 3.1 yang akurat terhadap implementasi: spec yang di-embed satu sumber + Swagger UI same-origin, Try It Out dengan CSRF, dapat divalidasi lint dan dicakup test terhadap route aktual.

## Yang Sudah Ada di Kode Hari Ini

- Tidak ada `openapi.yaml`, tidak ada package `httpdocs`, tidak ada `/swagger/`.
- `SWAGGER_ENABLED` belum ada di config maupun `.env.example`.
- Envelope response (`internal/platform/httpapi/response.go`), error catalog (TRD §2.6), cookie names (`notify_at`/`notify_rt`/`notify_csrf`), dan route aktual sudah ada — menjadi baseline spec.

## Requirement (ringkas)

- FR-APIDOC-001 Spec OpenAPI 3.1 mencakup seluruh route aktual; tidak ada route fiktif.
- FR-APIDOC-002 Swagger UI same-origin (`/swagger/`), `SWAGGER_ENABLED` default `false`; saat nonaktif → `404`.
- FR-APIDOC-003 Try It Out mutation berfungsi (interceptor `notify_csrf` → `X-CSRF-Token`).
- FR-APIDOC-004 Test cakupan route (`backend/tests/openapi_coverage_test.go`).

Detail ada di plan 14 (Tahap A spec+test, Tahap B UI+verifikasi).

## Acceptance Criteria

- [ ] Tidak ada satu pun di atas yang diklaim selesai sampai plan 14 tuntas.

## Catatan Implementasi

- Dokumentasi admin (`/admin/*`) ditambahkan saat plan 17 mendarat, pada perubahan yang sama.
- `/internal/metrics` tidak pernah didokumentasikan sebagai API publik.
