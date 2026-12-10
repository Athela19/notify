# Rencana — Message Reports & Export

**Status:** Dicabut — sempat selesai dikerjakan, lalu dihapus atas keputusan pemilik (2026-12-10) karena Ringkasan dinilai cukup
**Revisi:** 2026-12-10
**Prasyarat:** Tidak ada. Data dasar sudah ada (`messages`, `message_status_events`, `usage_counters`).

Dokumen acuan: `docs/feat/16-REPORTS.md`, `docs/feat/04-MESSAGING.md`, `docs/feat/02-DASHBOARD.md`, `docs/TRD.md`.

## 1. Tujuan

Halaman laporan terpadu: sent / incoming / outgoing / delivered / read / failed + detail pesan, dengan filter tanggal (timezone tenant) dan ekspor CSV.

## 2. Kondisi Saat Ini

| Area | Fakta |
|---|---|
| Status events | `message_status_events` (sent/delivered/read/failed) tercatat; siaran progress dihitung dari ini. |
| Dashboard | `GET /dashboard/stats` — agregat periode; bukan laporan per pesan. |
| Riwayat pesan | Filter + detail ada di Messages; tidak ada ekspor. |
| Ekspor | Tidak ada endpoint ekspor laporan. |

## 3. Ruang Lingkup

| Masuk | Di luar |
|---|---|
| 6 laporan inti (sent, incoming, outgoing, delivered, read, failed) | Laporan per CS (butuh plan 16) |
| Filter: rentang tanggal (default 30 hari), device, arah, status, nomor (q) | Realtime push notifikasi laporan |
| Kolom: waktu, nomor, arah, status akhir, failure_code, device | Pivot/pivot-like chart (gunakan tabel) |
| Detail: klik baris → detail dialog yang sudah ada (reuse) | Scheduled report via email (fase 2) |
| Ekspor CSV (stream, batas 100.000 baris per ekspor) | Excel/PDF — CSV dulu |
| Totals ringkas di header tabel + grafik bar sederhana (reuse dashboard) | |

## 4. Keputusan yang Perlu Dikonfirmasi

| # | Keputusan | Usulan |
|---|---|---|
| 1 | Definisi "delivered" | Status `delivered` (atau lebih jauh: `read`) dari status events terakhir. "Read" terpisah. |
| 2 | Timezone | Rentang tanggal diinterpretasi sebagai hari tenant (`tenants.timezone`), konsisten dengan dashboard. |
| 3 | Sumber | Tabel `messages` + subquery status terakhir per pesan; hindari tabel agregat baru. |
| 4 | Rate limit | Ekspor dibatasi 5/jam per tenant (masuk `internal/limits` saat plan 03 ada, atau in-memory dulu). |
| 5 | Data sensitif | Konten pesan tidak diekspor (hanya metadata); detail konten hanya via Messages. |

## 5. Backend

- `internal/reports`: query builder per laporan (select + filter + order + limit/offset page 10).
- Endpoint:
  - `GET /api/v1/reports/messages?type=sent|incoming|outgoing|delivered|read|failed&from=&to=&device_id=&q=&page=&per_page=` → `PageMeta`.
  - `GET /api/v1/reports/messages/export?...` → `text/csv` (stream).
  - `GET /api/v1/reports/summary?from=&to=...` → totals (untuk header + chart bar).
- CSV: kolom `id,created_at,direction,status,final_failure_code,contact_phone,device_name,media`.

## 6. Frontend

- Halaman `/reports`: tab berisi tipe laporan; tabel shared; filter tanggal (date range picker) di `PageHeader`; tombol "Export CSV"; klik baris → `MessageDetailDialog` yang sudah ada.
- Bar chart bar sederhana (reuse pola dashboard, tanpa library chart).

## 7. Verifikasi

- Unit test query builder (filter kombinasi), timezone boundaries.
- Integration test: seed 20 pesan campuran status → setiap laporan mengembalikan subset benar; ekspor CSV konsisten dengan tabel; isolation tenant.
- `go test ./...`, `npm run build`.

## 8. Acceptance Criteria

- [ ] 6 laporan berfungsi dengan filter + pagination 10.
- [ ] Ekspor CSV stream, sesuai filter, maks. 100.000 baris.
- [ ] Timezone tenant dihormati.
- [ ] Halaman konsisten dengan desain shared components.
- [ ] Dokumentasi `docs/feat/16-REPORTS.md` diperbarui penuh.

Semua kriteria di atas sempat terpenuhi saat implementasi selesai, lalu tidak lagi berlaku setelah fitur dicabut (lihat §10).

## 9. Risiko

- Query mahal pada data besar — index `(tenant_id, created_at)` sudah ada; pantau EXPLAIN untuk status filter.
- Definisi delivered/read bergantung receipt device — dokumentasikan batasan ini di UI ("delivered/read hanya untuk WhatsApp modern").

## 10. Hasil Implementasi dan Pencabutan (2026-12-10)

- Sempat diimplementasikan penuh: backend `internal/reports` (model/query/repo/service/handler/routes + limiter) dengan wiring di `internal/platform/httpapi` + `cmd/api`, OpenAPI, halaman frontend `/reports`, serta unit dan integration test. Keputusan §4 diterima dengan penajaman: status akhir dibaca dari `messages.status`; delivered bersifat kumulatif (`delivered`/`read`); rentang tanggal maks. 366 hari; rate limit ekspor 5/jam/tenant in-memory per proses.
- Atas keputusan pemilik, fitur ini kemudian dicabut total karena Ringkasan dinilai sudah memenuhi kebutuhan pantauan: menu sidebar **Laporan**, rute dan halaman `/reports` beserta service/hook/types frontend, modul backend `internal/reports`, wiring route, dokumentasi OpenAPI reports, dan integration test reports dihapus. Tidak ada lagi endpoint `/api/v1/reports*` maupun halaman `/reports` di codebase.
- Detail lihat `docs/feat/16-REPORTS.md`. Plan ini dipertahankan sebagai referensi definisi bila kebutuhan laporan/ekspor muncul lagi.
