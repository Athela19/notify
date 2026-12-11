# 18 — Billing & Subscription

| Atribut | Nilai |
|---|---|
| Modul | BIL |
| Prioritas | P1 (metering) / P2 (billing penuh) |
| Status | Metering terimplementasi (counter + harga Rp500/pesan plan 03 + estimasi total pengeluaran bulan berjalan plan 04, 2026-12-11); billing penuh (plan/langganan/invoice/payment gateway) belum diimplementasikan (plan 21) |
| Dokumen acuan | [PRD](../PRD.md) · [21-billing-subscription](../plan/21-billing-subscription.md) · [03-usage-limits](../plan/03-usage-limits.md) · [04-dashboard-cost-card](../plan/04-dashboard-cost-card.md) |

## Tujuan

Paket berlangganan dan pembayaran: subscription plans, my subscription, upgrade, renewal, payment history, payment gateway, usage quota→pemakaian, invoice, transaction history.

## Yang Sudah Ada di Kode Hari Ini

- `usage_counters` (migrasi `0005_usage_counters.sql`) + `BumpUsage`/`BumpUsageN` di `internal/messaging/store.go` — hanya menghitung jumlah pesan outbound/inbound per tenant per tanggal, bukan nominal rupiah.
- Harga per pesan disimpan sebagai `price_per_message_idr` (default 500) di `system_settings` (plan 03, migrasi `0011_limits.sql`) dan dikembalikan `GET /api/v1/usage`; konstanta kuota harian lama sudah dihapus.
- Keputusan produk (2026-11-18): tidak ada kuota harian; **Rp500 per pesan outbound**. Plan 04 (2026-12-11): `GET /api/v1/usage` mengembalikan `outbound_month_count`, `cost_current_month_idr` (= outbound bulan berjalan zona waktu tenant × `price_per_message_idr`), dan `month_start`; kartu "Total Pengeluaran" di Ringkasan menampilkan nilai itu dengan hint jumlah pesan × harga. Ini estimasi pemakaian, bukan tagihan final.
- Tidak ada tabel plans/subscriptions/invoices/payments; tidak ada payment gateway.

## Requirement (ringkas)

- FR-BIL-001 My Subscription + penggunaan bulan berjalan (Rp500/pesan) — fase metering (plan 03/04) **selesai untuk bagian pemakaian/biaya**; bagian subscription menyusul plan 21.
- FR-BIL-002 Subscription plans + upgrade/renewal — butuh keputusan pricing & payment gateway.
- FR-BIL-003 Payment gateway (midtrans/xendit/dll) + webhook verifikasi pembayaran.
- FR-BIL-004 Invoice management + transaction history.
- FR-BIL-005 Usage monitoring (dashboard, plan 04) — **selesai**: kartu Total Pengeluaran Ringkasan dari `GET /usage`.

Detail ada di plan 21.

## Acceptance Criteria

- [ ] Tidak ada satu pun di atas yang diklaim selesai sampai plan 21 tuntas (kecuali bagian yang diserahkan ke plan 03/04).

## Catatan Implementasi

- Metering Rp500/pesan adalah satu-satunya komponen wajib di fase awal; billing penuh menunggu keputusan payment gateway dan legal.
- Angka plan 04 adalah estimasi pemakaian, bukan tagihan final, selama FR-BIL-003 belum ada. Periode mengikuti zona waktu tenant (bulan kalender tenant, berdasarkan `created_at` pesan). Hanya pesan outbound berhasil (`sent`/`delivered`/`read`, termasuk siaran yang berhasil terkirim per penerima) yang dihitung; pesan `queued`/`failed` tidak termasuk — keputusan produk 2026-12-11 menggantikan asumsi enqueue pada plan 04 §4.7.
- Verifikasi plan 04: unit test `monthRange`/`costCurrentMonth` di `internal/dashboard`, integration test `TestUsageCurrentMonthCostIntegration` di `backend/tests` (DB-gated; belum terverifikasi hijau di lingkungan `.env` saat ini karena autentikasi `DATABASE_URL` gagal — lihat [02-DASHBOARD](./02-DASHBOARD.md)).
