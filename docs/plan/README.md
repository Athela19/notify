# Plan — Antrian Kerja Belum Dieksekusi

Folder ini hanya berisi **rencana yang belum dikerjakan**. Nomor plan menunjukkan **urutan eksekusi**: kerjakan nomor terkecil lebih dulu, dengan tetap menghormati prasyarat yang tercantum.

> **Catatan status (sinkronisasi repo):** plan **07 (Swagger)** sudah **selesai/diimplementasikan** (lihat `docs/feat/20-API-DOCS.md`, `backend/docs/openapi/`, `backend/internal/platform/httpdocs`, route `/swagger/` via `SWAGGER_ENABLED`, dan `backend/tests/openapi_coverage_test.go`). File plan-07 **tidak dihapus** dan dipertahankan sebagai acuan historis; barisnya ditandai SELESAI di tabel bawah dan tidak lagi masuk antrian aktif. Plan **01** pada header filenya sendiri sudah berstatus Selesai (primitif `Checkbox`/`StatCard` kini ada di `frontend/src/components/ui`) — barisnya juga ditandai SELESAI di tabel bawah.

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
| 01 | [uiux-design-audit](./01-uiux-design-audit.md) | **SELESAI** — Audit & perbaikan UI/UX sesuai `DESIGN.md`, wajib memakai komponen shared (header plan menyatakan selesai; `Checkbox`/`StatCard` sudah ada) | — |
| 02 | [message-reports](./02-message-reports.md) | Laporan sent/delivered/read/failed + ekspor CSV | — |
| 03 | [usage-limits](./03-usage-limits.md) | Limit paket, rate limit terdistribusi, konfigurasi harga Rp.500/pesan | — |
| 04 | [dashboard-cost-card](./04-dashboard-cost-card.md) | Total Pengeluaran = pesan outbound × Rp.500 | 03 |
| 05 | [admin-console](./05-admin-console.md) | Super admin: tenant, device, antrean, limit, harga, audit | 03 |
| 06 | [audit-code](./06-audit-code.md) | Audit keamanan, performa, standardisasi | — |
| 07 | [swagger](./07-swagger.md) | **SELESAI/diimplementasikan** — OpenAPI 3.1 + Swagger UI (`/swagger/` via `SWAGGER_ENABLED`; lihat `docs/feat/20-API-DOCS.md`). File plan dipertahankan sebagai acuan historis, bukan antrian aktif. | — (selesai sebelum 03/04; bila 03/04 mengubah `GET /usage`, spec wajib diperbarui bersamaan) |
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
| 19 | [app-shell-enhancements](./19-app-shell-enhancements.md) | Global search, sidebar collapsed, dark mode, tautan Dokumentasi API di sidebar (**belum dikerjakan** — Swagger UI sudah tersedia di `/swagger/`, tetapi item menunya belum ada di `Sidebar.tsx`) | — (prasyarat Swagger sudah terpenuhi oleh 07 yang selesai) |
| 20 | [account-privacy](./20-account-privacy.md) | Ekspor dan hapus akun | 15 (opsional) |
| 21 | [billing-subscription](./21-billing-subscription.md) | Metering → paket & pembayaran (fase 2 menunggu keputusan bisnis) | 03, 04 |
| 22 | [feature-map](./22-feature-map.md) | Peta 15 modul kompetitor → kode/plan/feat docs (bukan eksekusi) | — |

Ketergantungan penting:

- **01 → semua plan yang menyentuh UI**: hasil audit UI/UX menjadi acuan wajib; plan berikutnya tidak boleh membuat kontrol atau pola visual baru di luar `components/ui`.
- **03 → 04, 03 → 05**: admin dan kartu Total Pengeluaran memakai konfigurasi limit/harga dari plan 03.
- **03 → 04 → 07 (selesai, bukan lagi urutan aktif)**: Swagger/OpenAPI sudah diimplementasikan lebih dulu (feat/20). Bila plan 03/04 mengubah kontrak `GET /usage` (`outbound_limit`/`outbound_remaining` lama diganti field biaya), spec di `backend/docs/openapi/` wajib diperbarui pada perubahan yang sama agar tidak stale.
- **07 → 19 (prasyarat terpenuhi, pekerjaan sidebar belum dikerjakan)**: Swagger UI sudah tersedia di `/swagger/` (bila `SWAGGER_ENABLED`), tetapi item navigasi "Dokumentasi API" **belum ada** di `frontend/src/components/layout/Sidebar.tsx`. Penambahannya tetap pekerjaan plan 19 — jangan nyatakan sudah ada.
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

**Catatan implementasi keputusan harga:** plan 03 (harga di `system_settings`, kuota harian dihapus) dan plan 04 (estimasi biaya bulan berjalan di `GET /usage` + kartu Total Pengeluaran) **sudah terimplementasi di kode** (2026-12-11; lihat `docs/feat/02-DASHBOARD.md`). Integration test DB-gated plan 04 belum terverifikasi hijau di lingkungan `.env` saat ini (autentikasi `DATABASE_URL` gagal).

## Sinkronisasi dokumen

Dokumen berikut masih tidak sesuai kode dan perlu diperbarui saat plan terkait dikerjakan:

| Dokumen | Masalah | Dikerjakan di |
|---|---|---|
| `docs/feat/08-RATE-LIMIT.md` | Menyebut kuota harian 500/hari dan rate limit API key belum ada; keputusan revisi: kuota harian dibatalkan, diganti Rp.500/pesan, rate limit API key 120/menit | 03/04 |
| `docs/feat/02-DASHBOARD.md` | Menyebut limit outbound harian 500 dan kartu Total Pengeluaran placeholder; keputusan revisi: tampilkan pengeluaran Rp.500/pesan | 04 |
| `docs/feat/12-CONTACTS.md` s/d `docs/feat/23-MULTI-USER.md` | Stub status “Belum diimplementasikan” (kecuali `20-API-DOCS.md` yang sudah selesai); diisi penuh saat plan 12–21/15/18/20 dikerjakan | masing-masing plan |
| `docs/feat/04-MESSAGING.md`, `docs/feat/07-QUEUE.md`, `docs/feat/03-DEVICE.md` | Batas `maxRecipients`, antrean, dan pacing berubah | 09, 10, 11 |
| `README.md` (baris limit 500/1000) | Limit siaran/antrean & aturan gerbang penerima berubah | 09, 10 |
| `docs/plan/22-feature-map.md` | Peta 15 modul; perbarui status di tabel "Ringkasan 15 modul" setiap plan terkait ditutup | setiap penutupan plan |

**Selesai/dihapus dari daftar masalah di atas (sinkronisasi dokumen lain, diverifikasi ke kondisi repo terkini):**

- `AGENT.md` §2/§5/§8 — tidak lagi menyebut `worker`/`engine`/`dispatcher` placeholder, sudah memuat `MEDIA_DIR` + `RETENTION_*`, dan tabel fase sudah mencerminkan modul baru (Swagger/OpenAPI, retensi, vendor). Ditangani di luar folder plan.
- `docs/feat/03-DEVICE.md` — webhook `device.*` (`connected`/`disconnected`/`logged_out`) sudah dicatat di-emit engine; `device.temporary_ban` tetap belum sebagai webhook.
- `docs/feat/07-QUEUE.md` — delivery webhook sudah dicatat berjalan sebagai proses terpisah `cmd/dispatcher`.
- `docs/feat/10-AUDIT-LOG.md` — retensi audit 12 bulan sudah dicatat aktif via job retensi di worker.
- `docs/feat/11-APP-SHELL.md` — checklist API Keys/Webhooks + audit UI/UX plan 01 sudah dicentang/diisi.
- `PRD.md` navigasi — Swagger UI sudah ada di `/swagger/` (bila `SWAGGER_ENABLED`); catatan yang tersisa adalah item menu sidebar "Dokumentasi API" memang belum ada, dikerjakan di plan 19 (bukan lagi 07/19).

## Selesai (dihapus dari antrian)

Plan 05–13 yang lama (tenant enforcement, inbound media, workspace settings, broadcast pagination, API keys, webhooks, audit log, retention, observability) sudah selesai dan file plan-nya dihapus dari folder ini. Ringkasan hasil ada di `docs/feat/`.

- Plan lama 01 Device CRUD — lihat `docs/feat/03-DEVICE.md`
- Plan lama 02 WhatsApp engine/store — lihat `docs/feat/03-DEVICE.md`
- Plan lama 03 Pairing QR — lihat `docs/feat/03-DEVICE.md`
- Plan lama 04 Messages history, detail, resend, media — lihat `docs/feat/04-MESSAGING.md`

**Selesai (lifecycle Devices):** disconnect, logout, deactivate/activate, hapus session saat logout/delete — lihat `docs/feat/03-DEVICE.md`

**Selesai (Messaging MVP):** kirim/terima teks, queue/worker, Messages chat + Siaran UI — lihat `docs/feat/04-MESSAGING.md` dan `docs/feat/07-QUEUE.md`

**Selesai (Siaran MVP):** multi-nomor/CSV/file, progress, cancel — lihat `docs/feat/04-MESSAGING.md`

**Selesai (plan 07 Swagger — file plan dipertahankan sebagai acuan historis, tidak dihapus):** OpenAPI 3.1 + Swagger UI di `/swagger/` via `SWAGGER_ENABLED`, spec di `backend/docs/openapi/`, UI di `backend/internal/platform/httpdocs`, guard cakupan route `backend/tests/openapi_coverage_test.go` — lihat `docs/feat/20-API-DOCS.md`. Item menu "Dokumentasi API" di sidebar frontend **belum** dikerjakan (plan 19).

**Selesai (plan 01 UI/UX audit — file plan dipertahankan):** primitif `Checkbox.tsx` dan `StatCard.tsx` ada di `frontend/src/components/ui` (40 file); checklist di header plan 01 dan `docs/feat/11-APP-SHELL.md`.
