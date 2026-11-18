# 18 — Billing & Subscription

| Atribut | Nilai |
|---|---|
| Modul | BIL |
| Prioritas | P1 (metering) / P2 (billing penuh) |
| Status | Metering dirancang (plan 16/23); billing penuh belum diimplementasikan |
| Dokumen acuan | [PRD](../PRD.md) · [31-billing-subscription](../plan/31-billing-subscription.md) |

## Tujuan

Paket berlangganan dan pembayaran: subscription plans, my subscription, upgrade, renewal, payment history, payment gateway, usage quota→pemakaian, invoice, transaction history.

## Yang Sudah Ada di Kode Hari Ini

- `usage_counters` + `BumpUsage` (metering outbound/inbound).
- `dashboard.OutboundDailyLimit = 500` — konstanta tampilan, akan dihapus plan 16.
- Keputusan produk (2026-11-18): tidak ada kuota harian; **Rp.500 per pesan outbound**; kartu Total Pengeluaran (plan 23).
- Tidak ada tabel plans/subscriptions/invoices/payments; tidak ada payment gateway.

## Requirement (ringkas)

- FR-BIL-001 My Subscription + penggunaan bulan berjalan (Rp.500/pesan) — fase metering (plan 23).
- FR-BIL-002 Subscription plans + upgrade/renewal — butuh keputusan pricing & payment gateway.
- FR-BIL-003 Payment gateway (midtrans/xendit/dll) + webhook verifikasi pembayaran.
- FR-BIL-004 Invoice management + transaction history.
- FR-BIL-005 Usage monitoring (dashboard, plan 23).

Detail ada di plan 31.

## Acceptance Criteria

- [ ] Tidak ada satu pun di atas yang diklaim selesai sampai plan 31 tuntas (kecuali bagian yang diserahkan ke plan 23).

## Catatan Implementasi

- Metering Rp.500/pesan adalah satu-satunya komponen wajib di fase awal; billing penuh menunggu keputusan payment gateway dan legal.
- Angka plan 23 adalah estimasi pemakaian, bukan tagihan final, selama FR-BIL-003 belum ada.
