# 03 — Device Management

| Atribut | Nilai |
|---|---|
| Modul | DEV |
| Prioritas | P0 |
| Status | Selesai — CRUD + pairing QR + lifecycle (disconnect/logout/deactivate) |
| Dokumen acuan | [PRD](../PRD.md) · [TRD §3.1–3.3](../TRD.md) · [ERD §3.6](../ERD.md) |

## Tujuan

Mengelola sesi WhatsApp per tenant: membuat device, pairing via QR, memantau status, reconnect, disconnect, logout, nonaktifkan/aktifkan, dan hapus device.

## Requirement

### FR-DEV-001 Create Device

- Atribut: `id` (UUID dari backend), `tenant_id`, `name`, `phone_number` (terisi setelah pairing), `status`, `created_at`, `last_connected_at`.
- Nama device wajib dan unik per tenant.
- Nomor telepon yang sama tidak boleh terhubung pada lebih dari satu device dalam platform.
- Batas jumlah device ditunda (FR-DEV-001 limit).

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
connected ──network / disconnect──► disconnected ──reconnect/connect──► connecting ──► connected
connected / disconnected ──logout──► logged_out ──connect──► connecting
connected / disconnected ──deactivate / WA ban──► suspended ──activate──► connecting
any ──unrecoverable──► error
```

**Tenant Suspend Enforcement (Plan 05):**
- Tenant `suspended`: engine memutus client dan melepas lease, **session store dipertahankan** sehingga reaktivasi tidak perlu pairing ulang.
- Worker menunda job tenant suspended (delay 5 menit) hingga 24 jam sejak `jobs.created_at`, lalu gagal dengan `ACCOUNT_SUSPENDED`.

### FR-DEV-004–007 (status)

| Item | Status |
|---|---|
| Disconnect / logout / deactivate / activate API + UI | Selesai |
| Hapus session store saat logout & delete | Selesai (engine purge orphan) |
| Restore session setelah restart engine | Selesai (claim `connected` + keepAlive) |
| Reconnect otomatis penuh (advanced) | Selesai: reclaim `disconnected` + backoff; Disconnect manual = `user-paused` |
| Limit device | Ditunda |
| Webhook `device.connected`/`device.disconnected`/`device.logged_out` | Selesai — di-emit `internal/whatsapp` (`emitDeviceEvent`/`emitDeviceEventByID`) dan dapat disubscribe (lihat [06-WEBHOOK](./06-WEBHOOK.md)) |
| Webhook `device.temporary_ban` | Belum sebagai event webhook — ban sementara saat ini hanya dicatat di log (`handleTemporaryBan`, `internal/whatsapp/session.go`) dan memublikasikan status `suspended`; nama event ini **tidak** ada di `supportedEvents` `internal/webhook/service.go`, jadi belum dapat disubscribe/dikirim sebagai webhook |

## Kontrak API

| Method | Endpoint | Deskripsi |
|---|---|---|
| GET | `/devices` | Daftar device (`q`, `status`, `page`, `per_page`) |
| POST | `/devices` | Buat device |
| GET | `/devices/:id` | Detail device |
| POST | `/devices/:id/connect` | Mulai koneksi / pairing → `202` |
| POST | `/devices/:id/disconnect` | Putus sementara (session tetap) |
| POST | `/devices/:id/reconnect` | Hubungkan ulang dari `disconnected` → `202` |
| POST | `/devices/:id/logout` | Logout WhatsApp (session dihapus, phone di-clear) |
| POST | `/devices/:id/deactivate` | Nonaktifkan → `suspended` (session tetap) |
| POST | `/devices/:id/activate` | Aktifkan dari `suspended` → `202` |
| DELETE | `/devices/:id` | Soft-delete (+ clear lease; engine purge session) |
| GET | `/devices/:id/ws` | WebSocket QR & status |

Error terkait: `NOT_FOUND`, `VALIDATION_ERROR`, `EMAIL_NOT_VERIFIED`, `DEVICE_ALREADY_CONNECTED`, `DEVICE_INVALID_STATE`, `PAIRING_TIMEOUT` (WS), `PHONE_ALREADY_LINKED` (WS), `DEVICE_SUSPENDED` (WS).

### Event WS

```json
{ "type": "qr", "payload": "<string-qr>", "expires_at": "…" }
{ "type": "status", "status": "qr_pending", "occurred_at": "…" }
{ "type": "status", "status": "connected", "occurred_at": "…" }
{ "type": "status", "status": "suspended", "occurred_at": "…" }
{ "type": "error", "code": "PAIRING_TIMEOUT", "message": "…" }
{ "type": "error", "code": "DEVICE_SUSPENDED", "message": "…" }
```

## Acceptance Criteria

- [x] Membuat / daftar / detail / hapus device (tanpa limit; FR-DEV-001 ditunda).
- [x] Akses device tenant lain → `404` (diuji).
- [x] Connect + QR via WS; pairing sukses mengisi `phone_number` / `connected`.
- [x] Timeout pairing → `pending` + event error.
- [x] Isolasi tenant connect/WS + Origin invalid ditolak (integration test).
- [x] Email unverified tidak bisa connect.
- [x] Session pulih setelah restart tanpa scan ulang (claim `connected` + keepAlive).
- [x] Disconnect mempertahankan session; Logout menghapusnya + clear phone.
- [x] Nonaktifkan → `suspended`; ban WhatsApp (`TemporaryBan`) → `suspended`.
- [x] Delete menghapus kredensial session (engine orphan purge) dan membatalkan job/pesan/siaran tertunda.
- [x] QR dan session tidak muncul di log (redaction + `qr issued` tanpa payload).
- [x] Tenant suspend enforcement: worker menunda job, engine melepas lease tanpa hapus session, reaktivasi tanpa pairing ulang (plan 05).
- [x] Event webhook `device.connected`/`device.disconnected`/`device.logged_out` di-emit engine `internal/whatsapp` dan dapat disubscribe; `device.temporary_ban` belum (hanya log + status `suspended`, lihat Keputusan).

## Catatan Implementasi

### Selesai (Plan 01–03 + Lifecycle)

- Migrasi `0002_devices.sql`, modul `internal/device`, UI daftar/tambah/hapus/aksi lifecycle.
- Modul `internal/whatsapp`: store, lease, pairing, event logout/disconnect/ban, companion name dari `AppName`.
- List API: filter `q`/`status` + pagination page-based.
- UI: wizard tambah device (Detail → Connect → Konfirmasi), search/filter, pagination 10/page di desktop + infinite scroll di mobile, feedback aksi via toast.
- Engine claim: `connecting|qr_pending|connected` saja (bukan `disconnected`/`suspended`).
- Event `Disconnected` bersifat transient: status DB tetap `connected`; `keepAlive` reconnect. Baru `disconnected` setelah **10** gagal reconnect beruntun (atau `StreamReplaced` / logout / ban).
- Engine meng-claim `disconnected` (kecuali Disconnect manual `engine_instance_id=user-paused`) dan `autoReconnect` dengan backoff+jitter; sukses → `connected`. `POST /reconnect` tetap untuk trigger manual.

### UI restyle (DESIGN.md)

- Halaman Devices memakai shared `components/ui/*` (`PageHeader`, `SearchInput`, `FilterSelect`, `SearchFilterBar`, `DataList`, `EmptyState`, `Button`, `Badge`, `Card`, `Dialog`). Search/filter berada di `PageHeader`, bukan di dalam card/data list.
- `PageHeader` memisahkan judul dari search/filter: judul (+ `actions`) berada di luar card, di atas card search/filter; search diletakkan di kiri dan filter dimulai dari kanan (`SearchFilterBar`). Judul dan tombol aksi (`Tambah Device`) berada dalam satu baris (`flex-row items-center justify-between`) di semua ukuran layar. Diterapkan ke seluruh halaman.
- Page title saja (tanpa subheadline). Sidebar memakai label Indonesia (`Perangkat`); judul halaman tetap `Devices`.
- Layout: shell `h-full` → main `flex-1` (sisa viewport setelah header 72px + padding) → datagrid `flex-1` mengisi sisa area.
- Kolom datagrid hanya **Nama, Nomor, Status, Terakhir terhubung**. Kolom Device ID dan Dibuat tidak ditampilkan.
- Desktop: datagrid dengan **pagination footer** 10 data per page. Header kolom (`DataListHeader`) dan footer pagination (`Pagination`) dibuat **sama persis**: tinggi `h-11`, font Inter `text-xs font-semibold`, warna `text-neutral-500`, padding horizontal `px-5`, border `neutral-200`.
- Mobile: setiap device ditampilkan sebagai **kartu data dengan background putih** (item card saja); **tidak ada card pembungkus utama** dan tanpa padding container. Tanpa pagination; memakai **infinite scroll** 10 data per fetch (`page`/`per_page=10`) dengan sentinel `IntersectionObserver` sampai semua data termuat.
- Kolom aksi memakai ikon tiga titik **vertikal** (`MoreVertical`) yang membuka dropdown menu (`DeviceActionsMenu`), bukan tombol aksi terpisah.
- Pagination desain standar untuk semua daftar di halaman (Devices desktop, Siaran, Webhooks, API Keys, dialog delivery/penerima, riwayat pesan) adalah **10 data per page** (`PER_PAGE = 10`).
- Loading baris memakai `ListRowsSkeleton`/`ListCardsSkeleton` dari `components/ui/DataListSkeleton.tsx`; desktop menampilkan pagination saat loading, mobile menampilkan skeleton kartu.
- `Select` = custom listbox (bukan native `<select>`/OS dropdown); selected `brand-50` + check icon.
- Toolbar filter: `SearchFilterBar` + `SearchInput` + `FilterSelect` di `PageHeader`.
- Pola modal Devices: area stage (loading/ikon/QR) di atas; status/error di bawahnya (`ModalStage` / `ModalMessage`) — pairing, confirm, delete, form, verify. Dialog selalu tampil di tengah layar (mobile maupun desktop); response aksi memakai toast, bukan modal feedback.
- Tidak mengubah kontrak API/hooks/WS.
- Tanggal `last_connected_at` dan `created_at` memakai timezone tenant (`useFormatDateTime`), bukan zona waktu browser.

### Keputusan

- Connect ulang saat pairing aktif = **idempotent 202**.
- Connect dari `connected` = **422 DEVICE_ALREADY_CONNECTED**.
- Suspended diaktifkan lewat **activate**, bukan connect langsung.
- Bridge API↔Engine = `device_bus_events` + hub in-memory.
- Dashboard realtime: `GET /api/v1/realtime/ws` (tenant) mem-patch list Devices saat `device.status`; pairing tetap `/devices/:id/ws`. Polling list Devices hanya fallback (15s transitional / 60s idle) saat WS putus.
- Webhook device **sudah di-emit** (bukan ditunda): `device.connected`/`device.disconnected`/`device.logged_out` dipancarkan best-effort lewat `emitDeviceEvent`/`emitDeviceEventByID` di `backend/internal/whatsapp/device_events.go`, dipanggil dari `pairing.go` dan `session.go`; ketiganya termasuk `supportedEvents` di `backend/internal/webhook/service.go` sehingga dapat disubscribe tenant. Pengecualian: `device.temporary_ban` saat ini hanya muncul sebagai field log di `handleTemporaryBan` (`internal/whatsapp/session.go`) — tidak dipanggil lewat `EmitBestEffort` dan tidak ada di `supportedEvents`, jadi belum terkirim sebagai webhook. Audit aksi user tetap ditulis.

### Deviasi

- **FR-DEV-001 / PRD §3.3:** tidak ada batas jumlah device (limit paket ditunda).
- Hapus device membatalkan `jobs`/`messages` queued|processing dan siaran queued|running pada device yang sama (`CancelPendingForDevice`).

### Verifikasi

```bash
cd backend
go vet ./...
go test ./internal/device ./internal/whatsapp ./internal/platform/... -count=1

cd ../frontend
npm run build
```

Manual: api + engine → Connect/scan; Disconnect → Reconnect/Connect tanpa QR; Nonaktifkan → Aktifkan; Logout → Connect butuh QR; hapus device membersihkan link store.

### Env tambahan

| Variable | Default | Keterangan |
|---|---|---|
| `PAIRING_TIMEOUT` | `5m` | Batas total sesi pairing |
| `ENGINE_SMOKE_DEVICE_IDS` | kosong | Dev/test only; ditolak di production |
| `VITE_APP_NAME` | `notify` | Nama companion di perangkat tertaut WhatsApp |

### Audit UI � response feedback (toast)

- Panel pairing QR: error HTTP connect, event socket `error`, dan QR gagal render kini tampil sebagai toast; panel tetap menampilkan status generik + tombol "Coba lagi". State `message` di PairingPanel dihapus.

### Latency pengiriman: loop command engine terpisah + cache cek WA (2026-12-10)

Analisis DB batch 40+ pesan (2026-12-10) menunjukkan jeda antar `sent_at` 23–42 detik/pesan dengan fase `processing → sent` 15–30 detik. Perbaikan Fase 0–2 dari planning optimasi latency:

- **Loop engine dipisah**: `processCommands` kini berjalan di goroutine sendiri dengan ticker `ENGINE_POLL_INTERVAL` (default `1s`, rentang 100ms–30s, divalidasi di `internal/platform/config`), terpisah dari loop maintenance `step()` 5 detik (lease/pairing/reconnect/purge). `cmdCursor` hanya disentuh loop command.
- **Cache `IsOnWhatsApp`**: hasil positif di-cache in-memory per `(device_id, nomor)` selama 1 jam (maks. 4096 entri, stdlib saja); hasil negatif tidak di-cache. Entri dibuang saat client device di-drop (`Clients.Drop`/`DropExcept` → callback `onDrop`), termasuk jalur logout/purge.
- **Instrumentasi**: `handleSend` mencatat durasi `pickup_ms` (dari `device_bus_events.occurred_at`), `tenant_ms`, `ensure_ms`, `isonwa_ms`, `wa_cache_hit`, `build_ms`, `send_ms`, `finish_ms`, plus `DebugTimings` whatsmeow (`wa_lid_ms`, `wa_queue_ms`, `wa_devices_ms`, `wa_send_ms`, `wa_resp_ms`, `wa_retry_ms`). Tidak ada nomor telepon/isi pesan di log baru.
- Tidak ada perubahan skema DB, kontrak API, payload job, atau dependency Go (vendor tidak berubah).
- Guard in-flight: `handleSend` menandai device sebagai sedang mengirim; loop maintenance menunda disconnect/lease-free/`DropExcept` untuk device tersebut, dan `purgeSession` menunggu send selesai (maks. 30 detik) sebelum logout/hapus sesi. Shutdown engine menunggu command loop maks. 15 detik sebelum melepas lease.
- Verifikasi (Docker di WSL, `golang:1.26-alpine`, `-mod=vendor`): `gofmt -l` bersih; `go vet` whatsapp/config/cmd/engine lolos; `go test ./internal/... ./cmd/...` lolos (termasuk test unit cache, tracking send, dan batas `ENGINE_POLL_INTERVAL`); `go test -race -vet=off -p=1 ./internal/whatsapp/` lolos (vet bawaan mode race kehabisan memori di container saat mengompilasi proto whatsmeow). Integration test `backend/tests/` dan soak kirim 40 pesan ke nomor nyata **belum dijalankan** — dicek mandiri oleh pemilik. Detail planning: `.opencode/plan/perbaikan-lambat-pengiriman-wa.md`.

### Jeda Kirim Circuit Breaker (plan 09, 2026-12-12)

- Kolom baru `devices.send_paused_until` (migrasi `0014_send_pacing`), terekspos di API device sebagai `send_paused_until` (null bila tidak terjeda). Detail mekanisme breaker ada di 07-QUEUE.
- UI daftar Perangkat menampilkan badge warning **Terjeda (banyak gagal) � <sisa waktu>** (hitung mundur diperbarui tiap 30 detik, hilang otomatis saat jeda lewat) di samping badge status, pada baris desktop maupun kartu mobile. Event realtime `device.send_paused` men-patch cache daftar (`send_paused_until`) tanpa reload.
- Tidak ada aksi manual untuk membuka jeda: device pulih otomatis saat `send_paused_until` lewat dan satu kirim sukses mereset counter breaker.
