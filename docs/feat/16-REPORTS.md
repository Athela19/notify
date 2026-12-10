# 16 — Message Reports

| Atribut | Nilai |
|---|---|
| Modul | RPT |
| Prioritas | P1 |
| Status | Data ada, modul laporan belum diimplementasikan |
| Dokumen acuan | [PRD](../PRD.md) · [02-message-reports](../plan/02-message-reports.md) |

## Tujuan

Memantau seluruh aktivitas pengiriman/penerimaan pesan: laporan sent, incoming, outgoing, delivered, read, failed; detail pesan; ekspor laporan.

## Yang Sudah Ada di Kode Hari Ini

- `messages` + `message_status_events` (sent/delivered/read/failed) — `backend/internal/messaging/store.go` (AppendStatus, progress siaran).
- Halaman Riwayat Pesan (`frontend/src/pages/MessageHistory.tsx`, rute `/messages/history`) dan `GET /api/v1/dashboard/stats` (periode today/7d/30d, `internal/dashboard/routes.go`) untuk agregat periode.
- Tidak ada halaman reports terpisah, tidak ada ekspor CSV/Excel, tidak ada endpoint `/reports*`.

## Requirement (ringkas)

- FR-RPT-001 Laporan per kategori: sent/incoming/outgoing/delivered/read/failed.
- FR-RPT-002 Detail per pesan (sudah ada lewat Messages detail) — tautkan.
- FR-RPT-003 Ekspor CSV (rentang tanggal + filter).
- FR-RPT-004 Konsisten dengan zona waktu tenant.

Detail ada di plan 02.

## Acceptance Criteria

- [ ] Tidak ada satu pun di atas yang diklaim selesai sampai plan 02 tuntas.

## Catatan Implementasi

- Reuse `usage_counters` + query agregasi di atas `messages`; hindari tabel ringkasan baru kecuali terbukti perlu.
- Ekspor besar: stream, bukan buffer penuh di memori.
