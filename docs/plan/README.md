# Plan — Antrian Kerja Belum Dieksekusi

Folder ini hanya berisi **rencana yang belum dikerjakan**.

## Aturan

1. Setiap file `NN-nama.md` adalah satu unit kerja yang bisa dieksekusi end-to-end.
2. Nomor `NN` menandai urutan: kerjakan yang lebih kecil dulu; plan berikutnya boleh mengasumsikan plan sebelumnya sudah selesai.
3. Setelah plan selesai dan tercatat di `docs/feat/`, **hapus atau pindahkan** file plan dari folder ini agar isi folder = backlog aktif saja.
4. Jangan menambah dependensi baru kecuali plan menyebutkannya secara eksplisit dan alasan jelas.
5. Perubahan skema DB tetap butuh izin eksplisit saat eksekusi (lihat `CLAUDE.md`).

## Antrian saat ini

Tidak ada plan aktif di folder ini.

**Selesai (dihapus dari antrian):**
- Plan 01 Device CRUD — lihat `docs/feat/03-DEVICE.md`
- Plan 02 WhatsApp engine/store — lihat `docs/feat/03-DEVICE.md`
- Plan 03 Pairing QR — lihat `docs/feat/03-DEVICE.md`

**Selesai (lifecycle Devices):** disconnect, logout, deactivate/activate, hapus session saat logout/delete — lihat `docs/feat/03-DEVICE.md`

**Selesai (Messaging MVP):** kirim/terima teks, queue/worker, Messages chat + Broadcast UI — lihat `docs/feat/04-MESSAGING.md` dan `docs/feat/07-QUEUE.md`

**Selesai (Broadcast MVP):** multi-nomor/CSV/file, progress, cancel — lihat `docs/feat/04-MESSAGING.md`

**Follow-up (belum ada file plan):** reconnect otomatis penuh, limit device, OpenAPI, webhook, scheduler.
