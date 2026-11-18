# 21 — In-App Notifications

| Atribut | Nilai |
|---|---|
| Modul | NTF |
| Prioritas | P2 |
| Status | Belum diimplementasikan |
| Dokumen acuan | [PRD](../PRD.md) · [19-in-app-notifications](../plan/19-in-app-notifications.md) |

## Tujuan

Notifikasi in-app + badge unread realtime ke pengguna dashboard (device terhubung/terputus/login, broadcast selesai/gagal, webhook dinonaktifkan, milestone biaya), tersimpan dan dapat di-mark-read.

## Yang Sudah Ada di Kode Hari Ini

- Realtime WebSocket tenant (`/api/v1/realtime/ws`) sudah tersedia.
- Sumber event device/broadcast/webhook sudah ada (metering + handler).
- Tidak ada tabel `notifications`, tidak ada bell/badge di AppShell, tidak ada preferensi notifikasi.

## Requirement (ringkas)

- FR-NTF-001 List notifikasi (unread count, mark read, mark all).
- FR-NTF-002 Event awal: device.*, broadcast.*, webhook.disabled; `billing.cost_milestone` opsional.
- FR-NTF-003 Deduplikasi `(user_id, type, resource_id, day)`.
- FR-NTF-004 Push via WebSocket realtime yang sudah ada; tidak menambah komponen baru.

Detail ada di plan 19.

## Acceptance Criteria

- [ ] Tidak ada satu pun di atas yang diklaim selesai sampai plan 19 tuntas.

## Catatan Implementasi

- Event kuota `usage.quota_*` tidak dipakai (kuota harian dibatalkan, revisi 2026-11-18).
- Pertimbangkan preferensi notifikasi (aktif/nonaktif per tipe) sebagai bagian akhir plan.
