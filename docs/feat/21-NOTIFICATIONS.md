# 21 — In-App Notifications

| Atribut | Nilai |
|---|---|
| Modul | NTF |
| Prioritas | P2 |
| Status | Belum diimplementasikan |
| Dokumen acuan | [PRD](../PRD.md) · [18-in-app-notifications](../plan/18-in-app-notifications.md) |

## Tujuan

Notifikasi in-app + badge unread realtime ke pengguna dashboard (device terhubung/terputus/login, siaran selesai/gagal, webhook dinonaktifkan, milestone biaya), tersimpan dan dapat di-mark-read.

## Yang Sudah Ada di Kode Hari Ini

- Transport realtime tenant sudah ada: route `/api/v1/realtime/ws` (`internal/platform/httpapi/router.go`, `internal/platform/realtime`), client `frontend/src/services/realtime.ts` + `frontend/src/hooks/useTenantRealtime.ts`. Ini baru transport, bukan fitur notification center.
- Sumber event device/siaran/webhook sudah ada (metering + handler).
- Fitur notifikasi in-app belum ada: tidak ada tabel `notifications` (migrasi 0001–0010), tidak ada halaman/preferensi notifikasi. Di header hanya ada ikon bell placeholder statis bertuliskan "Belum ada notifikasi" (`frontend/src/components/layout/Header.tsx`) — tanpa badge, tanpa data, tanpa binding realtime.

## Requirement (ringkas)

- FR-NTF-001 List notifikasi (unread count, mark read, mark all).
- FR-NTF-002 Event awal: device.*, siaran.*, webhook.disabled; `billing.cost_milestone` opsional.
- FR-NTF-003 Deduplikasi `(user_id, type, resource_id, day)`.
- FR-NTF-004 Push via WebSocket realtime yang sudah ada; tidak menambah komponen baru.

Detail ada di plan 18.

## Acceptance Criteria

- [ ] Tidak ada satu pun di atas yang diklaim selesai sampai plan 18 tuntas.

## Catatan Implementasi

- Event kuota `usage.quota_*` tidak dipakai (kuota harian dibatalkan, revisi 2026-11-18).
- Pertimbangkan preferensi notifikasi (aktif/nonaktif per tipe) sebagai bagian akhir plan.
