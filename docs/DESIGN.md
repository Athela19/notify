# Design System & UI/UX Guidelines

Dokumen ini adalah **sumber kebenaran tunggal** untuk semua keputusan tampilan dan copy antarmuka: layout, tipografi, warna, komponen, pola halaman, modal, label, dan pesan. Kode yang sudah ada **bukan** acuan desain — bila pola di kode bertentangan dengan dokumen ini, dokumen ini yang diikuti dan kode diperbaiki (atau dokumen direvisi lebih dulu dalam perubahan yang sama, dengan alasan tertulis). Pola visual baru yang dipakai dua kali atau lebih wajib diabstraksi menjadi komponen bersama di `frontend/src/components/ui` dan didokumentasikan di dokumen ini sebelum dipakai meluas.

## 1. Design Overview

### 1.1 Design Philosophy

The application uses a **Modern Corporate Dashboard** design approach, focusing on simplicity, usability, consistency, and visual clarity.

The interface should feel professional without looking overly formal. Every component should have a clear purpose, predictable behavior, and sufficient spacing.

The design must prioritize:
- Simplicity over unnecessary decoration.
- Consistency across all application pages.
- Clear visual hierarchy.
- Comfortable readability.
- Efficient navigation and interaction.
- Responsive layouts across desktop, tablet, and mobile.

### 1.2 Design Direction

| Attribute | Specification |
|---|---|
| Design Style | Modern Corporate |
| Theme | Light |
| Primary Color | Blue |
| Layout | Sidebar Navigation |
| Content Density | Balanced |
| Typography | Inter |
| Border Radius | 10–14px |
| Visual Effects | Subtle shadows |
| Background | Light neutral |
| Component Style | Clean and minimal |

### 1.3 Design References

Use the provided dashboard reference as the primary visual direction.

Key characteristics:
- Dark navy sidebar.
- White content area.
- Blue as the primary interaction color.
- Clean statistic cards.
- Structured task lists.
- Timeline-based schedule.
- Minimal icons and subtle borders.

Do not reproduce the reference pixel by pixel. Adapt its visual principles into a consistent design system.

---

## 2. Color System

Use a restrained color palette. Blue should be the primary interaction color, not a decorative color applied everywhere.

### 2.1 Primary Colors

| Token | Hex | Usage |
|---|---|---|
| Primary | `#2563EB` | Primary buttons, links, active elements |
| Primary Hover | `#1D4ED8` | Hover state |
| Primary Light | `#EFF6FF` | Selected backgrounds |
| Primary Border | `#BFDBFE` | Highlighted borders |

### 2.2 Neutral Colors

| Token | Hex | Usage |
|---|---|---|
| Background | `#F7F8FA` | Main application background |
| Surface | `#FFFFFF` | Cards, dialogs, panels |
| Sidebar | `#14233F` | Main navigation |
| Sidebar Hover | `#1E3457` | Navigation hover |
| Text Primary | `#172033` | Headings and primary content |
| Text Secondary | `#64748B` | Descriptions and secondary information |
| Text Muted | `#94A3B8` | Placeholder and disabled text |
| Border | `#E8ECF2` | Dividers and component borders |

### 2.3 Semantic Colors

| Token | Hex | Usage |
|---|---|---|
| Success | `#16A34A` | Successful actions |
| Success Light | `#DCFCE7` | Success badges |
| Warning | `#D97706` | Warnings |
| Warning Light | `#FEF3C7` | Warning badges |
| Danger | `#DC2626` | Errors and destructive actions |
| Danger Light | `#FEE2E2` | Error badges |
| Info | `#2563EB` | Informational messages |
| Info Light | `#DBEAFE` | Informational backgrounds |

### 2.4 Color Usage Rules

- Never use gradients as a primary visual treatment.
- Avoid excessive saturated colors.
- Use semantic colors consistently.
- Maintain sufficient contrast between text and background.
- Do not use color as the only indicator of status.
- Keep the primary blue reserved for important actions and active navigation.

---

## 3. Typography

Use **Inter** as the primary typeface.

Fallback:
`Inter, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif`

### 3.1 Typography Scale

| Element | Size | Weight | Line Height |
|---|---:|---:|---:|
| Page Heading | 28px | 700 | 36px |
| Section Heading | 20px | 600 | 28px |
| Card Heading | 16px | 600 | 24px |
| Body | 14px | 400 | 22px |
| Secondary Text | 13px | 400 | 20px |
| Caption | 12px | 400 | 16px |
| Button | 14px | 500 | 20px |
| KPI Value | 30px | 700 | 36px |

### 3.2 Typography Rules

- Use clear heading hierarchy.
- Avoid using too many font weights.
- Do not use uppercase for ordinary content.
- Use consistent text sizes across similar components.
- Avoid overly small text, especially for important information.

---

## 4. Layout Architecture

### 4.1 Main Application Structure

The application consists of three primary areas:

1. Sidebar Navigation
2. Top Header
3. Main Content Area

### 4.2 Sidebar Navigation

The sidebar uses a dark navy background to establish a clear visual separation from the main workspace.

**Specifications:**

| Property | Value |
|---|---|
| Width | 240px |
| Background | `#14233F` |
| Position | Fixed on desktop |
| Logo Area Height | 76px |
| Navigation Item Height | 42px |
| Border Radius | 9px |
| Horizontal Padding | 16px |

**Navigation Structure:**

- Application Logo
- Utama
  - Ringkasan
  - Perangkat
  - Percakapan
  - Riwayat Pesan
  - Siaran
- Pengembang
  - Kunci API
  - Webhook
- Admin (hanya untuk role `super_admin`; tidak tampil untuk pengguna biasa)
  - Konsol Admin
- Akun
  - Pengaturan (bottom navigation)

**Interaction States:**

- Default: Transparent background.
- Hover: `#1E3457`.
- Active: Slightly lighter navy or primary blue.
- Disabled: Reduced opacity.

Navigation requirements:
- Each item must have a consistent icon.
- Active navigation must be visually distinguishable.
- Notification counters should only appear when necessary.
- Sidebar should support a collapsed state on smaller screens.

### 4.3 Top Header

The top header provides global application actions.

**Specifications:**

| Property | Value |
|---|---|
| Height | 72px |
| Background | `#FFFFFF` |
| Border Bottom | `#E8ECF2` |
| Horizontal Padding | 32px |

**Components:**
- Logo (compact on mobile, left).
- Notification button (placeholder dropdown).
- User avatar + name (desktop only; no role).
- User dropdown menu (Pengaturan profil, Keluar).
- Burger button to open the right-side navigation drawer (mobile only).

The header should remain visually lightweight and must not compete with the page heading. On mobile the profile menu is hidden and the navigation drawer slides in from the right; on desktop the sidebar remains fixed on the left.

### 4.4 Main Content

**Specifications:**

| Property | Value |
|---|---|
| Background | `#F7F8FA` |
| Padding | 32px |
| Max Width | 1600px |
| Content Alignment | Left |
| Section Gap | 24px |

The content area should use a consistent spacing system.

---

## 5. Spacing System

Use a consistent 4px-based spacing scale.

| Token | Value |
|---|---:|
| 1 | 4px |
| 2 | 8px |
| 3 | 12px |
| 4 | 16px |
| 5 | 20px |
| 6 | 24px |
| 8 | 32px |
| 10 | 40px |
| 12 | 48px |
| 16 | 64px |

Rules:
- Use 8px or 16px for common internal component spacing.
- Use 24px between major sections.
- Use 32px for main content padding on desktop.
- Avoid arbitrary spacing values.

---

## 6. Component Design System

All pages must reuse consistent components rather than introducing independent visual styles.

### 6.0 Shared UI Components (Mandatory)

The source of truth for UI primitives is `frontend/src/components/ui`. Pages, dialogs, and feature components must compose these files instead of creating one-off controls or duplicating Tailwind markup.

| Need | Shared component |
|---|---|
| Page title, section title, auth title | `PageHeader`, `PageTitle`, `SectionHeader` |
| Search, filter, toolbar | `SearchInput`, `FilterSelect`, `SearchFilterBar`, `ListToolbar` |
| Button, icon button, link button, menu item | `Button`, `IconButton`, `ButtonLink`, `MenuItem` |
| Dropdown, row action menu | `DropdownMenu`, `RowActionsMenu` |
| Clickable row/card/surface | `ListRowButton`, `ListRow`, `Pressable` |
| Data list, responsive list, table | `DataList`, `ResponsiveDataList`, `DataTable` |
| Loading, empty, error state | `Skeleton`, `DataListSkeleton`, `ListEmptyState`, `ListErrorState`, `EmptyState` |
| Status and data type display | `StatusBadge`, `Badge` |
| Form controls | `Input`, `Select`, `Textarea`, `FileInput`, `Checkbox`, `DateTimePicker` |
| KPI / statistic card | `StatCard` |
| Avatar and identity display | `Avatar` |
| Detail rows | `DetailRow` |
| Detail modal (semua modal detail) | `DetailDialog` |
| Container and feedback | `Card`, `Dialog`, `ModalStage`, `Toast`, `Alert`, `Pagination` |

List state (debounced search, filters, page, mobile accumulation) is shared via `hooks/useListState.ts`; pages must not reimplement debounce, reset-page, or mobile row accumulation.

Rules:

- Do not create a new button, input, select, textarea, search field, filter, title, menu, dialog, empty state, data list, table, or pagination markup in a page or feature component when a shared primitive exists.
- Raw `<button>`, `<input>`, `<select>`, `<textarea>`, and `<table>` elements are only allowed inside `components/ui` primitives.
- Search and filtering belong in the page header. Use `PageHeader` with `toolbar` or `filters`, or render `ListToolbar variant="header"` immediately below the title/actions.
- Search and filtering must not be placed inside `DataList`, `DataTable`, the scrollable body of a data list, or the body of a data-list dialog.
- A dialog that needs search/filter around a list must put those controls in the dialog header slot, separate from the scrollable list body.
- `ResponsiveDataList` owns loading, empty, error, row, card, and footer rendering. Its header is for column labels only, not page filters.
- Keep the responsive pattern: desktop table rows and mobile cards use `ResponsiveDataList`.
- Pagination is desktop-only; mobile lists use infinite scroll via `ResponsiveDataList`'s `mobile` prop and must not render the pagination footer.
- Row actions use `RowActionsMenu` (vertical three-dot trigger). Do not build a row of icon buttons for actions. Menu item labels are short text only (for example `Detail`, `Tangguhkan`, `Aktifkan`) without icons.
- Buttons inside action modals are text-only without icons (loading spinner while processing is allowed; the close icon owned by the shared `Dialog` primitive is exempt). Do not add decorative icons to modal action buttons or menu items.
- All detail modals (pesan, siaran, tenant, and any future detail) use the shared `DetailDialog` component with the same loading skeleton, error text, and `dl` + `DetailRow` body separated by `hr`. Do not hand-build a detail modal shell per feature.
- All user-facing labels and messages are short, clear Bahasa Indonesia in one clause (menu/button: `Detail`, `Simpan`, `Edit`; hint/error: `Alasan 10–500 karakter.`, `Tidak ada izin.`). Avoid long explanatory sentences in headers, buttons, menu items, toasts, and empty/error states.
- Every scrollable area (page, dialog panel, list body, dropdown, sidebar nav) uses the shared `.ui-scroll` utility (thin, rounded, transparent track) instead of ad-hoc scrollbar utilities or the browser default. The dialog overlay color sits on the fixed full-viewport container itself so it always covers the entire screen edge to edge.

**Page layout standard (applies to every page, reference implementation: Devices):**

1. The page header (`PageHeader`: title + `actions` + `search`/`filters`) sits **outside any card**, above a dedicated search/filter card rendered by `PageHeader` itself. Search is on the left; filters start from the right (`SearchFilterBar`).
2. The column-label header of a datagrid (`DataListHeader` / `DataTable` `thead`) and the pagination footer (`Pagination`) are **identical**: height `h-11`, font Inter `text-xs font-semibold`, color `text-neutral-500`, horizontal padding `px-5` (compact dialog pagination: `px-3`).
3. Page-based pagination uses **10 items per page** (`PER_PAGE = 10`) on desktop for all list pages. Mobile lists use infinite scroll, fetch 10 items per load, and must not render a pagination footer.
4. Row action columns use `RowActionsMenu` with the vertical three-dot icon (`MoreVertical`) opening a dropdown menu.
5. Section titles inside cards keep their `SectionHeader` styling; only page headers follow rule 1.
6. **No header carries a short description — anywhere.** Page headers (`PageHeader`), section headers (`SectionHeader`), auth titles (`PageTitle`), and every modal header (detail, create/edit, confirmation/action via `Dialog`/`DetailDialog`) render the **title only** (plus optional `actions` and, for list dialogs, search/filter controls in the `Dialog` header slot). Do not add a subtitle, short description, welcome text, or explanatory sentence under any title. The shared primitives accept no description prop, so this is enforced structurally — do not re-add one. Contextual or consequential information belongs in the body as short, specific content: `DetailRow` lists in detail bodies, `ModalMessage`/`Alert` for confirmation and action consequences, and field `hint`s in forms (for example the recipient shown in the compose form's destination field, or the endpoint URL inside the deliveries dialog filter panel).
7. Pages with submenus/tabs place the tab bar in the **second position** — directly below the page title and above the search/filter card — so switching tabs never shifts the tab bar's position. Search/filter for the active tab renders below the tabs.
8. Detail views open through the shared `DetailDialog` (modal), not as separate detail pages, unless the detail needs its own route for deep-linking. Detail bodies use `DetailRow` lists without statistic cards; destructive/status actions sit at the very bottom of the modal.

### 6.1 Cards

Cards are the primary containers for dashboard information.

Specifications:
- Background: `#FFFFFF`
- Border: `1px solid #E8ECF2`
- Radius: `12px`
- Padding: `20px`
- Shadow: `0 2px 8px rgba(15, 23, 42, 0.04)`

Avoid excessive shadows and decorative borders.

### 6.2 KPI / Statistic Cards

Used to display important dashboard metrics. Use the shared `StatCard` component (`frontend/src/components/ui/StatCard.tsx`) instead of hand-building KPI cards in pages.

Structure:
- Icon container.
- Metric label.
- Large metric value.
- Optional supporting information.
- Optional navigation link.

Specifications:
- Minimum height: 140px.
- Icon container: 48px.
- Metric value: 30px.
- Card radius: 12px.

Use subtle icon backgrounds:
- Blue for meetings.
- Purple for pending tasks.
- Green for completed tasks.
- Neutral or blue for additional metrics.

Do not assign semantic meaning to colors without a clear reason.

### 6.3 Buttons

Use the shared `Button`, `IconButton`, `ButtonLink`, `MenuItem`, `ListRowButton`, and `Pressable` components. Do not hand-build button styles in pages.

Button variants:

**Primary**
- Background: `#2563EB`
- Text: `#FFFFFF`
- Hover: `#1D4ED8`

**Secondary**
- Background: `#FFFFFF`
- Text: `#334155`
- Border: `#E2E8F0`

**Ghost**
- Transparent background.
- No visible border.
- Text: `#475569`.

**Danger**
- Background: `#DC2626`
- Text: `#FFFFFF`.

Specifications:
- Height: 38–40px.
- Horizontal padding: 14–16px.
- Radius: 8px.
- Font size: 14px.
- Weight: 500.

Every button must have appropriate hover, focus, disabled, and loading states.

### 6.4 Input Fields

Use the shared `Input`, `SearchInput`, `Select`, `FilterSelect`, `Textarea`, `FileInput`, and `Checkbox` components. Do not use raw form controls outside `components/ui`.

Specifications:
- Height: 40px.
- Background: `#FFFFFF`.
- Border: `#E2E8F0`.
- Radius: 8px.
- Padding: 12px.
- Font size: 14px.

States:
- Default.
- Focus.
- Error.
- Disabled.
- Read-only.

Focus state:
- Border: `#2563EB`.
- Visible focus ring.

Labels must be displayed clearly above their respective fields. Do not rely solely on placeholders.

### 6.5 Tables

Use `DataList` and `ResponsiveDataList` for page lists, and `DataTable` for compact tables inside dialogs or detail panels. Use `EmptyState` for empty results.

Tables should prioritize information readability.

Specifications:
- Header background: `#F8FAFC`.
- Row background: `#FFFFFF`.
- Border bottom: `#E8ECF2`.
- Header font: 12–13px, semibold.
- Body font: 14px.
- Row height: approximately 52–60px.

Features:
- Search.
- Filtering.
- Sorting.
- Pagination (10 items per page; Devices mobile uses infinite scroll with 10 items per load).
- Row actions (vertical three-dot icon, `MoreVertical`, opening a dropdown).
- Empty state.
- Loading state.

Search, filtering, and page actions must live in `PageHeader` or a `ListToolbar variant="header"` above the list, not inside the list card/body. Sorting and row actions may remain in the table header/row. The column-label header and the pagination footer must look identical (see §6.0 page layout standard).

Avoid excessive vertical borders.

### 6.6 Badges

Badges represent status, priority, or categories.

Examples:

| Status | Style |
|---|---|
| Completed | Green |
| Pending | Amber |
| In Progress | Blue |
| Failed | Red |
| Draft | Neutral |

Specifications:
- Font size: 12px.
- Font weight: 500.
- Padding: 4px 9px.
- Radius: 6px.

Use badges consistently throughout the application.

### 6.7 Modal / Dialog

Use the shared `Dialog` component. Do not create a custom overlay or dialog shell.

Specifications:
- Background: `#FFFFFF`.
- Radius: 14px.
- Padding: 24px.
- Maximum width: 480px for standard dialogs.
- Overlay: dark translucent background.
- Position: always centered horizontally and vertically on all viewport sizes (mobile and desktop). Never anchor the panel to the bottom of the screen.
- On short viewports the panel scrolls internally with `max-height: calc(100dvh - 2rem)`.

Requirements:
- Clear title only — no short description or subtitle under the title (§6.0 rule 6). Information needed to act (recipient, endpoint URL, consequence of the action) goes in the dialog body (`ModalMessage`, `Alert`, `DetailRow`), never in the header.
- Explicit close button.
- Clear primary and secondary actions.
- Proper keyboard interaction.
- If the dialog contains a searchable/filterable data list, place the search and filter controls in the `Dialog` header slot, not inside the scrollable list body.
- Action buttons inside dialogs are text-only without icons (loading spinner while processing is allowed).
- Detail dialogs must use the shared `DetailDialog` component instead of a hand-built `Dialog` shell, so loading skeleton, error text, and the `DetailRow` list layout stay identical everywhere.

Destructive confirmations must clearly explain the consequence — in the dialog body (`ModalMessage`), not as a header description.

### 6.8 Dropdown

Dropdown menus should:
- Have a white background.
- Use subtle borders and shadows.
- Have consistent item heights.
- Support hover and focus states.
- Close when an item is selected or the user clicks outside.

---

## 7. Dashboard Page

The dashboard provides a quick overview of important information.

### 7.1 Page Header

Structure:
- Page title only — no description and no welcome message on any header (page, section, or modal); see §6.0 rule 6.
- Optional contextual actions.
- Optional search/filter controls.

Search and filter controls belong in the page header, above the data list. Use `PageHeader` with `toolbar`/`filters` or `SearchFilterBar`/`ListToolbar variant="header"`. On pages with submenus/tabs, the tab bar sits in the second position (below the title, above the search/filter card) so it never shifts when switching tabs.

### 7.2 Statistics Section

Display important metrics using KPI cards.

Desktop:
- Four columns when space permits.
- Equal card widths.
- Consistent spacing.

Tablet:
- Two columns.

Mobile:
- One or two columns depending on available width.

### 7.3 Dashboard Content

Use a two-column layout.

**Left Column: My Tasks**

Display:
- User avatar.
- User name.
- Task title.
- Related information.
- Timestamp.
- Priority badge.

Requirements:
- Keep each task row consistent.
- Truncate long titles when necessary.
- Provide a clear action to view all tasks.
- Support empty and loading states.

**Right Column: Today's Schedule**

Display:
- Current date.
- Previous and next navigation.
- Schedule timeline.
- Event title.
- Event time.
- Related information.
- Event status.

The active event should use a subtle blue background and a blue indicator.

Avoid large saturated background blocks.

---

## 8. Iconography

Use Lucide icons as the standard icon library.

Guidelines:
- Prefer simple outline icons.
- Default size: 18–20px.
- Sidebar icons: 18px.
- Button icons: 16px.
- KPI icons: 22–24px.

Rules:
- Do not mix multiple icon libraries.
- Maintain consistent stroke width.
- Avoid decorative icons without functional meaning.

---

## 9. Interaction and Feedback

Every interactive component must provide appropriate visual feedback.

### 9.1 Interaction States

| State | Expected Behavior |
|---|---|
| Default | Normal appearance |
| Hover | Subtle background or border change |
| Focus | Visible focus ring |
| Active | Clear selected state |
| Disabled | Reduced contrast and no interaction |
| Loading | Loading indicator and protected action |
| Error | Clear error indication and message |
| Success | Clear success feedback |

### 9.2 Notifications

Use toast notifications for all action responses (success, error, warning, information). Do not use a modal dialog for temporary action feedback.

Types:
- Success.
- Error.
- Warning.
- Information.

Position:
- Desktop: bottom-right.
- Mobile: top-right.

Toasts should not block important application workflows.

### 9.3 Loading States

Use skeleton loaders for:
- Dashboard cards.
- Tables.
- Task lists.
- Schedule items.

Avoid unnecessarily displaying blank content while data is loading.

### 9.4 Empty States

Every data-driven section must have an appropriate empty state.

Include:
- Short explanation.
- Optional supporting icon.
- Relevant action when applicable.

Do not display empty tables without explanation.

---

## 10. Responsive Design

The application must support desktop, tablet, and mobile.

### 10.1 Breakpoints

| Device | Width |
|---|---|
| Mobile | < 640px |
| Tablet | 640px – 1023px |
| Desktop | 1024px – 1279px |
| Large Desktop | >= 1280px |

### 10.2 Desktop

- Sidebar remains visible.
- Main content uses available width.
- Dashboard uses a multi-column layout.
- Header displays all global actions.

### 10.3 Tablet

- Sidebar can collapse.
- KPI cards use two columns.
- Main content adjusts to available space.
- Task and schedule sections can stack when necessary.

### 10.4 Mobile

- Use a collapsible sidebar or navigation drawer.
- Main content padding: 16px.
- KPI cards use a single-column or compact two-column layout.
- Tables must support horizontal scrolling or an alternative card presentation.
- Forms must use full available width.
- Avoid horizontal page overflow.

---

## 11. Accessibility

The application must follow practical WCAG 2.2 AA accessibility principles.

Requirements:
- Maintain readable color contrast.
- All interactive elements must be keyboard accessible.
- Use semantic HTML elements.
- Provide accessible labels for form controls.
- Provide alternative text for meaningful images.
- Do not use color as the only status indicator.
- Ensure visible keyboard focus.
- Use appropriate ARIA attributes when native HTML semantics are insufficient.

---

## 12. Design Tokens

Centralize design tokens instead of hardcoding styles throughout the application.

Suggested CSS variables:

```css
:root {
  /* Colors */
  --color-primary: #2563EB;
  --color-primary-hover: #1D4ED8;
  --color-primary-light: #EFF6FF;

  --color-background: #F7F8FA;
  --color-surface: #FFFFFF;

  --color-sidebar: #14233F;
  --color-sidebar-hover: #1E3457;

  --color-text-primary: #172033;
  --color-text-secondary: #64748B;
  --color-text-muted: #94A3B8;

  --color-border: #E8ECF2;

  --color-success: #16A34A;
  --color-warning: #D97706;
  --color-danger: #DC2626;
  --color-info: #2563EB;

  /* Typography */
  --font-family: Inter, sans-serif;

  /* Radius */
  --radius-sm: 6px;
  --radius-md: 8px;
  --radius-lg: 12px;
  --radius-xl: 14px;

  /* Shadows */
  --shadow-card: 0 2px 8px rgba(15, 23, 42, 0.04);
  --shadow-dropdown: 0 8px 24px rgba(15, 23, 42, 0.10);

  /* Layout */
  --sidebar-width: 240px;
  --header-height: 72px;

  /* Spacing */
  --content-padding: 32px;
  --section-gap: 24px;
}
```

---

## 13. Frontend Implementation Guidelines

### 13.1 Component Architecture

Build reusable UI components. The shared primitives already live in `frontend/src/components/ui`; use them first.

```text
src/
├── components/
│   ├── ui/                 # Shared primitives — source of truth
│   │   ├── Alert.tsx
│   │   ├── Avatar.tsx
│   │   ├── Badge.tsx
│   │   ├── Button.tsx
│   │   ├── ButtonLink.tsx
│   │   ├── Card.tsx
│   │   ├── Checkbox.tsx
│   │   ├── DataList.tsx
│   │   ├── DataListSkeleton.tsx
│   │   ├── DataTable.tsx
│   │   ├── DateTimePicker.tsx
│   │   ├── DetailDialog.tsx
│   │   ├── DetailRow.tsx
│   │   ├── Dialog.tsx
│   │   ├── DropdownMenu.tsx
│   │   ├── EmptyState.tsx
│   │   ├── FileInput.tsx
│   │   ├── FilterSelect.tsx
│   │   ├── IconButton.tsx
│   │   ├── Input.tsx
│   │   ├── ListEmptyState.tsx
│   │   ├── ListErrorState.tsx
│   │   ├── ListRow.tsx
│   │   ├── ListRowButton.tsx
│   │   ├── ListToolbar.tsx
│   │   ├── MenuItem.tsx
│   │   ├── ModalStage.tsx
│   │   ├── PageHeader.tsx
│   │   ├── PageTitle.tsx
│   │   ├── Pagination.tsx
│   │   ├── Pressable.tsx
│   │   ├── ResponsiveDataList.tsx
│   │   ├── RowActionsMenu.tsx
│   │   ├── SearchFilterBar.tsx
│   │   ├── SearchInput.tsx
│   │   ├── SectionHeader.tsx
│   │   ├── Select.tsx
│   │   ├── Skeleton.tsx
│   │   ├── StatCard.tsx
│   │   ├── StatusBadge.tsx
│   │   ├── Textarea.tsx
│   │   └── Toast.tsx
│   ├── layout/             # Shell: Header, Sidebar, Layout
│   └── <feature>/          # Feature composition only
├── pages/
├── hooks/
├── lib/
└── styles/
```

Feature components may compose shared primitives, but must not fork their visual styles or recreate native controls. If a new pattern is needed twice, add it to `components/ui` and document it in this section.

### 13.2 Implementation Rules

- This document (`DESIGN.md`) is the single source of truth for design. Existing code is **not** a design reference: when code and this document disagree, follow this document and fix the code, or revise this document first in the same change with a written reason. Never copy a divergent one-off pattern from a page into new work.
- Use shared `components/ui` primitives for every title, search, filter, button, form control, data list, dialog, menu, empty state, badge, and pagination. Always prefer the shared component over hand-built markup; a pattern needed twice must be extracted into `components/ui` and documented in §6.0 and §13.1.
- All labels, buttons, menu items, toasts, hints, and error/empty messages use short, clear Bahasa Indonesia (§6.0). Action buttons and menu items inside modals carry no icons.
- Date/time input always uses the shared `DateTimePicker` (calendar popover + hour/minute selects, tenant timezone). Do not use the browser-native `datetime-local` input in pages; raw `<input>`/`<select>` for the picker live only inside the `ui` primitive.
- No header carries a short description — page, section, auth, and every modal (detail, create/edit, confirmation/action): title only, enforced structurally because `PageTitle`, `PageHeader`, `SectionHeader`, and `Dialog` accept no description. Contextual/consequential text belongs in the body (`DetailRow`, `ModalMessage`, `Alert`, field `hint`). Tabbed pages keep the tab bar in the second position (below the title, above search/filter). All detail modals use the shared `DetailDialog`.
- Put page search/filter controls in `PageHeader` (`toolbar` or `filters`) or `ListToolbar variant="header"` above the list.
- Do not put search/filter controls inside `DataList`, `DataTable`, a list card body, or a dialog list body.
- Use `Dialog` `header` for search/filter controls that belong to a list inside a dialog.
- Use `ResponsiveDataList` for desktop table + mobile card lists.
- Centralize design tokens.
- Keep business logic separate from presentation.
- Avoid duplicated CSS.
- Avoid unnecessary component abstractions.
- Follow existing project conventions.
- Use semantic HTML.
- Ensure responsive behavior.
- Do not introduce additional UI libraries without a clear technical reason.

### 13.3 Visual Consistency

Before implementing a new page, verify:
1. Typography matches the design system.
2. Colors use existing tokens.
3. Spacing follows the spacing scale.
4. Components reuse existing variants.
5. Interactive states are implemented.
6. Responsive behavior is handled.
7. No unnecessary visual decorations are introduced.

---

## 14. Design Do's and Don'ts

### Do

- Use clean white surfaces.
- Maintain consistent spacing.
- Use blue for important interactions.
- Keep layouts balanced.
- Use subtle borders and shadows.
- Prioritize content readability.
- Use consistent iconography.
- Design empty, loading, and error states.
- Make navigation predictable.
- Compose shared components from `components/ui` before creating anything new.
- Keep search/filter in the page header, outside the data list card.
- Treat this document as the design source of truth; align code to it, and extract any repeated pattern into `components/ui` (documented in §6.0/§13.1).
- Use `DetailDialog` for every detail modal, text-only actions inside modals, and short clear Bahasa Indonesia labels.
- Keep every header title-only (page, section, auth, modal detail/create/edit/confirmation); put context in the body instead.

### Don't

- Do not use gradient backgrounds.
- Do not use excessive shadows.
- Do not use too many accent colors.
- Do not use oversized decorative illustrations.
- Do not overcrowd dashboard cards.
- Do not mix different border-radius styles randomly.
- Do not use inconsistent typography.
- Do not introduce unnecessary animations.
- Do not sacrifice usability for visual appearance.
- Do not hand-build buttons, inputs, selects, search fields, filters, titles, tables, dialogs, or pagination outside `components/ui`.
- Do not place search/filter controls inside a data list or dialog list body.
- Do not add a short description, subtitle, or welcome text to any header (page, section, auth, or modal), move the tab bar between tabs, or put icons on modal action buttons/menu items.
- Do not treat existing code as the design reference, and do not copy a one-off pattern from a page when this document or a shared component already defines the pattern.

---

## 15. Final Design Principles

Every page in the application must follow these principles:

1. **Professional:** The interface should maintain a consistent corporate identity.
2. **Minimal:** Only display elements that contribute to the user's workflow.
3. **Readable:** Information hierarchy must be immediately understandable.
4. **Consistent:** Similar components must look and behave similarly.
5. **Responsive:** All important functionality must remain accessible across screen sizes.
6. **Accessible:** Components must support different interaction methods and accessibility needs.
7. **Maintainable:** The design system must be reusable and easy to extend.

**Final direction:** A clean, modern corporate dashboard with a navy sidebar, white surfaces, blue primary interactions, neutral backgrounds, balanced spacing, and minimal visual effects.

The design should feel similar to a professional SaaS administration platform rather than a decorative landing page.
