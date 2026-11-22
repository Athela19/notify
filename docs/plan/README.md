# Plan — Antrian Kerja Belum Dieksekusi

Folder ini hanya berisi **rencana yang belum dikerjakan**. Nomor plan menunjukkan **urutan eksekusi**: kerjakan nomor terkecil lebih dulu, dengan tetap menghormati prasyarat yang tercantum.

## Aturan

1. Setiap file `NN-nama.md` adalah satu unit kerja yang bisa dieksekusi end-to-end.
2. Nomor `NN` menandai prioritas eksekusi: kerjakan yang lebih kecil dulu; plan berikutnya boleh mengasumsikan plan sebelumnya sudah selesai.
3. Jika prasyarat belum selesai, plan boleh ditunda lalu lanjut ke nomor berikutnya yang tidak terblokir.
4. Setelah plan selesai dan tercatat di `docs/feat/`, **hapus atau pindahkan** file plan dari folder ini agar isi folder = backlog aktif saja. Menyimpan file lama sebagai referensi historis diperbolehkan selama tidak dimasukkan ke antrian aktif.
5. Jangan menambah dependensi baru kecuali plan menyebutkannya secara eksplisit dan alasan jelas.
6. Perubahan skema DB tetap butuh izin eksplisit saat eksekusi (lihat `CLAUDE.md`).

## Antrian saat ini (urutan eksekusi)

| No | Plan | Fokus | Prasyarat |
|---|---|---|---|
| 01 | [uiux-design-audit](./01-uiux-design-audit.md) | Audit & perbaikan UI/UX sesuai `DESIGN.md`, wajib memakai komponen shared | — |
| 02 | [message-reports](./02-message-reports.md) | Laporan sent/delivered/read/failed + ekspor CSV | — |
| 03 | [usage-limits](./03-usage-limits.md) | Limit paket, rate limit terdistribusi, konfigurasi harga Rp.500/pesan | — |
| 04 | [dashboard-cost-card](./04-dashboard-cost-card.md) | Total Pengeluaran = pesan outbound × Rp.500 | 03 |
| 05 | [admin-console](./05-admin-console.md) | Super admin: tenant, device, antrean, limit, harga, audit | 03 |
| 06 | [audit-code](./06-audit-code.md) | Audit keamanan, performa, standardisasi | — |
| 07 | [swagger](./07-swagger.md) | OpenAPI 3.1 + Swagger UI | 03, 04 |
| 08 | [broadcast-scheduler](./08-broadcast-scheduler.md) | Siaran terjadwal | — |
| 09 | [anti-ban-pacing](./09-anti-ban-pacing.md) | Pacing per device + jitter, sebaran `run_at`, circuit breaker, cache WA-check & upload media | — |
| 10 | [known-recipient-gate](./10-known-recipient-gate.md) | Siaran & `POST /messages` hanya ke kontak yang pernah chat; compose manual dikecualikan | — |
| 11 | [opt-out](./11-opt-out.md) | Keyword STOP/BERHENTI → `do_not_contact`; skip siaran & kirim API | 10 (dianjurkan) |
| 12 | [contact-management](./12-contact-management.md) | Kontak: CRUD, CSV import/export, groups/tags/custom fields | — |
| 13 | [campaign-drip](./13-campaign-drip.md) | Campaign builder, drip, follow-up, segmentasi | 08, 12 |
| 14 | [automation-chatbot](./14-automation-chatbot.md) | Autoreply keyword, jadwal aktif, offline reply | — |
| 15 | [multi-user-tenant](./15-multi-user-tenant.md) | Anggota tenant, undangan, role | 05 (opsional) |
| 16 | [multi-cs](./16-multi-cs.md) | Assignment, transfer, departemen, internal notes, performa CS | 15 |
| 17 | [chat-widget](./17-chat-widget.md) | Widget website (fase 1: click-to-chat + analytics) | 16 (multi-agent; fase lanjutan) |
| 18 | [in-app-notifications](./18-in-app-notifications.md) | Notifikasi in-app + badge realtime | — |
| 19 | [app-shell-enhancements](./19-app-shell-enhancements.md) | Global search, sidebar collapsed, dark mode | 07 (tautan dokumentasi) |
| 20 | [account-privacy](./20-account-privacy.md) | Ekspor dan hapus akun | 15 (opsional) |
| 21 | [billing-subscription](./21-billing-subscription.md) | Metering → paket & pembayaran (fase 2 menunggu keputusan bisnis) | 03, 04 |
| 22 | [feature-map](./22-feature-map.md) | Peta 15 modul kompetitor → kode/plan/feat docs (bukan eksekusi) | — |

Ketergantungan penting:

- **01 → semua plan yang menyentuh UI**: hasil audit UI/UX menjadi acuan wajib; plan berikutnya tidak boleh membuat kontrol atau pola visual baru di luar `components/ui`.
- **03 → 04, 03 → 05**: admin dan kartu Total Pengeluaran memakai konfigurasi limit/harga dari plan 03.
- **03 → 04 → 07**: kontrak `GET /usage` final sebelum spec OpenAPI ditulis; stage A spec dulu, stage B Swagger UI.
- **07 → 19**: item navigasi Dokumentasi API baru ditampilkan setelah Swagger UI tersedia.
- **08 → 13**: campaign runner memakai mesin waktu scheduler siaran.
- **09 → 10 → 11**: pacing (09) dan gerbang penerima (10) berdiri sendiri; opt-out (11) memakai pola skip yang sama dengan 10. 10/11 tidak boleh dijalankan sebelum keputusan produk "kirim ke orang baru" dicabut.
- **09 → 08 (opsional)**: siaran terjadwal mendapat manfaat pacing yang sama; scheduler menjadwalkan siaran dengan `run_at` yang sudah tersebar tetap aman.
- **12 → 13 → (14)**: contacts memasok segmentasi untuk campaign drip; automation (14) independen, boleh kapan pun.
- **15 → 16 → 17**: multi-user (15) → multi-CS (16) → multi-agent widget (17 fase lanjutan).
- **05 → 15**: penetapan role `super_admin` dan guard admin dipakai sebagai acuan role tenant.
- **15 → 20**: jika tenant punya banyak user, hapus akun harus menangani transfer ownership.
- **08 + 04**: siaran terjadwal tetap menghitung biaya Rp.500/pesan saat dieksekusi.
- **22 (feature-map)**: dokumen peta 15 modul kompetitor; bukan menunggu atau mengunci urutan eksekusi.

**Keputusan produk (2026-11-18):** kuota harian outbound dibatalkan. Pemakaian dihitung sebagai Rp.500 per pesan outbound; tidak ada `DAILY_LIMIT_EXCEEDED`.

**Keputusan produk (2026-11-18):** tidak mengirim ke nomor baru kecuali dari menu percakapan (compose manual satu-satu). Siaran/massal hanya ke nomor yang sudah pernah ada interaksi (plan 10). Untuk menjangkau nomor asing: tidak didukung; jalur resmi = WhatsApp Business API (di luar scope).

## Sinkronisasi dokumen

Dokumen berikut masih tidak sesuai kode dan perlu diperbarui saat plan terkait dikerjakan:

| Dokumen | Masalah | Dikerjakan di |
|---|---|---|
| `AGENT.md` §2 | Menyebut `worker`/`engine`/`dispatcher` placeholder | selesai (plan lama 05/10) |
| `AGENT.md` §5 | Belum memuat `MEDIA_DIR` dan variabel retensi | selesai (plan lama 06/12) |
| `AGENT.md` §8 | Tabel fase belum mencerminkan modul baru | selesai (plan lama 13) |
| `docs/feat/03-DEVICE.md` | Menyebut webhook `device.*` ditunda, padahal sudah diimplementasikan | sinkronisasi cepat |
| `docs/feat/07-QUEUE.md` | Menyebut webhook delivery jobs belum ada, padahal dispatcher sudah berjalan | sinkronisasi cepat |
| `docs/feat/08-RATE-LIMIT.md` | Menyebut kuota harian 500/hari dan rate limit API key belum ada; keputusan revisi: kuota harian dibatalkan, diganti Rp.500/pesan, rate limit API key 120/menit | 03/04 |
| `docs/feat/10-AUDIT-LOG.md` | Menyebut retensi 12 bulan belum aktif, padahal job retensi sudah berjalan | sinkronisasi cepat |
| `docs/feat/11-APP-SHELL.md` | Checklist API Keys/Webhooks belum dicentang padahal restyle selesai; tambahkan checklist audit UI/UX | 01 + sinkronisasi cepat |
| `docs/feat/02-DASHBOARD.md` | Menyebut limit outbound harian 500 dan kartu Total Pengeluaran placeholder; keputusan revisi: tampilkan pengeluaran Rp.500/pesan | 04 |
| `PRD.md` navigasi | API Documentation tidak ada di sidebar | 07/19 |
| `docs/feat/12-CONTACTS.md` s/d `docs/feat/23-MULTI-USER.md` | Stub baru status “Belum diimplementasikan”; diisi penuh saat plan 12–21/07/15/18/20 dikerjakan | masing-masing plan |
| `docs/feat/04-MESSAGING.md`, `docs/feat/07-QUEUE.md`, `docs/feat/03-DEVICE.md` | Batas `maxRecipients`, antrean, dan pacing berubah | 09, 10, 11 |
| `README.md` (baris limit 500/1000) | Limit siaran/antrean & aturan gerbang penerima berubah | 09, 10 |
| `docs/plan/22-feature-map.md` | Peta 15 modul; perbarui status di tabel "Ringkasan 15 modul" setiap plan terkait ditutup | setiap penutupan plan |

## Selesai (dihapus dari antrian)

Plan 05–13 yang lama (tenant enforcement, inbound media, workspace settings, broadcast pagination, API keys, webhooks, audit log, retention, observability) sudah selesai dan file plan-nya dihapus dari folder ini. Ringkasan hasil ada di `docs/feat/`.

- Plan lama 01 Device CRUD — lihat `docs/feat/03-DEVICE.md`
- Plan lama 02 WhatsApp engine/store — lihat `docs/feat/03-DEVICE.md`
- Plan lama 03 Pairing QR — lihat `docs/feat/03-DEVICE.md`
- Plan lama 04 Messages history, detail, resend, media — lihat `docs/feat/04-MESSAGING.md`

**Selesai (lifecycle Devices):** disconnect, logout, deactivate/activate, hapus session saat logout/delete — lihat `docs/feat/03-DEVICE.md`

**Selesai (Messaging MVP):** kirim/terima teks, queue/worker, Messages chat + Siaran UI — lihat `docs/feat/04-MESSAGING.md` dan `docs/feat/07-QUEUE.md`

**Selesai (Siaran MVP):** multi-nomor/CSV/file, progress, cancel — lihat `docs/feat/04-MESSAGING.md`
