# 14 — Campaign Management

| Atribut | Nilai |
|---|---|
| Modul | CAM |
| Prioritas | P2 (fase lanjutan) |
| Status | Belum diimplementasikan |
| Dokumen acuan | [PRD](../PRD.md) · [13-campaign-drip](../plan/13-campaign-drip.md) |

## Tujuan

Kampanye pemasaran berseri: campaign builder, lead capture & management, drip campaign (pesan berurutan berdasarkan jadwal/event), follow-up otomatis, scheduling, analytics, audience segmentation.

## Yang Sudah Ada di Kode Hari Ini

- Siaran/broadcast sudah ada — berbeda dari campaign: `internal/broadcast` (`GET/POST /api/v1/broadcasts`, `GET /{id}`, `GET /{id}/recipients`, `POST /{id}/cancel`), halaman `Broadcast.tsx`, migrasi `0004_broadcasts.sql`. Penerima adalah nomor hasil normalisasi/deduplikasi, tanpa daftar campaign/drip/segmentasi.
- Siaran scheduler (plan 08, belum dikerjakan; tidak ada kolom jadwal di migrasi broadcasts) akan menjadi mesin waktu untuk drip.
- Segmentasi/tag kontak belum ada (plan 12).

## Requirement (ringkas)

- FR-CAM-001 Campaign builder + audience segmentation.
- FR-CAM-002 Drip/follow-up sequence berbasis jadwal dan event.
- FR-CAM-003 Lead capture (form/widget) dan lead management.
- FR-CAM-004 Campaign analytics (delivery/read/click bila tersedia).

Detail ada di plan 13.

## Acceptance Criteria

- [ ] Tidak ada satu pun di atas yang diklaim selesai sampai plan 13 tuntas.

## Catatan Implementasi

- Ketergantungan keras: plan 12 (contacts/segmentation) dan plan 08 (scheduler).
- Tidak ada perhitungan biaya khusus campaign; metering Rp.500/pesan adalah keputusan produk yang implementasinya belum terverifikasi penuh di kode (lihat [18-BILLING](./18-BILLING.md), plan 03/04).
