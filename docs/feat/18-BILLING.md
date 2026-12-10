# 18 — Billing & Subscription

| Atribut | Nilai |
|---|---|
| Modul | BIL |
| Prioritas | P1 (metering) / P2 (billing penuh) |
| Status | Belum diimplementasikan (counter pemakaian + harga Rp.500/pesan terkonfigurasi via plan 03; billing penuh dan tampilan total pengeluaran menyusul plan 04/21) |
| Dokumen acuan | [PRD](../PRD.md) · [21-billing-subscription](../plan/21-billing-subscription.md) · [03-usage-limits](../plan/03-usage-limits.md) · [04-dashboard-cost-card](../plan/04-dashboard-cost-card.md) |

## Tujuan

Paket berlangganan dan pembayaran: subscription plans, my subscription, upgrade, renewal, payment history, payment gateway, usage quota→pemakaian, invoice, transaction history.

## Yang Sudah Ada di Kode Hari Ini

- `usage_counters` (migrasi `0005_usage_counters.sql`) + `BumpUsage`/`BumpUsageN` di `internal/messaging/store.go` — hanya menghitung jumlah pesan outbound/inbound per tenant per tanggal, bukan nominal rupiah.
- Harga per pesan disimpan sebagai `price_per_message_idr` (default 500) di `system_settings` (plan 03, migrasi `0011_limits.sql`) dan dikembalikan `GET /api/v1/usage`; konstanta kuota harian lama sudah dihapus.
- Keputusan produk (2026-11-18): tidak ada kuota harian; **Rp.500 per pesan outbound**. Perhitungan total pengeluaran bulan berjalan dan kartu "Total Pengeluaran" di Ringkasan dikerjakan di plan 04 (masih placeholder).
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
