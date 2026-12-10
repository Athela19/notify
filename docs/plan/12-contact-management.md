# Rencana — Contact Management

**Status:** Belum dikerjakan
**Revisi:** 2026-11-18
**Prasyarat:** Tidak ada (tabel `contacts` sudah ada dari jalur inbound). Menjadi prasyarat [13-campaign-drip](./13-campaign-drip.md).

Dokumen acuan: `docs/feat/12-CONTACTS.md`, `docs/feat/04-MESSAGING.md`, `docs/PRD.md`, `docs/TRD.md`.

## 1. Tujuan

Mengubah tabel `contacts` (yang saat ini hanya diisi otomatis dari pesan masuk) menjadi modul kontak penuh: daftar, tambah/edit/hapus, impor/ekspor CSV, group, tag, custom fields, validasi, duplikat, segmentasi.

## 2. Kondisi Saat Ini

| Area | Fakta |
|---|---|
| Skema | `contacts` (migration `0003_messaging.sql`): `tenant_id`, `device_id`, `jid`, `lid`, `phone_number`, `display_name`; index unik tenant+phone dan tenant+lid. |
| Modul backend | Tidak ada; kontak dibuat di `internal/messaging/store.go` (upsert saat inbound). |
| Frontend | Tidak ada halaman kontak. |
| WIP | Migrasi `0009_contact_avatars.sql` **sudah ter-commit** dan menambah avatar kontak; `0010_message_hidden.sql` juga sudah ada — penomoran migrasi plan ini harus mulai setelah `0010`. |

## 3. Ruang Lingkup

| Masuk | Di luar |
|---|---|
| CRUD kontak, pencarian, pagination 10/halaman | Sinkronisasi dua arah ke Google/Outlook |
| Group (many-to-many) + tag (label) | Omnichannel (email/Telegram) |
| Custom fields (key-value per tenant) | Validasi ke server WhatsApp (hanya format) |
| Import CSV/Excel (stream, laporan baris gagal) | Menduplikat pesan otomatis ke kontak baru |
| Export CSV | Scoring lead |
| Deteksi duplikat (normalisasi nomor) | Merge kontak otomatis |
| Segmentasi: filter kombinasi tag/grup/custom field | |
| UI `/contacts` + pilih kontak di siaran (opsional, tautan) | |

## 4. Keputusan yang Perlu Dikonfirmasi

| # | Keputusan | Usulan |
|---|---|---|
| 1 | Identitas kontak | Gabungan: `phone_number` (E.164) wajib; `jid`/`lid` opsional (dari inbound). |
| 2 | Impor | CSV (RFC 4180) + XLSX via library ringan; max 20.000 baris per impor; baris gagal dilaporkan (nomor tidak valid / duplikat / kelebihan limit). |
| 3 | Limit paket | Batas kontak per tenant? Pakai limit plan 03 (`contact_limit` baru, usulan 10.000) atau tidak? **Keputusan produk.** |
| 4 | Custom fields | Maks. 20 field per tenant; tipe: text/number/select(options)/checkbox. |
| 5 | Tag vs Group | Group = keanggotaan terstruktur (CRUD, warna); Tag = label sederhana (flat). Keduanya didukung. |
| 6 | Hapus kontak | Soft-delete (`deleted_at`) agar riwayat pesan tetap valid; purge mengikuti retensi. |

## 5. Migrasi Database (usulan)

`0011_contacts.sql` — nomor usulan; `0010_message_hidden.sql` sudah ada, pakai nomor pertama yang bebas setelah `0010` saat eksekusi (butuh izin skema):

```sql
ALTER TABLE contacts ADD COLUMN IF NOT EXISTS notes text;
ALTER TABLE contacts ADD COLUMN IF NOT EXISTS deleted_at timestamptz;

CREATE TABLE contact_groups (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    name text NOT NULL,
    color text NOT NULL DEFAULT '#6b7280',
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, lower(name))
);

CREATE TABLE contact_group_members (
    group_id uuid NOT NULL REFERENCES contact_groups (id) ON DELETE CASCADE,
    contact_id uuid NOT NULL REFERENCES contacts (id) ON DELETE CASCADE,
    PRIMARY KEY (group_id, contact_id)
);

CREATE TABLE contact_tags (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    name text NOT NULL,
    UNIQUE (tenant_id, lower(name))
);

CREATE TABLE contact_tag_links (
    tag_id uuid NOT NULL REFERENCES contact_tags (id) ON DELETE CASCADE,
    contact_id uuid NOT NULL REFERENCES contacts (id) ON DELETE CASCADE,
    PRIMARY KEY (tag_id, contact_id)
);

CREATE TABLE contact_custom_fields (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    key text NOT NULL,
    label text NOT NULL,
    type text NOT NULL CHECK (type IN ('text','number','select','checkbox')),
    options jsonb,
    UNIQUE (tenant_id, key)
);

CREATE TABLE contact_custom_values (
    custom_field_id uuid NOT NULL REFERENCES contact_custom_fields (id) ON DELETE CASCADE,
    contact_id uuid NOT NULL REFERENCES contacts (id) ON DELETE CASCADE,
    value jsonb,
    PRIMARY KEY (custom_field_id, contact_id)
);
```

## 6. Backend

- Modul baru `internal/contacts`: list/get/create/update/delete, groups, tags, custom fields, import (worker + progress), export (stream).
- Endpoint:
  - `GET/POST /api/v1/contacts`, `GET/PATCH/DELETE /api/v1/contacts/{id}`
  - `GET/POST/DELETE /api/v1/contact-groups[/{id}]`, `POST/DELETE /api/v1/contact-groups/{id}/members`
  - `GET/POST/DELETE /api/v1/contact-tags[/{id}]`
  - `GET/POST/PATCH/DELETE /api/v1/contact-fields` (custom fields)
  - `POST /api/v1/contacts/import` (202 + job id), `GET /api/v1/contacts/import/{job}` (progress)
  - `GET /api/v1/contacts/export?format=csv` (stream)
  - `GET /api/v1/contacts/segments` (preview filter)
- Scope API key: `contacts:read`, `contacts:write` (baru).
- Metering: impor memvalidasi nomor; kontak hasil impor tidak otomatis menerima pesan apa pun.

## 7. Frontend

- Halaman `/contacts`: shared `PageHeader` + `SearchInput` + `FilterSelect` + `ResponsiveDataList` + `Pagination` (10/halaman).
- Import dialog: upload, progress, laporan baris gagal (unduh CSV).
- Group/tag manager: CRUD inline di panel kanan atau halaman `/contacts/groups`.
- Custom fields: pengaturan di `/settings` (tab Kontak) atau section terpisah.
- Pilihan kontak untuk composer siaran: integrasi di plan 13.

## 8. Verifikasi

- Unit test normalisasi nomor, deduplikasi, parser CSV (baris rusak).
- Integration test: CRUD + isolation tenant; impor 1.000 baris dengan 10 rusak → laporan benar; ekspor konsisten; custom fields select/checkbox.
- `go vet ./...`, `go test ./...`, `npm run build`.

## 9. Acceptance Criteria

- [ ] Kontak CRUD + impor/ekspor + grup/tag/custom fields berjalan.
- [ ] Normalisasi nomor dan deteksi duplikat bekerja.
- [ ] Laporan impor menunjukkan baris gagal beserta alasannya.
- [ ] Segmentasi bisa di-preview (jumlah kontak cocok).
- [ ] Dokumentasi `docs/feat/12-CONTACTS.md` diperbarui penuh.

## 10. Risiko

- Nomor tanpa country code saat impor — wajib E.164/Normalisasi + laporan error jelas.
- Impor besar membebani DB — wajib stream + chunk, bukan insert satu per satu.
- Koordinasi penomoran migrasi dengan migrasi avatar (`0009`, sudah ter-commit) dan `0010_message_hidden.sql`.
