# Rencana — Multi CS Management

**Status:** Belum dikerjakan
**Revisi:** 2026-11-18
**Prasyarat:** [15-multi-user-tenant](./15-multi-user-tenant.md) (anggota tenant, role, sesi). [03-usage-limits](./03-usage-limits.md) untuk limit per tenant. [18-in-app-notifications](./18-in-app-notifications.md) untuk notifikasi assignment (opsional).

Dokumen acuan: `docs/feat/13-MULTI-CS.md`, `docs/feat/04-MESSAGING.md`, `docs/plan/15-multi-user-tenant.md`.

## 1. Tujuan

Mengelola banyak customer service dalam satu tenant: assignment percakapan ke CS, transfer antar-CS, departemen, funneling, internal notes, performa CS, jam kerja, auto-assignment.

## 2. Kondisi Saat Ini

| Area | Fakta |
|---|---|
| Percakapan | Sudah tersimpan (`conversations` + `messages`); belum ada `assigned_to`. |
| Multi-user | Belum ada (plan 15). Saat ini efektif 1 user per tenant (MVP). |
| Notifikasi | Belum ada (plan 18). |
| Internal notes | Belum ada. Pesan terlihat oleh seluruh sesi dashboard tenant. |

## 3. Ruang Lingkup

| Masuk | Di luar |
|---|---|
| Anggota CS = user tenant dengan role `cs`/`admin` (di atas plan 15) | Omnichannel routing (non-WA) |
| Assignment manual + auto (round-robin / load-balanced) | AI suggested reply |
| Transfer percakapan antar-CS (dengan catatan) | SLA enforcement otomatis |
| Departemen (grup CS + aturan routing sederhana) | Billing per-seat |
| Internal notes (hanya CS, tidak masuk ke pelanggan) | |
| Performa CS: jumlah handled, avg first-response, avg resolution | |
| Jam kerja per CS (untuk auto-assign & offline reply) | |
| Halaman `/settings/cs` + filter "My chats"/"Unassigned" di Inbox | |

## 4. Keputusan yang Perlu Dikonfirmasi

| # | Keputusan | Usulan |
|---|---|---|
| 1 | Model assignment | `conversations.assigned_to` (nullable user_id) + tabel riwayat `conversation_assignments(conversation_id, from_user, to_user, assigned_by, reason, created_at)`. |
| 2 | Auto-assignment | Round-robin per departemen berdasarkan beban (jumlah unread terbuka) + jam kerja; skip di luar jam kerja. |
| 3 | Departemen | Entitas `departments(id, tenant_id, name)`; CS anggota banyak departemen; aturan routing: nomor WA masuk → departemen default → auto-assign. |
| 4 | Internal notes | Tabel `conversation_notes(id, conversation_id, author_id, body, created_at)`; tidak pernah dikirim ke WA; tidak masuk webhook. |
| 5 | Peran | `owner` > `admin` > `cs`. CS hanya melihat percakapan miliknya (atau unassigned di departemennya). Admin/owner melihat semua. |
| 6 | Metrik performa | Perhitungan on-demand dari pesan + assignments; tidak menambah tabel agregat dulu. |

## 5. Migrasi Database (usulan)

`0011_multi_cs.sql` — nomor usulan; pakai nomor pertama yang bebas setelah `0010_message_hidden.sql` saat eksekusi (butuh izin skema):

```sql
ALTER TABLE conversations
    ADD COLUMN IF NOT EXISTS assigned_to uuid REFERENCES users (id),
    ADD COLUMN IF NOT EXISTS department_id uuid;

CREATE TABLE conversation_assignments (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    conversation_id uuid NOT NULL REFERENCES conversations (id) ON DELETE CASCADE,
    from_user uuid REFERENCES users (id),
    to_user uuid REFERENCES users (id),
    assigned_by uuid REFERENCES users (id),
    reason text,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE departments (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    name text NOT NULL,
    UNIQUE (tenant_id, lower(name))
);

CREATE TABLE department_members (
    department_id uuid NOT NULL REFERENCES departments (id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    PRIMARY KEY (department_id, user_id)
);

CREATE TABLE conversation_notes (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    conversation_id uuid NOT NULL REFERENCES conversations (id) ON DELETE CASCADE,
    author_id uuid REFERENCES users (id),
    body text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE user_work_hours (
    user_id uuid PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    timezone text NOT NULL DEFAULT 'Asia/Jakarta',
    days jsonb NOT NULL,   -- {"1":["09:00","17:00"], ...}
    updated_at timestamptz NOT NULL DEFAULT now()
);
```

## 6. Backend

- `internal/assignment`: assign/transfer/auto-assign, daftar "My chats" (join assigned_to = actor), permission check per role.
- `internal/notes`: CRUD notes per conversation (hanya CS/admin).
- `internal/department`: CRUD departemen + anggota + routing default.
- Auto-assign dipanggil dari jalur inbound (setelah pesan masuk disimpan): cari departemen default → pilih CS aktif & available (beban terendah) → assign → notifikasi (plan 18, jika ada).
- Audit: `conversation.assign`, `conversation.transfer`, `note.create`.

## 7. Frontend

- Inbox: tab `Semua` / `Milik saya` / `Belum di-assign`; badge assignee; bulk assign.
- Tombol "Assign to…" + "Transfer" di panel percakapan; dialog alasan (opsional).
- Internal notes: panel samping berbeda warna, jelas bukan bubble WA.
- Halaman pengaturan CS: departemen CRUD, jam kerja editor, metrik performa (tabel sederhana).
- Performa CS: jumlah handled, avg first response (dari status event), avg resolution (dari timestamp close/archive) — definisi "resolved" perlu FR Conversation Status (backlog; sementara pakai assignment close manual).

## 8. Verifikasi

- Integration test: assignment + isolation antar-CS; auto-assign melewati CS di luar jam kerja; transfer mencatat riwayat; notes tidak muncul di API pesan publik/webhook.
- `go test ./...`, `npm run build`.

## 9. Acceptance Criteria

- [ ] CS hanya melihat percakapan yang di-assign (role `cs`).
- [ ] Auto-assignment mempertimbangkan beban dan jam kerja.
- [ ] Transfer tercatat di `conversation_assignments` + audit.
- [ ] Internal notes tidak bocor ke WhatsApp/webhook.
- [ ] Dokumentasi `docs/feat/13-MULTI-CS.md` diperbarui penuh.

## 10. Risiko

- Scope creep (SLA, AI, QA) — batasi ke assignment + notes + metrik dasar.
- Beban auto-assign pada volume tinggi — batasi ke 1 query round-robin dengan index.
- Peran `cs` memengaruhi modul lain (siaran CS?) — kunci akses: CS tidak boleh create siaran/API keys.
