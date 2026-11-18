# Rencana — Gerbang Penerima: Broadcast Hanya untuk Kontak yang Sudah Dikenal

**Status:** Belum dikerjakan
**Revisi:** 2026-11-18
**Prasyarat:** Tidak ada.

Dokumen acuan: `docs/feat/04-MESSAGING.md`, `docs/feat/07-QUEUE.md`.

## 1. Tujuan

Menerapkan keputusan produk: **tidak mengirim ke nomor baru kecuali lewat menu percakapan yang manual**. Artinya: bulk/massal (broadcast) dan kirim via API hanya boleh ke nomor yang sudah memiliki percakapan (atau minimal sudah pernah dihubungi) pada device terpilih; pengiriman satu-satu manual dari halaman Percakapan tetap diizinkan ke nomor mana pun.

Angka & asumsi:

- Broadcast ke nomor yang belum pernah ada interaksi = jalan tercepat ke "Report + Block" → risiko ban seluruh device.
- Gerbang ditegakkan di **service layer** (bukan hanya UI) karena API key bisa dipakai di luar frontend.

## 2. Kondisi Saat Ini

| Area | Fakta |
|---|---|
| Broadcast | Menerima daftar nomor apa pun (manual/CSV); tidak ada cek pernah-dihubungi (`internal/broadcast/service.go`). |
| Compose manual | Menu Percakapan → "Pilih nomor" → "Nomor baru" → kirim (`ComposeMessageDialog.tsx`); jalur ini yang dikecualikan. |
| `POST /api/v1/messages` | Dipakai compose frontend (`useSendMessage`) dan bisa dipakai API key; tidak ada flag sumber. |
| Kontak | `contacts` diciptakan saat pesan dikirim/diterima; tidak ada flag "pernah dihubungi"/`do_not_contact`. |

## 3. Ruang Lingkup

| Masuk | Di luar |
|---|---|
| Validasi eligibility penerima broadcast (pernah ada percakapan tenant+device) | Opt-out keyword STOP (plan 34) |
| `POST /api/v1/messages` gated bila sumber bukan compose manual | Segmentasi kontak, groups/tags (plan 25) |
| Flag `source: "manual_compose"` pada payload kirim (hanya dipakai frontend compose) | Migrasi WhatsApp Business API |
| Ringkasan `eligible`/`skipped` saat broadcast dibuat + UI menampilkannya | Pengiriman massal nomor asing dalam bentuk apa pun |
| Audit penolakan | Perubahan skema tarif/billing |

## 4. Keputusan yang Perlu Dikonfirmasi

| # | Keputusan | Usulan |
|---|---|---|
| 1 | Definisi "dikenal" | Ada minimal 1 pesan (inbound atau outbound) pada conversation (tenant+device) dengan nomor itu. Paling ketat & sederhana. |
| 2 | Cakupan gate | `POST /broadcasts` selalu digate. `POST /messages` digate **kecuali** `source: "manual_compose"`. `Reply` otomatis lolos (berbasis conversation existing). `Resend` lolos (pesan pernah dikirim). |
| 3 | Nasib nomor tidak eligible | Di-skip per penerima dengan code `RECIPIENT_NOT_CONTACTED` (pola sama seperti `INVALID_PHONE`); jika **semua** tidak eligible → broadcast gagal `NO_ELIGIBLE_RECIPIENTS` (422). |
| 4 | Flag `source` | Field opsional `source` di `SendInput`/`SendMessage`, hanya nilai `manual_compose` yang mengecualikan gate. API key yang menyetel flag ini tetap tercatat di audit (tenant memilih sendiri). |
| 5 | Import CSV | Kolom baris tetap sama; nomor tidak eligible ditandai `skipped` di ringkasan, bukan menggagalkan seluruh broadcast. |
| 6 | Kirim ke diri sendiri / device sendiri | Lolos gate bila ada percakapan; jika belum pernah chat dengan device sendiri, disarankan kecualikan secara eksplisit di UI (opsional). |
| 7 | Eligibility per tenant vs per device | Per device yang dipilih + seluruh tenant? Usulan: **per tenant** (lebih longgar, masih dalam lingkup hubungan yang sama); jika ingin lebih ketat, ganti ke per device di keputusan ini. |

## 5. Migrasi Database

Tidak ada perubahan skema wajib (eligibility dihitung dari `conversations`/`messages`). Opsional performa: index `messages_tenant_phone` tidak perlu karena join lewat contacts → conversations → messages.

Jika keputusan 7 memilih cache flag: `contacts ADD COLUMN known_chat boolean` — **butuh izin skema saat eksekusi**; usulan default: tidak perlu.

## 6. Backend

### 6.1 `internal/messaging`
- Tambah `IsKnownRecipient(ctx, tx, tenantID, deviceID, phone) (bool, error)`: `SELECT EXISTS(SELECT 1 FROM contacts c JOIN conversations v ON ... JOIN messages m ON m.conversation_id = v.id WHERE c.tenant_id=$1 AND c.device_id=$2 AND c.phone_number=$3 AND (m.direction='inbound' OR m.direction='outbound'))`.
- `Send()`: jika `in.Source != "manual_compose"` dan nomor tidak dikenal → `ErrRecipientNotContacted`.
- `Reply()`/`Resend()`: bypass (sudah dikenal by construction).
- `SendInput.Source` (`"manual_compose"` | kosong).

### 6.2 `internal/broadcast`
- Di loop penerima: setelah `NormalizePhone`, panggil `IsKnownRecipient`; jika false → `InsertRecipient(status='skipped', failure_code='RECIPIENT_NOT_CONTACTED', failure_reason='Nomor belum pernah ada chat.')`, `skipped++`, continue.
- Jika `queued == 0` dan `skipped > 0` → broadcast `failed` + error `NO_ELIGIBLE_RECIPIENTS` (422) dengan ringkasan jumlah; audit `broadcast.create_rejected`.
- Respons sukses tetap berisi `skipped`; tambah field ringkasan (atau reuse) — koordinasikan dengan kontrak yang ada.

### 6.3 Audit & realtime
- Audit `broadcast.create` dan `broadcast.create_rejected`; event realtime `broadcast.progress` sudah ada — tampilkan `Skipped` (sudah ada di model).

## 7. Frontend
- Halaman Broadcast: tampilkan ringkasan setelah create — "X penerima diantrekan, Y dilewati (belum pernah chat)" — gunakan `skipped`/`queued` yang sudah ada.
- Detail broadcast → tab Penerima: badge **"Belum pernah chat"** untuk `RECIPIENT_NOT_CONTACTED`.
- Tooltip/notice di wizard: "Broadcast hanya ke nomor yang pernah berinteraksi. Untuk nomor baru, gunakan menu Percakapan → Pesan baru."
- Compose (`ComposeMessageDialog`): kirim `source: "manual_compose"` pada `POST /messages`.

## 8. Verifikasi
- Unit: `IsKnownRecipient` (ada pesan inbound/outbound → true; kontak tanpa pesan → false; beda device → false bila keputusan 7 per device).
- Integration test: broadcast campuran eligible/non-eligible → eligible diantrekan, non-eligible `skipped` + code benar; semua non-eligible → 422 `NO_ELIGIBLE_RECIPIENTS`; `POST /messages` tanpa source ke nomor asing → ditolak; dengan `source: "manual_compose"` → lolos; `Reply` tidak terpengaruh.
- Manual: coba compose nomor baru (lolos), coba broadcast nomor baru (dilewati/digagalkan), lihat toast & badge.
- `go vet ./...`, `go test ./...`, `npm run build`.

## 9. Acceptance Criteria
- [ ] Broadcast tidak lagi mengantrekan nomor yang belum pernah dihubungi.
- [ ] Compose manual dari menu Percakapan tetap bisa ke nomor baru.
- [ ] API key tanpa `source` ditolak untuk nomor asing; dengan `source: "manual_compose"` lolos dan teraudit.
- [ ] Ringkasan eligible/skipped tampil di UI.
- [ ] Tidak ada regresi pada `Reply`, `Resend`, `Outbound` yang sudah ada.
- [ ] `docs/feat/04-MESSAGING.md` diperbarui (aturan penerima).

## 10. Risiko
- Tenant lama dengan CSV besar mungkin menolak nomor historis; sediakan dokumentasi jelas + kode alasan di response.
- Query eligibility N penerima × 1 EXISTS: dengan index yang ada masih OK (≤1000 penerima).
- Flag `source` bisa disetel API key; ini disengaja (self-service) dan tercatat di audit — bukan batas keamanan mutlak.
- Definisi "dikenal" berbasis pesan memasukkan nomor yang pernah **kita** hubungi tanpa jawaban; konfirmasi keputusan 1, atau perketat ke inbound-only.
