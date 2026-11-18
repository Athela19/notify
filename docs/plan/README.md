# Plan — Antrian Kerja Belum Dieksekusi

Folder ini hanya berisi **rencana yang belum dikerjakan**.

## Aturan

1. Setiap file `NN-nama.md` adalah satu unit kerja yang bisa dieksekusi end-to-end.
2. Nomor `NN` menandai urutan: kerjakan yang lebih kecil dulu; plan berikutnya boleh mengasumsikan plan sebelumnya sudah selesai.
3. Setelah plan selesai dan tercatat di `docs/feat/`, **hapus atau pindahkan** file plan dari folder ini agar isi folder = backlog aktif saja. Menyimpan file lama sebagai referensi historis diperbolehkan selama tidak dimasukkan ke antrian aktif.
4. Jangan menambah dependensi baru kecuali plan menyebutkannya secara eksplisit dan alasan jelas.
5. Perubahan skema DB tetap butuh izin eksplisit saat eksekusi (lihat `CLAUDE.md`).

## Antrian saat ini

| No | Plan | Fokus | Prasyarat |
|---|---|---|---|
| 14 | [swagger](./14-swagger.md) | OpenAPI 3.1 + Swagger UI | 16, 23 |
| 15 | [audit-code](./15-audit-code.md) | Audit keamanan, performa, standardisasi | — |
| 16 | [usage-limits](./16-usage-limits.md) | Limit paket, rate limit terdistribusi, konfigurasi harga Rp.500/pesan | — |
| 17 | [admin-console](./17-admin-console.md) | Super admin: tenant, device, antrean, limit, harga, audit | 16 |
| 18 | [broadcast-scheduler](./18-broadcast-scheduler.md) | Broadcast terjadwal | — |
| 19 | [in-app-notifications](./19-in-app-notifications.md) | Notifikasi in-app + badge realtime | — |
| 20 | [app-shell-enhancements](./20-app-shell-enhancements.md) | Global search, sidebar collapsed, dark mode | 14 (tautan dokumentasi) |
| 21 | [account-privacy](./21-account-privacy.md) | Ekspor dan hapus akun | 22 (opsional) |
| 22 | [multi-user-tenant](./22-multi-user-tenant.md) | Anggota tenant, undangan, role | 17 (opsional) |
| 23 | [dashboard-cost-card](./23-dashboard-cost-card.md) | Total Pengeluaran = pesan outbound × Rp.500 | 16 |
| 24 | [feature-map](./24-feature-map.md) | Peta 15 modul kompetitor → kode/plan/feat docs (bukan eksekusi) | — |
| 25 | [contact-management](./25-contact-management.md) | Kontak: CRUD, CSV import/export, groups/tags/custom fields | — |
| 26 | [multi-cs](./26-multi-cs.md) | Assignment, transfer, departemen, internal notes, performa CS | 22 |
| 27 | [campaign-drip](./27-campaign-drip.md) | Campaign builder, drip, follow-up, segmentasi | 25, 18 |
| 28 | [automation-chatbot](./28-automation-chatbot.md) | Autoreply keyword, jadwal aktif, offline reply | — |
| 29 | [message-reports](./29-message-reports.md) | Laporan sent/delivered/read/failed + ekspor CSV | — |
| 30 | [chat-widget](./30-chat-widget.md) | Widget website (fase 1: click-to-chat + analytics) | 26 (multi-agent; fase lanjutan) |
| 31 | [billing-subscription](./31-billing-subscription.md) | Metering → paket & pembayaran (fase 2 menunggu keputusan bisnis) | 16, 23 |
| 32 | [anti-ban-pacing](./32-anti-ban-pacing.md) | Pacing per device + jitter, sebaran `run_at`, circuit breaker, cache WA-check & upload media | — |
| 33 | [known-recipient-gate](./33-known-recipient-gate.md) | Broadcast & `POST /messages` hanya ke kontak yang pernah chat; compose manual dikecualikan | — |
| 34 | [opt-out](./34-opt-out.md) | Keyword STOP/BERHENTI → `do_not_contact`; skip broadcast & kirim API | 33 (dianjurkan) |

Ketergantungan penting:

- **16 → 17, 16 → 23**: admin memakai konfigurasi limit/harga dari plan 16; kartu Total Pengeluaran memakai resolver harga yang sama.
- **16 → 23 → 14**: 14 dikerjakan terakhir agar kontrak `GET /usage` (plan 23) final saat spec ditulis; stage A spec dulu, stage B Swagger UI.
- **14 → 20**: item navigasi Dokumentasi API baru ditampilkan setelah Swagger UI tersedia.
- **22 → 26 → 30**: multi-user (22) → multi-CS (26) → multi-agent widget (30 fase lanjutan).
- **25 → 27 → (28)**: contacts memasok segmentasi untuk campaign drip; automation (28) independen, boleh kapan pun.
- **18 → 27**: campaign runner memakai mesin waktu scheduler broadcast.
- **32 → 33 → 34**: pacing (32) berdiri sendiri; gerbang penerima (33) berdiri sendiri; opt-out (34) memakai pola skip yang sama dengan 33. 33/34 tidak boleh dijalankan sebelum keputusan produk "kirim ke orang baru" dicabut.
- **32 → 18 (opsional)**: broadcast terjadwal mendapat manfaat pacing yang sama; scheduler mem-broadacast dengan `run_at` yang sudah tersebar tetap aman.
- **17 → 22**: penetapan role `super_admin` dan guard admin dipakai sebagai acuan role tenant.
- **22 → 21**: jika tenant punya banyak user, hapus akun harus menangani transfer ownership.
- **18 + 23**: broadcast terjadwal tetap menghitung biaya Rp.500/pesan saat dieksekusi.
- **24 (feature-map)**: dokumen peta 15 modul kompetitor; bukan menunggu atau mengunci urutan eksekusi.

**Keputusan produk (2026-11-18):** kuota harian outbound dibatalkan. Pemakaian dihitung sebagai Rp.500 per pesan outbound; tidak ada `DAILY_LIMIT_EXCEEDED`.

**Keputusan produk (2026-11-18):** tidak mengirim ke nomor baru kecuali dari menu percakapan (compose manual satu-satu). Broadcast/massal hanya ke nomor yang sudah pernah ada interaksi (plan 33). Untuk menjangkau nomor asing: tidak didukung; jalur resmi = WhatsApp Business API (di luar scope).

## Sinkronisasi dokumen

Dokumen berikut masih tidak sesuai kode dan perlu diperbarui saat plan terkait dikerjakan:

| Dokumen | Masalah | Dikerjakan di |
|---|---|---|
| `AGENT.md` §2 | Menyebut `worker`/`engine`/`dispatcher` placeholder | 05/10 |
| `AGENT.md` §5 | Belum memuat `MEDIA_DIR` dan variabel retensi | 06/12 |
| `AGENT.md` §8 | Tabel fase belum mencerminkan modul baru | setelah 13 |
| `docs/feat/03-DEVICE.md` | Menyebut webhook `device.*` ditunda, padahal sudah diimplementasikan | sinkronisasi cepat |
| `docs/feat/07-QUEUE.md` | Menyebut webhook delivery jobs belum ada, padahal dispatcher sudah berjalan | sinkronisasi cepat |
| `docs/feat/08-RATE-LIMIT.md` | Menyebut kuota harian 500/hari dan rate limit API key belum ada; keputusan revisi: kuota harian dibatalkan, diganti Rp.500/pesan, rate limit API key 120/menit | 16/23 |
| `docs/feat/10-AUDIT-LOG.md` | Menyebut retensi 12 bulan belum aktif, padahal job retensi sudah berjalan | sinkronisasi cepat |
| `docs/feat/11-APP-SHELL.md` | Checklist API Keys/Webhooks belum dicentang padahal restyle selesai | sinkronisasi cepat |
| `docs/feat/02-DASHBOARD.md` | Menyebut limit outbound harian 500 dan kartu Total Pengeluaran placeholder; keputusan revisi: tampilkan pengeluaran Rp.500/pesan | 23 |
| `PRD.md` navigasi | API Documentation tidak ada di sidebar | 14/20 |
| `docs/feat/12-CONTACTS.md` s/d `docs/feat/23-MULTI-USER.md` | Stub baru status “Belum diimplementasikan”; diisi penuh saat plan 25–31/14/19/21/22 dikerjakan | masing-masing plan |
| `docs/feat/04-MESSAGING.md`, `docs/feat/07-QUEUE.md`, `docs/feat/03-DEVICE.md` | Batas `maxRecipients`, antrean, dan pacing berubah | 32, 33, 34 |
| `README.md` (baris limit 500/1000) | Limit broadcast/antrean & aturan gerbang penerima berubah | 32, 33 |
| `docs/plan/24-feature-map.md` | Peta 15 modul; perbarui status di tabel "Ringkasan 15 modul" setiap plan terkait ditutup | setiap penutupan plan |

## Selesai (dihapus dari antrian)

Plan 05–13 yang masih berada di folder ini sudah selesai dan disimpan sebagai referensi historis.

- Plan 01 Device CRUD — lihat `docs/feat/03-DEVICE.md`
- Plan 02 WhatsApp engine/store — lihat `docs/feat/03-DEVICE.md`
- Plan 03 Pairing QR — lihat `docs/feat/03-DEVICE.md`
- Plan 04 Messages history, detail, resend, media — lihat `docs/feat/04-MESSAGING.md`

**Selesai (lifecycle Devices):** disconnect, logout, deactivate/activate, hapus session saat logout/delete — lihat `docs/feat/03-DEVICE.md`

**Selesai (Messaging MVP):** kirim/terima teks, queue/worker, Messages chat + Broadcast UI — lihat `docs/feat/04-MESSAGING.md` dan `docs/feat/07-QUEUE.md`

**Selesai (Broadcast MVP):** multi-nomor/CSV/file, progress, cancel — lihat `docs/feat/04-MESSAGING.md`
