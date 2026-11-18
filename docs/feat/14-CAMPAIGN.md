# 14 — Campaign Management

| Atribut | Nilai |
|---|---|
| Modul | CAM |
| Prioritas | P2 (fase lanjutan) |
| Status | Belum diimplementasikan |
| Dokumen acuan | [PRD](../PRD.md) · [27-campaign-drip](../plan/27-campaign-drip.md) |

## Tujuan

Kampanye pemasaran berseri: campaign builder, lead capture & management, drip campaign (pesan berurutan berdasarkan jadwal/event), follow-up otomatis, scheduling, analytics, audience segmentation.

## Yang Sudah Ada di Kode Hari Ini

- Broadcast MVP (feat/04): multi-nomor, progress, cancel, retry via resend.
- Broadcast scheduler (plan 18, belum dikerjakan) akan menjadi mesin waktu untuk drip.
- Segmentasi/tag kontak belum ada (plan 25).

## Requirement (ringkas)

- FR-CAM-001 Campaign builder + audience segmentation.
- FR-CAM-002 Drip/follow-up sequence berbasis jadwal dan event.
- FR-CAM-003 Lead capture (form/widget) dan lead management.
- FR-CAM-004 Campaign analytics (delivery/read/click bila tersedia).

Detail ada di plan 27.

## Acceptance Criteria

- [ ] Tidak ada satu pun di atas yang diklaim selesai sampai plan 27 tuntas.

## Catatan Implementasi

- Ketergantungan keras: plan 25 (contacts/segmentation) dan plan 18 (scheduler).
- Tidak ada perhitungan biaya khusus; setiap pesan dalam campaign tetap metering Rp.500/pesan (plan 23).
