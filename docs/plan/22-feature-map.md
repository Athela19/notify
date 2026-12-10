# Pemetaan 15 Modul ke Roadmap Notify

**Status:** Aktif (dokumen rujukan, bukan plan eksekusi langsung)
**Revisi:** 2026-11-18
**Sumber:** Daftar fitur "WhatsApp Gateway" (analisis kompetitor, didiskusikan 2026-11-18).

Dokumen ini memetakan 15 modul kompetitor ke `docs/feat/*` (kondisi kode hari ini) dan `docs/plan/*` (backlog). Legenda:

- **[Kode]** — sudah ada di kode/terdokumentasi `docs/feat/*`
- **[Plan NN]** — ada rencana implementasi di `docs/plan/NN-*.md` (belum dikerjakan)
- **[Backlog]** — diakui sebagai gap; belum ada plan
- **[Keputusan]** — butuh keputusan produk sebelum dikerjakan
- **[Di luar]** — di luar scope awal; dicatat, tidak direncanakan

## Keputusan scope (mengikat)

1. **Chat 1:1 saja** — grup, channel/newsletter, dan Status tidak diproses (TRD §2, PRD). Fitur "Group Message", "Group AutoReply", "Group Greeter" dari daftar kompetitor **[Keputusan]** — tidak dikerjakan kecuali TRD direvisi.
2. **Gateway tidak resmi (QR/Web protocol)** — tidak pindah ke WhatsApp Cloud API resmi untuk fase awal.
3. **Rp.500 per pesan outbound** — keputusan 2026-11-18; tidak ada kuota harian. Keputusan ini **belum terimplementasi** di kode (plan 03/04); konstanta lama 500/hari masih ada di `GET /usage`.
4. **10 per halaman** — standar pagination UI.
5. **Agency/Sub-account** (modul 14) **[Keputusan]** — tidak dikerjakan; skema multi-user tenant (plan 15) adalah batasan tenant tunggal.
6. **Product & Order** (modul 12) **[Di luar]** untuk roadmap awal (`docs/feat/19-PRODUCT-ORDER.md` sebagai stub).
7. **AI Chatbot / Knowledge Base** **[Keputusan]** — menunggu keputusan model, biaya, guardrail; hanya fase lanjutan plan 14.

## Ringkasan 15 modul

| # | Modul kompetitor | Kondisi kode | Kepemilikan plan | Feat doc |
|---|---|---|---|---|
| 1 | Dashboard | [Kode] sebagian besar selesai | [Plan 04] (kartu biaya) | `docs/feat/02-DASHBOARD.md` |
| 2 | WhatsApp Device Management | [Kode] selesai | — | `docs/feat/03-DEVICE.md` |
| 3 | Inbox & Live Chat | [Kode] MVP selesai | Backlog: conversation status, contact profile, search | `docs/feat/04-MESSAGING.md` |
| 4 | Multi CS Management | Belum ada | [Plan 16] (+15 prasyarat) | `docs/feat/13-MULTI-CS.md` |
| 5 | Contact Management | Tabel `contacts` ada (inbound); modul belum | [Plan 12] | `docs/feat/12-CONTACTS.md` |
| 6 | WhatsApp Siaran | [Kode] MVP selesai | [Plan 08] (scheduler) | `docs/feat/04-MESSAGING.md` |
| 7 | Campaign Management | Belum ada | [Plan 13] | `docs/feat/14-CAMPAIGN.md` |
| 8 | Automation & Chatbot | Belum ada | [Plan 14] | `docs/feat/15-AUTOMATION.md` |
| 9 | Message Reports | Data event ada; modul belum | [Plan 02] | `docs/feat/16-REPORTS.md` |
| 10 | API & Integration | [Kode] API keys/webhook/queue + dokumentasi API selesai | [Plan 03] (limit/rate-limit & harga); item menu sidebar docs di [Plan 19] | `docs/feat/05-API-KEY.md`, `docs/feat/06-WEBHOOK.md`, `docs/feat/20-API-DOCS.md` |
| 11 | Chat Widget | Belum ada | [Plan 17] | `docs/feat/17-WIDGET.md` |
| 12 | Product & Order Mgmt | Belum ada | [Di luar] (stub) | `docs/feat/19-PRODUCT-ORDER.md` |
| 13 | Billing & Subscription | Metering dirancang; billing belum | [Plan 03], [Plan 05], [Plan 04], [Plan 21] | `docs/feat/18-BILLING.md` |
| 14 | User & Tenant Mgmt | [Kode] auth, sesi, audit selesai; sisanya plan | [Plan 05], [Plan 20], [Plan 15] | `docs/feat/01-AUTHENTICATION.md`, `docs/feat/09-ADMIN.md`, `docs/feat/10-AUDIT-LOG.md` |
| 15 | System Settings | [Kode] sebagian | [Plan 18], [Plan 19] | `docs/feat/01-AUTHENTICATION.md`, `docs/feat/11-APP-SHELL.md` |

## Rincian per modul

### 1. Dashboard

- [Kode] Overview Dashboard — KPI perangkat, pesan gagal, diterima, statistik periode, aktivitas terbaru (feat/02).
- [Kode] Message Statistics — `GET /dashboard/stats` per periode.
- [Kode] Device Statistics — kartu Total Perangkat + status.
- [Kode] Recent Activities — `dashboard/activities` + infinite scroll.
- [Plan 04] Usage Statistics — diganti: Total Pengeluaran = outbound bulan berjalan × Rp.500; "kuota harian" dibatalkan.
- [Backlog] Kartu Device Statistics lebih detail (online/offline/error breakdown) — opsional, tidak ada plan.

### 2. WhatsApp Device Management

- [Kode] Device List, Connect (QR), Status, Session (engine), Reconnect, multi-device, lifecycle activate/deactivate/logout (feat/03).
- [Kode] Device Session — logout menghapus sesi; reconnect mengambil ulang sesi.
- [Backlog] Device Settings per nomor (nama tampilan? auto-reply default?) — tidak ada requirement dari PRD; tunggu input.
- [Kode] Semua device CRUD + pairing tercatat audit.

### 3. Inbox & Live Chat

- [Kode] Unified Inbox — daftar percakapan lintas device (`/conversations`), realtime WebSocket.
- [Kode] Live Chat — baca + balas (teks/media) langsung dari dashboard.
- [Kode] Conversation History — riwayat percakapan tersimpan.
- [Kode] Message Reply — `POST /conversations/{id}/messages`.
- [Kode] Media Messages — kirim/terima gambar, dokumen, video, audio (upload multipart; batas 16 MiB).
- [Kode] Message Search — filter/pencarian pada riwayat Messages.
- [Backlog] Conversation Status (open/pending/resolved) — kolom status + workflow belum ada; lihat plan 16 (hal ini terkait CS/assignment).
- [Backlog] Contact Profile dalam panel percakapan (nama, nomor, metadata custom field) — bergantung plan 12.
- [Kode] Message Status — sent/delivered/read/failed (status events) + Webhook `message.*`.
- [Di luar] Group chat — TRD: 1:1 saja.

### 4. Multi CS Management

Semua **[Plan 16]** (butuh [Plan 15] multi-user dulu), dipetakan di `docs/feat/13-MULTI-CS.md`:

- CS Management, Chat Assignment, Chat Transfer, Department Management, Chat Funneling, Internal Notes, CS Performance, Working Hours (per CS), Auto Assignment.

### 5. Contact Management

Semua **[Plan 12]** (`docs/feat/12-CONTACTS.md`), kecuali:

- [Kode] Tabel `contacts` terisi otomatis dari inbound (basis modul).
- Contact List, Add Contact, Import (CSV/Excel), Export, Groups, Tags, Custom Fields, Validation, Duplicate Detection, Segmentation → plan 12.

### 6. WhatsApp Siaran

- [Kode] Create Siaran, Bulk Message, Siaran History, media siaran, multi-nomor, progress, cancel, repeat-send/resend gagal (feat/04).
- [Kode] Single Message — via `POST /messages`/composer (satu nomor).
- [Kode] Batch Sending — queue pacing (engine + worker). (`dispatcher` hanya mengantar notifikasi webhook keluar, bukan pengiriman siaran.)
- [Plan 08] Scheduled Siaran — plan siaran scheduler.
- [Backlog] Personalization (`{{nama}}`) — dimasukkan plan 13 (campaign), bukan 08; siaran sederhana tetap polos.
- [Di luar] **Group Message** — TRD: 1:1 saja. [Keputusan] jika produk menginginkan.
- [Kode] Failed Message Retry — resend via endpoint messages (hanya gagal).

### 7. Campaign Management

Semua **[Plan 13]** (`docs/feat/14-CAMPAIGN.md`; prasyarat 08 + 12):

- Campaign Builder (wizard), Drip Campaign, Follow-up Automation, Campaign Scheduling, Campaign Analytics, Audience Segmentation.
- Lead Capture — [Keputusan]/fase 2; butuh form/widget publik (lihat plan 17).
- Lead Management — sama dengan Contacts + tag/segment (plan 12).

### 8. Automation & Chatbot

- [Plan 14] Smart AutoReply (keyword), Keyword Rules, Auto Reply Schedule, Offline Reply, Conditional Reply (sederhana).
- [Backlog] Chatbot Flow Builder — fase lanjutan plan 14 (belum dijanjikan).
- [Keputusan] AI Chatbot + AI Knowledge Base — butuh keputusan produk (model/biaya/guardrail). Tidak dikerjakan tanpa itu.
- [Di luar] Group AutoReply, Group Greeter — TRD 1:1.

### 9. Message Reports

Semua **[Plan 02]** (`docs/feat/16-REPORTS.md`):

- Send/Incoming/Outgoing/Delivered/Read/Failed Report, Message Detail (reuse Messages), Export Reports (CSV stream).
- [Kode] Sebagian besar data sudah tersedia sebagai bahan laporan.

### 10. API & Integration

- [Kode] REST API, API Key Management (scope, rate limit, UI), Webhook Management (HMAC, rotate secret, redeliver, deliveries log) (feat/05, 06).
- [Kode] Webhook Logs — `GET /webhooks/{id}/deliveries` + redeliver.
- [Kode] Callback Events — event `message.received/sent/delivered/read/failed` dan `device.connected/disconnected/logged_out` (daftar subscribable di `internal/webhook/service.go`). Event siaran (`broadcast.*`) dan `webhook.disabled` **tidak** ada di daftar tersebut saat sinkronisasi ini.
- [Kode] API Documentation — OpenAPI 3.1 + Swagger UI same-origin sudah diimplementasikan (plan 07 selesai; spec di `backend/docs/openapi/`, UI di `/swagger/` via `SWAGGER_ENABLED`, feat/20). Item menu "Dokumentasi API" di sidebar frontend tetap pekerjaan plan 19.
- [Backlog] API Usage Statistics — sebagian tersedia via `usage_counters` + metrics; belum ada halaman khusus; tidak ada plan (kandidat plan 03/05 dashboard monitoring).
- [Di luar] Integration Plugins (Shopify/WooCommerce/dll) — out of scope awal; revisit setelah modul 12.

### 11. Chat Widget

Semua **[Plan 17]** (`docs/feat/17-WIDGET.md`): Widget Builder, Customization, Welcome Message, Embed Code, Widget Analytics (impresi/klik), Multi Agent Widget (fase 2, butuh plan 16).

### 12. Product & Order Management

- [Di luar] Semua (Product Management, Order Management, Order Tracking, Shipping Cost, CS Order, Order Reports, Product Link Rotator, Click Analytics) — `docs/feat/19-PRODUCT-ORDER.md` stub; menunggu stabilnya contacts/campaign/CS; kemungkinan integrasi commerce existing, bukan bangun sendiri.

### 13. Billing & Subscription

- [Kode] Usage/Metering — `usage_counters` + `BumpUsage`.
- [Plan 03] Konfigurasi harga `price_per_message_idr=500` + limit paket.
- [Plan 04] Total Pengeluaran (bulan berjalan) di Ringkasan.
- [Plan 05] Admin settings (harga & limit dapat diubah tanpa deploy).
- [Plan 21] Subscription Plans, My Subscription, Upgrade/Renewal, Payment History, Payment Gateway, Invoice, Transaction History — fase 2, butuh keputusan bisnis/legal.
- [Plan 21 fase 1] Usage quota → monitoring pemakaian (tanpa kuota bar).

### 14. User & Tenant Management

- [Kode] User Management (register/login/sesi/password/email) — feat/01.
- [Kode] Tenant Settings — pengaturan workspace (nama, timezone).
- [Kode] Session Management — cabut sesi (feat/01).
- [Kode] Activity Logs / Audit Logs — feat/10; `audit-logs` API + UI (feat/11? tidak — audit log UI ada di Settings? lihat `docs/feat/10-AUDIT-LOG.md`).
- [Plan 05] Tenant Management (admin) — daftar/suspend/override limit semua tenant.
- [Plan 20] Ekspor & hapus akun (privacy).
- [Plan 15] Role Management + multi-user (owner/admin/member).
- [Backlog] Permission granular (per modul) — kandidat fase lanjutan plan 15.
- [Keputusan]/[Di luar] Agency Management, Sub-account Management — di luar scope (satu tenant = satu akun bisnis).
- [Backlog] Invitation flow — bagian plan 15.

### 15. System Settings

- [Kode] General/Profile Settings — pengaturan profil, password, email, workspace, sesi (feat/01, feat/07-plan).
- [Kode] Timezone Settings — `tenants.timezone` (dipakai dashboard/usage).
- [Kode] Security Settings — password policy, sessions, 2FA? (2FA belum).
- [Kode] Audit Logs — feat/10.
- [Plan 18] Notification Settings — notifikasi in-app (preferensi fase 2).
- [Plan 19] App Shell — global search, sidebar collapsed, dark mode, tautan Dokumentasi API.
- [Backlog] Working Hours (jam operasional bisnis) — direncanakan di plan 14 (jam operasional untuk autoreply/offline).
- [Backlog] File Storage Settings (MEDIA_DIR, retensi) — env; belum ada UI; tidak ada plan (AGENT §5 menyebut `MEDIA_DIR`).

## Urutan eksekusi yang disarankan

1. **01 uiux-design-audit** — fondasi tampilan; kerjakan sebelum plan yang menyentuh UI.
2. **02 message-reports** — data sudah ada, nilai langsung, paling murah.
3. **03 usage-limits + 04 dashboard-cost-card** — merapikan "kuota" jadi Rp.500/pesan di UI/API.
4. **05 admin-console** — memakai konfigurasi limit/harga dari plan 03.
5. **06 audit-code** — audit keamanan/standar sebelum kontrak API didokumentasikan.
6. **07 swagger** — **SELESAI** (docs API sudah tersedia di `/swagger/`); bukan lagi langkah antrian. Bila 03+04 mengubah kontrak `GET /usage`, perbarui spec OpenAPI pada perubahan yang sama.
7. **08 broadcast-scheduler** — prasyarat campaign.
8. **09 anti-ban-pacing** → **10 known-recipient gate** → **11 opt-out** — jalur kirim aman dan patuh keputusan produk.
9. **12 contacts** → **13 campaign** → **14 automation** — marketing chain.
10. **15 multi-user** → **16 multi-cs** → **17 widget** — CS chain.
11. **18 in-app-notifications** dan **19 app-shell-enhancements** — kecil, kapan pun; untuk app shell, Swagger UI sudah tersedia sejak 07 selesai, yang tersisa hanya menambahkan item menu "Dokumentasi API" ke sidebar.
12. **20 account-privacy** — setelah multi-user (15) bila diperlukan.
13. **21 billing** — setelah keputusan bisnis/legal dan plan 03+04.
14. **22 feature-map** — dokumen rujukan, diperbarui setiap plan ditutup.

## Aturan pemeliharaan dokumen ini

- Setiap plan baru wajib menyebut feat doc yang akan dibuat/diperbarui; setiap feat doc wajib menyebut plan yang relevan.
- Stub feat (12–23) adalah **status jujur**: "Belum diimplementasikan" sampai plan-nya tuntas.
- Saat plan tuntas dan `docs/feat` diperbarui, perbarui juga tabel "Ringkasan 15 modul" di sini.
- Keputusan scope di atas mengikat; mengubahnya = revisi TRD/PRD dulu, baru tabel di sini.
