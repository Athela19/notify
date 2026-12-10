# Rencana — Opt-out: STOP/BERHENTI Menghormati Penolakan Penerima

**Status:** Belum dikerjakan
**Revisi:** 2026-11-18
**Prasyarat:** [10-known-recipient-gate](./10-known-recipient-gate.md) (gerbang penerima) — dianjurkan, agar skip konsisten memakai pola yang sama.

Dokumen acuan: `docs/feat/04-MESSAGING.md`, `docs/feat/12-CONTACTS.md`, `docs/feat/04-MESSAGING.md`.

## 1. Tujuan

Menghormati orang yang ingin berhenti menerima pesan: keyword STOP/BERHENTI (dan sejenisnya) dari inbound menandai kontak `do_not_contact = true`; siaran & `POST /messages` melewati/menolak nomor tersebut; ada cara tenant melihat & mengaktifkan kembali.

Angka & asumsi:

- Penyebab ban #1 adalah "Report + Block". Semprotan tanpa opt-out = sinyal buruk bahkan ke nomor yang pernah chat.
- Auto-reply konfirmasi **satu kali** setelah opt-out diperbolehkan (standar industri); setelahnya tidak ada pesan apa pun ke nomor itu.

## 2. Kondisi Saat Ini

| Area | Fakta |
|---|---|
| Inbound | `internal/whatsapp/inbound.go` menyimpan pesan masuk & notifikasi `inbox.message`; tidak ada deteksi keyword opt-out. |
| Kontak | Tidak ada kolom `do_not_contact`; tidak ada tampilan opt-out. |
| Siaran | Akan mengecek eligibility (plan 10) tapi belum tahu "sudah opt-out". |
| Kirim manual | Compose ke nomor yang opt-out tidak dibedakan. |

## 3. Ruang Lingkup

| Masuk | Di luar |
|---|---|
| Kolom `contacts.do_not_contact` + `opted_out_at` | Web form opt-out / link preference center |
| Deteksi keyword di inbound (`STOP`, `BERHENTI`, `UNSUBSCRIBE`, `BATAL`) | Keyword custom per tenant |
| Set flag + audit + notifikasi realtime (opsional) | Auto-blacklist berdasarkan laporan |
| Siaran & `POST /messages` menolak nomor opt-out | Re-subscribe otomatis berbasis waktu |
| Tampilan status di kontak/percakapan + aksi "Aktifkan lagi" | Integrasi email/SMS opt-out |

## 4. Keputusan yang Perlu Dikonfirmasi

| # | Keputusan | Usulan |
|---|---|---|
| 1 | Keyword | `stop`, `berhenti`, `unsubscribe`, `batal`, `stop langganan` — dibandingkan setelah trim+lowercase, exact match seluruh pesan atau pesan = keyword saja? Usulan: **seluruh pesan** (bukan substring) untuk hindari false positive ("Saya mau stop di lampu merah" tidak boleh dianggap opt-out). |
| 2 | Auto-reply | Kirim 1 balasan: "Anda telah berhenti menerima pesan dari kami. Ketik START untuk bergabung lagi." — opsional, bisa dimatikan env `OPT_OUT_ACK=false`. |
| 3 | Re-subscribe | Keyword `START`/`LANJUT`/`MULAI` → `do_not_contact = false`. Konsisten dengan #1. |
| 4 | Efek ke pengiriman | Siaran: penerima opt-out → `skipped` code `OPT_OUT`. `POST /messages` (non-manual): error `OPT_OUT_CONTACT` (409). `manual_compose`: **tetap diizinkan** tapi UI menampilkan banner "Nomor ini sudah berhenti — kirim tetap mungkin" (keputusan produk? usulan: tetap boleh, tanggung jawab manusia). |
| 5 | Notifikasi tenant | Badge/unread biasa sudah cukup; tidak ada event khusus wajib. |
| 6 | Audit | `contact.opt_out` / `contact.opt_in`. |

## 5. Migrasi Database

File baru: `backend/migrations/0012_opt_out.sql` — nomor adalah usulan; pakai nomor pertama yang bebas setelah `0010_message_hidden.sql` saat eksekusi (plan 13 lama juga memakai `0012`). Butuh izin skema saat eksekusi.

```sql
ALTER TABLE contacts
    ADD COLUMN IF NOT EXISTS do_not_contact boolean NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS opted_out_at timestamptz;

CREATE INDEX IF NOT EXISTS contacts_tenant_optout_idx
    ON contacts (tenant_id) WHERE do_not_contact;
```

## 6. Backend

### 6.1 Inbound (`internal/whatsapp/inbound.go` / `handleMessage`)
- Setelah pesan inbound teks diekstrak: normalisasi (trim, lowercase); jika exact-match keyword opt-out → update kontak (`do_not_contact = true, opted_out_at = now()`), audit, opsional kirim ack, skip normal inbound storage? **Tetap simpan pesannya** (transparansi), hanya flag saja.
- Keyword opt-in → flag false.
- Event realtime `contact.opt_out` opsional untuk badge.

### 6.2 Messaging & siaran
- `EnqueueInTx`/`Send`: cek kontak opt-out → untuk siaran: `skipped` `OPT_OUT`; untuk send biasa: `ErrOptOutContact` (`OPT_OUT_CONTACT`, 409) kecuali `source = manual_compose` (diizinkan, tetap teraudit).
- Konsisten dengan pola gate plan 10.

### 6.3 Kontak API (minimal)
- `GET /contacts/:id` (atau yang sudah ada) menyertakan `do_not_contact`, `opted_out_at`.
- Endpoint kecil atau reuse update kontak: tombol "Aktifkan lagi" → audit `contact.opt_in`.

## 7. Frontend
- Percakapan/daftar kontak: badge **"Berhenti"** (merah lembut) untuk kontak opt-out; peringatan di compose.
- Tombol "Aktifkan lagi" (konfirmasi dialog) di detail kontak/percakapan.
- Ringkasan siaran: penerima opt-out masuk kategori `skipped` (reuse UI plan 10).

## 8. Verifikasi
- Unit: matcher keyword (exact match, trim/lowercase, false positive seperti "stopin").
- Integration: kirim "STOP" → flag terisi + ack terkirim; siaran ke nomor itu → skipped `OPT_OUT`; `POST /messages` non-manual → 409 `OPT_OUT_CONTACT`; "START" → flag reset; siaran normal.
- Manual: kirim STOP dari device uji → badge tampil; coba compose manual → banner; siaran → tidak terkirim ke nomor itu.
- `go vet ./...`, `go test ./...`, `npm run build`.

## 9. Acceptance Criteria
- [ ] Keyword opt-out/in dikenali dengan exact match.
- [ ] Kontak opt-out dilewati siaran dengan alasan `OPT_OUT`.
- [ ] Kirim API (non-manual) ke kontak opt-out ditolak 409.
- [ ] Compose manual menampilkan peringatan, tetap bisa kirim.
- [ ] Audit `contact.opt_out`/`contact.opt_in` tercatat.
- [ ] `docs/feat/04-MESSAGING.md` & `docs/feat/12-CONTACTS.md` diperbarui.

## 10. Risiko
- False positive keyword: exact match + trim meminimalkan; tetap ada kemungkinan orang mengetik "STOP" bercanda — re-subscribe tersedia.
- Auto-reply ack bisa dianggap pesan tambahan ke yang menolak; matikan via `OPT_OUT_ACK=false` bila diperlukan.
- Keyword non-Inggris ("berhenti") terbatas pada bahasa yang didukung; perluasan = keputusan tenant.
- Race: opt-out saat siaran berjalan → penerima bisa tetap terkirim sebelum flag terbaca; mitigasi: cek opt-out lagi saat job diworker sebelum `IsOnWhatsApp` (disarankan, biaya 1 query).
