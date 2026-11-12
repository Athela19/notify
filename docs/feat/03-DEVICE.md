# 03 — Device Management

| Atribut | Nilai |
|---|---|
| Modul | DEV |
| Prioritas | P0 |
| Status | Sebagian — CRUD + pairing QR; disconnect/logout/restore belum |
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

### FR-DEV-004–007

Reconnect otomatis penuh, disconnect/logout API, delete session store, dan limit device — belum diimplementasikan (follow-up).

## Kontrak API

| Method | Endpoint | Deskripsi |
|---|---|---|
| GET | `/devices` | Daftar device |
| POST | `/devices` | Buat device |
| GET | `/devices/:id` | Detail device |
| POST | `/devices/:id/connect` | Mulai koneksi / pairing → `202` |
| DELETE | `/devices/:id` | Soft-delete (+ clear lease) |
| GET | `/devices/:id/ws` | WebSocket QR & status |

Error terkait: `NOT_FOUND`, `VALIDATION_ERROR`, `EMAIL_NOT_VERIFIED`, `DEVICE_ALREADY_CONNECTED`, `DEVICE_INVALID_STATE`, `PAIRING_TIMEOUT` (WS), `PHONE_ALREADY_LINKED` (WS).

### Event WS

```json
{ "type": "qr", "payload": "<string-qr>", "expires_at": "…" }
{ "type": "status", "status": "qr_pending", "occurred_at": "…" }
{ "type": "status", "status": "connected", "occurred_at": "…" }
{ "type": "error", "code": "PAIRING_TIMEOUT", "message": "…" }
```

## Acceptance Criteria

- [x] Membuat / daftar / detail / hapus device (tanpa limit; FR-DEV-001 ditunda).
- [x] Akses device tenant lain → `404` (diuji).
- [x] Connect + QR via WS; pairing sukses mengisi `phone_number` / `connected`.
- [x] Timeout pairing → `pending` + event error.
- [x] Isolasi tenant connect/WS + Origin invalid ditolak (integration test).
- [x] Email unverified tidak bisa connect.
- [ ] Session pulih setelah restart tanpa scan ulang (follow-up).
- [ ] Disconnect mempertahankan session; Logout menghapusnya.
- [ ] Delete membatalkan job tertunda dan menghapus kredensial session.
- [x] QR dan session tidak muncul di log (redaction + `qr issued` tanpa payload).

## Catatan Implementasi

### Selesai (Plan 01 — Device CRUD)

- Migrasi `0002_devices.sql`, modul `internal/device`, UI daftar/tambah/hapus.
- UI Devices: judul hanya di main content (navbar tanpa page title); filter cari + status di atas datagrid; header kolom bergaya modal (`rounded` + `shadow`); baris data dipisah garis bawah; scroll vertikal di area row (bukan membungkus header).

### Selesai (Plan 02 — Engine & Session Store)

- Modul `internal/whatsapp` (whatsmeow), lease, skema `wa_store`, `cmd/engine`.

### Selesai (Plan 03 — Pairing QR)

- `POST /api/v1/devices/:id/connect` → status `connecting` (idempotent bila sudah `connecting`/`qr_pending`; `422` bila `connected`).
- `GET /api/v1/devices/:id/ws` — cookie sesi + Origin host patterns (`coder/websocket`); event via Postgres `LISTEN/NOTIFY` channel `wanot_device`.
- Engine: claim `connecting` → `GetQRChannel` + `Connect` → `qr_pending` + notify QR → scan → link JID + `connected` + phone E.164 tanpa `+`.
- Timeout total: `PAIRING_TIMEOUT` (default `5m`) → `pending` + `PAIRING_TIMEOUT`.
- Unique phone → status `error` + WS `PHONE_ALREADY_LINKED`.
- UI: `PairingDialog` + `useDeviceSocket`; QR dirender lokal dengan dependency `qrcode` (pin di `package.json`) agar payload tidak dikirim ke layanan pihak ketiga.
- nginx: lokasi khusus upgrade WS untuk `/api/v1/devices/*/ws`.
- API server `ReadTimeout`/`WriteTimeout` = 0 agar WS tidak diputus.

### Keputusan

- Connect ulang saat pairing aktif = **idempotent 202** (bukan 409).
- Connect dari `connected` = **422 DEVICE_ALREADY_CONNECTED** (belum ada logout).
- Bridge API↔Engine = tabel `device_bus_events` (poll ~300ms; tahan pooler/PgBouncer) + hub in-memory replay last event ke WS.
- WS memakai `CloseRead` agar control frame/pong tetap diproses.
- Claim lease tidak reclaim lease aktif milik instance yang sama (hanya NULL/expired).
- Webhook `device.connected` ditunda; audit `device.connect` / `device.connected` ditulis.

### Deviasi

- **FR-DEV-001 / PRD §3.3:** tidak ada batas jumlah device.
- Soft-delete belum menghapus kredensial whatsmeow store (follow-up plan).

### Verifikasi

```bash
cd backend
go vet ./...
go test ./internal/device ./internal/whatsapp ./internal/platform/... -count=1
# Manual: jalankan api + engine, Connect di UI, scan HP.

cd ../frontend
npm run build
```

### Env tambahan

| Variable | Default | Keterangan |
|---|---|---|
| `PAIRING_TIMEOUT` | `5m` | Batas total sesi pairing |
| `ENGINE_SMOKE_DEVICE_IDS` | kosong | Dev/test only; ditolak di production |
