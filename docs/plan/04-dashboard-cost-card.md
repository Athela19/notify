# Rencana — Total Pengeluaran Rp.500 per Pesan

**Status:** Selesai (2026-12-11) — backend `GET /usage` + kartu Ringkasan terimplementasi; integration test DB-gated belum terverifikasi hijau karena `DATABASE_URL` di `.env` gagal autentikasi (unit test + OpenAPI coverage + build lolos; lihat `docs/feat/02-DASHBOARD.md`)
**Revisi:** 2026-11-18 (revisi harga: kartu Total Pengeluaran menampilkan Rp.500/pesan, bukan placeholder)
**Prasyarat:** [03-usage-limits](./03-usage-limits.md) untuk `system_settings` dan konstanta harga. Jika tidak ingin menunggu, gunakan harga konstan Rp.500 di service terlebih dahulu, lalu pindah ke `system_settings`.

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
| Harga | Belum ada. `dashboard.OutboundDailyLimit = 500` hanya konstanta tampilan (akan dihapus di plan 03). |
| Endpoint | `GET /api/v1/usage` menampilkan ringkasan pemakaian; belum memuat biaya. |
| Invoice | Belum ada billing/tagihan. |

## 3. Ruang Lingkup

| Masuk | Di luar |
|---|---|
| Harga `price_per_message_idr = 500` di `system_settings` | Payment gateway dan invoice |
| Endpoint ringkasan biaya bulan berjalan | Biaya inbound, media, siaran tambahan |
| Kartu Total Pengeluaran di Ringkasan | Kredit/promo/refund |
| Breakdown jumlah pesan × harga | Pajak |
| Dokumentasi Dashboard | Billing bulanan otomatis |

## 4. Keputusan yang Perlu Dikonfirmasi

| # | Keputusan | Usulan |
|---|---|---|
| 1 | Pesan yang dihitung | Hanya pesan outbound **berhasil** (`sent`/`delivered`/`read` di `messages`, termasuk siaran yang berhasil per penerima). Diubah 2026-12-11 dari usulan semula berbasis `usage_counters`. |
| 2 | Periode | Bulan kalender berjalan mengikuti zona waktu tenant. |
| 3 | Mata uang | IDR; format tampilan `Rp.500` per pesan, total dengan pemisah ribuan. |
| 4 | Harga | Default Rp.500; tersimpan di `system_settings.price_per_message_idr` dan dapat diubah tanpa deploy (plan 03/05). |
| 5 | Belum ada data | Tampilkan `Rp.0`, bukan “Belum tersedia”. |
| 6 | Label kartu | “Total Pengeluaran” tetap; sublabel “bulan ini”. Tooltip: “Rp.500 per pesan terkirim”. |
| 7 | Pesan gagal | **Keputusan 2026-12-11: hanya pesan berhasil yang dihitung.** Pesan `queued`/`failed` tidak termasuk biaya. Ini menggantikan usulan semula (dihitung saat di-enqueue). |
| 8 | Historis | Pesan berhasil bulan berjalan yang sudah ada langsung terhitung dari `messages`; tidak ada migrasi/perhitungan ulang counter. |

## 5. Backend

### 5.1 Resolver harga (di plan 03)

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
SELECT COUNT(*)
FROM messages
WHERE tenant_id = $1::uuid
  AND direction = 'outbound'
  AND status IN ('sent', 'delivered', 'read')
  AND created_at >= $2
  AND created_at < $3;
```

- Batas bulan adalah timestamp awal bulan berjalan dan awal bulan depan di zona waktu tenant (dikonversi UTC untuk query); `$2`/`$3` pada query di atas adalah batas tersebut.
- Untuk respons lama, `OutboundLimit`/`OutboundRemaining` dihapus (kuota harian dibatalkan).
- Catatan implementasi (2026-12-11): nama field harian eksisting (`outbound_count`/`inbound_count`/`date` dari `usage_counters`) dipertahankan demi kompatibilitas; field bulan berjalan dinamai `outbound_month_count` (bukan `outbound` seperti contoh di atas) dan kini hanya menghitung pesan berhasil di `messages` — bukan `usage_counters` seperti query usulan semula.

### 5.3 Siaran

- Tidak ada perhitungan khusus; setiap pesan siaran yang berhasil (`sent`/`delivered`/`read`) terhitung 1, sama seperti pesan satuan.

## 6. Frontend

- `Overview.tsx`:
  - Hapus entri `empty: true` untuk Total Pengeluaran.
  - Tampilkan `formatRupiah(cost_current_month_idr)`, sublabel “bulan ini · Rp.500/pesan”.
  - Tooltip atau baris kecil: `1.234 pesan × Rp.500`.
- `hooks/useUsage.ts` (atau endpoint terkait) diperbarui mengikuti kontrak baru.
- Tidak ada kartu biaya baru di halaman lain.
- Jika API belum mengembalikan biaya (plan 03 belum dikerjakan), tampilkan `Rp.0` dengan prefix harga konstan 500 di frontend? **Tidak.** Frontend selalu mengambil harga dari API; placeholder dihapus hanya setelah endpoint siap. Urutan eksekusi: plan 03 → plan 04.

## 7. Verifikasi

- Unit test perhitungan bulan berjalan dan format rupiah.
- Integration test:
  - 100 pesan outbound berhasil (`sent`/`delivered`/`read`) → `cost_current_month_idr = 50000`; pesan `failed`/`queued` tidak terhitung.
  - Tenant dengan timezone berbeda memakai bulan tenant, bukan UTC.
  - Tenant lain tidak melihat angka tenant terkait.
- Manual: Ringkasan desktop/mobile menampilkan kartu dengan nilai.
- `go vet ./...`, `go test ./...`, `npm run build`.

## 8. Acceptance Criteria

- [x] Tidak ada kuota harian di UI/API.
- [x] Total Pengeluaran = pesan outbound berhasil × Rp500 (dari `system_settings`, bukan hardcode frontend).
- [x] Periode perhitungan mengikuti zona waktu tenant.
- [x] Harga per pesan dapat diubah lewat konfigurasi tanpa deploy (plan 03, cache 30 detik).
- [x] Kartu placeholder “Belum tersedia” dihapus.
- [x] `docs/feat/02-DASHBOARD.md` dan `docs/feat/18-BILLING.md` diperbarui penuh.

## 9. Risiko

- Metering berbasis status akhir: pesan yang masih `queued` belum terhitung sampai berstatus `sent`/`delivered`/`read`; pesan `failed` tidak pernah terhitung (keputusan produk 2026-12-11).
- Perubahan kontrak `GET /usage` dapat memengaruhi klien lain; grep dan update semua pemakaian.
- Jika billing resmi dibangun nanti, angka ini menjadi estimasi pemakaian, bukan tagihan final.
