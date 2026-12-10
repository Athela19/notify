# 13 — Multi CS Management

| Atribut | Nilai |
|---|---|
| Modul | CSM |
| Prioritas | P1 (fase lanjutan setelah multi-user tenant) |
| Status | Belum diimplementasikan |
| Dokumen acuan | [PRD](../PRD.md) · [16-multi-cs](../plan/16-multi-cs.md) |

## Tujuan

Mengelola beberapa customer service dalam satu atau beberapa nomor WhatsApp: assignment percakapan, transfer antar-CS, departemen, funneling, internal notes, performa CS, jam kerja, auto-assignment.

## Yang Sudah Ada di Kode Hari Ini

- Tidak ada konsep CS/assignment/departemen di kode.
- Percakapan sudah tersimpan (`internal/messaging`); belum ada kolom `assigned_to` atau mekanisme assignment.
- Multi-user tenant (plan 15) juga belum ada — menjadi prasyarat. Modul `internal/tenant` yang ada hanya workspace settings (`GET/PATCH /api/v1/tenant`), bukan membership.

## Requirement (ringkas)

- FR-CSM-001 Kelola akun CS, departemen, dan jam kerja.
- FR-CSM-002 Chat assignment & auto-assignment; FR-CSM-003 chat transfer antar-CS.
- FR-CSM-004 Funneling (round-robin / load-based).
- FR-CSM-005 Internal notes (tidak terlihat pelanggan).
- FR-CSM-006 Performa CS (response time, jumlah handled).

Detail ada di plan 16.

## Acceptance Criteria

- [ ] Tidak ada satu pun di atas yang diklaim selesai sampai plan 16 tuntas.

## Catatan Implementasi

- Dokumentasikan setelah implementasi pertama (skema `conversation_assignments` / `departments`).
- Notifikasi in-app assignment (plan 18) yang akan dipakai untuk menandai CS.
