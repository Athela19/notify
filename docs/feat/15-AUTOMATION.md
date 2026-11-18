# 15 — Automation & Chatbot

| Atribut | Nilai |
|---|---|
| Modul | AUT |
| Prioritas | P2 (fase lanjutan) |
| Status | Belum diimplementasikan |
| Dokumen acuan | [PRD](../PRD.md) · [28-automation-chatbot](../plan/28-automation-chatbot.md) |

## Tujuan

Otomasi respons dan interaksi: autoreply berbasis keyword, keyword rules, jadwal aktif autoreply, chatbot flow builder, conditional reply, offline reply, dan (fase lanjutan) AI chatbot + knowledge base.

## Yang Sudah Ada di Kode Hari Ini

- Jalur inbound webhook → parsing pesan masuk sudah ada (`internal/messaging`).
- Tidak ada modul automation, tidak ada rules engine, tidak ada flow builder.
- Grup/Status diabaikan sesuai TRD (scope chat hanya 1:1) → Group AutoReply & Group Greeter **di luar scope** tanpa keputusan produk baru.

## Requirement (ringkas)

- FR-AUT-001 Keyword rules + autoreply; FR-AUT-002 jadwal aktif autoreply.
- FR-AUT-003 Offline reply di luar jam kerja.
- FR-AUT-004 Conditional reply (kondisi sederhana: keyword, jam, status kontak).
- FR-AUT-005 Flow builder (canvas sederhana) — fase lanjutan.
- FR-AUT-006 AI chatbot + knowledge base — fase lanjutan, perlu keputusan produk (sumber model, biaya, guardrail).

Detail ada di plan 28.

## Acceptance Criteria

- [ ] Tidak ada satu pun di atas yang diklaim selesai sampai plan 28 tuntas.

## Catatan Implementasi

- AI chatbot **tidak** dikerjakan sebelum keputusan produk eksplisit (model, biaya per token, anti-halusinasi, human handoff).
- Scope grup: tidak didukung kecuali TRD direvisi.
