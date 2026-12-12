# 27 — Frontend Display-Only (logika di backend)

## Keputusan

Semua logika bisnis wajib tinggal di backend; frontend hanya tampilan.
Aturan mengikat ditulis di `docs/CLAUDE.md` aturan 10 dan `docs/AGENT.md` §7.
Implementasi mengikuti planning `perbaikan-fe-display-only.md` (WP1–WP5).

## Perubahan backend

- `allowed_actions` (komputasi, tanpa migrasi):
  - Device: `internal/device/actions.go` (`AllowedActionsFor`), diisi di `scanDevice`.
    Status `disconnected` mengembalikan `connect` **dan** `reconnect`.
  - Message: `internal/messaging/actions.go` — `resend` hanya outbound `failed`, `hide` selalu.
  - Broadcast: `internal/broadcast/actions.go` — `edit_schedule` hanya `scheduled`, `cancel` untuk `scheduled`/`queued`/`running`.
- `GET /api/v1/meta` (package `internal/meta`, sesi wajib): daftar
  `webhook_events` (`webhook.SupportedEvents()`), `device_statuses`,
  `broadcast_statuses`, `message_statuses`, `api_key_statuses`.
- Admin tenant detail: field baru `outbound_cost_this_month_idr`
  (= pesan sukses bulan ini × harga efektif tenant, dari `limits` service).
- Pencarian conversations (cursor): klausa digit-normalisasi seperti versi page,
  sehingga pencarian nomor format lokal menemukan kontak tanpa bantuan FE.
- OpenAPI: `allowed_actions` pada schema Device/Message/Broadcast, field biaya
  admin, path `/api/v1/meta` + schema `Meta`/`MetaSuccess`.

## Perubahan frontend

- Menu aksi digerakkan `allowed_actions`: `DeviceActionsMenu` (tombol
  "Reconnect" untuk `disconnected` memakai endpoint `reconnect` yang sebelumnya
  tidak pernah dipakai FE), `MessageActionsMenu`, `BroadcastActionsMenu`.
  Fallback berbasis status hanya bila field belum ada (transisi).
- `SelectRecipientDialog`: tidak ada lagi hardcode `62`; kanonikalisasi memakai
  `default_country_code` tenant (`useTenantCountryCode`), query lookup kedua
  dihapus karena pencarian backend sudah menormalisasi digit.
- `TenantDetailDialog`: memakai `outbound_cost_this_month_idr` dari backend,
  tidak mengalikan harga sendiri.
- Event webhook & opsi filter status diambil dari `/meta` (`useMetaList`,
  `useWebhookEventOptions`) dengan fallback statis saat loading. Label/tone
  tetap di FE.
- Realtime invalidate-only: `patchMessageCaches`/`patchBroadcastCaches`/
  `patchDeviceInLists` dihapus; `RealtimeProvider` menginvalidasi query sesuai
  jenis event. Pengecualian yang dipertahankan: penjadwalan mark-read untuk
  percakapan aktif dan dedupe request connect.

## Komentar dihapus

Seluruh komentar kode dihapus dari kode milik proyek (backend non-vendor,
frontend, skrip, YAML/Compose/OpenAPI, `.env.example`, Dockerfile, nginx,
CSS/HTML), memakai parser Go dan scanner TypeScript agar string tidak rusak.
Pengecualian yang dipertahankan karena dibaca tooling: `//go:embed`,
`/// <reference`, shebang, dan direktif parser Dockerfile (tidak ada).
Tidak disentuh: `backend/vendor/`, `backend/migrations/` (riwayat migrasi
yang sudah diterapkan), prose Markdown.
Aturan kode tanpa komentar kini tertulis di `docs/CLAUDE.md` aturan 3.

## Verifikasi

- Backend: `go vet ./...`, unit test tabel `AllowedActionsFor`
  (device/messaging/broadcast), integration test diperluas
  (device/messaging/broadcast/admin) + `TestMetaIntegration` baru +
  `TestOpenAPICoversActualRoutes`; suite lengkap di Docker (Postgres testing
  lokal).
- Frontend: `npm run build` (`tsc --noEmit && vite build`) di Docker
  `node:22-alpine`.
- Semua test pengiriman memakai nomor palsu pola `081200000xxx`; tidak ada
  pengiriman ke nomor asli (integration test tidak menjalankan engine/worker).
