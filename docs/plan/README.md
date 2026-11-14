# Plan — Antrian Kerja Belum Dieksekusi

Folder ini hanya berisi **rencana yang belum dikerjakan**.

## Aturan

1. Setiap file `NN-nama.md` adalah satu unit kerja yang bisa dieksekusi end-to-end.
2. Nomor `NN` menandai urutan: kerjakan yang lebih kecil dulu; plan berikutnya boleh mengasumsikan plan sebelumnya sudah selesai.
3. Setelah plan selesai dan tercatat di `docs/feat/`, **hapus atau pindahkan** file plan dari folder ini agar isi folder = backlog aktif saja.
4. Jangan menambah dependensi baru kecuali plan menyebutkannya secara eksplisit dan alasan jelas.
5. Perubahan skema DB tetap butuh izin eksplisit saat eksekusi (lihat `CLAUDE.md`).

## Antrian saat ini

| No | Plan | Fokus | Prasyarat |
|---|---|---|---|
| 04 | [messages-history](./04-messages-history.md) | Riwayat pesan global, detail, resend, media | — |
| 05 | [tenant-enforcement](./05-tenant-enforcement.md) | Suspend tenant berlaku di worker dan engine | — |
| 06 | [inbound-media](./06-inbound-media.md) | Unduh dan simpan media masuk | 04 |
| 07 | [workspace-settings](./07-workspace-settings.md) | Ubah workspace, kelola sesi, ekstrak audit | — |
| 08 | [broadcast-pagination](./08-broadcast-pagination.md) | Pagination dan pencarian broadcast/penerima | — |
| 09 | [api-keys](./09-api-keys.md) | API key, Bearer auth, scope, rate limit | 07 |
| 10 | [webhooks](./10-webhooks.md) | Outbox, dispatcher, signature, retry, UI | 07, 09 |
| 11 | [audit-log](./11-audit-log.md) | Cakupan audit + endpoint baca + UI | 07, 09, 10 |
| 12 | [retention](./12-retention.md) | Retensi data dan pembersihan media | 04, 06, 10 |
| 13 | [observability](./13-observability.md) | Request ID, metrik, readiness | 05, 10 |

Ketergantungan penting:

- **04 → 06**: endpoint dan paket `internal/media` dibuat di 04, dipakai ulang di 06.
- **07 → 09/10/11**: `internal/audit` diekstrak di 07; 09, 10, dan 11 memakainya.
- **10 → 12**: retensi menghapus tabel webhook.
- **09 + 10**: keduanya menyentuh guard/aktor; kerjakan 09 lebih dulu agar pola auth stabil.

## Belum dijadwalkan (menunggu keputusan)

- **Admin** — role `super_admin` ada di skema, tetapi belum ada penetapan role, guard, endpoint, atau UI. Menunggu keputusan cakupan.
- **API Documentation** — disebut di PRD tetapi tidak ada route maupun OpenAPI. Putuskan: bangun atau hapus dari roadmap.
- **Broadcast terjadwal** — PRD menyebut scheduler; implementasi hanya kirim langsung.
- **Notifikasi in-app** — belum ada model, badge, atau pusat notifikasi.
- **Hapus/ekspor akun** — kebutuhan privasi; belum ada alur.
- **Multi-user tenant dan role** — saat ini efektif satu user per tenant.

## Sinkronisasi dokumen

Dokumen berikut masih tidak sesuai kode dan perlu diperbarui saat plan terkait dikerjakan:

| Dokumen | Masalah | Dikerjakan di |
|---|---|---|
| `PRD.md`, `TRD.md` | Sebagian status masih menyatakan messaging belum selesai | 04 |
| `README.md` | Menyebut messaging/queue sebagai placeholder | 04 |
| `AGENT.md` §2 | Menyebut `worker`/`engine`/`dispatcher` placeholder | 05/10 |
| `AGENT.md` §5 | Belum memuat `MEDIA_DIR` dan variabel retensi | 06/12 |
| `AGENT.md` §8 | Tabel fase belum mencerminkan modul baru | setelah 13 |
| `ERD.md` §9 | Retensi tertulis seolah sudah berjalan | 12 |
| `PRD.md` navigasi | API Documentation tidak ada di sidebar | keputusan scope |

## Selesai (dihapus dari antrian)

- Plan 01 Device CRUD — lihat `docs/feat/03-DEVICE.md`
- Plan 02 WhatsApp engine/store — lihat `docs/feat/03-DEVICE.md`
- Plan 03 Pairing QR — lihat `docs/feat/03-DEVICE.md`

**Selesai (lifecycle Devices):** disconnect, logout, deactivate/activate, hapus session saat logout/delete — lihat `docs/feat/03-DEVICE.md`

**Selesai (Messaging MVP):** kirim/terima teks, queue/worker, Messages chat + Broadcast UI — lihat `docs/feat/04-MESSAGING.md` dan `docs/feat/07-QUEUE.md`

**Selesai (Broadcast MVP):** multi-nomor/CSV/file, progress, cancel — lihat `docs/feat/04-MESSAGING.md`
