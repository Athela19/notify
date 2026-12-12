# ERD — Notify (WhatsApp Notification & Messaging Gateway)

| Atribut | Nilai |
|---|---|
| **Database** | PostgreSQL 15+ |
| **Versi Dokumen** | 1.1 |
| **Sumber** | [PRD](./PRD.md) · [TRD](./TRD.md) |

Dokumen ini mendefinisikan entitas, kolom kunci, relasi, dan indeks. Skema final dituangkan sebagai migrasi SQL terversi; setiap perubahan skema wajib disetujui (lihat [CLAUDE](./CLAUDE.md) aturan 4).

> **Status implementasi:** migrasi yang sudah ada di `backend/migrations/`: `0001_auth` membuat `tenants`, `users`, `auth_sessions`, `auth_tokens`, dan `audit_logs`; `0002_devices` membuat `devices` (§3.6) dengan indeks unik nomor parsial `WHERE phone_number IS NOT NULL AND deleted_at IS NULL` (deviasi dari UNIQUE tanpa soft-delete filter); `0003_messaging` membuat `contacts`, `conversations`, `messages`, `message_status_events`, `idempotency_keys`, dan `jobs`; `0004_broadcasts` membuat `broadcasts` dan `broadcast_recipients`; `0005_usage_counters` membuat `usage_counters`; `0006_api_keys` membuat `api_keys`; `0007_webhooks` membuat `webhook_endpoints`, `webhook_events`, dan `webhook_deliveries`; `0008_audit_logs_read` menambah indeks baca `audit_logs`; `0009_contact_avatars` membuat `contact_avatars`; `0010_message_hidden` menambah kolom `messages.hidden_at`. Tabel §3.3 (`tenant_members`) dan §3.19 (`system_settings`) masih spesifikasi dan belum ada di migrasi — jangan dianggap sudah dibuat.

---

## 1. Konvensi

| Aspek | Aturan |
|---|---|
| Primary key | `uuid` (default `gen_random_uuid()`); prefix ID publik (`msg_`, `dev_`, `evt_`) direncanakan untuk resource baru, autentikasi memakai UUID polos |
| Timestamp | `timestamptz`, selalu UTC |
| Multi-tenant | Setiap tabel bisnis memiliki `tenant_id` NOT NULL |
| Soft delete | `deleted_at timestamptz NULL` hanya pada entitas yang butuh audit (`devices`, `users`) |
| Foreign key | Wajib; relasi antar-tabel bisnis memakai FK komposit `(tenant_id, id)` |
| Enumerasi | `text` + `CHECK` (lebih mudah dimigrasikan daripada `ENUM`) |
| JSON | `jsonb` untuk payload/job/content |
| Retensi | Dihapus oleh job terjadwal (lihat §9) |
| Skema | `public` untuk data bisnis, `wa_store` untuk kredensial `whatsmeow` |

Semua tabel bisnis memiliki indeks awal pada `tenant_id` (atau komposit yang dimulai `tenant_id`).

---

## 2. Diagram Relasi

```mermaid
erDiagram
    tenants ||--o{ users : "memiliki"
    tenants ||--o{ api_keys : "memiliki"
    tenants ||--o{ devices : "memiliki"
    tenants ||--o{ webhook_endpoints : "memiliki"
    tenants ||--o{ audit_logs : "mencatat"
    tenants ||--o{ usage_counters : "menghitung"
    tenants ||--o{ broadcasts : "memiliki"
    devices ||--o{ broadcasts : "mengirim siaran"
    broadcasts ||--o{ broadcast_recipients : "berisi"
    contacts ||--o| contact_avatars : "avatar"
    users ||--o{ auth_sessions : "login"
    users ||--o{ auth_tokens : "verifikasi"
    devices ||--o{ contacts : "mengenal"
    devices ||--o{ conversations : "memuat"
    devices ||--o{ messages : "mengirim"
    contacts ||--o{ conversations : "berpartisipasi"
    conversations ||--o{ messages : "berisi"
    messages ||--o{ message_status_events : "berstatus"
    messages ||--o{ jobs : "diproses"
    messages ||--o{ idempotency_keys : "dirujuk"
    webhook_endpoints ||--o{ webhook_deliveries : "menerima"
    webhook_events ||--o{ webhook_deliveries : "dikirim"
    tenants ||--o{ webhook_events : "menghasilkan"
    devices ||--o| wa_store_device : "sesi"
```

`wa_store_device` mewakili skema `wa_store` milik `whatsmeow` (bukan tabel bisnis).

---

## 3. Tabel

### 3.1 `tenants`

| Kolom | Tipe | Constraint |
|---|---|---|
| `id` | uuid | PK |
| `name` | text | NOT NULL |
| `status` | text | NOT NULL, CHECK (`active`,`suspended`) DEFAULT `active` |
| `timezone` | text | NOT NULL DEFAULT `Asia/Jakarta` |
| `default_country_code` | text | NOT NULL DEFAULT `62` |
| `created_at` | timestamptz | NOT NULL DEFAULT now() |
| `updated_at` | timestamptz | NOT NULL DEFAULT now() |

### 3.2 `users`

| Kolom | Tipe | Constraint |
|---|---|---|
| `id` | uuid | PK |
| `tenant_id` | uuid | NOT NULL, FK → `tenants(id)` |
| `name` | text | NOT NULL |
| `email` | text | NOT NULL |
| `pending_email` | text | NULL — email baru menunggu verifikasi |
| `password_hash` | text | NOT NULL |
| `role` | text | NOT NULL, CHECK (`user`,`super_admin`) DEFAULT `user` |
| `email_verified_at` | timestamptz | NULL |
| `status` | text | NOT NULL, CHECK (`unverified`,`active`,`suspended`) DEFAULT `unverified` |
| `deleted_at` | timestamptz | NULL |
| `created_at` | timestamptz | NOT NULL DEFAULT now() |
| `updated_at` | timestamptz | NOT NULL DEFAULT now() |

`email` unik secara case-insensitive melalui indeks `lower(email)`. `pending_email`
memiliki indeks unik parsial `lower(pending_email)` agar email baru tidak dipakai akun lain.

### 3.3 `tenant_members` (spesifikasi, belum dibuat)

| Kolom | Tipe | Constraint |
|---|---|---|
| `tenant_id` | uuid | FK → `tenants(id)` |
| `user_id` | uuid | FK → `users(id)` |
| `role` | text | CHECK (`owner`,`member`) DEFAULT `owner` |
| `created_at` | timestamptz | NOT NULL DEFAULT now() |

PK komposit `(tenant_id, user_id)`.

### 3.4 `auth_sessions`

Satu baris = satu pasangan access + refresh token. Rotasi refresh membuat baris baru
dengan `family_id` yang sama dan menandai baris lama lewat `replaced_by`; pemakaian ulang
refresh token lama mencabut seluruh family.

| Kolom | Tipe | Constraint |
|---|---|---|
| `id` | uuid | PK |
| `user_id` | uuid | NOT NULL, FK → `users(id)` ON DELETE CASCADE |
| `family_id` | uuid | NOT NULL — pengelompokan rotasi |
| `access_hash` | text | NOT NULL, UNIQUE |
| `access_expires_at` | timestamptz | NOT NULL |
| `refresh_hash` | text | NOT NULL, UNIQUE |
| `refresh_expires_at` | timestamptz | NOT NULL |
| `replaced_by` | uuid | NULL, FK → `auth_sessions(id)` |
| `revoked_at` | timestamptz | NULL |
| `ip` | inet | NULL |
| `user_agent` | text | NULL |
| `last_used_at` | timestamptz | NULL |
| `created_at` | timestamptz | NOT NULL DEFAULT now() |

Indeks: `(user_id)`, `(family_id)`, `(refresh_expires_at)`.

### 3.5 `auth_tokens`

Token OTP sekali pakai untuk verifikasi email, perubahan email, dan reset password.
Disimpan sebagai HMAC-SHA256 (`OTP_PEPPER`), bukan plaintext.

| Kolom | Tipe | Constraint |
|---|---|---|
| `id` | uuid | PK |
| `user_id` | uuid | NOT NULL, FK → `users(id)` ON DELETE CASCADE |
| `purpose` | text | NOT NULL, CHECK (`verify_email`,`change_email`,`reset_password`) |
| `token_hash` | text | NOT NULL |
| `target_email` | text | NULL — diisi untuk `change_email` |
| `attempts` | integer | NOT NULL DEFAULT 0, CHECK (≥ 0) |
| `expires_at` | timestamptz | NOT NULL |
| `used_at` | timestamptz | NULL |
| `created_at` | timestamptz | NOT NULL DEFAULT now() |

Indeks: `(user_id, purpose)`, `(token_hash)`, `(expires_at)`.

### 3.6 `devices`

| Kolom | Tipe | Constraint |
|---|---|---|
| `id` | uuid | PK |
| `tenant_id` | uuid | NOT NULL, FK → `tenants(id)` |
| `name` | text | NOT NULL |
| `phone_number` | text | NULL (terisi setelah pairing), UNIQUE bila NOT NULL |
| `status` | text | NOT NULL, CHECK (`pending`,`connecting`,`qr_pending`,`connected`,`disconnected`,`logged_out`,`error`,`suspended`) DEFAULT `pending` |
| `engine_instance_id` | text | NULL |
| `lease_expires_at` | timestamptz | NULL |
| `send_paused_until` | timestamptz | NULL — ditambah migrasi `0014_send_pacing`; device terjeda circuit breaker sampai waktu ini (plan 09) |
| `last_connected_at` | timestamptz | NULL |
| `deleted_at` | timestamptz | NULL |
| `created_at` | timestamptz | NOT NULL DEFAULT now() |
| `updated_at` | timestamptz | NOT NULL DEFAULT now() |

Constraint:
- `UNIQUE (tenant_id, id)` — target FK komposit.
- `UNIQUE (tenant_id, lower(name)) WHERE deleted_at IS NULL` — nama unik per tenant.
- `UNIQUE (phone_number) WHERE phone_number IS NOT NULL` — satu nomor hanya pada satu device dalam platform.
- Indeks: `(tenant_id, status)`, `(status, lease_expires_at)`.

### 3.7 `contacts`

| Kolom | Tipe | Constraint |
|---|---|---|
| `id` | uuid | PK |
| `tenant_id` | uuid | NOT NULL, FK → `tenants(id)` |
| `device_id` | uuid | NOT NULL |
| `jid` | text | NOT NULL — identitas asli WhatsApp |
| `lid` | text | NULL — identitas alternatif |
| `phone_number` | text | NULL — E.164 tanpa `+` |
| `display_name` | text | NULL |
| `is_on_wa` | boolean | NULL — ditambah migrasi `0014_send_pacing`; cache hasil cek WhatsApp (plan 09) |
| `wa_checked_at` | timestamptz | NULL — waktu cek WA terakhir; segar 30 hari |
| `created_at` | timestamptz | NOT NULL DEFAULT now() |
| `updated_at` | timestamptz | NOT NULL DEFAULT now() |

Constraint:
- `UNIQUE (tenant_id, id)`
- `UNIQUE (device_id, jid)`
- FK komposit `(tenant_id, device_id)` → `devices(tenant_id, id)`
- Indeks: `(tenant_id, phone_number)`, `(tenant_id, lid)`.

### 3.7b `contact_avatars` (migrasi `0009_contact_avatars`)

Avatar kontak yang diambil dari WhatsApp; satu baris per kontak.

| Kolom | Tipe | Constraint |
|---|---|---|
| `contact_id` | uuid | PK, FK → `contacts(id)` ON DELETE CASCADE |
| `tenant_id` | uuid | NOT NULL, FK → `tenants(id)` ON DELETE CASCADE |
| `url` | text | NOT NULL DEFAULT `''` |
| `picture_id` | text | NOT NULL DEFAULT `''` |
| `not_found` | boolean | NOT NULL DEFAULT `false` |
| `fetched_at` | timestamptz | NULL |
| `requested_at` | timestamptz | NOT NULL DEFAULT now() |

Indeks: `(tenant_id)`.

### 3.8 `conversations`

| Kolom | Tipe | Constraint |
|---|---|---|
| `id` | uuid | PK |
| `tenant_id` | uuid | NOT NULL |
| `device_id` | uuid | NOT NULL |
| `contact_id` | uuid | NOT NULL |
| `last_message_id` | uuid | NULL |
| `last_message_at` | timestamptz | NULL |
| `unread_count` | integer | NOT NULL DEFAULT 0 CHECK (`>= 0`) |
| `created_at` | timestamptz | NOT NULL DEFAULT now() |
| `updated_at` | timestamptz | NOT NULL DEFAULT now() |

Constraint:
- `UNIQUE (tenant_id, device_id, contact_id)`
- `UNIQUE (tenant_id, id)`
- FK komposit `(tenant_id, device_id)` → `devices`, `(tenant_id, contact_id)` → `contacts`
- Indeks: `(tenant_id, last_message_at DESC NULLS LAST)`.

### 3.9 `messages`

| Kolom | Tipe | Constraint |
|---|---|---|
| `id` | uuid | PK |
| `tenant_id` | uuid | NOT NULL |
| `device_id` | uuid | NOT NULL |
| `conversation_id` | uuid | NOT NULL |
| `direction` | text | NOT NULL, CHECK (`inbound`,`outbound`) |
| `type` | text | NOT NULL, CHECK (`text`,`image`,`document`,`video`,`audio`,`location`,`unsupported`) |
| `content` | jsonb | NOT NULL DEFAULT `{}` |
| `status` | text | NOT NULL — lihat §4 |
| `provider_message_id` | text | NULL — ID dari WhatsApp |
| `client_reference` | text | NULL |
| `source` | text | NOT NULL, CHECK (`platform`,`external_device`) DEFAULT `platform` |
| `failure_code` | text | NULL |
| `failure_reason` | text | NULL |
| `created_at` | timestamptz | NOT NULL DEFAULT now() |
| `sent_at` | timestamptz | NULL |
| `delivered_at` | timestamptz | NULL |
| `read_at` | timestamptz | NULL |
| `hidden_at` | timestamptz | NULL — ditambah migrasi `0010_message_hidden`; pesan tersembunyi dikeluarkan dari tampilan riwayat |

Constraint:
- `UNIQUE (device_id, provider_message_id) WHERE provider_message_id IS NOT NULL` — dedup inbound.
- `UNIQUE (tenant_id, id)`
- FK komposit `(tenant_id, device_id)` → `devices`, `(tenant_id, conversation_id)` → `conversations`
- Indeks: `(tenant_id, device_id, created_at DESC)`, `(conversation_id, created_at DESC)`, `(tenant_id, status)`, `(client_reference)`.

### 3.9b `broadcasts` / `broadcast_recipients`

Batch kirim massal; tiap penerima valid merujuk `messages` lewat `message_id`.

**broadcasts:** `id`, `tenant_id`, `device_id`, `name`, `type`, `content` jsonb, `status` (`draft|queued|running|completed|cancelled|failed`), counters `total/queued/sent/failed/skipped`, `created_at`, `started_at`, `finished_at`. FK `(tenant_id, device_id)` → `devices`.

**broadcast_recipients:** `id`, `broadcast_id`, `tenant_id`, `phone_number`, `message_id` nullable, `status` (`pending|queued|sent|failed|skipped`), `failure_code/reason`, timestamps. `UNIQUE (broadcast_id, phone_number)`.

### 3.10 `message_status_events`

Append-only; sumber timeline status.

| Kolom | Tipe | Constraint |
|---|---|---|
| `id` | uuid | PK |
| `message_id` | uuid | NOT NULL, FK → `messages(id)` ON DELETE CASCADE |
| `status` | text | NOT NULL |
| `occurred_at` | timestamptz | NOT NULL |
| `raw_ref` | jsonb | NULL — metadata receipt tanpa konten sensitif |
| `created_at` | timestamptz | NOT NULL DEFAULT now() |

Indeks: `(message_id, occurred_at)`.

### 3.11 `idempotency_keys`

| Kolom | Tipe | Constraint |
|---|---|---|
| `tenant_id` | uuid | NOT NULL |
| `key` | text | NOT NULL |
| `request_hash` | text | NOT NULL |
| `message_id` | uuid | NULL |
| `status` | text | NOT NULL, CHECK (`in_progress`,`completed`) |
| `expires_at` | timestamptz | NOT NULL |
| `created_at` | timestamptz | NOT NULL DEFAULT now() |

PK komposit `(tenant_id, key)`; indeks `(expires_at)` untuk pembersihan.

### 3.12 `jobs`

| Kolom | Tipe | Constraint |
|---|---|---|
| `id` | uuid | PK |
| `tenant_id` | uuid | NOT NULL |
| `type` | text | NOT NULL — `send_message`, `webhook_delivery`, `retention`, dst. |
| `payload` | jsonb | NOT NULL |
| `status` | text | NOT NULL, CHECK (`queued`,`processing`,`done`,`failed`,`cancelled`) DEFAULT `queued` |
| `stage` | text | NULL, CHECK (`claimed`,`dispatching`,`done`) |
| `attempts` | integer | NOT NULL DEFAULT 0 |
| `max_attempts` | integer | NOT NULL DEFAULT 5 |
| `run_at` | timestamptz | NOT NULL DEFAULT now() |
| `locked_by` | text | NULL |
| `locked_until` | timestamptz | NULL |
| `last_error` | text | NULL |
| `created_at` | timestamptz | NOT NULL DEFAULT now() |
| `updated_at` | timestamptz | NOT NULL DEFAULT now() |

Indeks:
- `(status, run_at)` — klaim job.
- `(tenant_id, status)` — hitung panjang antrean/backpressure.
- `(status, locked_until)` — reaper.

### 3.13 `api_keys`

| Kolom | Tipe | Constraint |
|---|---|---|
| `id` | uuid | PK |
| `tenant_id` | uuid | NOT NULL, FK → `tenants(id)` |
| `name` | text | NOT NULL |
| `key_prefix` | text | NOT NULL, UNIQUE |
| `key_hash` | text | NOT NULL |
| `scopes` | text[] | NOT NULL DEFAULT `{}` |
| `status` | text | NOT NULL, CHECK (`active`,`revoked`) DEFAULT `active` |
| `last_used_at` | timestamptz | NULL |
| `expires_at` | timestamptz | NULL |
| `revoked_at` | timestamptz | NULL |
| `created_at` | timestamptz | NOT NULL DEFAULT now() |

Indeks: `(tenant_id, status)`. Secret tidak pernah disimpan dalam bentuk plaintext.

### 3.14 `webhook_endpoints`

| Kolom | Tipe | Constraint |
|---|---|---|
| `id` | uuid | PK |
| `tenant_id` | uuid | NOT NULL, FK → `tenants(id)` |
| `url` | text | NOT NULL |
| `secret_encrypted` | bytea | NOT NULL — perlu plaintext untuk HMAC, disimpan terenkripsi |
| `secret_prev_encrypted` | bytea | NULL — jendela rotasi 24 jam |
| `secret_rotated_at` | timestamptz | NULL |
| `events` | text[] | NOT NULL DEFAULT `{}` |
| `status` | text | NOT NULL, CHECK (`active`,`paused`,`disabled`) DEFAULT `active` |
| `consecutive_failures` | integer | NOT NULL DEFAULT 0 |
| `created_at` | timestamptz | NOT NULL DEFAULT now() |
| `updated_at` | timestamptz | NOT NULL DEFAULT now() |

Indeks: `(tenant_id, status)`.

> Berbeda dari `api_keys` yang cukup di-hash, secret webhook harus dapat dipakai ulang untuk menandatangani payload, sehingga disimpan terenkripsi dengan kunci dari secret store.

### 3.15 `webhook_events`

Outbox event yang akan dikirim ke endpoint tenant.

| Kolom | Tipe | Constraint |
|---|---|---|
| `id` | uuid | PK — dipakai sebagai `event_id` |
| `tenant_id` | uuid | NOT NULL, FK → `tenants(id)` |
| `type` | text | NOT NULL |
| `payload` | jsonb | NOT NULL |
| `created_at` | timestamptz | NOT NULL DEFAULT now() |

Indeks: `(tenant_id, created_at DESC)`.

### 3.16 `webhook_deliveries`

| Kolom | Tipe | Constraint |
|---|---|---|
| `id` | uuid | PK |
| `tenant_id` | uuid | NOT NULL |
| `endpoint_id` | uuid | NOT NULL, FK → `webhook_endpoints(id)` ON DELETE CASCADE |
| `event_id` | uuid | NOT NULL, FK → `webhook_events(id)` |
| `attempt` | integer | NOT NULL DEFAULT 1 |
| `http_status` | integer | NULL |
| `response_ms` | integer | NULL |
| `response_snippet` | text | NULL — dipotong 2 KB |
| `status` | text | NOT NULL, CHECK (`pending`,`success`,`failed`,`exhausted`) |
| `next_attempt_at` | timestamptz | NULL |
| `created_at` | timestamptz | NOT NULL DEFAULT now() |

Indeks: `(endpoint_id, created_at DESC)`, `(status, next_attempt_at)`.

### 3.17 `usage_counters`

| Kolom | Tipe | Constraint |
|---|---|---|
| `tenant_id` | uuid | NOT NULL |
| `date` | date | NOT NULL — tanggal pada zona waktu tenant |
| `outbound_count` | integer | NOT NULL DEFAULT 0 |
| `inbound_count` | integer | NOT NULL DEFAULT 0 |

PK komposit `(tenant_id, date)`.

### 3.18 `audit_logs`

Append-only, tanpa secret.

| Kolom | Tipe | Constraint |
|---|---|---|
| `id` | uuid | PK |
| `tenant_id` | uuid | NULL (aksi sistem/global) |
| `actor_type` | text | NOT NULL, CHECK (`user`,`api_key`,`admin`,`system`) |
| `actor_id` | uuid | NULL |
| `action` | text | NOT NULL |
| `resource_type` | text | NOT NULL |
| `resource_id` | uuid | NULL |
| `ip` | inet | NULL |
| `request_id` | text | NULL |
| `reason` | text | NULL — wajib untuk aksi admin |
| `created_at` | timestamptz | NOT NULL DEFAULT now() |

Indeks aktual: `(tenant_id, created_at DESC)` dan `(action, created_at DESC)` dari `0001_auth`; migrasi `0008_audit_logs_read` menambah indeks baca `audit_logs_tenant_created_id_idx` pada `(tenant_id, created_at DESC, id DESC)` dan `audit_logs_tenant_action_created_idx` pada `(tenant_id, action, created_at DESC)`. Indeks `(resource_type, resource_id)` dapat ditambahkan saat halaman investigasi admin dikerjakan.

### 3.19 `system_settings` (spesifikasi, belum dibuat)

| Kolom | Tipe | Constraint |
|---|---|---|
| `key` | text | NOT NULL |
| `value` | jsonb | NOT NULL |
| `scope` | text | NOT NULL, CHECK (`global`,`tenant`) DEFAULT `global` |
| `tenant_id` | uuid | NULL |

> Belum ada di migrasi `0001`–`0010`; tabel ini adalah spesifikasi sebelum dibuat, bukan skema yang sudah berjalan.

`UNIQUE (key, scope, tenant_id)`; `CHECK (scope = 'global' OR tenant_id IS NOT NULL)`.

### 3.20 `wa_store.*` (skema terpisah)

Tabel milik `whatsmeow` (`device`, `identity_key`, `session`, `pre_key`, `app_state_version`, `app_state_mutation_mac`, dst.).

- Skema dan role database berbeda dari aplikasi bisnis.
- Tidak diakses langsung oleh modul bisnis; hanya modul `whatsapp`.
- Kredensial tidak pernah masuk log, backup terenkripsi, akses produksi minimal.
- Tidak memiliki `tenant_id`; pemetaan dilakukan lewat `devices.id` di skema bisnis.

---

## 4. Enumerasi Status

| Entitas | Nilai |
|---|---|
| `devices.status` | `pending`, `connecting`, `qr_pending`, `connected`, `disconnected`, `logged_out`, `error`, `suspended` |
| `messages.status` (outbound) | `queued`, `processing`, `sent`, `delivered`, `read`, `failed`, `cancelled` |
| `messages.status` (inbound) | `received` |
| `jobs.status` | `queued`, `processing`, `done`, `failed`, `cancelled` |
| `jobs.stage` | `claimed`, `dispatching`, `done` |
| `webhook_endpoints.status` | `active`, `paused`, `disabled` |
| `webhook_deliveries.status` | `pending`, `success`, `failed`, `exhausted` |
| `tenants.status` | `active`, `suspended` |
| `users.status` | `unverified`, `active`, `suspended` |

Status pesan outbound hanya bergerak maju; `failed` dan `cancelled` terminal. Receipt yang datang tidak berurutan tidak menurunkan status.

---

## 5. Relasi & Aturan Integritas

| Relasi | Kardinalitas | Aturan |
|---|---|---|
| `tenants` → `users` | 1 : N (MVP efektif 1:1) | User tidak dapat pindah tenant |
| `tenants` → `devices` | 1 : N | Batas device per tenant dari `system_settings` |
| `devices` → `contacts` | 1 : N | Contact unik per `(device_id, jid)` |
| `devices` + `contacts` → `conversations` | 1 : 1 per pasangan | Unik `(tenant_id, device_id, contact_id)` |
| `conversations` → `messages` | 1 : N | Pesan selalu memiliki conversation |
| `messages` → `message_status_events` | 1 : N | Append-only |
| `messages` → `jobs` | 1 : N | Job merujuk pesan lewat `payload.message_id` |
| `tenant` → `webhook_endpoints` | 1 : N | Maksimum 3 endpoint (free tier) |
| `webhook_events` → `webhook_deliveries` | 1 : N | Satu event dapat dikirim ke beberapa endpoint |
| `tenants` → `usage_counters` | 1 : N per hari | Satu baris per tanggal |
| `devices` → `wa_store.device` | 1 : 1 | Session dihapus saat logout/delete |

Aturan hapus:
- `devices` soft-delete; session `wa_store` dihapus permanen.
- `messages` dihapus oleh retensi; `message_status_events` ikut terhapus (CASCADE).
- `webhook_endpoints` dihapus → `webhook_deliveries` ikut terhapus (CASCADE).
- `users` soft-delete; data tenant dianonimisasi dalam 30 hari.

---

## 6. Isolasi Tenant di Level Database

1. **FK komposit** `(tenant_id, id)` pada tabel induk (`devices`, `conversations`, `contacts`) sehingga anak tidak dapat merujuk resource tenant lain meski `tenant_id` dipalsukan.
2. **RLS (opsional, evaluasi MVP):** setiap transaksi menjalankan `SET LOCAL app.tenant_id = $1`; policy `USING (tenant_id = current_setting('app.tenant_id')::uuid)`.
3. **Role aplikasi** tidak memiliki hak `BYPASSRLS`; migrasi memakai role terpisah.
4. **Test wajib:** setiap endpoint yang menerima ID resource diuji lintas-tenant dan harus mengembalikan `404`.

---

## 7. Indeks Minimum

| Tabel | Indeks |
|---|---|
| `users` | `UNIQUE (lower(email))`, `UNIQUE (lower(pending_email)) WHERE pending_email IS NOT NULL` |
| `auth_sessions` | `(user_id)`, `(family_id)`, `(refresh_expires_at)` |
| `auth_tokens` | `(user_id, purpose)`, `(token_hash)`, `(expires_at)` |
| `devices` | `(tenant_id, status)`, `UNIQUE (tenant_id, lower(name)) WHERE deleted_at IS NULL`, `UNIQUE (phone_number)` |
| `contacts` | `UNIQUE (device_id, jid)`, `(tenant_id, phone_number)` |
| `conversations` | `UNIQUE (tenant_id, device_id, contact_id)`, `(tenant_id, last_message_at DESC)` |
| `messages` | `(tenant_id, device_id, created_at DESC)`, `UNIQUE (device_id, provider_message_id)`, `(conversation_id, created_at DESC)`, `(tenant_id, status)` |
| `jobs` | `(status, run_at)`, `(status, locked_until)`, `(tenant_id, status)` |
| `idempotency_keys` | PK `(tenant_id, key)`, `(expires_at)` |
| `webhook_deliveries` | `(endpoint_id, created_at DESC)`, `(status, next_attempt_at)` |
| `contact_avatars` | PK `(contact_id)`, `(tenant_id)` (migrasi `0009`) |
| `messages` (`hidden_at`) | Indeks visibilitas `(tenant_id, created_at DESC) WHERE hidden_at IS NULL` (migrasi `0010`) |
| `audit_logs` | `(tenant_id, created_at DESC)`, `(tenant_id, created_at DESC, id DESC)`, `(tenant_id, action, created_at DESC)` (migrasi `0001` + `0008`) |

Partisi bulanan pada `messages` disiapkan bila volume tumbuh; tidak wajib di MVP.

---

## 8. Catatan Desain

- `provider_message_id` unik per device — WhatsApp dapat mengirim ulang event yang sama.
- Kontak menyimpan `jid` dan `lid` karena identitas LID tidak selalu dapat dipetakan ke nomor telepon.
- `client_reference` berasal dari klien dan dikembalikan pada Webhook, bukan pengganti `message_id`.
- Pesan dari ponsel utama pengguna disimpan sebagai `outbound` dengan `source = external_device` agar inbox lengkap.
- `consecutive_failures` pada `webhook_endpoints` dipakai untuk auto-pause setelah ambang (default 50).
- `secret_encrypted` memakai kunci dari secret store, bukan kunci yang tersimpan di database.

---

## 9. Retensi & Pembersihan

Job retensi aktif dijalankan binary `worker` (`backend/internal/retention`, dikontrol `RETENTION_*`); tabel di bawah adalah kebijakan dan statusnya, bukan janji bahwa seluruh baris sudah terverifikasi diuji.

| Data | Retensi | Aksi job |
|---|---|---|
| `messages` + `message_status_events` | 30 hari | Hapus permanen |
| `webhook_deliveries` | 30 hari | Hapus |
| `jobs` berstatus `done`/`failed` | 7 hari | Hapus |
| `audit_logs` | 12 bulan | Arsip/hapus |
| `auth_sessions` kedaluwarsa | Masa berlaku + 7 hari | Hapus |
| `idempotency_keys` | ≥ 24 jam | Hapus setelah `expires_at` |
| Data akun setelah penghapusan | 30 hari | Hapus/anonymize |

Metadata agregat statistik dapat dipertahankan tanpa konten dan tanpa identitas kontak. Backup mengikuti siklus rotasi sehingga data yang dihapus hilang dari backup pada siklus berikutnya.
