# 04 — Messaging

| Atribut | Nilai |
|---|---|
| Modul | MSG |
| Prioritas | P0 (image/document P1; broadcast & scheduler P2) |
| Status | Selesai MVP teks 1:1 (API + worker/engine + Inbox/Messages UI) |
| Dokumen acuan | [PRD](../PRD.md) · [TRD §3.4–3.13](../TRD.md) · [ERD §3.9–3.11](../ERD.md) |

## Tujuan

Mengirim dan menerima pesan WhatsApp dua arah, menyimpan riwayat, dan menyajikan inbox percakapan.

## Requirement

### FR-MSG-001 Kirim Pesan Teks

Input: `device_id`, `to`, `text`, opsional `idempotency_key`, opsional `client_reference`.

- Device milik tenant dan `connected` saat enqueue; jika tidak → `409 DEVICE_NOT_CONNECTED` (OQ-03, MVP: tolak).
- `to` dinormalisasi ke E.164 tanpa `+`; input lokal (`0812…`) dinormalisasi berdasarkan `default_country_code` tenant (default `62`).
- `text` tidak kosong; batas panjang default 4.096 karakter.
- Pengiriman asynchronous; API menjawab `202 Accepted` dengan `message_id` dan status `queued`.
- "Tidak terdaftar di WhatsApp" dilaporkan sebagai kegagalan pesan (`RECIPIENT_NOT_ON_WHATSAPP`), bukan error HTTP.

### FR-MSG-002–009

Lihat spesifikasi sebelumnya; MVP mencakup teks 1:1, inbound dedup, status maju, cursor pagination, inbox, idempotency, abaikan grup/channel/status.

## Kontrak API

| Method | Endpoint | Deskripsi |
|---|---|---|
| POST | `/messages` | Kirim pesan (`202`) |
| GET | `/messages` | Riwayat (cursor) |
| GET | `/messages/:id` | Detail + riwayat status |
| POST | `/messages/:id/resend` | Kirim ulang pesan `failed` |
| GET | `/conversations` | Daftar percakapan |
| GET | `/conversations/:id/messages` | Pesan dalam percakapan |
| POST | `/conversations/:id/messages` | Balas percakapan |
| POST | `/conversations/:id/read` | Tandai sudah dibaca |

## Acceptance Criteria

- [x] Kirim pesan teks via dashboard dan REST API.
- [x] API mengembalikan `202` + `message_id`; pemrosesan asynchronous.
- [x] Pesan masuk 1:1 diterima, dideduplikasi, disimpan.
- [x] Status bergerak sesuai receipt dan tidak pernah mundur.
- [x] Riwayat dapat difilter dan dipaginasi cursor.
- [x] Inbox menampilkan percakapan, unread count, dan dapat membalas.
- [x] Idempotency mencegah pesan ganda; payload berbeda ditolak.
- [x] Pesan grup/channel/Status tidak disimpan.

## Catatan Implementasi

### Selesai

- Migrasi `0003_messaging.sql`: contacts, conversations, messages, message_status_events, idempotency_keys, jobs.
- Modul `internal/messaging`: enqueue transaksional, list/get/resend, conversations.
- Modul `internal/queue` + `cmd/worker`: claim `SKIP LOCKED`, serial per device, pacing, reaper, publish command `send`.
- Engine: `SendMessage` teks, inbound `events.Message`, receipt `delivered`/`read`.
- Bridge kirim: `device_bus_events` payload JSON `{"op":"send",...}`; engine menyelesaikan job/message.
- UI: `/messages` (kirim + riwayat + detail), `/inbox` (sidebar + thread + composer).
- Realtime inbox: React Query refetch (WS pesan ditunda).

### Keputusan

- Device tidak connected → tolak enqueue (`409`).
- Worker poll hasil job (timeout → `OUTCOME_UNKNOWN`).
- Media / webhook message.* / API Key: di luar scope MVP.

### Verifikasi

```bash
cd backend && go test ./internal/messaging ./internal/queue ./internal/whatsapp -count=1
cd frontend && npx tsc --noEmit
# jalankan migrate up, lalu api + worker + engine
```
