# 03 — Device Management

| Atribut | Nilai |
|---|---|
| Modul | DEV |
| Prioritas | P0 |
| Status | Belum diimplementasikan — halaman placeholder |
| Dokumen acuan | [PRD](../PRD.md) · [TRD §3.1–3.3](../TRD.md) · [ERD §3.6](../ERD.md) |

## Tujuan

Mengelola sesi WhatsApp per tenant: membuat device, pairing via QR, memantau status, reconnect, disconnect, logout, dan hapus device.

## Requirement

### FR-DEV-001 Create Device

- Atribut: `id` (UUID dari backend), `tenant_id`, `name`, `phone_number` (terisi setelah pairing), `status`, `created_at`, `last_connected_at`.
- Nama device wajib dan unik per tenant.
- Ditolak jika batas device tenant tercapai → `422 DEVICE_LIMIT_REACHED`.
- Nomor telepon yang sama tidak boleh terhubung pada lebih dari satu device dalam platform.

### FR-DEV-002 QR Pairing

1. Backend membuat instance WhatsApp client.
2. Engine memulai koneksi dan menghasilkan QR.
3. QR dikirim ke frontend via WebSocket (terautentikasi dan terotorisasi per device).
4. Frontend menampilkan dan memperbarui QR setiap kali engine mengeluarkan QR baru.
5. Engine menerima event pairing berhasil dan menyimpan session.

Ketentuan: QR tidak disimpan permanen dan tidak ditulis ke log; sesi pairing punya timeout total lalu status kembali ke `pending`; hanya satu proses pairing aktif per device.

### FR-DEV-003 Connection Status & State Machine

Status: `pending`, `connecting`, `qr_pending`, `connected`, `disconnected`, `logged_out`, `error`, `suspended`.

```
pending ──connect──► connecting ──► qr_pending ──scan──► connected
connected ──network lost──► disconnected ──reconnect──► connecting ──► connected
connected / disconnected ──logout event──► logged_out ──connect──► qr_pending
any ──unrecoverable──► error
any (non-deleted) ◄──► suspended (oleh admin)
```

Perubahan status hanya dari event Engine atau aksi eksplisit pengguna/admin, dicatat di audit log dan memicu Webhook terkait.

### FR-DEV-004 Reconnect Otomatis

- Memakai session tersimpan; tidak minta scan ulang bila session valid.
- Exponential backoff + jitter: 5s → 15s → 45s → … maksimum 10 menit.
- Batas percobaan beruntun dapat dikonfigurasi; setelah terlampaui status `error` dan tenant dinotifikasi.
- Sinyal `logged_out` menghentikan reconnect dan menetapkan `logged_out`.
- Saat server start, device `connected`/`disconnected` dengan session valid dipulihkan bertahap (staggered).

### FR-DEV-005 Disconnect vs Logout

- **Disconnect** — memutus koneksi, mempertahankan session; dapat reconnect tanpa QR.
- **Logout** — mencabut session WhatsApp, menghapus kredensial session, wajib konfirmasi pengguna, perlu pairing ulang.

### FR-DEV-006 Delete Device

- Menghentikan koneksi aktif.
- Membatalkan job outbound yang belum diproses (`cancelled`, alasan `DEVICE_DELETED`).
- Menghapus kredensial session secara permanen.
- Soft-delete metadata device agar audit trail dan referensi pesan historis tetap utuh.
- Menjeda Webhook delivery yang berkaitan hanya jika diperlukan; event historis tetap terkirim.

### FR-DEV-007 Device Ownership

Setiap operasi memeriksa kepemilikan tenant. Akses device tenant lain → `404` (bukan `403`) untuk mencegah enumerasi.

## Kebutuhan UI

- Daftar device: nama, nomor, status, last connected.
- Aksi: Connect, Disconnect, Reconnect, Logout, Delete, View Details.
- Modal QR: countdown, penyegaran otomatis, status real-time, peringatan risiko.
- Logout dan delete memerlukan konfirmasi.

## Kontrak API

| Method | Endpoint | Deskripsi |
|---|---|---|
| GET | `/devices` | Daftar device |
| POST | `/devices` | Buat device |
| GET | `/devices/:id` | Detail device |
| POST | `/devices/:id/connect` | Mulai koneksi / pairing |
| POST | `/devices/:id/disconnect` | Putus sementara |
| POST | `/devices/:id/reconnect` | Hubungkan ulang |
| POST | `/devices/:id/logout` | Logout WhatsApp |
| DELETE | `/devices/:id` | Hapus device |
| GET | `/devices/:id/ws` | WebSocket QR & status |

Error terkait: `DEVICE_LIMIT_REACHED`, `NOT_FOUND`, `VALIDATION_ERROR`, `ACCOUNT_SUSPENDED`.

## Acceptance Criteria

- [ ] Membuat device dengan batas ditegakkan.
- [ ] QR tampil, diperbarui otomatis, dan pairing berhasil.
- [ ] Status koneksi mengikuti event engine.
- [ ] Session pulih setelah restart tanpa scan ulang.
- [ ] Disconnect mempertahankan session; Logout menghapusnya.
- [ ] Delete membatalkan job tertunda dan menghapus kredensial session.
- [ ] Akses device tenant lain → `404` (diuji).
- [ ] QR dan session tidak muncul di log.

## Catatan Implementasi

- Belum ada modul backend, tabel `devices`, atau endpoint device.
- Menu `/devices` menampilkan `Placeholder` di `frontend/src/pages/Placeholder.tsx`.
- `cmd/engine` baru berupa placeholder heartbeat; belum ada integrasi `whatsmeow`, QR, atau WebSocket.

---

## Rencana Implementasi Tahap 1

Rencana final ada di [`docs/plan/03-device-management.md`](../plan/03-device-management.md).

Ringkasan keputusan:

- CRUD device (`list`, `create`, `detail`, `delete`) dengan status `pending`; engine, QR, dan WebSocket belum termasuk.
- Migrasi `0002_devices.sql` hanya membuat tabel `devices`; `system_settings` dan limit device ditunda.
- Tidak ada limit, kuota, subscription, atau endpoint `/usage` pada tahap ini.
- ID publik memakai UUID polos; delete bersifat soft delete; nama 1–64 karakter.
- Audit action `device.create` dan `device.delete`.
- Guard sesi/CSRF/Origin/no-store diekstrak dari modul `auth`.
- Akun belum verifikasi melihat modal alert saat menekan Tambah Device.

Deviasi dari FR-DEV-001 (limit) dan ERD §3.6 (indeks nomor parsial) dicatat saat implementasi.