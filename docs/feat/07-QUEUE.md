# 07 — Queue & Worker

| Atribut | Nilai |
|---|---|
| Modul | QUEUE |
| Prioritas | P0 |
| Status | Selesai untuk `send_message` MVP |
| Dokumen acuan | [PRD](../PRD.md) · [TRD §3.4–3.9](../TRD.md) · [ERD §3.12](../ERD.md) |

## Tujuan

Memproses pengiriman pesan secara asynchronous, durabel, dan serial per device, tanpa komponen tambahan di luar PostgreSQL.

## Keputusan Arsitektur

Antrean memakai tabel `jobs` di PostgreSQL dengan `SELECT … FOR UPDATE SKIP LOCKED`.

Worker klaim job → `stage=dispatching` → publish command ke `device_bus_events` → engine mengirim via whatsmeow → update message/job. Worker menunggu status job terminal atau timeout.

## Requirement (status)

| Item | Status |
|---|---|
| Enqueue message+job satu transaksi | Selesai (modul messaging) |
| Claim SKIP LOCKED + lease | Selesai |
| Serial per device | Selesai |
| Pacing per device | Selesai (jeda ~1.5s) |
| Reaper claimed→queued / dispatching→OUTCOME_UNKNOWN | Selesai |
| Backpressure 1000 queued/tenant | Selesai |
| Klasifikasi error FR-QUEUE-003 | Selesai dasar |

## Catatan Implementasi

- Paket `internal/queue`, binary `cmd/worker`.
- Hanya tipe job `send_message` di MVP.
- Hapus device membatalkan job `queued`/`processing` untuk `payload.device_id` tersebut; worker menghentikan poll bila status jadi `cancelled`.
- Webhook delivery jobs: belum (dispatcher masih placeholder).

### Verifikasi

```bash
cd backend && go test ./internal/queue -count=1
go run ./cmd/worker
```
