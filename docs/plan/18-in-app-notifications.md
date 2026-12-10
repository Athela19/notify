# Rencana — Notifikasi In-App

**Status:** Belum dikerjakan
**Revisi:** 2026-11-18
**Prasyarat:** Tidak ada. Realtime WebSocket tenant sudah tersedia.

Dokumen acuan: `docs/PRD.md`, `docs/DESIGN.md` (§9), `docs/feat/11-APP-SHELL.md`, `docs/feat/03-DEVICE.md`, `docs/feat/06-WEBHOOK.md`.

## 1. Tujuan

Mengganti ikon bel placeholder di header dengan pusat notifikasi in-app: daftar notifikasi, badge unread, tandai dibaca, dan update realtime untuk kejadian penting tenant.

## 2. Kondisi Saat Ini

| Area | Fakta |
|---|---|
| UI | Ikon bel di header hanya placeholder; belum ada dropdown/panel. |
| Model | Belum ada tabel notifikasi. |
| API | Belum ada endpoint notifikasi. |
| Realtime | WebSocket tenant `/api/v1/realtime/ws` sudah dipakai Devices + Siaran. |
| Event | Device status, siaran, dan webhook sudah punya sumber data; biaya per pesan dihitung di plan 04. |

## 3. Ruang Lingkup

| Masuk | Di luar |
|---|---|
| Tabel `notifications` per user | Email/push notification |
| API list, unread count, mark read, mark all | Preferensi notifikasi per event (fase berikut) |
| Badge unread di header | Notifikasi lintas tenant |
| Panel/dropdown notifikasi + navigasi ke resource | Notifikasi untuk super admin |
| Realtime `notification.created` | Retensi notifikasi (ikut kebijakan retensi) |
| Sumber event awal: device, siaran, webhook, biaya | Notifikasi chat per pesan |

## 4. Keputusan yang Perlu Dikonfirmasi

| # | Keputusan | Usulan |
|---|---|---|
| 1 | Penerima | Per user (`user_id`), bukan per tenant, agar badge akurat. |
| 2 | Event awal | `device.connected`, `device.disconnected`, `device.logged_out`, `device.error`, `broadcast.completed`, `broadcast.failed`, `webhook.disabled`, `billing.cost_milestone` (opsional). |
| 3 | Deduplikasi | Unique `(user_id, type, resource_id, day)` untuk event berulang seperti biaya/kuota bulanan. |
| 4 | Badge | Maksimum 99+; polling ringan sebagai fallback bila WS putus. |
| 5 | Retensi | Ikut job retensi; usulan 90 hari. |
| 6 | Mark read | Per item dan semua sekaligus. |
| 7 | Bahasa | Pesan disimpan sebagai tipe + metadata; teks dirender di frontend agar konsisten. |

## 5. Migrasi Database

File baru: `backend/migrations/0011_notifications.sql` — nomor usulan; pakai nomor pertama yang bebas setelah `0010_message_hidden.sql` saat eksekusi (butuh izin skema).

```sql
CREATE TABLE IF NOT EXISTS notifications (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   uuid NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    type        text NOT NULL,
    resource_type text,
    resource_id text,
    payload     jsonb NOT NULL DEFAULT '{}'::jsonb,
    read_at     timestamptz,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS notifications_user_unread_idx
    ON notifications (user_id, created_at DESC)
    WHERE read_at IS NULL;

CREATE INDEX IF NOT EXISTS notifications_user_all_idx
    ON notifications (user_id, created_at DESC);
```

## 6. Backend

### 6.1 Paket `internal/notification`

| File | Isi |
|---|---|
| `model.go` | `Notification`, `CreateInput`, `ListFilter` |
| `repo.go` | Insert, list cursor, unread count, mark read |
| `service.go` | Fan-out ke user tenant, deduplikasi, batas |
| `handler.go` | Endpoint + envelope |
| `routes.go` | Route `/api/v1/notifications*` |

### 6.2 Endpoint

| Method | Endpoint | Deskripsi |
|---|---|---|
| GET | `/api/v1/notifications` | Cursor `created_at,id`; filter `unread` |
| GET | `/api/v1/notifications/unread-count` | Jumlah unread |
| POST | `/api/v1/notifications/:id/read` | Tandai satu |
| POST | `/api/v1/notifications/read-all` | Tandai semua |

Semua endpoint tenant-scoped dan hanya untuk user yang login.

### 6.3 Integrasi event

- Buat helper `notification.Notify(ctx, tenantID, type, resource, payload)`.
- Panggil dari service device/siaran/webhook/usage setelah transaksi sukses.
- Jangan menggagalkan operasi utama jika pembuatan notifikasi gagal; log `warn`.
- Kirim realtime `notification.created` ke user terkait lewat hub yang sudah ada.
- Audit tidak perlu per notifikasi; cukup log terstruktur.

### 6.4 Retensi

- Tambah `Retention.NotificationsDays` (default 90) di config dan job retensi yang sudah berjalan di `internal/retention` (dijalankan `worker`, env `RETENTION_*`).

## 7. Frontend

- Header: tombol bel dengan badge unread; klik membuka panel/dropdown.
- Panel:
  - Daftar 20 terbaru, “Tandai semua dibaca”, tautan ke resource.
  - Empty state “Belum ada notifikasi”.
  - Skeleton saat memuat.
  - Infinite scroll atau tombol “Muat lebih banyak”.
- Realtime: saat `notification.created`, tambah ke cache dan naikkan badge; fallback polling 60 detik.
- Toast tetap dipakai untuk respons aksi; notifikasi in-app untuk kejadian asinkron.
- Mobile: panel menjadi sheet/dialog penuh yang tetap center sesuai aturan `Dialog`.

## 8. Verifikasi

- Unit test deduplikasi dan pembuatan notifikasi per user.
- Integration test:
  - Device disconnect membuat notifikasi unread.
  - Mark read menurunkan badge.
  - User tenant lain tidak melihat notifikasi.
  - Realtime terkirim ke user yang tepat.
  - Retensi menghapus notifikasi lama.
- Manual: badge, panel, navigasi, mobile.
- `go vet ./...`, `go test ./...`, `npm run build`.

## 9. Acceptance Criteria

- [ ] Bel notifikasi menampilkan jumlah unread.
- [ ] Daftar notifikasi dapat dibuka dan dipaginasi.
- [ ] Notifikasi dapat ditandai dibaca (satu/semua).
- [ ] Notifikasi baru muncul realtime tanpa refresh.
- [ ] Notifikasi terisolasi per tenant/user.
- [ ] Event device, siaran, webhook, dan (opsional) biaya tercakup.
- [ ] `docs/feat/21-NOTIFICATIONS.md` diperbarui penuh; `docs/feat/11-APP-SHELL.md` diperbarui (bel + badge di shell).

## 10. Risiko

- Fan-out ke banyak user dapat membebani DB; batasi jumlah user per tenant saat ini.
- Notifikasi berulang dapat membanjiri UI; deduplikasi wajib.
- Realtime putus harus fallback tanpa membuat badge salah.
