# WANOT — DESIGN SYSTEM

**Product:** Wanot  
**Document:** Design System & UI Guidelines  
**Version:** 1.0  
**Status:** Initial Design Specification  
**Frontend:** React + Vite + TypeScript  
**Design Direction:** Modern Corporate SaaS

---

# 1. Design Philosophy

## 1.1. Overview

Wanot adalah WhatsApp Notification & Messaging Gateway berbasis SaaS yang memungkinkan pengguna mengelola koneksi WhatsApp, mengirim dan menerima pesan, mengelola API Key, serta mengintegrasikan komunikasi WhatsApp melalui REST API dan Webhook.

Antarmuka Wanot harus memberikan kesan:

- Professional.
- Trustworthy.
- Clean.
- Minimalist.
- Consistent.
- Functional.
- Enterprise-ready.

Desain harus mengutamakan kejelasan informasi, kemudahan navigasi, dan efisiensi operasional.

## 1.2. Design Direction

Gunakan pendekatan **Modern Corporate SaaS**.

Referensi prinsip desain:
- Stripe: struktur dashboard, tabel, dan informasi bisnis.
- Linear: konsistensi komponen dan hierarki visual.
- Vercel: minimalisme dan tipografi.

Referensi tersebut hanya digunakan sebagai inspirasi prinsip desain, bukan untuk menyalin tampilan secara langsung.

## 1.3. Design Principles

### A. Clarity Over Decoration

Setiap elemen visual harus memiliki fungsi.

Hindari dekorasi yang tidak membantu pengguna memahami informasi atau menyelesaikan pekerjaan.

### B. Consistency

Semua halaman harus menggunakan sistem visual, spacing, typography, dan komponen yang konsisten.

### C. Information Hierarchy

Informasi penting harus mudah ditemukan.

Gunakan:
- Typography hierarchy.
- Spacing.
- Subtle borders.
- Neutral backgrounds.
- Consistent alignment.

### D. Functional Simplicity

Setiap interaksi harus sederhana dan dapat diprediksi.

### E. Professional Appearance

Hindari tampilan yang terlalu playful, terlalu colorful, atau menyerupai landing page promosi.

Wanot adalah platform operasional, sehingga desain harus mengutamakan produktivitas.

---

# 2. Brand Identity

## 2.1. Brand Name

**Wanot**

Nama produk harus ditampilkan secara konsisten dengan penulisan `Wanot`.

## 2.2. Brand Positioning

Wanot merupakan platform komunikasi WhatsApp yang menyediakan integrasi sederhana melalui dashboard dan REST API.

Karakter brand:

- Reliable.
- Accessible.
- Professional.
- Developer-friendly.
- Efficient.

## 2.3. Logo Guidelines

Logo Wanot harus memiliki desain sederhana dan mudah dikenali.

Rekomendasi:
- Wordmark menggunakan lowercase `wanot`.
- Gunakan typography modern dan tegas.
- Hindari efek gradient.
- Hindari efek 3D.
- Hindari shadow pada logo.
- Sediakan versi horizontal dan icon-only.
- Pastikan logo tetap terbaca pada ukuran kecil.

Logo tidak boleh menggunakan logo CNT secara langsung.

---

# 3. Color System

## 3.1. Color Philosophy

Wanot menggunakan pendekatan Blue Primary dengan neutral-first interface.

Warna biru merupakan identitas utama produk.

Warna kuning dan coral hanya digunakan sebagai aksen pendukung, bukan sebagai warna dominan seluruh interface.

Seluruh penggunaan warna harus menggunakan design tokens.

## 3.2. Brand Colors

| Token | Hex | Usage |
|---|---|---|
| brand-50 | #EFF6FC | Subtle blue background |
| brand-100 | #DCEBFA | Hover background |
| brand-200 | #BBD8F3 | Light border |
| brand-300 | #8DBBE5 | Secondary emphasis |
| brand-400 | #5598D0 | Interactive elements |
| brand-500 | #2972B6 | Primary brand |
| brand-600 | #225F99 | Primary hover |
| brand-700 | #1C4D7D | Active state |
| brand-800 | #173E65 | Strong emphasis |
| brand-900 | #102D49 | Dark emphasis |

Primary brand color:

`#2972B6`

## 3.3. Accent Colors

| Token | Hex | Usage |
|---|---|---|
| accent-yellow | #F0C600 | Small decorative accents |
| accent-yellow-light | #FFF9DB | Highlight background |
| accent-coral | #ED6C56 | Secondary accent |
| accent-coral-light | #FFF0EC | Subtle highlight |

Accent colors tidak boleh menggantikan warna semantic status.

## 3.4. Neutral Colors

| Token | Hex | Usage |
|---|---|---|
| neutral-0 | #FFFFFF | Primary surface |
| neutral-50 | #F8FAFC | Application background |
| neutral-100 | #F1F5F9 | Secondary surface |
| neutral-200 | #E2E8F0 | Border |
| neutral-300 | #CBD5E1 | Strong border |
| neutral-400 | #94A3B8 | Muted icons |
| neutral-500 | #64748B | Secondary text |
| neutral-600 | #475569 | Body text |
| neutral-700 | #334155 | Heading |
| neutral-800 | #1E293B | Strong heading |
| neutral-900 | #0F172A | Primary text |

## 3.5. Semantic Colors

Semantic colors digunakan untuk menyampaikan kondisi sistem.

| Status | Color | Background |
|---|---|---|
| Success | #15803D | #F0FDF4 |
| Warning | #B45309 | #FFFBEB |
| Error | #DC2626 | #FEF2F2 |
| Information | #2563EB | #EFF6FF |
| Neutral | #64748B | #F1F5F9 |

Penggunaan:

- Success: Connected, Delivered, Active.
- Warning: Pending, Processing, Reconnecting.
- Error: Failed, Disconnected, Invalid.
- Information: Information message, API information.
- Neutral: Draft, Disabled, Inactive.

Jangan menggunakan warna status hanya sebagai dekorasi.

## 3.6. CSS Color Tokens

```css
:root {
  /* Brand */
  --color-brand-50: #EFF6FC;
  --color-brand-100: #DCEBFA;
  --color-brand-200: #BBD8F3;
  --color-brand-300: #8DBBE5;
  --color-brand-400: #5598D0;
  --color-brand-500: #2972B6;
  --color-brand-600: #225F99;
  --color-brand-700: #1C4D7D;
  --color-brand-800: #173E65;
  --color-brand-900: #102D49;

  /* Accent */
  --color-accent-yellow: #F0C600;
  --color-accent-coral: #ED6C56;

  /* Neutral */
  --color-white: #FFFFFF;
  --color-background: #F8FAFC;
  --color-surface: #FFFFFF;
  --color-surface-secondary: #F1F5F9;
  --color-border: #E2E8F0;
  --color-border-strong: #CBD5E1;

  --color-text-primary: #0F172A;
  --color-text-secondary: #475569;
  --color-text-muted: #94A3B8;

  /* Semantic */
  --color-success: #15803D;
  --color-success-bg: #F0FDF4;

  --color-warning: #B45309;
  --color-warning-bg: #FFFBEB;

  --color-danger: #DC2626;
  --color-danger-bg: #FEF2F2;

  --color-info: #2563EB;
  --color-info-bg: #EFF6FF;
}
```

---

# 4. Typography

## 4.1. Font Family

Primary font:

**Inter**

Fallback:

`Inter, ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif`

Gunakan Inter untuk seluruh interface.

## 4.2. Typography Scale

| Element | Size | Weight | Line Height |
|---|---:|---:|---:|
| Display | 32px | 700 | 40px |
| H1 | 28px | 700 | 36px |
| H2 | 22px | 600 | 30px |
| H3 | 18px | 600 | 26px |
| H4 | 16px | 600 | 24px |
| Body Large | 16px | 400 | 24px |
| Body | 14px | 400 | 22px |
| Body Small | 13px | 400 | 20px |
| Caption | 12px | 400 | 18px |
| Button | 14px | 600 | 20px |

## 4.3. Typography Rules

- Gunakan ukuran heading secara konsisten.
- Jangan menggunakan terlalu banyak variasi font size.
- Hindari penggunaan uppercase berlebihan.
- Gunakan font weight untuk membangun hierarki.
- Gunakan tabular numbers untuk statistik dan angka transaksi.
- Gunakan monospace untuk API Key, identifier, dan code snippets.

Monospace recommendation:

`JetBrains Mono`

---

# 5. Layout System

## 5.1. Main Layout

Wanot menggunakan fixed left sidebar dengan content area di sebelah kanan.

Struktur:

```text
+----------------------------------------------------+
| Sidebar     | Top Header                          |
|             +--------------------------------------+
| Logo        |                                      |
|             | Page Title                           |
| Overview    |                                      |
| Devices     | Main Content                         |
| Inbox       |                                      |
| Messages    |                                      |
| API Keys    |                                      |
| Webhooks    |                                      |
|             |                                      |
| Settings    |                                      |
|             |                                      |
| User        |                                      |
+-------------+--------------------------------------+
```

## 5.2. Sidebar

Specification:

| Property | Value |
|---|---|
| Width | 248px |
| Collapsed Width | 72px |
| Background | #FFFFFF |
| Border Right | 1px solid #E2E8F0 |
| Position | Fixed |
| Height | 100vh |

Sidebar contents:

### Brand Section
- Wanot Logo.
- Product name.

### Main Navigation

1. Overview.
2. Devices.
3. Inbox.
4. Messages.

### Developer Section

5. API Keys.
6. Webhooks.
7. API Documentation.

### Footer Section

8. Settings.
9. User Profile.

Navigation rules:

- Active navigation menggunakan background brand-50.
- Active text menggunakan brand-600.
- Active icon menggunakan brand-600.
- Hover menggunakan neutral-100.
- Inactive text menggunakan neutral-600.

Sidebar harus mendukung collapsed state.

Pada viewport mobile, sidebar berubah menjadi drawer.

## 5.3. Header

Specification:

| Property | Value |
|---|---|
| Height | 64px |
| Background | #FFFFFF |
| Border Bottom | 1px solid #E2E8F0 |
| Padding | 24px |

Header contents:
- Sidebar toggle.
- Breadcrumb.
- Notifications.
- User menu.

Jangan menambahkan terlalu banyak elemen di header.

## 5.4. Main Content

| Property | Value |
|---|---|
| Background | #F8FAFC |
| Padding Desktop | 32px |
| Padding Tablet | 24px |
| Padding Mobile | 16px |
| Maximum Width | 1440px |

Content harus memiliki hierarki:

1. Page Header.
2. Primary Actions.
3. Main Content.
4. Secondary Information.

## 5.5. Spacing System

Gunakan sistem spacing berbasis kelipatan 4px.

| Token | Value |
|---|---:|
| space-1 | 4px |
| space-2 | 8px |
| space-3 | 12px |
| space-4 | 16px |
| space-5 | 20px |
| space-6 | 24px |
| space-8 | 32px |
| space-10 | 40px |
| space-12 | 48px |
| space-16 | 64px |

Jangan menggunakan arbitrary spacing tanpa alasan desain yang jelas.

---

# 6. Shape, Border, and Shadow

## 6.1. Border Radius

| Token | Value | Usage |
|---|---:|---|
| radius-sm | 4px | Small elements |
| radius-md | 6px | Inputs and buttons |
| radius-lg | 8px | Cards |
| radius-xl | 12px | Dialogs |
| radius-full | 9999px | Avatars and pills |

Gunakan border radius secara konsisten.

Hindari penggunaan radius yang terlalu besar sehingga interface terlihat playful.

## 6.2. Border

Default border:

`1px solid #E2E8F0`

Border digunakan untuk:
- Card separation.
- Table boundaries.
- Input outlines.
- Sidebar separation.
- Dialog boundaries.

## 6.3. Shadow

Gunakan shadow seminimal mungkin.

```css
:root {
  --shadow-sm:
    0 1px 2px rgba(15, 23, 42, 0.05);

  --shadow-md:
    0 4px 8px rgba(15, 23, 42, 0.06);

  --shadow-lg:
    0 12px 24px rgba(15, 23, 42, 0.08);
}
```

Shadow hanya digunakan pada:
- Dropdown.
- Popover.
- Modal.
- Floating elements.

Card biasa lebih baik menggunakan border daripada shadow.

---

# 7. Component Design System

Semua halaman harus menggunakan reusable components.

## 7.1. Button

Variants:

### Primary
- Background: brand-500.
- Text: white.
- Hover: brand-600.
- Active: brand-700.

### Secondary
- Background: neutral-100.
- Text: neutral-700.
- Hover: neutral-200.

### Outline
- Background: white.
- Border: neutral-200.
- Text: neutral-700.

### Ghost
- Background: transparent.
- Text: neutral-600.
- Hover: neutral-100.

### Destructive
- Background: danger.
- Text: white.

Sizes:

| Size | Height |
|---|---:|
| Small | 32px |
| Medium | 40px |
| Large | 44px |

Button requirements:
- Memiliki hover state.
- Memiliki active state.
- Memiliki disabled state.
- Mendukung loading state.
- Mendukung icon.
- Label harus jelas dan berorientasi pada tindakan.

Hindari tombol yang hanya menggunakan ikon tanpa tooltip atau accessible label.

## 7.2. Input

Default specification:

| Property | Value |
|---|---|
| Height | 40px |
| Border | 1px solid neutral-200 |
| Radius | 6px |
| Padding | 12px |
| Font Size | 14px |

States:
- Default.
- Focus.
- Error.
- Disabled.
- Read-only.

Focus state menggunakan border brand-500 dan focus ring yang jelas.

Setiap input harus memiliki label.

Placeholder tidak boleh menjadi pengganti label.

## 7.3. Select

Select harus:
- Memiliki label.
- Memiliki selected state.
- Mendukung disabled.
- Mendukung error.
- Menampilkan dropdown indicator.
- Mendukung keyboard navigation.

## 7.4. Card

Card specification:

```css
.card {
  background: #FFFFFF;
  border: 1px solid #E2E8F0;
  border-radius: 8px;
  padding: 24px;
}
```

Card tidak menggunakan gradient.

Card harus memiliki konten yang jelas dan tidak digunakan hanya sebagai dekorasi.

## 7.5. Badge

Badge digunakan untuk menunjukkan status.

Examples:

| Status | Style |
|---|---|
| Connected | Success |
| Disconnected | Error |
| Pending | Warning |
| Processing | Information |
| Delivered | Success |
| Failed | Error |
| Inactive | Neutral |

Badge harus menggunakan warna teks dan background dengan kontras yang memadai.

## 7.6. Table

Table merupakan komponen utama untuk halaman administratif.

Specification:

- Header background: neutral-50.
- Header text: neutral-600.
- Body background: white.
- Border: neutral-200.
- Row height: 52–60px.
- Font size: 14px.
- Horizontal alignment konsisten.

Table harus mendukung:
- Pagination.
- Sorting jika relevan.
- Search.
- Filtering.
- Loading state.
- Empty state.
- Error state.

Hindari menampilkan terlalu banyak kolom yang tidak diperlukan.

## 7.7. Modal / Dialog

Dialog digunakan untuk tindakan yang membutuhkan perhatian pengguna.

Contoh:
- Create Device.
- Create API Key.
- Delete Device.
- Configure Webhook.

Rules:
- Memiliki title.
- Memiliki description jika diperlukan.
- Memiliki primary action.
- Memiliki cancel action.
- Mendukung Escape untuk menutup jika aman.
- Menangani focus trap.
- Tidak terlalu besar.

Confirmation dialog harus digunakan untuk tindakan destruktif.

## 7.8. Dropdown Menu

Dropdown harus:
- Memiliki trigger yang jelas.
- Memiliki hover dan active state.
- Mendukung keyboard navigation.
- Menutup ketika pengguna klik di luar.
- Memiliki visual separation untuk destructive actions.

## 7.9. Tooltip

Tooltip digunakan untuk menjelaskan icon-only actions atau informasi tambahan.

Jangan menggunakan tooltip untuk informasi penting yang seharusnya selalu terlihat.

## 7.10. Toast Notification

Toast digunakan untuk feedback singkat.

Types:
- Success.
- Error.
- Warning.
- Information.

Toast tidak boleh menjadi satu-satunya tempat menampilkan error penting yang membutuhkan tindakan lanjutan.

---

# 8. Iconography

Gunakan Lucide Icons.

Recommended package:

`lucide-react`

Icon rules:
- Default size: 18px.
- Small size: 16px.
- Large size: 20–24px.
- Stroke width: 1.75–2.
- Hindari mencampur icon dari berbagai library.
- Icon harus konsisten dengan ukuran teks.

Recommended icons:

| Feature | Icon |
|---|---|
| Overview | LayoutDashboard |
| Devices | Smartphone |
| Inbox | Inbox |
| Messages | MessageSquare |
| API Keys | KeyRound |
| Webhooks | Webhook |
| Settings | Settings |
| Documentation | BookOpen |
| User | UserRound |
| Search | Search |
| Notifications | Bell |

---

# 9. Page Design Guidelines

## 9.1. Overview Dashboard

Purpose:

Memberikan gambaran aktivitas sistem kepada pengguna.

Layout:

### Page Header
- Title: Overview.
- Description: Monitor your WhatsApp messaging activity.
- Date filter.

### Statistics Cards

Cards:
1. Total Messages.
2. Sent Messages.
3. Received Messages.
4. Failed Messages.
5. Connected Devices.

Setiap card menampilkan:
- Label.
- Value.
- Optional trend.
- Optional icon.

### Charts

Tampilkan grafik aktivitas pesan.

Chart requirements:
- Outbound messages.
- Inbound messages.
- Failed messages.
- Filter berdasarkan periode.

Gunakan warna chart yang konsisten dengan semantic colors.

Jangan menggunakan gradient pada area chart.

### Recent Activity

Tampilkan aktivitas terbaru:
- Device connected.
- Device disconnected.
- Message sent.
- Message received.
- Message failed.

## 9.2. Devices Page

Purpose:

Mengelola koneksi WhatsApp.

Page Header:
- Title: Devices.
- Description: Manage your connected WhatsApp devices.
- Primary action: Add Device.

Table columns:
- Device Name.
- Phone Number.
- Connection Status.
- Last Connected.
- Created At.
- Actions.

Actions:
- Connect.
- Disconnect.
- Reconnect.
- View Details.
- Delete.

### QR Pairing Dialog

QR pairing harus menjadi salah satu interaksi penting dalam aplikasi.

Dialog menampilkan:
- Device Name.
- QR Code.
- Connection Status.
- Pairing Instructions.
- Expiration / Refresh State.

States:
- Initializing.
- Waiting for QR.
- QR Available.
- QR Expired.
- Pairing.
- Connected.
- Failed.

QR harus ditampilkan secara jelas di area putih dengan ukuran yang cukup untuk dipindai.

Jangan menggunakan background berwarna yang mengurangi kemampuan pemindaian QR.

## 9.3. Inbox Page

Purpose:

Memudahkan pengguna melihat dan membalas percakapan WhatsApp.

Layout:

```text
+--------------------------------------------------+
| Inbox                                            |
+----------------------+---------------------------+
| Conversation List    | Conversation Detail      |
|                      |                           |
| Search               | Contact Information       |
|                      |                           |
| Contact A            | Message History           |
| Last Message         |                           |
|                      |                           |
| Contact B            | Message Timeline          |
| Last Message         |                           |
|                      |                           |
| Contact C            | Message Composer          |
+----------------------+---------------------------+
```

Conversation sidebar:
- Search.
- Contact Number.
- Last Message.
- Timestamp.
- Unread Count.

Conversation area:
- Contact Header.
- Device Information.
- Message Timeline.
- Message Composer.

Message bubbles:
- Incoming: neutral-100.
- Outgoing: brand-50 or subtle blue.
- Timestamp menggunakan neutral-500.
- Message status menggunakan semantic colors.

Jangan membuat tampilan menyerupai aplikasi WhatsApp Web secara penuh. Wanot harus tetap memiliki identitas dashboard SaaS.

## 9.4. Messages Page

Purpose:

Menampilkan riwayat seluruh pesan.

Filters:
- Device.
- Direction.
- Status.
- Date Range.

Table columns:
- Message ID.
- Device.
- Recipient / Sender.
- Direction.
- Type.
- Status.
- Timestamp.

Message Detail:
- Message Content.
- Sender.
- Recipient.
- Device.
- Provider Message ID.
- Delivery Status.
- Error Information.
- Created At.
- Updated At.

## 9.5. API Keys Page

Purpose:

Mengelola kredensial API.

Display:
- Key Name.
- Masked Key.
- Created At.
- Last Used At.
- Status.

Actions:
- Create.
- Revoke.

Create API Key Dialog:
- API Key Name.
- Permission Scope jika sudah didukung backend.

Ketika API Key dibuat, tampilkan secret hanya satu kali.

Sediakan tombol copy.

Tampilkan peringatan bahwa secret tidak dapat dilihat kembali.

API Key tidak boleh ditampilkan dalam bentuk plaintext setelah proses pembuatan.

## 9.6. Webhooks Page

Purpose:

Mengelola integrasi event dengan aplikasi eksternal.

Display:
- Endpoint URL.
- Subscribed Events.
- Status.
- Last Delivery.
- Success Rate.

Actions:
- Create.
- Edit.
- Delete.
- Test Delivery.
- View Delivery History.

Webhook Form:
- Endpoint URL.
- Secret.
- Event Subscriptions.
- Active / Inactive.

Delivery History:
- Event.
- HTTP Status.
- Attempt Count.
- Response Time.
- Delivery Status.

## 9.7. API Documentation Page

Purpose:

Membantu developer mengintegrasikan Wanot.

Layout:
- Documentation Sidebar.
- Content Area.
- Code Examples.
- API Endpoint Information.

Content:
- Introduction.
- Authentication.
- Device Management.
- Send Messages.
- Receive Webhooks.
- Error Handling.
- Rate Limits.

Code snippets harus menggunakan monospace font.

## 9.8. Settings Page

Sections:
- Account Profile.
- Security.
- Usage Limits.
- Preferences.

Setiap section harus memiliki struktur dan heading yang jelas.

---

# 10. Interaction and Feedback

## 10.1. Loading State

Semua operasi asynchronous harus memiliki feedback.

Gunakan:
- Skeleton untuk content loading.
- Spinner untuk button action.
- Progress indicator jika operasi membutuhkan waktu.

Hindari layar kosong ketika data sedang dimuat.

## 10.2. Empty State

Empty state harus memberikan informasi dan tindakan selanjutnya.

Contoh:

Devices empty state:

Title:
"No devices connected"

Description:
"Connect a WhatsApp device to start sending and receiving messages."

Action:
"Add Device"

## 10.3. Error State

Error message harus:
- Menjelaskan masalah.
- Menggunakan bahasa yang mudah dipahami.
- Memberikan tindakan yang bisa dilakukan pengguna.
- Tidak membocorkan informasi internal sistem.

## 10.4. Confirmation State

Gunakan confirmation dialog untuk tindakan penting.

Contoh:
- Delete Device.
- Revoke API Key.
- Delete Webhook.
- Disconnect Device jika berdampak pada proses aktif.

## 10.5. Real-time Updates

Gunakan WebSocket untuk:
- Device connection status.
- QR Code updates.
- Incoming messages.
- Outgoing message status.
- Inbox updates.

Ketika koneksi WebSocket terputus:
- Tampilkan status reconnecting secara informatif.
- Lakukan reconnect dengan backoff.
- Sinkronkan ulang data dari REST API setelah koneksi pulih.

---

# 11. Responsive Design

Wanot harus mendukung desktop, tablet, dan mobile.

## 11.1. Desktop

Breakpoint:

`min-width: 1024px`

Rules:
- Fixed sidebar.
- Full dashboard layout.
- Multi-column cards.
- Full table.
- Two-panel inbox.

## 11.2. Tablet

Breakpoint:

`768px – 1023px`

Rules:
- Collapsible sidebar.
- Reduced content padding.
- Responsive statistics cards.
- Tables dapat menggunakan horizontal scroll.
- Inbox menyesuaikan lebar panel.

## 11.3. Mobile

Breakpoint:

`below 768px`

Rules:
- Sidebar berubah menjadi drawer.
- Header lebih sederhana.
- Statistics cards menggunakan satu atau dua kolom.
- Table menggunakan horizontal scroll atau responsive row layout.
- Inbox menggunakan navigasi dua tahap: conversation list dan conversation detail.
- Modal menggunakan hampir seluruh lebar viewport.
- Semua tombol memiliki area interaksi yang cukup.

Jangan hanya mengecilkan layout desktop. Setiap halaman harus tetap mudah digunakan pada layar kecil.

---

# 12. Accessibility

Wanot harus mengikuti prinsip WCAG 2.2 AA sejauh relevan.

Requirements:

- Gunakan semantic HTML.
- Setiap input memiliki label.
- Semua interactive elements dapat diakses melalui keyboard.
- Focus state harus terlihat.
- Gunakan aria-label untuk icon-only button.
- Jangan mengandalkan warna saja untuk menyampaikan status.
- Pastikan kontras teks memadai.
- Dialog memiliki accessible title.
- Dropdown mendukung keyboard navigation.
- Tabel memiliki struktur header yang benar.

Target minimum:
- Contrast ratio 4.5:1 untuk teks normal.
- Contrast ratio 3:1 untuk teks besar dan komponen visual yang relevan.

---

# 13. Motion and Animation

Wanot menggunakan motion yang minimal dan fungsional.

Allowed:
- Button hover transition.
- Dropdown appearance.
- Modal fade.
- Sidebar transition.
- Toast appearance.
- Loading indicator.

Duration:

| Type | Duration |
|---|---:|
| Hover | 120ms |
| Dropdown | 150ms |
| Modal | 180ms |
| Sidebar | 200ms |

Rules:
- Hindari animasi dekoratif.
- Hindari parallax.
- Hindari animated gradients.
- Hindari efek bouncing.
- Hormati `prefers-reduced-motion`.

---

# 14. Strict Visual Restrictions

Semua implementasi UI harus mengikuti batasan berikut.

## 14.1. Prohibited Design

DILARANG menggunakan:

1. Gradient backgrounds.
2. Gradient buttons.
3. Glassmorphism.
4. Excessive shadows.
5. Excessive rounded corners.
6. Neon colors.
7. Excessive decorative illustrations.
8. Excessive animations.
9. Random color combinations.
10. Inconsistent typography.
11. Unnecessary decorative cards.
12. Large colorful backgrounds tanpa fungsi.
13. Excessive use of yellow and coral.

## 14.2. Preferred Design

WAJIB mengutamakan:

1. Solid colors.
2. White surfaces.
3. Neutral backgrounds.
4. Subtle borders.
5. Consistent spacing.
6. Clear typography hierarchy.
7. Consistent icons.
8. Functional layouts.
9. Balanced whitespace.
10. Reusable components.

---

# 15. Frontend Implementation Guidelines

## 15.1. Technology

Required:
- React.
- Vite.
- TypeScript.
- Tailwind CSS.
- React Router.
- Lucide React.
- TanStack Query.

## 15.2. Component Architecture

Gunakan pendekatan reusable components.

Suggested structure:

```text
src/
├── assets/
├── components/
│   ├── ui/
│   │   ├── button/
│   │   ├── input/
│   │   ├── select/
│   │   ├── dialog/
│   │   ├── dropdown/
│   │   ├── badge/
│   │   ├── card/
│   │   ├── table/
│   │   ├── toast/
│   │   └── skeleton/
│   │
│   ├── layout/
│   │   ├── app-sidebar/
│   │   ├── app-header/
│   │   └── app-layout/
│   │
│   └── shared/
│
├── features/
│   ├── auth/
│   ├── dashboard/
│   ├── devices/
│   ├── inbox/
│   ├── messages/
│   ├── api-keys/
│   ├── webhooks/
│   └── settings/
│
├── hooks/
├── lib/
├── routes/
├── services/
├── styles/
│   ├── globals.css
│   └── tokens.css
├── types/
└── main.tsx
```

## 15.3. Component Rules

- Hindari duplikasi komponen.
- Jangan membuat satu komponen yang terlalu besar.
- Pisahkan business logic dari presentation.
- Gunakan TypeScript types.
- Gunakan design tokens.
- Jangan menggunakan inline arbitrary colors secara berlebihan.
- Jangan membuat komponen baru jika komponen existing sudah memenuhi kebutuhan.

## 15.4. Data Handling

- TanStack Query digunakan untuk server state.
- React state digunakan untuk local UI state.
- Jangan menyimpan seluruh server response di global state tanpa kebutuhan.
- Semua API request harus melalui service layer.
- Loading, error, dan empty states harus ditangani secara konsisten.

## 15.5. Styling Rules

Gunakan Tailwind CSS dengan design tokens yang terpusat.

Hindari:
- Hardcoded hex colors di setiap komponen.
- Arbitrary spacing berlebihan.
- CSS yang saling bertabrakan.
- Duplicate styling.
- Penggunaan `!important` tanpa alasan yang kuat.

---

# 16. Quality Assurance

Setiap halaman harus diuji terhadap kriteria berikut:

## Visual Consistency
- Warna mengikuti design tokens.
- Typography konsisten.
- Spacing konsisten.
- Border radius konsisten.
- Tidak ada gradient.
- Tidak ada shadow berlebihan.

## Functional Consistency
- Semua tombol bekerja.
- Semua form memiliki validasi.
- Semua loading state tersedia.
- Semua error state tersedia.
- Semua empty state tersedia.
- Semua modal dapat ditutup dengan benar.

## Responsive Quality
- Desktop tidak overflow.
- Tablet dapat digunakan.
- Mobile tidak mengalami horizontal overflow yang tidak disengaja.
- Sidebar bekerja dengan benar.

## Accessibility
- Keyboard navigation.
- Visible focus.
- Semantic HTML.
- Input labels.
- Sufficient contrast.

---

# 17. Design Acceptance Criteria

Implementasi desain Wanot dianggap sesuai apabila:

1. Seluruh halaman menggunakan Modern Corporate SaaS visual language.
2. Light mode menjadi tema utama.
3. Biru menjadi warna brand utama.
4. Warna kuning dan coral hanya digunakan sebagai aksen.
5. Seluruh komponen mengikuti design tokens.
6. Sidebar memiliki active, hover, dan collapsed states.
7. Dashboard menggunakan balanced information density.
8. Table dan form konsisten di semua halaman.
9. Inbox mudah digunakan untuk membaca dan membalas pesan.
10. Device management memiliki QR pairing experience yang jelas.
11. Seluruh halaman responsive.
12. Tidak terdapat gradient atau glassmorphism.
13. Tidak terdapat dekorasi yang tidak memiliki fungsi.
14. Semua interactive components memiliki feedback yang jelas.
15. Semua halaman mengikuti accessibility guidelines.

---

# 18. Final Design Direction

Wanot harus terlihat seperti produk SaaS profesional yang siap digunakan oleh perusahaan dan developer.

Desain tidak boleh terlihat seperti template dashboard generik yang dipenuhi gradient, warna mencolok, dan card dekoratif.

Fokus utama adalah:

- Clean white interface.
- Blue corporate identity.
- Neutral surfaces.
- Clear information hierarchy.
- Consistent component system.
- Functional dashboard.
- Balanced whitespace.
- Professional typography.

**Core Design Statement:**

"Professional, clear, and reliable. Every visual element serves a purpose."

Seluruh implementasi frontend Wanot wajib menjadikan dokumen ini sebagai pedoman visual utama.

---

# 19. Status Implementasi Frontend

Status saat ini: design system dasar sudah diterapkan pada halaman autentikasi dan shell dashboard. Halaman modul bisnis masih placeholder.

## 19.1 Token & Fondasi

- `frontend/tailwind.config.js` memuat token warna, font, radius, shadow, durasi transisi, lebar sidebar, dan `max-w-content` sesuai dokumen ini.
- `frontend/src/index.css` memuat CSS variables, background, focus ring, reduced-motion, dan utilitas `.tabular`.
- Font Inter dan JetBrains Mono dimuat dari Google Fonts di `index.html`.

## 19.2 Komponen Terimplementasi

| Komponen | Lokasi | Catatan |
|---|---|---|
| Button | `src/components/ui/Button.tsx` | Varian primary, secondary, outline, ghost, danger; loading state |
| Input | `src/components/ui/Input.tsx` | Label, hint, error, ARIA, toggle lihat/sembunyikan password |
| Card | `src/components/ui/Card.tsx` | Surface dasar |
| Alert | `src/components/ui/Alert.tsx` | Success, error, info |
| Badge | `src/components/ui/Badge.tsx` | Status dan tone |
| Logo | `src/components/Logo.tsx` | Gambar `/logo.png`; `aria-label` dari `VITE_APP_NAME` |
| Sidebar | `src/components/Sidebar.tsx` | Menu penuh (Utama, Developer, Settings); tanpa profil user |
| UserMenu | `src/components/UserMenu.tsx` | Navbar: foto, nama, role; dropdown Pengaturan profil + Keluar |
| AuthLayout | `src/components/AuthLayout.tsx` | Card auth di tengah; judul halaman saja |
| Layout | `src/components/Layout.tsx` | Sidebar fixed `md+` 248px (tidak collapsible), drawer `<md`, header + UserMenu |
| RequireAuth | `src/components/RequireAuth.tsx` | Route guard berbasis sesi |
| PageLoader | `src/components/PageLoader.tsx` | Loading layar penuh |

## 19.3 Halaman Terimplementasi

- Autentikasi: `/login`, `/register`, `/verify-email`, `/forgot-password`, `/reset-password`.
- Dashboard: `/` (overview + status API), `/settings` (profil, email, password, workspace).
- Placeholder: `/devices`, `/inbox`, `/messages`, `/api-keys`, `/webhooks`.

## 19.4 Belum Diimplementasikan

- Table, modal/dialog, dropdown, tooltip, dan toast reusable.
- Grafik statistik, skeleton loading, empty/error state per modul.
- Halaman inbox, device/QR, messaging, API key, webhook, admin, dokumentasi API.
- Dark mode (P1) dan i18n.

Komponen baru wajib mengikuti token dan pola yang sudah ada, bukan membuat style terpisah.