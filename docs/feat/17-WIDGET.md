# 17 — Chat Widget

| Atribut | Nilai |
|---|---|
| Modul | WGT |
| Prioritas | P2 (fase lanjutan) |
| Status | Belum diimplementasikan |
| Dokumen acuan | [PRD](../PRD.md) · [30-chat-widget](../plan/30-chat-widget.md) |

## Tujuan

Menyematkan live chat WhatsApp di website tenant: widget builder, kustomisasi warna/posisi/teks, multi-agent routing, welcome message, analytics, embed code.

## Yang Sudah Ada di Kode Hari Ini

- Tidak ada modul widget, tidak ada aset JS embed, tidak ada endpoint publik untuk widget.
- Autentikasi publik (tanpa sesi) belum punya pola selain endpoint auth/healthcheck.

## Requirement (ringkas)

- FR-WGT-001 Widget builder + preview (warna, posisi, teks, logo).
- FR-WGT-002 Embed code (`<script>`) + validasi origin per tenant.
- FR-WGT-003 Welcome message otomatis.
- FR-WGT-004 Multi-agent routing — bergantung plan 26.
- FR-WGT-005 Widget analytics (impresi, klik, percakapan dimulai).

Detail ada di plan 30.

## Acceptance Criteria

- [ ] Tidak ada satu pun di atas yang diklaim selesai sampai plan 30 tuntas.

## Catatan Implementasi

- Endpoint widget harus rate-limited per IP (plan 16) dan tidak mengekspos kredensial device.
- Widget memanggil endpoint publik terpisah (`/api/v1/widget/*`) dengan token widget, bukan sesi.
