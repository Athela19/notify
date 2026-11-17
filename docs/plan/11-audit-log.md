# Rencana — Audit Log Menyeluruh dan Halaman Audit

Dokumen acuan: `docs/CLAUDE.md`, `docs/ERD.md` (§3.18), `docs/feat/10-AUDIT-LOG.md`.

Status: selesai - audit aksi tulis, endpoint baca cursor/filter, UI tab Audit, unit/build lulus; integration dan verifikasi manual menunggu environment.
Prasyarat: plan 07 (`internal/audit`), plan 08/09/10 untuk aksi yang diaudit.

## 1. Tujuan

Menjadikan audit log bisa dibaca dan mencakup seluruh aksi penting, bukan hanya auth dan device.

Saat ini hanya `auth.*` dan `device.*` yang tercatat; messaging, broadcast, API key, webhook, dan perubahan workspace tidak. Tidak ada endpoint baca maupun UI.

## 2. Ruang Lingkup

| Masuk | Di luar |
|---|---|
| Cakupan audit untuk aksi tulis utama | Audit setiap request baca |
| Endpoint baca + filter + cursor | Ekspor CSV |
| Halaman/tab Audit | Retensi (plan 12) |
| Label aksi berbahasa Indonesia | Analitik audit |

## 3. Keputusan yang Perlu Dikonfirmasi

| # | Keputusan | Usulan |
|---|---|---|
| 1 | Lokasi UI | Tab "Audit" di halaman Settings |
| 2 | Siapa yang bisa membaca | Semua user terverifikasi dalam tenant |
| 3 | Penulisan audit | Best-effort setelah aksi sukses; tidak membatalkan aksi |
| 4 | Filter | `action`, `resource_type`, `actor_type`, rentang tanggal |
| 5 | Pagination | Cursor `(created_at, id)` |

## 4. Cakupan Aksi

| Modul | Action |
|---|---|
| Auth | `auth.register`, `auth.login`, `auth.logout`, `auth.refresh`, `auth.password_reset`, `auth.email_change`, `auth.session_revoke` |
| Device | `device.create`, `device.delete`, `device.connect`, `device.disconnect`, `device.logout`, `device.reconnect`, `device.deactivate`, `device.activate` |
| Messaging | `message.send`, `message.resend`, `message.reply` |
| Broadcast | `broadcast.create`, `broadcast.cancel` |
| Tenant | `tenant.update` |
| API Key | `apikey.create`, `apikey.revoke` |
| Webhook | `webhook.create`, `webhook.update`, `webhook.delete`, `webhook.rotate_secret`, `webhook.test`, `webhook.redeliver` |

Aturan:

- `actor_type` = `user`, `api_key`, atau `system`.
- `actor_id` diisi user/key ID; untuk sistem boleh kosong.
- `resource_id` diisi ID objek terkait.
- `reason` hanya untuk aksi yang butuh penjelasan (misalnya rotate secret).
- Jangan pernah menyimpan isi pesan, token, secret, atau password.

## 5. Backend

### 5.1 Penulisan

- Gunakan `audit.BestEffort` dari plan 07.
- Handler membangun `audit.Entry` dari request:

```go
func metaFrom(r *http.Request) (ip, requestID string)
```

- Untuk messaging dan broadcast, tulis setelah service sukses agar ID resource tersedia.
- Untuk aksi yang sudah berada dalam transaksi (device, tenant), tetap gunakan transaksi yang sama.
- Bila audit gagal, log warning dan lanjut; jangan mengembalikan error ke klien.

### 5.2 Endpoint baca

Tambahkan ke paket `internal/audit`:

| File | Isi |
|---|---|
| `repo.go` | `List(ctx, tenantID, Filter) ([]Log, error)` + cursor |
| `service.go` | validasi filter, batas limit |
| `auditapi/handler.go` | envelope + meta (dipisah agar tidak ada import cycle `auth` ↔ `audit`) |
| `auditapi/routes.go` | `GET /api/v1/audit-logs` |

Aturan query:

- Selalu `WHERE tenant_id = $1`; tenant dari konteks.
- Filter opsional digabung dengan `AND`.
- Cursor: `(created_at, id) < ($n, $n+1)`; urut `created_at DESC, id DESC`.
- `limit` default 50, maksimum 100.
- Rentang tanggal memakai RFC3339; `from > to` → `422 VALIDATION_ERROR`.
- Respons tidak memuat data sensitif.

### 5.3 Retensi

Penghapusan audit lama dilakukan oleh plan 12 (12 bulan), bukan di plan ini.

## 6. Kontrak API

| Method | Endpoint | Parameter |
|---|---|---|
| GET | `/api/v1/audit-logs` | `action`, `resource_type`, `actor_type`, `from`, `to`, `cursor`, `limit` |

Contoh respons:

```json
{
  "success": true,
  "data": {
    "logs": [
      {
        "id": "uuid",
        "actor_type": "user",
        "actor_id": "uuid",
        "action": "message.send",
        "resource_type": "message",
        "resource_id": "uuid",
        "ip": "103.20.1.5",
        "request_id": "req_...",
        "created_at": "2026-11-14T04:00:00Z"
      }
    ]
  },
  "meta": { "next_cursor": null }
}
```

## 7. Frontend

| File | Isi |
|---|---|
| `src/types/audit.ts` | `AuditLog`, filter |
| `src/services/audit.ts` | `list` |
| `src/hooks/useAuditLogs.ts` | infinite query |
| `src/components/settings/AuditCard.tsx` | filter + tabel + muat lebih banyak |
| `src/pages/Settings.tsx` | tambah tab Audit |

Perilaku UI:

- Wajib memakai shared `components/ui`: `PageHeader`, `FilterSelect`, `DataList`/`DataTable`, `Pagination`, `Badge`, `EmptyState`.
- Filter aksi/resource/actor/rentang tanggal di `PageHeader`, bukan di body list.
- Filter: aksi (select), tipe resource, aktor, rentang tanggal.
- Tabel: waktu, aktor, aksi, resource, IP.
- Label aksi dipetakan ke teks Indonesia (mis. `message.send` → "Kirim pesan").
- Klik baris membuka detail kecil berisi `request_id` dan `reason`.
- State kosong menjelaskan bahwa belum ada aktivitas yang tercatat.
- Muat lebih banyak memakai cursor.

## 8. Test dan Verifikasi

- Unit: pemetaan filter dan validasi tanggal.
- Integration: aksi kirim pesan menghasilkan baris `message.send` dengan `resource_id` benar.
- Integration: isolasi tenant — user tenant A tidak melihat log tenant B.
- Integration: cursor tidak mengulang atau melewatkan baris.
- Integration: filter aksi dan tanggal bekerja.
- Pastikan tidak ada isi pesan/secret di kolom mana pun.
- `go vet ./...`, `go test ./...`, `npm run build`.

## 9. Urutan Pengerjaan

1. Tambahkan penulisan audit per modul.
2. Repo/service/handler baca.
3. Hook + komponen UI.
4. Test isolasi dan cursor.
5. Dokumentasi `docs/feat/10-AUDIT-LOG.md`.

## 10. Risiko

- **Kebisingan**: audit hanya untuk aksi tulis penting, bukan setiap request.
- **Kegagalan audit**: jangan menggagalkan aksi bisnis.
- **Kebocoran data**: jangan simpan payload pesan; cukup ID dan metadata.
- **Volume**: index `(tenant_id, created_at DESC)` sudah ada; pantau pertumbuhan.

## 11. Definisi Selesai

- [x] Aksi tulis utama tercatat.
- [x] Endpoint baca dengan filter dan cursor berfungsi.
- [x] UI Audit tersedia dan hanya menampilkan data tenant sendiri.
- [x] Tidak ada data sensitif di audit.
- [x] Test dan build lulus.
- [ ] Integration test isolasi/cursor dan verifikasi manual browser (butuh `TEST_DATABASE_URL` serta API berjalan).

## 12. Follow-up

- Ekspor CSV.
- Peringatan aktivitas mencurigakan.
- Audit untuk aksi admin saat modul admin dibuat.
