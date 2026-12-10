# Rencana — Campaign Management (Drip & Follow-up)

**Status:** Belum dikerjakan
**Revisi:** 2026-11-18
**Prasyarat:** [12-contact-management](./12-contact-management.md) (kontak + segmentasi), [08-broadcast-scheduler](./08-broadcast-scheduler.md) (mesin waktu). Metering Rp.500/pesan mengikuti plan 04.

Dokumen acuan: `docs/feat/14-CAMPAIGN.md`, `docs/feat/04-MESSAGING.md`, `docs/plan/08-broadcast-scheduler.md`, `docs/plan/12-contact-management.md`.

## 1. Tujuan

Kampanye pemasaran berseri: campaign builder, audience segmentation (di atas modul contacts), drip sequence (langkah berjeda), follow-up otomatis, scheduling, analytics sederhana.

## 2. Kondisi Saat Ini

| Area | Fakta |
|---|---|
| Siaran | MVP berjalan (multi-nomor/CSV/progress/cancel/resend). Scheduler (plan 08) belum. |
| Kontak & segmentasi | Tabel `contacts` ada (inbound); modul kontak belum (plan 12). |
| Analytics | `usage_counters` + status events (sent/delivered/read/failed) ada; belum ada per-campaign. |
| Personalisasi | Belum ada variabel `{{nama}}` dkk. |

## 3. Ruang Lingkup

| Masuk | Di luar |
|---|---|
| Campaign CRUD (draft/active/paused/completed) | Campaign builder visual drag-and-drop (canvas) |
| Langkah drip: urutan pesan + delay (jam/hari) | A/B testing otomatis |
| Trigger: manual enroll (pilih segment/grup) | Event-based enroll (balas kata kunci → masuk campaign) — fase 2, butuh plan 14 |
| Personalisasi variabel `{{nama}}`, `{{custom.field}}` | Rich media per langkah? — media reuse dari messaging (image/doc/video/audio) |
| Scheduling per langkah + pacing batch | Tuan rumah (hosted) landing pages / form lead capture — butuh widget (plan 17) |
| Analytics: enroll, delivered, read, failed, completed per langkah | Click tracking (link rotator) — lihat plan 21 / `docs/feat/19-PRODUCT-ORDER.md`; di luar fase awal |
| Duplicate detection saat enroll ulang | |

## 4. Keputusan yang Perlu Dikonfirmasi

| # | Keputusan | Usulan |
|---|---|---|
| 1 | Model data | `campaigns(id, tenant_id, name, status, segment jsonb, created_at)` + `campaign_steps(id, campaign_id, position, delay_minutes, content, media)` + `campaign_enrollments(campaign_id, contact_id, current_step, next_run_at, status)`. |
| 2 | Mesin eksekusi | Worker cron memproses `next_run_at <= now` per tenant (anti-flood via pacing siaran yang ada). |
| 3 | Personalisasi | Resolusi server-side saat enqueue; variabel hilang → fallback kosong, bukan error. |
| 4 | Biaya | Setiap pesan per langkah metering Rp.500 (plan 04); enrollment yang tidak punya nomor valid → `skipped`. |
| 5 | Enroll ulang | Default tidak; opsi "allow re-enroll after N days" per campaign. |
| 6 | Analytics | Hitung dari `messages` + `message_status_events` join enrollment; tidak menambah counter baru. |

## 5. Migrasi Database (usulan)

`0012_campaigns.sql` — nomor usulan; pakai nomor pertama yang bebas setelah `0010_message_hidden.sql` saat eksekusi (butuh izin skema):

```sql
CREATE TABLE campaigns (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    name text NOT NULL,
    status text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','active','paused','completed','archived')),
    segment jsonb NOT NULL DEFAULT '{}',
    allow_reenroll_days integer,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE campaign_steps (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id uuid NOT NULL REFERENCES campaigns (id) ON DELETE CASCADE,
    position integer NOT NULL,
    delay_minutes integer NOT NULL DEFAULT 0,
    content text NOT NULL,
    media_path text,
    media_type text,
    UNIQUE (campaign_id, position)
);

CREATE TABLE campaign_enrollments (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id uuid NOT NULL REFERENCES campaigns (id) ON DELETE CASCADE,
    contact_id uuid NOT NULL REFERENCES contacts (id) ON DELETE CASCADE,
    current_step integer NOT NULL DEFAULT 0,
    next_run_at timestamptz NOT NULL,
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','completed','skipped','failed')),
    last_error text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX campaign_enrollments_next_idx ON campaign_enrollments (next_run_at) WHERE status = 'active';
```

## 6. Backend

- Modul `internal/campaigns`: CRUD, enroll (dari segment), step runner (worker), personalisasi, analytics.
- Endpoint: `GET/POST /api/v1/campaigns`, `GET/PATCH/DELETE /api/v1/campaigns/{id}`, `POST /api/v1/campaigns/{id}/steps`, `POST /api/v1/campaigns/{id}/enroll`, `POST /api/v1/campaigns/{id}/pause|resume`, `GET /api/v1/campaigns/{id}/analytics`.
- Runner: poll `campaign_enrollments.next_run_at`; resolve template; enqueue via jalur messaging yang ada (metering + rate limit + pacing); update step; jika gagal permanen → `skipped/failed` dengan alasan.

## 7. Frontend

- `/campaigns`: list (status badge, jumlah enroll, progress), wizard 3 langkah (segment → steps → review), analytics ringkas (bar per langkah).
- Personalisasi: dropdown variabel di editor pesan + preview dengan contoh kontak.
- Toast feedback (konsisten dengan seluruh app).

## 8. Verifikasi

- Integration test: enroll segment 50 kontak → 2 langkah → pesan terkirim sesuai delay (gunakan clock fake); variabel ter-resolve; kontak tanpa nomor → skipped; campaign pause menghentikan runner.
- `go test ./...`, `npm run build`.

## 9. Acceptance Criteria

- [ ] Campaign drip berjalan end-to-end dengan delay benar.
- [ ] Personalisasi variabel bekerja atau fallback kosong.
- [ ] Analytics per langkah akurat terhadap `messages`.
- [ ] Biaya Rp.500/pesan tetap berlaku (metering existing).
- [ ] Dokumentasi `docs/feat/14-CAMPAIGN.md` diperbarui penuh.

## 10. Risiko

- Spam perception — tetap perlu opt-out manual (kata kunci STOP) di masa depan; catat sebagai keputusan lanjutan.
- Dependensi pada plan 08 — jika 08 ditunda, campaign runner hanya bekerja untuk delay menit/jam (bukan tanggal terjadwal jauh).
- Volume besar — wajib pacing; jangan enqueue 10.000 pesan sekaligus.
