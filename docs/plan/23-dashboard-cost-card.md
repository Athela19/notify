# Rencana — Total Pengeluaran Rp.500 per Pesan

**Status:** Belum dikerjakan
**Revisi:** 2026-11-18 (revisi harga: kartu Total Pengeluaran menampilkan Rp.500/pesan, bukan placeholder)
**Prasyarat:** [16-usage-limits](./16-usage-limits.md) untuk `system_settings` dan konstanta harga. Jika tidak ingin menunggu, gunakan harga konstan Rp.500 di service terlebih dahulu, lalu pindah ke `system_settings`.

Dokumen acuan: `docs/PRD.md`, `docs/TRD.md` (§3.15), `docs/feat/02-DASHBOARD.md`, `docs/feat/08-RATE-LIMIT.md`, `docs/DESIGN.md`.

## 1. Tujuan

Menampilkan **Total Pengeluaran** di Ringkasan sebagai nilai nyata:

```text
total pengeluaran = jumlah pesan outbound × harga per pesan
```

Dengan keputusan saat ini: **Rp.500 per pesan outbound**.

## 2. Kondisi Saat Ini

| Area | Fakta |
|---|---|
| UI | `frontend/src/pages/Overview.tsx` menampilkan kartu `Total Pengeluaran` dengan `empty: true` dan teks “Belum tersedia”. |
| Metering | `usage_counters` menyimpan `outbound_count` per tenant per tanggal (zona waktu tenant). |
| Harga | Belum ada. `dashboard.OutboundDailyLimit = 500` hanya konstanta tampilan (akan dihapus di plan 16). |
| Endpoint | `GET /api/v1/usage` menampilkan ringkasan pemakaian; belum memuat biaya. |
| Invoice | Belum ada billing/tagihan. |

## 3. Ruang Lingkup

| Masuk | Di luar |
|---|---|
| Harga `price_per_message_idr = 500` di `system_settings` | Payment gateway dan invoice |
| Endpoint ringkasan biaya bulan berjalan | Biaya inbound, media, broadcast tambahan |
| Kartu Total Pengeluaran di Ringkasan | Kredit/promo/refund |
| Breakdown jumlah pesan × harga | Pajak |
| Dokumentasi Dashboard | Billing bulanan otomatis |

## 4. Keputusan yang Perlu Dikonfirmasi

| # | Keputusan | Usulan |
|---|---|---|
| 1 | Pesan yang dihitung | Hanya `direction = outbound` di `usage_counters` (termasuk broadcast). |
| 2 | Periode | Bulan kalender berjalan mengikuti zona waktu tenant. |
| 3 | Mata uang | IDR; format tampilan `Rp.500` per pesan, total dengan pemisah ribuan. |
| 4 | Harga | Default Rp.500; tersimpan di `system_settings.price_per_message_idr` dan dapat diubah tanpa deploy (plan 16/17). |
| 5 | Belum ada data | Tampilkan `Rp.0`, bukan “Belum tersedia”. |
| 6 | Label kartu | “Total Pengeluaran” tetap; sublabel “bulan ini”. Tooltip: “Rp.500 per pesan terkirim”. |
| 7 | Pesan gagal | Dihitung sebagai terkirim saat di-enqueue (metering existing). Jika produk ingin hanya `sent`/`delivered` yang dihitung, buat keputusan terpisah — itu mengubah metering. |
| 8 | Historis | Tidak ada perhitungan ulang; nilai bertambah dari sekarang. |

## 5. Backend

### 5.1 Resolver harga (di plan 16)

- `internal/limits.Service.PricePerMessageIDR(ctx) (int64, error)`.
- Fallback 500 jika setting tidak ada.

### 5.2 Ringkasan biaya

- Tambah ke response `GET /api/v1/usage`:

```json
{
  "outbound": 1234,
  "inbound": 120,
  "price_per_message_idr": 500,
  "cost_current_month_idr": 617000,
  "month_start": "2026-11-01"
}
```

- Query bulan berjalan:

```sql
SELECT COALESCE(SUM(outbound_count), 0)
FROM usage_counters
WHERE tenant_id = $1::uuid
  AND date >= $2::date
  AND date < $3::date;
```

- `date` di `usage_counters` sudah mengikuti zona waktu tenant (lihat `internal/messaging/store.go`).
- Untuk respons lama, `OutboundLimit`/`OutboundRemaining` dihapus (kuota harian dibatalkan).

### 5.3 Broadcast

- Tidak ada perhitungan khusus; metering outbound tetap satu counter.

## 6. Frontend

- `Overview.tsx`:
  - Hapus entri `empty: true` untuk Total Pengeluaran.
  - Tampilkan `formatRupiah(cost_current_month_idr)`, sublabel “bulan ini · Rp.500/pesan”.
  - Tooltip atau baris kecil: `1.234 pesan × Rp.500`.
- `hooks/useUsage.ts` (atau endpoint terkait) diperbarui mengikuti kontrak baru.
- Tidak ada kartu biaya baru di halaman lain.
- Jika API belum mengembalikan biaya (plan 16 belum dikerjakan), tampilkan `Rp.0` dengan prefix harga konstan 500 di frontend? **Tidak.** Frontend selalu mengambil harga dari API; placeholder dihapus hanya setelah endpoint siap. Urutan eksekusi: plan 16 → plan 23.

## 7. Verifikasi

- Unit test perhitungan bulan berjalan dan format rupiah.
- Integration test:
  - Counter 100 pesan → `cost_current_month_idr = 50000`.
  - Tenant dengan timezone berbeda memakai bulan tenant, bukan UTC.
  - Tenant lain tidak melihat angka tenant terkait.
- Manual: Ringkasan desktop/mobile menampilkan kartu dengan nilai.
- `go vet ./...`, `go test ./...`, `npm run build`.

## 8. Acceptance Criteria

- [ ] Tidak ada kuota harian di UI/API.
- [ ] Total Pengeluaran = pesan outbound × Rp.500.
- [ ] Periode perhitungan mengikuti zona waktu tenant.
- [ ] Harga per pesan dapat diubah lewat konfigurasi tanpa deploy.
- [ ] Kartu placeholder “Belum tersedia” dihapus.
- [ ] `docs/feat/02-DASHBOARD.md` dan `docs/feat/18-BILLING.md` diperbarui penuh.

## 9. Risiko

- Metering di-enqueue membuat pesan gagal ikut terhitung; perlu keputusan produk bila ditolak.
- Perubahan kontrak `GET /usage` dapat memengaruhi klien lain; grep dan update semua pemakaian.
- Jika billing resmi dibangun nanti, angka ini menjadi estimasi pemakaian, bukan tagihan final.
