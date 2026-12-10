# 19 — Product & Order Management

| Atribut | Nilai |
|---|---|
| Modul | PRD2 |
| Prioritas | P3 / fase lanjutan (di luar roadmap awal) |
| Status | Belum diimplementasikan |
| Dokumen acuan | [PRD](../PRD.md) · (belum ada plan; lihat [22-feature-map](../plan/22-feature-map.md)) |

## Tujuan

Mengelola katalog produk dan pesanan via WhatsApp: product management, order management, order tracking, shipping cost checker, CS order management, order reports, product link rotator + click analytics.

## Yang Sudah Ada di Kode Hari Ini

- Tidak ada skema produk/pesanan; tidak ada endpoint; tidak ada UI.
- "Product Link Rotator + Click Analytics" mirip pola atribusi yang bisa dibangun di atas modul campaign/widget nanti.

## Keputusan Tingkat Roadmap

- Modul ini **tidak** masuk roadmap awal di [22-feature-map](../plan/22-feature-map.md) — terlalu jauh dari inti gateway dan tumpang tindih dengan toko/e-commerce yang sudah ditangani tools lain.
- Dibuat stub agar terdaftar di inventaris fitur; rencana detail menyusul setelah inti (contacts, campaign, CS) stabil.

## Acceptance Criteria

- [ ] Belum ada yang dikerjakan; dokumentasi modul penuh dibuat saat plan-nya ditulis.

## Catatan Implementasi

- Jika nanti dikerjakan, pertimbangkan integrasi (bukan membangun ulang) dengan platform commerce yang sudah dipakai tenant.
