# Rencana — Chat Widget (Website)

**Status:** Belum dikerjakan
**Revisi:** 2026-11-18
**Prasyarat:** Fase 1 (widget dasar) tidak butuh apa pun. Multi-agent routing menunggu [16-multi-cs](./16-multi-cs.md); embed code butuh keputusan domain/CDN.

Dokumen acuan: `docs/feat/17-WIDGET.md`, `docs/feat/05-API-KEY.md`, `docs/plan/03-usage-limits.md`.

## 1. Tujuan

Widget live-chat WhatsApp yang disematkan ke website tenant: builder + preview, kustomisasi, welcome message, embed code, analytics dasar.

## 2. Kondisi Saat Ini

| Area | Fakta |
|---|---|
| Widget | Tidak ada. Tidak ada endpoint publik untuk widget, tidak ada aset embed JS. |
| Endpoint publik | Belum ada pola endpoint publik non-auth selain healthcheck. |
| Frontend | SPA dashboard; tidak ada target build untuk embed script. |

## 3. Ruang Lingkup

| Masuk (fase 1) | Di luar (fase lanjutan) |
|---|---|
| Widget config per tenant: warna, posisi, teks sambutan, judul, avatar | Multi-agent routing / departemen (plan 16) |
| Embed code: `<script src="https://app.example.com/widget.js" data-tenant="...">` | Integrasi SDK mobile |
| Endpoint publik `GET /api/v1/widget/{tenant_key}/config` (CORS allowlist per domain) | Live human chat dari website (perlu inbox widget frontend + WebSocket tamu) |
| Click-to-chat: buka `wa.me/<nomor>?text=<pesan awal>` | Bot di dalam widget |
| Analytics: impresi config-fetch, klik CTA (counter per hari) | |
| Preview di dashboard + salin embed code | |

## 4. Keputusan yang Perlu Dikonfirmasi

| # | Keputusan | Usulan |
|---|---|---|
| 1 | Arsitektur fase 1 | "Click-to-chat" — widget hanya mengarahkan ke WhatsApp; tidak ada chat real-time di website. Jauh lebih sederhana dan cukup untuk mayoritas UMKM. |
| 2 | Token | `widget_key` publik per tenant (bukan API key); origin validation via `widget_allowed_origins`. |
| 3 | Fase 2 (real chat) | Butuh guest session + WebSocket publik + moderasi; **bukan** fase 1. |
| 4 | Hosting | `widget.js` disajikan oleh frontend app (static asset); jika beda domain, CORS dibatasi ke origin terdaftar tenant. |
| 5 | Rate limit | `GET /widget/{key}/config` 60/menit per IP (`internal/limits` atau in-memory dulu). |

## 5. Migrasi Database (usulan)

`0014_widget.sql` — nomor usulan; pakai nomor pertama yang bebas setelah `0010_message_hidden.sql` saat eksekusi (butuh izin skema):

```sql
CREATE TABLE widget_configs (
    tenant_id uuid PRIMARY KEY REFERENCES tenants (id) ON DELETE CASCADE,
    public_key text NOT NULL UNIQUE,
    color text NOT NULL DEFAULT '#2563eb',
    position text NOT NULL DEFAULT 'bottom-right' CHECK (position IN ('bottom-right','bottom-left')),
    title text NOT NULL DEFAULT 'Chat via WhatsApp',
    welcome text NOT NULL DEFAULT 'Halo! Ada yang bisa kami bantu?',
    avatar_url text,
    allowed_origins text[] NOT NULL DEFAULT '{}',
    is_active boolean NOT NULL DEFAULT true,
    impressions integer NOT NULL DEFAULT 0,
    clicks integer NOT NULL DEFAULT 0,
    updated_at timestamptz NOT NULL DEFAULT now()
);
```

## 6. Backend

- Modul `internal/widget`: CRUD config (session), endpoint publik config-fetch + increment impression, endpoint klik CTA.
- Endpoint:
  - `GET /api/v1/widget/config` (session, dashboard) · `PUT /api/v1/widget/config` (session+CSRF)
  - `GET /api/v1/widget/{public_key}/public` (publik; CORS + rate limit; return warna/teks/nomor device default)
  - `POST /api/v1/widget/{public_key}/click` (publik; increment clicks)
- Metering: impresi/klik counter di `widget_configs` (simple counters, tidak perlu `usage_counters`).

## 7. Frontend

- Dashboard `/widget`: preview live (iframe/komponen), form kustomisasi, daftar origin diizinkan (textarea), tombol "Salin embed code".
- `frontend/public/widget.js`: vanilla JS kecil (<5 kB) — baca `data-tenant`, fetch config, render bubble; klik → buka `wa.me`.
- Halaman pengaturan terpisah agar tidak membebani bundle utama.

## 8. Verifikasi

- CORS: origin tidak terdaftar → 403; terdaftar → config terkirim.
- Rate limit widget config-fetch.
- `go test ./...`, `npm run build` incl. `widget.js`.

## 9. Acceptance Criteria

- [ ] Embed code bekerja di halaman HTML statis (uji manual).
- [ ] Config ter-fetch hanya dari origin terdaftar.
- [ ] Impressions/clicks tercatat; tampil di dashboard.
- [ ] Tidak ada kebocoran kredensial device — hanya nomor WA + teks.
- [ ] Dokumentasi `docs/feat/17-WIDGET.md` diperbarui penuh.

## 10. Risiko

- "Real chat" dijanjikan user — komunikasikan jelas bahwa fase 1 = click-to-chat.
- Spam klik — rate limit + counter atomik; jangan andalkan akurasi analytics fase 1.
- CORS misconfig — default deny.
