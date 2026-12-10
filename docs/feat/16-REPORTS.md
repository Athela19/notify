# 16 — Message Reports

| Atribut | Nilai |
|---|---|
| Modul | RPT |
| Prioritas | P1 |
| Status | Belum diimplementasikan — modul laporan pernah dikerjakan dari plan 02 lalu dicabut total atas keputusan pemilik (2026-12-10) |
| Revisi | 2026-12-10 |
| Dokumen acuan | [PRD](../PRD.md) · [02-message-reports](../plan/02-message-reports.md) |

## Tujuan

Memantau seluruh aktivitas pengiriman/penerimaan pesan: laporan sent, incoming, outgoing, delivered, read, failed; detail pesan; ekspor laporan.

## Kondisi Saat Ini

- `messages` + `message_status_events` (sent/delivered/read/failed) — `backend/internal/messaging/store.go` (AppendStatus, progress siaran).
- Halaman Riwayat Pesan (`frontend/src/pages/MessageHistory.tsx`, rute `/messages/history`) untuk daftar pesan per baris, dan Ringkasan/dashboard (`GET /api/v1/dashboard/stats`, `GET /api/v1/dashboard/overview`) untuk agregat — dinilai sudah memenuhi kebutuhan pantauan.
- Tidak ada halaman `/reports`, tidak ada menu Laporan di sidebar, tidak ada endpoint `/api/v1/reports*`, dan tidak ada ekspor CSV/Excel.

## Requirement (target)

- FR-RPT-001 Laporan per kategori: sent/incoming/outgoing/delivered/read/failed.
- FR-RPT-002 Detail per pesan (sudah ada lewat Messages detail) — tautkan.
- FR-RPT-003 Ekspor CSV (rentang tanggal + filter).
- FR-RPT-004 Konsisten dengan zona waktu tenant.

Definisi kategori, filter, dan kontrak endpoint yang sempat dipakai tercatat di plan 02 §4 dan §10.

## Acceptance Criteria

- [ ] Tidak ada satu pun di atas yang diklaim selesai. Modul laporan dicabut total (frontend, backend, OpenAPI, dan test) karena Ringkasan dinilai cukup.

## Catatan Implementasi

- Keputusan 2026-12-10: pemilik menghapus menu Laporan, kemudian seluruh kode `/reports` (halaman frontend lebih dulu, lalu modul backend `internal/reports`) karena Ringkasan sudah memenuhi kebutuhan pantauan.
- Jika kebutuhan ekspor/perincian per pesan muncul lagi, plan 02 dapat dipakai ulang: sumber `messages` + status akhir, ekspor CSV stream (bukan buffer penuh), tanpa tabel ringkasan baru kecuali terbukti perlu.
