# 18 — Billing & Subscription

| Atribut | Nilai |
|---|---|
| Modul | BIL |
| Prioritas | P1 (metering) / P2 (billing penuh) |
| Status | Belum diimplementasikan (counter pemakaian ada; billing penuh dan harga Rp.500/pesan belum terimplementasi penuh) |
| Dokumen acuan | [PRD](../PRD.md) · [21-billing-subscription](../plan/21-billing-subscription.md) · [03-usage-limits](../plan/03-usage-limits.md) · [04-dashboard-cost-card](../plan/04-dashboard-cost-card.md) |

## Tujuan

Paket berlangganan dan pembayaran: subscription plans, my subscription, upgrade, renewal, payment history, payment gateway, usage quota→pemakaian, invoice, transaction history.

## Yang Sudah Ada di Kode Hari Ini

- `usage_counters` (migrasi `0005_usage_counters.sql`) + `BumpUsage`/`BumpUsageN` di `internal/messaging/store.go` — hanya menghitung jumlah pesan outbound/inbound per tenant per tanggal, bukan nominal rupiah.
- `dashboard.OutboundDailyLimit = 500` (`internal/dashboard/model.go`) masih ada; `GET /api/v1/usage` masih mengembalikan `outbound_limit`/`outbound_remaining`. Angka 500 di sini adalah batas hitungan pesan, bukan Rp.500.
- Keputusan produk (2026-11-18): tidak ada kuota harian; **Rp.500 per pesan outbound**. Implementasinya belum terverifikasi penuh di kode: tidak ditemukan perhitungan harga Rp di backend, dan kartu "Total Pengeluaran" di `frontend/src/pages/Overview.tsx` masih placeholder kosong.
- Tidak ada tabel plans/subscriptions/invoices/payments; tidak ada payment gateway.

## Requirement (ringkas)

- FR-BIL-001 My Subscription + penggunaan bulan berjalan (Rp.500/pesan) — fase metering (plan 03/04).
- FR-BIL-002 Subscription plans + upgrade/renewal — butuh keputusan pricing & payment gateway.
- FR-BIL-003 Payment gateway (midtrans/xendit/dll) + webhook verifikasi pembayaran.
- FR-BIL-004 Invoice management + transaction history.
- FR-BIL-005 Usage monitoring (dashboard, plan 04).

Detail ada di plan 21.

## Acceptance Criteria

- [ ] Tidak ada satu pun di atas yang diklaim selesai sampai plan 21 tuntas (kecuali bagian yang diserahkan ke plan 03/04).

## Catatan Implementasi

- Metering Rp.500/pesan adalah satu-satunya komponen wajib di fase awal; billing penuh menunggu keputusan payment gateway dan legal.
- Angka plan 04 adalah estimasi pemakaian, bukan tagihan final, selama FR-BIL-003 belum ada.
