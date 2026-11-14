# Rencana — Media Masuk (Unduh dan Simpan)

Dokumen acuan: `docs/CLAUDE.md`, `docs/TRD.md` (§3.12–3.13), `docs/ERD.md` (§3.4), `docs/feat/04-MESSAGING.md`, `docs/AGENT.md` (§5).

Status: belum dikerjakan.
Prasyarat: plan 04 (endpoint media + paket `internal/media`).

## 1. Tujuan

Menyimpan media yang dikirim pelanggan sehingga riwayat percakapan tidak kehilangan konteks.

Saat ini `whatsapp/inbound.go` hanya menyimpan `{"note": "image", "text": caption}`. File tidak pernah diunduh dan tidak bisa ditampilkan.

## 2. Ruang Lingkup

| Masuk | Di luar |
|---|---|
| Unduh image, document, video, audio | Sticker, location, kontak, polling |
| Batas ukuran 16 MB | Transkripsi audio / thumbnail video |
| Simpan path relatif + mime + nama | Enkripsi media di disk |
| Fallback saat unduhan gagal | Retensi file (plan 12) |
| Tampilan di UI (plan 04) | Media dari pesan yang dihapus |

## 3. Keputusan yang Perlu Dikonfirmasi

| # | Keputusan | Usulan |
|---|---|---|
| 1 | Ukuran maksimum | 16 MB, sama dengan media keluar |
| 2 | Unduhan gagal | Tetap simpan pesan dengan `media_error`, jangan dibuang |
| 3 | Nama file | Nama asli untuk dokumen; untuk media lain `<type>_<message_id>.<ext>` |
| 4 | Lokasi | `MEDIA_DIR/<tenant_id>/inbound_<timestamp>_<nama>` |
| 5 | Sinkronisasi disk | Volume Compose yang sama untuk api, worker, engine (sudah ada) |

## 4. Backend

### 4.1 Unduh media

File baru: `backend/internal/whatsapp/media.go` (hanya modul ini yang boleh menyentuh `whatsmeow`).

- `downloadInbound(ctx, cli *whatsmeow.Client, evt *events.Message) (mediaRef, error)`.
- Gunakan `cli.Download(ctx, evt.Message)`; hasil berupa byte.
- Tentukan mime dari pesan:
  - `GetImageMessage().GetMimetype()`
  - `GetDocumentMessage().GetMimetype()` + `GetFileName()`
  - `GetVideoMessage().GetMimetype()`
  - `GetAudioMessage().GetMimetype()`
- Tentukan ekstensi dari tabel mime → ext; fallback `bin`.
- Tolak bila `len(data) > 16 << 20`.
- Simpan lewat `media.SaveReader`, kembalikan path relatif, mime, nama, ukuran.
- Jangan mencatat isi file atau caption ke log.

### 4.2 Integrasi ke `handleMessage`

File: `backend/internal/whatsapp/inbound.go`.

- Ubah `extractContent` menjadi mengembalikan deskriptor media:

```go
type mediaHint struct {
    Kind string // image, document, video, audio
    Mime string
    Name string
}

type inboundContent struct {
    Type    string
    Content map[string]any
    Media   *mediaHint
}
```

- Alur baru:
  1. Tentukan tipe dan konten seperti sekarang.
  2. Jika ada media, ambil client dengan `e.clients.Get(deviceID)`.
  3. Unduh dan simpan.
  4. Tambahkan `media_path`, `media_mime`, `media_name`, `media_size` ke `content`.
  5. Bila unduhan gagal: tambahkan `media_error` (`download_failed`, `too_large`, `unavailable`) dan lanjut menyimpan pesan.
- `SaveInbound` tidak berubah; `content` tetap `jsonb`.

### 4.3 Konfigurasi dan dokumentasi

- `MEDIA_DIR` sudah dipakai API dan Compose; tambahkan ke tabel environment `docs/AGENT.md` §5 (saat ini belum terdokumentasi).
- Pastikan `engine`, `worker`, dan `api` memakai volume yang sama di Compose.
- Tambahkan catatan izin direktori (`0750`) dan kepemilikan file (`0640`) di `docs/feat/04-MESSAGING.md`.

## 5. Test dan Verifikasi

- Unit: pemetaan mime → ekstensi, sanitasi nama, penolakan ukuran > 16 MB.
- Unit: `extractContent` untuk image/document/video/audio menghasilkan tipe dan konten yang benar.
- Integration/DB: `SaveInbound` dengan media menyimpan field `media_*` dan tetap menyimpan caption.
- Manual (device nyata): kirim gambar, dokumen, video pendek, voice note → muncul di UI; matikan akses file untuk menguji fallback.
- `go vet ./...`, `go test ./...`.

## 6. Urutan Pengerjaan

1. Pastikan paket `internal/media` dari plan 04 tersedia.
2. Fungsi unduh + unit test.
3. Integrasi `handleMessage` + fallback.
4. Dokumentasi environment.
5. Uji manual dengan device.

## 7. Risiko

- **Disk penuh**: media masuk menambah pemakaian disk; retensi (plan 12) wajib menyertakan file.
- **Blocking event handler**: unduhan berjalan di goroutine event WhatsApp. Batasi ukuran dan pertimbangkan timeout; jangan menahan event lain terlalu lama.
- **Nama file berbahaya**: selalu sanitasi dan jangan gunakan nama dari pengirim sebagai path langsung.
- **Duplikasi pesan**: `SaveInbound` sudah idempoten lewat `provider_message_id`; unduhan bisa terjadi sebelum insert gagal. Terima file yatim, bersihkan lewat retensi.

## 8. Definisi Selesai

- [ ] Media masuk tersimpan dan tampil di UI.
- [ ] Caption tetap tersimpan.
- [ ] Unduhan gagal tidak menghilangkan pesan.
- [ ] Batas ukuran dan sanitasi nama teruji.
- [ ] `MEDIA_DIR` terdokumentasi.
- [ ] Test dan build lulus.

## 9. Follow-up

- Thumbnail dan kompresi gambar.
- Dukungan sticker dan location.
- Pembersihan file yatim secara berkala.
