# Rencana — Automation & Chatbot (AutoReply, Rules, Offline)

**Status:** Belum dikerjakan
**Revisi:** 2026-11-18
**Prasyarat:** Tidak ada untuk fase 1 (keyword autoreply memakai jalur inbound yang sudah ada). Fase lanjutan (flow builder, AI) menunggu keputusan produk.

Dokumen acuan: `docs/feat/15-AUTOMATION.md`, `docs/feat/04-MESSAGING.md`, `docs/TRD.md` (scope chat 1:1).

## 1. Tujuan

Otomasi respons: autoreply berbasis keyword, aturan pemicu, jadwal aktif autoreply, offline reply di luar jam kerja, conditional reply sederhana. Fase lanjutan (di luar fase 1): flow builder, AI chatbot + knowledge base.

## 2. Kondisi Saat Ini

| Area | Fakta |
|---|---|
| Inbound | Engine WhatsApp menerima pesan masuk → parse → simpan `messages` + upsert `contacts` (bukan jalur webhook keluar); belum ada hook otomasi. |
| Scope | Chat hanya 1:1; grup/channel/Status diabaikan (TRD §2). |
| Autoreply | Tidak ada modul; tidak ada tabel rules. |

## 3. Ruang Lingkup

| Masuk (fase 1) | Di luar (fase lanjutan — perlu keputusan) |
|---|---|
| Keyword rules per device atau semua device: `keyword → balasan` | Flow builder (canvas) |
| Match mode: exact / contains / startsWith | AI chatbot + knowledge base |
| Jadwal aktif: selalu / hari tertentu + jam tertentu (timezone tenant) | Group AutoReply / Group Greeter — **diblokir TRD (1:1 only)** |
| Offline reply: di luar jam kerja → balasan otomatis sekali per sesi | Conditional branching kompleks |
| Priority rules: urutan evaluasi, first-match-wins | |
| Rate limit autoreply per kontak (hindari spam loop) | |
| Toggle aktif/nonaktif + audit `automation.update` | |

## 4. Keputusan yang Perlu Dikonfirmasi

| # | Keputusan | Usulan |
|---|---|---|
| 1 | Model | `autoreply_rules(id, tenant_id, device_id nullable, name, match_type, keyword, response, schedule jsonb, is_active, position)`. |
| 2 | Evaluasi | Pada inbound: ambil rules aktif → match keyword → cek jadwal (timezone tenant) → kirim balasan via jalur outbound (metering Rp.500 tetap berlaku!). |
| 3 | Anti-loop | Maks. 1 autoreply per kontak per 60 detik; autoreply tidak memicu autoreply (flag `source=autoreply`). |
| 4 | Offline hours | Pakai `user_work_hours` tenant (baru; berbeda dari per-CS di plan 16) atau reuse `tenants.timezone` + jam operasional di settings. |
| 5 | AI chatbot | Fase 3: butuh keputusan (model, biaya/token, anti-halusinasi, human handoff). Tidak dikerjakan tanpa keputusan. |

## 5. Migrasi Database (usulan)

`0013_automation.sql` — nomor usulan; pakai nomor pertama yang bebas setelah `0010_message_hidden.sql` saat eksekusi (butuh izin skema):

```sql
CREATE TABLE autoreply_rules (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    device_id uuid REFERENCES devices (id) ON DELETE CASCADE,
    name text NOT NULL,
    match_type text NOT NULL CHECK (match_type IN ('exact','contains','starts_with')),
    keyword text NOT NULL,
    response text NOT NULL,
    schedule jsonb,            -- {"days":[1..7],"start":"09:00","end":"17:00"} atau NULL = selalu
    position integer NOT NULL DEFAULT 0,
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX autoreply_rules_active_idx ON autoreply_rules (tenant_id, is_active, position);
```

## 6. Backend

- Modul `internal/automation`: evaluasi rules pada inbound (hook setelah pesan tersimpan), CRUD rules, audit.
- Endpoint: `GET/POST /api/v1/automation/rules`, `PATCH/DELETE /api/v1/automation/rules/{id}`, `POST /api/v1/automation/rules/{id}/test` (dry-run), `GET/PUT /api/v1/automation/hours` (jam operasional).
- Guard: hasil autoreply ditandai `source=autoreply`; tidak re-trigger rules; metering seperti pesan normal.

## 7. Frontend

- Halaman `/automation`: list rules (order by position, drag untuk ubah urutan atau tombol naik/turun), toggle aktif, editor dialog (match type, keyword, response, schedule), tombol Test (input → output balasan).
- Jam operasional: di `/settings` (tab Bisnis) — reuse pola settings yang ada.

## 8. Verifikasi

- Unit test matcher (exact/contains/starts_with + case-insensitive), evaluasi jadwal lintas timezone, anti-loop.
- Integration test: pesan masuk keyword → autoreply terkirim; di luar jam kerja → offline reply sekali; `source=autoreply` tidak memicu rules lain; aturan position lebih kecil menang.
- `go test ./...`, `npm run build`.

## 9. Acceptance Criteria

- [ ] Keyword autoreply berfungsi dengan 3 match mode.
- [ ] Jadwal aktif (hari/jam, timezone tenant) dihormati.
- [ ] Anti-loop 1 balasan/kontak/60 detik.
- [ ] Offline reply berjalan di luar jam kerja.
- [ ] Tidak ada autoreply untuk grup (inbound grup memang tidak diproses).
- [ ] Dokumentasi `docs/feat/15-AUTOMATION.md` diperbarui penuh.

## 10. Risiko

- Autoreply "terlalu pintar" menyakiti pelanggan — default off; mulai dengan rules eksplisit user.
- Biaya: balasan otomatis tetap metering; tampilkan estimasi.
- Flow builder/AI: jaga sebagai keputusan produk terpisah, jangan diselundupkan.
