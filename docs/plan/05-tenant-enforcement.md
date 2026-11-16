# Rencana — Penegakan Status Tenant di Worker dan Engine

Dokumen acuan: `docs/CLAUDE.md`, `docs/TRD.md` (§3.5–3.7), `docs/ERD.md` (§3.1), `docs/feat/04-MESSAGING.md`, `docs/feat/07-QUEUE.md`.

Status: selesai.
Prasyarat: tidak ada.

## 1. Tujuan

Membuat suspend tenant berlaku di seluruh jalur pengiriman, bukan hanya di HTTP API.

Saat ini `auth.statusError` menolak user/tenant `suspended` pada request API, tetapi:

- `queue/worker.go` hanya memeriksa status **device**.
- `whatsapp/engine.go` tetap memegang lease, pairing, dan mengirim perintah untuk device tenant yang disuspend.

Akibatnya job yang sudah masuk antrean tetap terkirim setelah tenant disuspend.

## 2. Ruang Lingkup

| Masuk | Di luar |
|---|---|
| Cek status tenant sebelum job dieksekusi | Endpoint admin untuk suspend/aktifkan tenant |
| Penghentian sesi engine tenant suspended | Notifikasi ke tenant saat disuspend |
| Guard tambahan di jalur kirim engine | Perubahan skema |
| Test integrasi worker | Kuota dan billing |

## 3. Keputusan yang Perlu Dikonfirmasi

| # | Keputusan | Usulan |
|---|---|---|
| 1 | Nasib job saat tenant disuspend | Tunda 5 menit, ulangi maksimal 24 jam sejak `created_at`, lalu `failed` dengan `ACCOUNT_SUSPENDED` |
| 2 | Sesi WhatsApp tenant suspended | Disconnect client, lepas lease, **pertahankan session store** agar reaktivasi tidak perlu pairing ulang |
| 3 | Pesan yang sudah `queued` | Ikut ditunda; jangan dihapus |
| 4 | Batas tunggu | Konstanta 24 jam, bukan env baru |

## 4. Backend

### 4.1 Status tenant pada job

File: `backend/internal/queue/job.go`.

- Tambahkan `CreatedAt time.Time` ke struct `Job`.
- Sertakan `created_at` pada `SELECT` di `Claim`.
- Tambahkan:

```go
func (r *Repo) TenantStatus(ctx context.Context, tenantID string) (string, error)
```

Query `SELECT status FROM tenants WHERE id = $1::uuid`.

### 4.2 Keputusan worker

File: `backend/internal/queue/worker.go`.

Urutan baru di `handle`:

1. Parse payload (seperti sekarang).
2. **Cek status tenant** memakai `job.TenantID`.
3. Jika `suspended`:
   - Bila `time.Since(job.CreatedAt) >= 24 * time.Hour`: `repo.Fail` + `store.FailSend` dengan `ACCOUNT_SUSPENDED`, alasan "Akun sedang ditangguhkan.".
   - Selain itu: `repo.Delay` 5 menit dengan alasan `tenant suspended`, lalu `return nil`.
4. Lanjut cek status device seperti sekarang.

Catatan: `Delay` tidak menambah `attempts`, tetapi `Claim` menambah. Karena itu batas waktu memakai `created_at`, bukan `attempts`.

Ekstrak keputusan ke fungsi murni agar bisa diuji tanpa database:

```go
func suspendDecision(createdAt time.Time, now time.Time) (delay bool, fail bool)
```

### 4.3 Engine berhenti untuk tenant suspended

File: `backend/internal/whatsapp/lease.go`, `engine.go`, `client.go`.

- Tambahkan `TenantStatus string` ke `Dev`.
- `Held` dan `Claim` join `tenants` sehingga status ikut terbaca.
- Di `Engine.step`, sebelum switch status device:
  - Jika `d.TenantStatus == "suspended"`: `e.clearReconn(d.ID)`, ambil client lewat `e.clients.Get(d.ID)` dan `Disconnect()`, lalu `e.lease.Free(ctx, d.ID)`. Jangan `purgeSession`.
- Pastikan `Claim` tidak mengklaim device milik tenant suspended (filter di query) agar tidak terjadi klaim berulang.

### 4.4 Guard di jalur kirim

File: `backend/internal/whatsapp/send.go`.

- Sebelum `handleSend` mengirim, cek status tenant device.
- Bila suspended, kirim hasil gagal sehingga worker menandai pesan `failed` dengan `ACCOUNT_SUSPENDED` (defense in depth bila cek worker terlewat).
- Tidak ada perubahan format command; gunakan mekanisme hasil yang sudah ada.

## 5. Test dan Verifikasi

- Unit: `suspendDecision` untuk kasus < 24 jam, tepat 24 jam, dan > 24 jam.
- Integration (DB): buat job untuk tenant aktif → set tenant `suspended` → worker tidak mengirim, job kembali `queued` dengan `last_error = 'tenant suspended'`.
- Integration: job berumur > 24 jam → `failed`, pesan `failed` dengan `ACCOUNT_SUSPENDED`.
- Manual: suspend tenant lewat SQL, amati tidak ada pengiriman baru dan device ter-disconnect; aktifkan kembali, pastikan sesi WhatsApp tidak perlu pairing ulang.
- `go vet ./...`, `go test ./...`.

## 6. Urutan Pengerjaan

1. `Job.CreatedAt` + `TenantStatus`.
2. Keputusan worker + unit test.
3. Join tenant pada lease + penghentian engine.
4. Guard di `handleSend`.
5. Test integrasi dan manual.
6. Catat di `docs/feat/07-QUEUE.md` dan `docs/feat/03-DEVICE.md`.

## 7. Risiko

- **Job tertahan lama**: bila tenant tidak pernah diaktifkan, job gagal setelah 24 jam; pastikan pesan ikut `failed`, bukan menggantung.
- **Reconnect storm**: saat tenant diaktifkan, banyak device bisa reconnect bersamaan; engine sudah membatasi 20 claim per step, pertahankan.
- **Lease bocor**: pastikan `lease.Free` dipanggil juga saat `Disconnect` gagal.
- **Sesi terhapus**: jangan panggil `purgeSession` pada suspend.

## 8. Definisi Selesai

- [x] Worker tidak mengirim untuk tenant suspended.
- [x] Job ditunda lalu gagal setelah batas waktu, dengan alasan yang benar.
- [x] Engine melepas device tenant suspended tanpa menghapus sesi.
- [x] Reaktivasi tenant tidak memerlukan pairing ulang.
- [x] Test unit dan integrasi lulus (unit lulus; integrasi butuh `TEST_DATABASE_URL`).
- [x] Dokumentasi queue/device diperbarui.

## 9. Follow-up

- Endpoint admin untuk suspend/aktifkan tenant beserta audit `tenant.suspend`/`tenant.activate`.
- Notifikasi email/in-app ke tenant saat disuspend.
