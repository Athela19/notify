# Rencana — Billing & Subscription

**Status:** Belum dikerjakan
**Revisi:** 2026-11-18
**Prasyarat:** [16-usage-limits](./16-usage-limits.md) (konfigurasi `price_per_message_idr`), [23-dashboard-cost-card](./23-dashboard-cost-card.md) (metering tampil). Payment gateway menunggu keputusan legal/komersial.

Dokumen acuan: `docs/feat/18-BILLING.md`, `docs/feat/02-DASHBOARD.md`, `docs/plan/16-usage-limits.md`, `docs/plan/23-dashboard-cost-card.md`, `docs/PRD.md`.

## 1. Tujuan

Tahap metering (fase 1, wajib): pengguna melihat dan memahami biaya Rp.500/pesan bulan berjalan. Tahap billing penuh (fase 2, keputusan bisnis): paket berlangganan, upgrade/renewal, payment gateway, invoice, transaction history.

## 2. Kondisi Saat Ini

| Area | Fakta |
|---|---|
| Metering | `usage_counters` + `BumpUsage` (outbound/inbound) sudah berjalan. |
| Harga | Belum ada di kode; plan 16 menyimpan `price_per_message_idr = 500` di `system_settings`. |
| Tampilan | Plan 23 menambahkan kartu Total Pengeluaran (bulan berjalan × Rp.500). |
| Billing | Tidak ada tabel paket/langganan/pembayaran/invoice; tidak ada payment gateway. |

## 3. Ruang Lingkup

| Fase 1 — metering (bagian [23-dashboard-cost-card]) | Fase 2 — billing penuh (keputusan bisnis) |
|---|---|
| Kartu Total Pengeluaran + rincian "N pesan × Rp.500" | `plans` (nama, harga bulanan, limit device/msg opsional) |
| Resolver harga `PricePerMessageIDR` (plan 16) | `subscriptions` (tenant ↔ plan, periode, status) |
| Endpoint `GET /usage` memuat biaya bulan berjalan | `invoices` + `payments` + `transactions` |
| — | Payment gateway (Midtrans/Xendit/dll) + webhook verifikasi |
| — | Upgrade/renewal + grace period bila gagal bayar |
| — | Notifikasi invoice terbit / pembayaran berhasil (plan 19) |

**Fase 1 bukan billing** — hanya estimasi pemakaian. Semua label UI harus jujur: "Estimasi pemakaian bulan ini", bukan "Tagihan".

## 4. Keputusan yang Perlu Dikonfirmasi

| # | Keputusan | Usulan |
|---|---|---|
| 1 | Model harga | Flat Rp.500/pesan outbound, tanpa paket wajib. Paket opsional nanti = diskon volume? **Keputusan bisnis.** |
| 2 | Fase 2 scope | Payment gateway mana? Midtrans (umum di RI, VA+e-wallet+QRIS). Perlu keputusan legal (PT, NPWP) + KYB. |
| 3 | Invoice | PDF sederhana (template server-side) + nomor invoice berurutan per tenant; atau link gateway saja. |
| 4 | Gagal bayar | Grace 7 hari → tenant `suspended` (plan 17 guard) → data tidak dihapus (retensi 30 hari setelah cancel). |
| 5 | Prorata | Upgrade di tengah periode: kredit sisa ÷ harga baru. Fase 2. |
| 6 | Pajak | PPN 11% ditambahkan di invoice jika PKP. **Keputusan bisnis.** |
| 7 | Auto-renewal | Langganan bulanan auto-charge butuh consent eksplisit + penyimpanan token kartu (dikelola gateway, bukan kita). |

## 5. Migrasi Database (usulan, hanya fase 2)

```sql
CREATE TABLE plans (
    id text PRIMARY KEY,             -- 'starter', 'pro', dst.
    name text NOT NULL,
    monthly_price_idr integer NOT NULL,
    device_limit integer,
    msg_included integer,            -- pesan termasuk (sisanya Rp.500)
    is_active boolean NOT NULL DEFAULT true
);

CREATE TABLE subscriptions (
    tenant_id uuid PRIMARY KEY REFERENCES tenants (id) ON DELETE CASCADE,
    plan_id text NOT NULL REFERENCES plans (id),
    status text NOT NULL CHECK (status IN ('active','past_due','suspended','cancelled')),
    current_period_start date NOT NULL,
    current_period_end date NOT NULL,
    auto_renew boolean NOT NULL DEFAULT true,
    gateway_customer_id text,
    gateway_subscription_id text,
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE invoices (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    number text NOT NULL UNIQUE,
    period_start date NOT NULL,
    period_end date NOT NULL,
    subtotal_idr integer NOT NULL,
    tax_idr integer NOT NULL DEFAULT 0,
    total_idr integer NOT NULL,
    status text NOT NULL CHECK (status IN ('issued','paid','void','uncollectible')),
    pdf_path text,
    issued_at timestamptz NOT NULL DEFAULT now(),
    paid_at timestamptz
);
```

## 6. Backend (fase 2)

- `internal/billing`: subscription lifecycle (create/upgrade/cancel), invoice generator (bulanan, hitung pemakaian × harga + paket), webhook gateway (verifikasi signature, idempoten), perkreditan prorata.
- Suspension hook: `past_due` 7 hari → `suspended` (reuse guard plan 17/admin).
- Integrasi plan 19: notifikasi `billing.invoice_issued`, `billing.payment_succeeded`.

## 7. Frontend (fase 2)

- `/billing`: paket saat ini, penggunaan bulan berjalan (Rp), riwayat invoice (download PDF), tombol upgrade, metode pembayaran (dikelola gateway).
- Pengaturan: auto-renew toggle + consent eksplisit.

## 8. Verifikasi

- Fase 1: mengikuti plan 23 (uji metering).
- Fase 2: test webhook idempotensi; test invoice math (paket + prorata + PPN); test grace → suspended; tidak ada auto-charge tanpa consent.
- `go test ./...`, `npm run build`.

## 9. Acceptance Criteria

- [ ] Fase 1: tampilan biaya konsisten dengan metering (plan 23).
- [ ] Fase 2: tidak auto-charge tanpa consent eksplisit.
- [ ] Webhook payment gateway idempoten dan terverifikasi signature.
- [ ] Invoice total = pemakaian × harga + pajak, terdokumentasi.
- [ ] Dokumentasi `docs/feat/18-BILLING.md` diperbarui penuh.

## 10. Risiko

- Scope fase 2 besar — jangan mulai sebelum keputusan gateway + legal (PT/NPWP) selesai.
- Estimasi Rp.500/pesan pada kartu **bukan** tagihan — label harus jelas sampai fase 2 ada.
- Kegagalan webhook gateway = status pembayaran salah — wajib rekonsiliasi harian job.
