# 05 — API Key & Dokumentasi API

| Atribut | Nilai |
|---|---|
| Modul | API |
| Prioritas | P0 |
| Status | Belum diimplementasikan — halaman placeholder |
| Dokumen acuan | [PRD](../PRD.md) · [TRD §2](../TRD.md) |

## Tujuan

Memungkinkan integrasi eksternal memakai API Key dengan hak terbatas, serta menyediakan dokumentasi yang menjadi sumber kebenaran kontrak API.

## Requirement

### FR-API-001 Create API Key

- Atribut: Name, Key (ditampilkan sekali), Key Prefix, Created At, Last Used At, Expires At (opsional), Status (`active`/`revoked`).
- Batas 5 key aktif per tenant (free tier).

### FR-API-002 Keamanan API Key

- Format `sk_live_<prefix>_<secret>`; prefix disimpan polos untuk lookup dan ditampilkan masked; secret entropi ≥ 128 bit.
- Backend hanya menyimpan hash SHA-256 (cukup untuk secret entropi tinggi) dan membandingkan constant-time.
- Key tidak pernah dapat ditampilkan ulang.
- Dapat dicabut; pencabutan berlaku segera (≤ 1 menit bila memakai cache).
- Terikat ke tenant; tidak memberi akses lintas-tenant.
- Dikirim via header `Authorization: Bearer <key>`; tidak diterima via query string.
- P1: scope (`messages:send`, `messages:read`) dan pembatasan device.
- Dokumentasikan prosedur rotasi untuk key yang bocor.

### FR-API-003 Dokumentasi API

Dashboard menyediakan: Authentication, Request Parameters, Response Format, HTTP Status Codes, katalog Error Code, Rate Limit Headers, Idempotency, Webhook Payload & verifikasi signature, serta contoh kode (cURL, Node.js, Python, PHP, Go). Spesifikasi OpenAPI menjadi sumber kebenaran dokumentasi.

## Kebutuhan UI

- Wajib memakai shared `components/ui`: `PageHeader`, `DataList`/`ResponsiveDataList`, `Button`, `Input`, `Dialog`, `Badge`, `EmptyState`, `Pagination`. Search/filter daftar key di `PageHeader`, bukan di dalam card list.
- Daftar key: nama, masked key, tanggal dibuat, terakhir digunakan, status.
- Pembuatan menampilkan secret sekali dengan tombol salin dan peringatan jelas.
- Pencabutan memerlukan konfirmasi.

## Kontrak API

| Method | Endpoint | Deskripsi |
|---|---|---|
| GET | `/api-keys` | Daftar (masked) |
| POST | `/api-keys` | Buat (secret sekali) |
| DELETE | `/api-keys/:id` | Cabut |

Endpoint yang dapat diakses API Key: `POST /messages`, `GET /messages*`, `GET /devices` (read-only), `GET /conversations*`.

## Acceptance Criteria

- [ ] Key dibuat dan secret ditampilkan tepat sekali.
- [ ] Key dapat dipakai mengirim pesan melalui header Bearer.
- [ ] Key yang dicabut langsung ditolak (`401 UNAUTHORIZED`).
- [ ] Key tidak dapat mengakses data tenant lain.
- [ ] Key tidak diterima lewat query string.
- [ ] Dokumentasi OpenAPI tersedia dan sesuai implementasi.
- [ ] `last_used_at` diperbarui saat key dipakai.

## Catatan Implementasi

- Belum ada tabel `api_keys`, middleware Bearer API Key, atau endpoint `/api-keys`.
- Menu `/api-keys` masih placeholder; dokumentasi OpenAPI belum dibuat.
