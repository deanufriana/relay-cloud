# Tunaique Web Marketing, Owner Console & Hidden Super Admin Design System

This document defines the visual identity, layout architecture, component standards, and security-aware UX specification for the **Tunaique** web ecosystem: the public marketing website, the Owner Web Console, and the hidden Super Admin Console.

It extends—without modifying—the desktop POS specification in [`tunaique-app/DESIGN.md`](../../../tunaique-app/DESIGN.md). Both products share one ledger/receipt aesthetic, one typographic discipline (`tabular-nums` on every monetary figure), and one semantic status vocabulary, while adapting density, elevation, and motion to their distinct jobs.

---

## 1. Product Ecosystem & Surface Architecture

Grounded in [PRD-WEB-PORTAL-AND-LANDING-PAGE.md](../docs/PRD-WEB-PORTAL-AND-LANDING-PAGE.md) and [PRD-OFFLINE-VS-ONLINE-LICENSING.md](../docs/PRD-OFFLINE-VS-ONLINE-LICENSING.md), the web platform lives in `web/` inside this monorepo (for shared API contract visibility alongside the Go backend) with an independent build and deployment (`api.tunaique.app` vs `tunaique.app`). It uses **Vite + Vue 3 + TypeScript + Tailwind CSS v4 + `shadcn-vue` + Pinia + Vue Router 4 + `vite-ssg` + `@unhead/vue`** (static prerendering for public SEO routes, authenticated SPA routes for `/app/*` and `/internal/ops/*`).

The platform splits into three surfaces with strict visibility boundaries:

```text
+------------------------------------------------------------------------------+
|                            TUNAIQUE WEB ECOSYSTEM                            |
+--------------------------+--------------------------+------------------------+
| 1. MARKETING WEBSITE     | 2. OWNER WEB CONSOLE     | 3. SUPER ADMIN CONSOLE |
| Public · SEO-indexed     | Authenticated · Tenant   | Hidden · Internal only |
+--------------------------+--------------------------+------------------------+
| /          Landing Page  | /login     Owner Login   | /internal/ops/login    |
| /pricing   Pricing       | /app/*     Dashboard     | /internal/ops/*        |
| /download  Downloads     |            Staff, HPP,   |   Tenants, Licenses,   |
| /signup    30-Day Trial  |            Products,     |   Seat Engine, Audit   |
| /help      FAQ & Guides  |            Branches      | (or ops.tunaique.app)   |
+--------------------------+--------------------------+------------------------+
```

### Route Map & Visibility Matrix

| Surface                    | Route / Host                                | Indexing                       | Navigation Link Placement                                                                                                  | Roles Allowed                                            |
| :------------------------- | :------------------------------------------ | :----------------------------- | :------------------------------------------------------------------------------------------------------------------------- | :------------------------------------------------------- |
| Marketing Landing          | `/`                                         | `index, follow`                | Public navbar & footer                                                                                                     | Anonymous / All                                          |
| Pricing & Mode Comparison  | `/pricing` (or `#pricing`)                  | `index, follow`                | Public navbar (`Harga`)                                                                                                    | Anonymous / All                                          |
| Desktop Downloads          | `/download`                                 | `index, follow`                | Public navbar (`Unduh`) — consumes `GET /updates/latest.json` and `GET /updates/files/:name` with graceful static fallback | Anonymous / All                                          |
| Self-Serve Onboarding      | `/signup`                                   | `index, follow`                | Primary navbar & hero CTA                                                                                                  | Anonymous / All                                          |
| FAQ & Help Center          | `/help`                                     | `index, follow`                | Public navbar (`Bantuan`) & footer                                                                                         | Anonymous / All                                          |
| Owner Login & Store Picker | `/login`                                    | `noindex, nofollow`            | Subtle navbar link (`Masuk`)                                                                                               | `owner`, `admin`                                         |
| Owner Web Console          | `/app/*`                                    | `noindex, nofollow`            | Post-login only                                                                                                            | `owner`, `admin` (`super_admin` in read-only Audit Mode) |
| Hidden Super Admin Login   | `/internal/ops/login` or `ops.tunaique.app` | `noindex, nofollow, noarchive` | **None** — zero links anywhere                                                                                             | `super_admin` only                                       |
| Hidden Super Admin Console | `/internal/ops/*` or `ops.tunaique.app/*`   | `noindex, nofollow, noarchive` | **None** — post-login only                                                                                                 | `super_admin` only                                       |

> [!IMPORTANT]
> The marketing site and Owner Console must never link to, hint at, or leak route paths for the Super Admin Console in menus, footers, `sitemap.xml`, or client-side navigation configs. See §7 for full stealth and server-side security rules.

---

## 2. Liveliness Dials & Aesthetic Bridge

The marketing site should feel **noticeably more modern and editorial** than the fixed-height cashier till while remaining unmistakably the same product. That balance comes from shifting the three liveliness dials per surface rather than inventing a second brand.

| Surface                      | Dial (`ENERGY / RHYTHM / MOTION`)    | Visual Character                                                                                                                                                                        |
| :--------------------------- | :----------------------------------- | :-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Desktop POS (`tunaique-app`) | `ENERGY 1 / RHYTHM 1 / MOTION 1`     | Flat, fixed 3-column workstation, instantaneous feedback, zero page scroll                                                                                                              |
| **Marketing Website**        | **`ENERGY 2 / RHYTHM 2 / MOTION 2`** | **Clean Editorial SaaS** (Linear / Stripe restraint): generous whitespace, asymmetric bento grids, crisp hairline borders, layered product frames, subtle transform/opacity transitions |
| Owner Web Console            | `ENERGY 1 / RHYTHM 1 / MOTION 1`     | Calm operational clarity, scannable KPIs, predictable sidebar + table rhythm                                                                                                            |
| Super Admin Console          | `ENERGY 1 / RHYTHM 1 / MOTION 1`     | Dense-when-needed internal tool with persistent `INTERNAL · SUPER ADMIN` bar                                                                                                            |

### How the Web Feels "More Modern" Without Losing Brand Alignment

- **Editorial Typography Contrast**: Large, tight-tracked display headlines (`-0.03em`) paired with calm `16px–18px` body copy and crisp `font-mono tabular-nums` figures.
- **Layered Surfaces & Hairline Depth**: Alternate pure white (`--background`) and whisper-quiet tinted sections (`--surface-subtle`), separated by crisp `1px` borders (`--border`) and restrained soft shadows on product preview frames—never heavy blurred drop shadows.
- **Authentic Embedded Previews**: Showcase the real 3-column Tunaique till (`Catalog / Cart / Tender`), thermal receipt preview, and four-state sync strip inside crisp desktop/browser frames instead of abstract vector illustrations.
- **Strict Anti-Slop Discipline**: No neon mesh blobs, no pulsating `animate-ping` glow rings, no generic purple/indigo SaaS gradients, and no floating stock photography cards. One primary accent (emerald on web; see §3 note vs `tunaique-app`), sharp geometry, real copy.

---

## 3. Shared Design Tokens & Extended Web Palette (OKLCH)

### Core Brand & Surface Tokens (`web/src/assets/main.css`)

> [!NOTE]
> The web portal uses a **warm paper + emerald ledger** palette (`--background: oklch(0.982 0.004 80)`, `--primary: oklch(0.46 0.11 165)`). The desktop POS (`tunaique-app/DESIGN.md`) uses **logo-sampled brand blue** (`oklch(0.5 0.19 258)`) for primary checkout CTAs and reserves emerald strictly for synced status. Keep that distinction intentional—or unify on one primary hue if desired.

| Token                    | Light Theme               | Dark Theme                  | Purpose                                                      |
| :----------------------- | :------------------------ | :-------------------------- | :----------------------------------------------------------- |
| `--background`           | `oklch(0.982 0.004 80)`   | `oklch(0.16 0.004 80)`      | Primary warm-paper page canvas                               |
| `--foreground`           | `oklch(0.19 0.01 160)`    | `oklch(0.975 0.004 80)`     | Display headings & primary text                              |
| `--card`                 | `oklch(1 0 0)`            | `oklch(0.205 0.004 80)`     | Bento cards, console panels, pricing cards                   |
| `--card-foreground`      | `oklch(0.19 0.01 160)`    | `oklch(0.975 0.004 80)`     | Text inside cards                                            |
| `--primary`              | `oklch(0.46 0.11 165)`    | `oklch(0.52 0.11 165)`      | Web brand emerald (primary CTAs, active nav bar, highlights) |
| `--primary-foreground`   | `oklch(0.985 0.008 165)`  | `oklch(0.985 0.008 165)`    | Label text on primary buttons                                |
| `--secondary`            | `oklch(0.962 0.006 80)`   | `oklch(0.26 0.004 80)`      | Secondary buttons & segmented toggles                        |
| `--secondary-foreground` | `oklch(0.22 0.01 160)`    | `oklch(0.975 0.004 80)`     | Text on secondary surfaces                                   |
| `--muted`                | `oklch(0.96 0.005 80)`    | `oklch(0.25 0.004 80)`      | Subdued pills, table headers, form backgrounds               |
| `--muted-foreground`     | `oklch(0.5 0.012 160)`    | `oklch(0.72 0.006 80)`      | Supporting copy & metadata (AA compliant)                    |
| `--destructive`          | `oklch(0.5 0.245 27.325)` | `oklch(0.704 0.191 22.216)` | Destructive actions, revoked terminals, offline errors       |
| `--border`               | `oklch(0.91 0.006 80)`    | `oklch(1 0 0 / 10%)`        | Dividers & card hairlines                                    |
| `--input`                | `oklch(0.64 0.01 160)`    | `oklch(1 0 0 / 40%)`        | Form control borders (3:1+ WCAG 1.4.11 floor)                |
| `--ring`                 | `oklch(0.46 0.11 165)`    | `oklch(0.58 0.11 165)`      | High-visibility focus indicators (3:1+ floor)                |

### Extended Surface & Sidebar Tokens

| Token                | Light Theme             | Dark Theme              | Purpose                                                   |
| :------------------- | :---------------------- | :---------------------- | :-------------------------------------------------------- |
| `--surface-subtle`   | `oklch(0.965 0.005 80)` | `oklch(0.18 0.004 80)`  | Two-tone console sidebar & alternating marketing bands    |
| `--surface-elevated` | `oklch(1 0 0)`          | `oklch(0.225 0.004 80)` | Hero product frame & featured pricing card                |
| `--border-subtle`    | `oklch(0.89 0.008 80)`  | `oklch(1 0 0 / 14%)`    | Highlighted frame edge around interactive POS preview     |
| `--primary-soft`     | `oklch(0.945 0.02 165)` | `oklch(0.25 0.025 165)` | Subtle callout backgrounds & active sidebar nav item tint |

### Semantic Sync & License Status Tokens (Strictly Reserved)

Keep exact parity with `StatusStrip.tsx` in the desktop app. Never repurpose these colors as generic marketing decoration:

| State                       | Classes                         | Desktop Meaning                   | Web Console / Super Admin Meaning            |
| :-------------------------- | :------------------------------ | :-------------------------------- | :------------------------------------------- |
| **Local-only / Perpetual**  | `bg-foreground text-background` | Offline mode active, outbox off   | Beli Putus / Perpetual offline license       |
| **Synced / Active**         | `bg-emerald-700 text-white`     | Outbox empty (5.37:1 AA contrast) | Active online subscription / Healthy sync    |
| **Pending / Grace / Floor** | `bg-amber-500 text-amber-950`   | Transactions queued locally       | Pending sync, Grace Period, or Offline Floor |
| **Offline / Revoked**       | `bg-destructive text-white`     | Server unreachable / sync halted  | Expired, Revoked, or Deactivated terminal    |

### Corner Radii & Elevation Hierarchy

| Element                                      | Radius                       | Elevation                                                |
| :------------------------------------------- | :--------------------------- | :------------------------------------------------------- |
| Marketing hero frame & featured pricing card | `rounded-2xl`                | `shadow-lg ring-1 ring-border-subtle`                    |
| Bento feature cards & onboarding card        | `rounded-xl`                 | `shadow-xs border border-border`                         |
| Embedded POS preview internals               | `rounded-sm`                 | Flat (faithful to desktop `DESIGN.md`)                   |
| Console KPI cards & data table containers    | `rounded-md`                 | Flat, `border border-border` (no resting shadow)         |
| Console active sidebar item                  | `rounded-r-sm`               | `border-l-2 border-primary bg-primary-soft text-primary` |
| Receipt / summary total dividers             | —                            | `border-t border-dashed border-border`                   |
| Console inputs, selects & buttons            | `rounded-sm`                 | Flat muted style matching `tunaique-app`                 |
| Status badges, plan pills & tags             | `rounded-full`               | Flat                                                     |
| Dialogs, drawers & modals                    | `rounded-xl` / `rounded-2xl` | `shadow-xl`                                              |

---

## 4. Typography, Grid & Spacing System

### Font Families

- **Display & Interface**: `Plus Jakarta Sans`, system sans-serif fallback.
- **Numerical & Tabular Data**: `JetBrains Mono` (`font-mono tabular-nums`) for every Rupiah figure (`Rp 25.000`), KPI metric, seat quota, last-sync timestamp, invoice ID, and discount percentage.
- **Thermal Receipt Demo**: `ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace` with `line-height: 1.15`.
- **Icons**: `@lucide/vue` at default `2px` stroke (matches hairline borders and desktop POS chrome).

### Typographic Scale

| Element                     | Size / Line Height                      | Weight           | Tracking / Font                        |
| :-------------------------- | :-------------------------------------- | :--------------- | :------------------------------------- |
| Hero Display (`<h1>`)       | `clamp(2.25rem, 5vw, 3.75rem)` / `1.06` | Bold (`700`)     | `-0.03em`, `text-balance`              |
| Section Heading (`<h2>`)    | `clamp(1.75rem, 3vw, 2.5rem)` / `1.15`  | SemiBold (`600`) | `-0.025em`, `text-balance`             |
| Bento / Card Title (`<h3>`) | `1.125rem–1.25rem` / `1.3`              | SemiBold (`600`) | `-0.015em`                             |
| Hero Subheadline            | `1.125rem` / `1.6`                      | Regular (`400`)  | `text-muted-foreground max-w-2xl`      |
| Body Copy                   | `0.9375rem–1rem` / `1.65`               | Regular (`400`)  | `font-sans`                            |
| Console KPI Figure          | `1.75rem–2rem` / `1.1`                  | Bold (`700`)     | `font-mono tabular-nums`               |
| Pricing Figure              | `2rem–2.5rem` / `1.05`                  | Bold (`700`)     | `font-mono tabular-nums`               |
| Eyebrow / Metadata          | `0.75rem–0.8125rem` / `1.3`             | Medium (`500`)   | `uppercase tracking-wider` (sparingly) |

### Layout Containers & Section Rhythm

- **Marketing Content Max Width**: `max-w-6xl` (`1152px`) for copy/pricing/FAQ; `max-w-7xl` (`1280px`) for the hero product frame and bento showcase.
- **Section Vertical Padding**: `py-16 md:py-24 lg:py-28` with alternating `--background` and `--surface-subtle` bands.
- **Console Content Area**: Fluid full width with `px-4 md:px-6 lg:px-8 py-6`, capped at `max-w-7xl` for readable data tables and charts.
- **Breakpoints**: Standard Tailwind v4 (`sm` 640px, `md` 768px, `lg` 1024px, `xl` 1280px). No horizontal page overflow (`html { overflow-x: clip }`).

---

## 5. Module 1: Public Marketing Landing Page (`/`)

### Structural Wireframe

```text
+------------------------------------------------------------------------------+
| [Logo] Tunaique      Fitur   Harga   Unduh   Bantuan     [Theme] Masuk [Coba]|
+------------------------------------------------------------------------------+
|                                                                              |
|        Kasir Modern yang Tetap Jalan Tanpa Internet.                         |
|        Offline is the Floor, Online is the Superpower.                       |
|        [ Coba Gratis 30 Hari ]   [ Lihat Paket Beli Putus ]                  |
|        Windows · macOS · Linux · Printer Thermal 58/80mm                     |
|                                                                              |
|   +----------------------------------------------------------------------+   |
|   |  ● ● ●   Tunaique v0.1.0                                [Tersinkron] |   |
|   |  +----------------------+-------------------+---------------------+  |   |
|   |  | Catalog & Barcode    | Active Cart       | Tender & Keypad     |  |   |
|   |  | [K] Es Kopi  25.000  | Es Kopi x2 50.000 | TOTAL:  Rp 89.000   |  |   |
|   |  | [C] Croissant 35.000 | Croissant  35.000 | [Pas] [50rb] [100rb]|  |   |
|   |  |                      |                   | [F8] Bayar Sekarang |  |   |
|   |  +----------------------+-------------------+---------------------+  |   |
|   +----------------------------------------------------------------------+   |
|                                                                              |
+------------------------------------------------------------------------------+
|  [Split Band]  Offline Floor  vs  Cloud Superpower                           |
+------------------------------------------------------------------------------+
|  [Bento Grid]  6-card asymmetric feature showcase                            |
+------------------------------------------------------------------------------+
|  [Pricing]     Toggle: [ Beli Putus (Offline) | Langganan (Online) ]         |
+------------------------------------------------------------------------------+
|  [Onboarding]  30-Day Free Trial Registration Form (/signup)                 |
+------------------------------------------------------------------------------+
|  [FAQ]         Accordion: Hardware · Offline→Online · Security               |
+------------------------------------------------------------------------------+
|  [Footer]      Product · Resources · Legal · © Tunaique (NO admin link)      |
+------------------------------------------------------------------------------+
```

### Section-by-Section Specification

#### 5.1 Sticky Minimal Navbar

- Height `h-16`, `backdrop-blur-md bg-background/85 border-b border-border/60` on scroll.
- Left: Tunaique logo mark (`public/logo.png`) + `Tunaique` wordmark.
- Center: 4 single-word links (`Fitur`, `Harga`, `Unduh`, `Bantuan`).
- Right: `ThemeToggle`, subtle text link `Masuk` (routes to Owner `/login`), and one primary blue button `Coba Gratis 30 Hari` (routes to `/signup`).
- **Mobile (`< md`)**: Logo + `Coba` button + menu drawer trigger. Every tap target `>= 44px`.
- **Forbidden**: No "Admin" or "Super Admin" link anywhere.

#### 5.2 Editorial Hero

- Centered or left-weighted editorial header with crisp line breaks (`text-balance`):
  - **Headline**: _"Kasir Modern yang Tetap Jalan Tanpa Internet."_
  - **Subheadline**: _"Offline is the Floor, Online is the Superpower. Mulai sekali bayar offline, atau sinkronkan seluruh cabang secara real-time saat bisnis Anda siap."_
  - **Primary CTA**: `Coba Gratis 30 Hari` (`bg-primary text-primary-foreground h-11 px-6 rounded-sm`).
  - **Secondary CTA**: `Lihat Paket Beli Putus` (ghost/outline button scrolling to `#pricing`).
  - **Trust Metadata Strip**: Plain monochrome row — `Windows · macOS · Linux · SQLite Lokal · Printer Thermal 58/80mm`.
- **Framed Interactive POS Preview**:
  - Clean desktop window chrome (`rounded-2xl border border-border-subtle shadow-lg overflow-hidden bg-card`).
  - Renders a realistic, interactive miniature of the actual 3-column workstation (`Catalog`, `Active Cart`, `Tender Keypad`) using `rounded-sm` internals.
  - Visitors can toggle sample items or switch the preview between **`Online Sync`** and **`Mode Offline`** to watch the bottom `StatusStrip` switch between `bg-emerald-700` (`Tersinkron`) and `bg-foreground` (`Lokal`) live.
  - On narrow viewports (`< md`), gracefully displays a single tabbed panel preview (`Katalog | Keranjang | Struk`) so nothing overflows horizontally.

#### 5.3 Offline vs. Online Value Pillar (Split Editorial Band)

- Two equal cards on `--surface-subtle`, visually contrasting the two pillars from [PRD-OFFLINE-VS-ONLINE-LICENSING.md](../docs/PRD-OFFLINE-VS-ONLINE-LICENSING.md):
  - **Left — Offline Floor (Lantai Aman)**: Icon `HardDrive`, badge `Lokal` (`bg-foreground text-background`). Explains 100% SQLite local database, zero internet dependency, perpetual invoice numbering (`OFF-<device>-<date>-<seq>`), one-click JSON backup, and **never locking the till even if a subscription lapses**.
  - **Right — Cloud Superpower**: Icon `Cloud`, badge `Tersinkron` (`bg-emerald-700 text-white`). Explains automatic outbox retry queue, multi-device/multi-branch sync, remote Owner Web Console, and automated cloud backup.

#### 5.4 Bento Feature Grid (Asymmetric 6-Card Grid)

- Desktop layout: 12-column grid (`grid-cols-1 md:grid-cols-6 lg:grid-cols-12 gap-4`).
  1. **Large (7 cols) — Checkout Kilat Barcode & Pintasan Keyboard**: Mini keycap visual showing `F2` (Cari/Scan), `F8` (Bayar), `Esc` (Kosongkan), plus quick-tender buttons (`Pas`, `20rb`, `50rb`, `100rb`).
  2. **Medium (5 cols) — Struk Thermal 58mm & 80mm**: Authentic monospace thermal receipt preview snippet (`INV-...`, rounded line itemization, UUID traceability).
  3. **Medium (4 cols) — Multi-Cabang & Multi-Perangkat**: Compact store switcher visual (`Kopi Senja 1`, `Kopi Senja 2`) and terminal revenue breakdown.
  4. **Medium (4 cols) — Privasi Modal (HPP) & Hak Akses**: Clean 4-role matrix chip preview (`owner`, `admin`, `kasir`, hidden HPP for cashiers).
  5. **Medium (4 cols) — Backup & Restore Satu Klik**: Local `.json` backup/restore safeguard alongside cloud sync indicator.
  6. **Full-Width Compact Strip (12 cols) — Native Desktop Speed (Tauri v2 + Rust)**: Highlights low memory footprint, instant startup on modest 1024×600 POS hardware, and Windows/macOS/Linux installers linking to `/download` (populated from `GET /updates/latest.json` and `GET /updates/files/:name` with a graceful static fallback).

#### 5.5 Interactive Pricing & Mode Comparison (`#pricing` / `/pricing`)

- Centered **Segmented Mode Toggle**: `Beli Putus (Offline)` vs `Langganan (Online · Bulanan/Tahunan)`.
- When **Beli Putus (Offline)** is selected:
  - Highlights single perpetual card (`Sekali Bayar Selamanya`, `expiresAt: null`), zero recurring fees, local SQLite, manual JSON backup, invoice format `OFF-*`.
- When **Langganan (Online)** is selected:
  - Shows monthly/annual toggle + tier cards (e.g., Starter Single Store vs Multi-Branch) with `font-mono tabular-nums` Rupiah figures, seat quota (`deviceSeats`), Owner Web Console access, and automatic cloud sync.
  - Note: Exact pricing numbers are left as configurable data props until finalized by product/sales (do not hardcode invented prices as fact).
- **Upgrade Assurance Callout** (`bg-primary-soft border border-primary/20 rounded-xl p-5`):
  - _"Mulai dari Beli Putus Offline sekarang. Upgrade ke Online kapan pun toko Anda siap ekspansi tanpa instal ulang aplikasi."_
- **Expandable Feature Matrix**: Clean comparison table matching §2 of [PRD-OFFLINE-VS-ONLINE-LICENSING.md](../docs/PRD-OFFLINE-VS-ONLINE-LICENSING.md), wrapped in `overflow-x-auto` on mobile.

#### 5.6 Self-Serve Store Onboarding (`/signup`)

- Clean 2-column split (`lg:grid-cols-12 gap-10 items-start`):
  - **Left (5 cols)**: 30-day free trial summary, checklist of what is included immediately (1 toko pertama, Owner Web Console, aplikasi desktop kasir), and subtle reassurance (_"Tanpa kartu kredit. Data tetap milik Anda."_).
  - **Right (7 cols)**: Clean elevated form card (`rounded-xl border border-border bg-card p-6 md:p-8`) with unified muted inputs (`rounded-sm bg-muted/40 border-none h-11 md:h-10`) aligned with `POST /auth/register`:
    - Nama Owner (`owner.fullName`)
    - Username (`owner.username`, required)
    - Email (`owner.email`, required)
    - Password (`owner.password`, required)
    - No. WhatsApp (`store.whatsapp`)
    - Nama Toko (`store.name`, required)
    - Kota / Provinsi (`store.city`, `store.province`)
    - Primary submit CTA: `Aktifkan Uji Coba 30 Hari`
- **Backend contract notes**: `POST /auth/register` requires an `Idempotency-Key` header, auto-provisions the store, owner account, membership, defaults, and 30-day trial license in a single transaction, requires `ALLOW_REGISTRATION=true` in production, and should be paired with bot protection (e.g., Cloudflare Turnstile) before public launch.
- Post-submit confirmation state shows store creation status, download links for desktop installers (`/download`), and a direct button to open `/login`.

#### 5.7 FAQ Accordion & Clean Footer

- **FAQ (`/help` & landing section)**: Reka UI/`shadcn-vue` `Accordion` covering thermal printer compatibility (58/80mm via OS print dialog), USB barcode scanners (keyboard wedge + `Enter`), Offline-to-Online upgrade path & data integrity, Offline Floor behavior on lapsed subscriptions, and HPP data privacy.
- **Clean Footer**: 4 concise columns (`Produk`, `Sumber Daya`, `Dukungan`, `Legal`), subtle `ThemeToggle` or status note, copyright line, and **zero** references to internal ops/admin routes.

---

## 6. Module 2: Owner Web Console (`/login` & `/app/*`)

Designed for store owners and branch managers checking revenue, managing staff, and updating catalogs from a laptop or phone—matching the calm, utilitarian rhythm of `casier-app` while taking advantage of spacious web viewports.

### 6.1 Login & Automatic Multi-Store Picker (`/login`)

- Centered single card (`max-w-md w-full rounded-xl border border-border bg-card p-8 shadow-sm`) on `--background`.
- Reuses the exact authentication flow from `casier-app` (`src/views/LoginView.tsx`), driven by `POST /auth/login`'s `stores[]` and `nextStep` (`"select_store"` vs `"open_console"`):
  1. Username/Email + Password form.
  2. If `nextStep === "open_console"` (`stores.length === 1`): redirects directly to `/app/overview`.
  3. If `nextStep === "select_store"` (`stores.length >= 2`): transitions smoothly into the **`Pilih Toko` (`StorePicker`)** card listing each store name and assigned role (`owner` / `admin`), with an option to view **`Ringkasan Semua Cabang`**.
- Subtle footer link back to `/` (_"Kembali ke beranda"_).

### 6.2 Console App Shell

```text
+------------------------------------------------------------------------------+
| [Sidebar 240px]  | [Top Bar: h-14, border-b]                                 |
| Tunaique         | [Store Switcher: Semua Cabang v]  [7 hari v]  [Theme] [U] |
| ---------------- +-----------------------------------------------------------+
| Overview         | Main Content Area (max-w-7xl, px-4 md:px-6 lg:px-8 py-6)  |
| Staff & Roles    |                                                           |
| Produk & Harga   |  +------------+ +------------+ +------------+ +---------+ |
| Cabang & Lisensi |  | Omzet      | | Transaksi  | | Laba Kotor | |Terminal | |
| ---------------- |  | Rp 14,2jt  | | 312        | | Rp 5,1jt   | | 3/3 Akt | |
| [Kembali ke Web] |  +------------+ +------------+ +------------+ +---------+ |
+------------------+-----------------------------------------------------------+
```

- **Sidebar**: Fixed `w-60` on `lg+`, collapsible mobile sheet drawer below `lg`.
- **Top Bar**:
  - **Multi-Store Switcher**: Dropdown allowing instant switching between `Cabang 1`, `Cabang 2`, or `Semua Cabang` without logging out or re-entering credentials (`X-Store-Id` header updated per active store).
  - **Period Selector**: Quick presets matching `casier-app` (`Hari ini`, `7 hari`, `30 hari`) with `aria-pressed` semantics.
  - **Utilities**: `ThemeToggle` and user profile menu (name, role badge, `Keluar`).
- **Role Scoping**:
  - `owner`: Full access to all assigned branches, financial/HPP metrics, partner owners, admins, and cashiers.
  - `admin`: Scoped to assigned branches; can manage cashiers only (cannot create `owner` accounts).
  - `kasir`: Denied access to `/app/*`; directed to the desktop POS client.

### 6.3 Core Owner Views

| Route           | Key Elements                                                                                                                                                                                                                                                                                 |
| :-------------- | :------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `/app/overview` | 4-card KPI strip (`Omzet`, `Jumlah Transaksi`, `Laba Kotor / HPP`, `Terminal Aktif`), daily/weekly/monthly revenue bar/line chart (`font-mono tabular-nums` tooltips), **Per-Device / Per-Terminal Revenue Breakdown** table (`Terminal 1` vs `Terminal 2`), and Top-Selling Products table. |
| `/app/staff`    | Searchable staff table with role badges (`owner`, `admin`, `kasir`), assigned branch pills, active status dot, and actions: `Tambah Kasir`, `Tambah Admin / Partner`, `Edit Penugasan Cabang`, `Reset PIN Supervisor`, and instant `Nonaktifkan Staf`.                                       |
| `/app/products` | Centralized product catalog synced to online tills: selling price, minimum floor price (_batas harga bawah_), HPP modal (role-gated), stock per branch, search + category tab filter (`Semua`, etc.), and CSV/JSON export.                                                                   |
| `/app/branches` | Branch cards showing active license badge (`Online Active` / `Offline Floor` / `Grace Period`), `deviceSeats` usage (`2 / 3 terpakai`), last cloud sync age, and an `Ajukan Upgrade Paket` action pointing to vendor support/sales.                                                          |

---

## 7. Module 3: Hidden Super Admin Console (Architecture, Security & UX)

The Super Admin Console is strictly for internal Tunaique vendor operations: provisioning tenants, managing licenses/seats, handling emergency terminal revocations, and auditing sync health.

### 7.1 Stealth & Discoverability Rules

- **Zero Public Surface Area**: No link, button, breadcrumb, keyboard shortcut hint, or footer item anywhere on the marketing site or Owner Console may expose `/internal/ops`.
- **Search Engine & Crawler Blocking**:
  - Exclude all `/internal/*` paths from `sitemap.xml` and add `Disallow: /internal/` in `robots.txt`.
  - Include `<meta name="robots" content="noindex, nofollow, noarchive">` on every HTML shell serving the console.
  - Send HTTP response header `X-Robots-Tag: noindex, nofollow, noarchive` from the server/reverse proxy.
- **Recommended Deployment Topology**:
  - **Preferred**: Host on a separate internal origin/subdomain (e.g., `ops.tunaique.app`) with its own build bundle so Super Admin UI code and route names never ship to public browsers.
  - **Acceptable Alternative**: Mount under `/internal/ops/*` behind strict reverse-proxy rules, where **unauthenticated requests to protected routes return a generic public `404 Not Found`** rather than redirecting to a discoverable login URL.

### 7.2 Security Posture (Obscurity ≠ Security)

> [!CAUTION]
> **Hiding the route is UX hygiene, NOT access control.** Every security guarantee must be enforced on the backend regardless of whether the URL is known.

The current Go backend authenticates via Bearer JWTs (`isSuperAdmin` claim) with no `HttpOnly` cookie session or TOTP/MFA endpoints yet. Security controls roll out in two phases:

- **Phase 1 (Launch)**:
  1. **Server-Side RBAC Verification**: Every API endpoint under `/admin/*` validates `isSuperAdmin` on the server from a verified JWT. Never rely on client-side route guards alone.
  2. **Isolated Memory-Only Token Store**: Keep `super_admin` access tokens strictly in an isolated Pinia memory-only store (never `localStorage`, never shared with Owner Console state), delivered in a lazy-loaded async Vite chunk.
  3. **Edge Protection**: Place `ops.tunaique.app` or `/internal/ops/*` behind VPN, IP allowlist, or Zero-Trust access proxy with MFA (e.g., Cloudflare Access / Tailscale) in production.
  4. **Immutable Audit Logging**: Log every login attempt, license mutation, mode switch, seat change, and terminal deactivation with actor ID, timestamp, IP, and before/after diff.
- **Phase 2 (Hardening)**:
  1. **Backend MFA/TOTP & Hardened Auth**: Add TOTP/MFA endpoints, strict IP/account rate limiting, and no self-registration or password-hint flows.
  2. **Isolated Session Cookies (or BFF)**: Replace memory-only Bearer tokens with a dedicated, short-lived session cookie scoped strictly to the admin path/origin (`HttpOnly`, `Secure`, `SameSite=Strict`).

### 7.3 Hidden Login Screen (`/internal/ops/login`)

- **Visual Restraint**: Stark monochrome centered card (`max-w-sm`) on `--background`—no hero copy, no marketing navbar, no feature highlights, no "Daftar" or public "Lupa Password" links.
- **Neutral Copy**: Title `Operasional Internal` with a subtle lock icon (`Lock` from `lucide-vue-next`).
- **Generic Error Feedback**: Always render `"Kredensial tidak valid."` on failed auth so responses never enumerate valid emails or confirm whether an account exists.
- **2-Step Slot**: Clean 6-digit monospace TOTP input step immediately after password verification (UI slot reserved for Phase 2 backend MFA).

### 7.4 Distinct Internal Chrome

- Persistent slim top warning strip (`h-8 bg-foreground text-background` or subtle amber accent `bg-amber-500 text-amber-950`) reading: **`INTERNAL · SUPER ADMIN`**, plus the signed-in operator email and quick `Keluar` button.
- Visual contrast prevents vendor staff from ever confusing an internal ops session with a customer's Owner Web Console.
- Navigation sidebar (compact `w-56`): `Tenants & Stores`, `License & Seats`, `Audit Log`.

### 7.5 Core Super Admin Views

#### Tenants & Stores Directory

- Searchable, filterable data table of every tenant/store registered in Tunaique.
- Columns: `Nama Toko`, `Owner`, `Mode` (`Offline` / `Online`), `Status Lisensi` (exact semantic pills: `Active` in `emerald-700`, `Perpetual` in `foreground`, `Grace Period` / `Offline Floor` in `amber-500`, `Expired` / `Revoked` in `destructive`), `Seats` (`2/3`), `Sinkron Terakhir`, and quick actions (`Kelola Lisensi`, `Tautkan Owner`, `Audit Mode`).
- Primary header action: **`Buat Toko Manual`** modal for offline or enterprise clients (creates store + optionally provisions a new Owner account).

#### License & Seat Engine Drawer / View

- Opens when clicking `Kelola Lisensi` on a tenant row:
  - **License Mode Switch**: Segmented control toggling **`Offline (Perpetual)`** (`expiresAt: null`) vs **`Online (Subscription)`**.
  - **Device Seat Quota (`deviceSeats`)**: Numeric control with quick presets (`1`, `2`, `5`, custom).
  - **Expiry Control**: Disabled and labelled _"Tanpa batas waktu"_ when in Perpetual Offline mode; date/duration picker (`+1 bln`, `+12 bln`, custom date) when in Online mode.
  - **Active Terminals List**: Shows registered device IDs, last-seen timestamps, and app versions.
  - **Guarded Destructive Action — `Deactivate Terminal`**: Styled with `--destructive`, opens a confirmation dialog requiring the operator to **type the exact store name or terminal ID** before enabling the revoke button (prevents accidental lockout of a live cashier terminal).

#### Audit Log & Read-Only Tenant Privacy Boundary

- Chronological, filterable log table showing `Waktu`, `Operator`, `Aksi`, `Tenant`, and expandable JSON diff (`Sebelum` → `Sesudah`).
- **Tenant Privacy Enforcement** (per [PRD-WEB-PORTAL-AND-LANDING-PAGE.md](../docs/PRD-WEB-PORTAL-AND-LANDING-PAGE.md) §4):
  - Financial and HPP masking is **enforced on the Go backend** (`/reports/profit` and all store-scoped `/reports/*` endpoints require `requireStore` membership; `/admin/*` endpoints must never bypass `requireStore` to expose financial data).
  - When a `super_admin` inspects a tenant via **Audit Mode**, a persistent amber banner reads `MODE AUDIT (HANYA BACA) — Data keuangan & HPP disembunyikan sesuai kebijakan privasi tenant`.
  - Raw sales totals, gross profit, and HPP cost columns remain masked/excluded unless a separate explicit support consent flow is later specified.

---

## 8. Component Standards, Motion & Accessibility

### Component & Styling Rules

- Follow repository standards in `casier-app` `.agents/rules/ui-and-styling.md` and `.agents/skills/shadcn/SKILL.md`:
  - Build primitives with `shadcn-vue` (Reka UI + `cva` + `cn()`).
  - Use Tailwind numeric shorthands (`max-w-350`, `w-60`, `h-11`, `gap-*`) rather than arbitrary pixel brackets or `space-x/y`.
  - Unified borderless muted form controls inside both consoles (`border-none bg-muted/40 rounded-sm focus-visible:bg-muted/70 focus-visible:ring-1 focus-visible:ring-ring`).
  - Accessible `DialogTitle` / `SheetTitle` on every modal and drawer.
  - Contain wide data tables inside `overflow-x-auto` wrappers so mobile viewports never scroll horizontally.

### Motion Budget (Marketing Site Only)

- **Allowed Properties**: `transform` and `opacity` only (compositor-friendly, zero layout shift / CLS).
- **Duration & Easing**: `150ms–250ms` `cubic-bezier(0.16, 1, 0.3, 1)` for subtle entrance reveals, hover lifts, and segmented toggle indicators.
- **No Motion on Critical Consoles**: Owner and Super Admin data tables, license mutations, and KPI switches render instantaneously (`MOTION 1`).
- **Reduced Motion**: Wrap all marketing transitions with `@media (prefers-reduced-motion: reduce)` / Tailwind `motion-safe:` so animations disable cleanly for sensitive users.

### Accessibility & WCAG AA Checklist

- **Contrast**: Body text `>= 4.5:1`, large headings `>= 3:1`, form borders & focus rings `>= 3:1` (full opacity `focus-visible:ring-2 focus-visible:ring-ring`).
- **Touch Targets**: All interactive elements on mobile (`< md`) measure at least `44×44px` (`h-11 min-w-11`).
- **Landmarks & Headings**: Semantic `<header>`, `<nav>`, `<main>`, `<footer>`, exactly one `<h1>` per page, logical heading order.
- **Keyboard Operability**: Segmented toggles, FAQ accordions, Store Switcher, modals, and tables are fully operable via `Tab`, `Enter`, `Space`, Arrow keys, and `Escape`.
- **Tabular Numerals**: Always apply `font-mono tabular-nums` to prices, seat counters, and dashboard metrics to prevent horizontal jitter during state changes.

---

## 9. Design Decision Rationale Table

| Decision                                                                            | Rationale                                                                                                                                                 |
| :---------------------------------------------------------------------------------- | :-------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Separate `web/DESIGN.md` instead of editing desktop `DESIGN.md`                     | Root `DESIGN.md` is the verified contract for the fixed-height desktop POS till; mixing editorial marketing rules into it would dilute workstation rules. |
| Inherit exact OKLCH brand blue (`hue 258`) from `casier-app`                        | Keeps desktop, marketing, and consoles unmistakably one product sampled from `public/logo.png` while preserving measured AA contrast floors.              |
| `ENERGY 2 / RHYTHM 2 / MOTION 2` only on marketing site                             | Gives the public site modern editorial polish without slowing down or distracting operators inside the Owner or Super Admin consoles.                     |
| Framed interactive POS preview in the hero                                          | Shows buyers the real 3-column till and live `Offline` / `Tersinkron` behavior immediately instead of generic SaaS illustrations.                         |
| Configurable pricing data rather than invented numbers                              | Avoids publishing unconfirmed prices while finalizing exact Beli Putus vs Langganan figures with sales/product.                                           |
| Reserve `emerald-700`, `amber-500`, `foreground`, `destructive` strictly for status | Preserves the exact four-state semantic vocabulary from `StatusStrip.tsx` so status pills never get confused with marketing decoration.                   |
| Zero links to Super Admin + `404` for unauthenticated ops routes                    | Keeps internal tooling out of public navigation, search indexes, and casual discovery without pretending obscurity replaces auth.                         |
| Separate ops origin (`ops.tunaique.app`) or isolated `/internal/ops/*` bundle       | Prevents internal route paths, admin UI code, and ops terminology from shipping in the public marketing JS bundle.                                        |
| Type-to-confirm on `Deactivate Terminal`                                            | Revoking a live cashier terminal halts a store's cloud sync; a friction gate prevents expensive accidental clicks.                                        |
| Persistent `INTERNAL · SUPER ADMIN` top bar                                         | Eliminates visual ambiguity when vendor operators hold both internal and customer-facing browser sessions.                                                |
| Audit Mode masks tenant financials & HPP                                            | Directly enforces the RBAC privacy boundary documented in `PRD-WEB-PORTAL-AND-LANDING-PAGE.md` §4.                                                        |
| Light-first default with full `ThemeToggle` support                                 | Aligns with the bright retail aesthetic of `casier-app` while honoring dark-mode preferences across all web surfaces.                                     |
| `motion-safe:` + `transform`/`opacity` only                                         | Ensures modern feel with zero layout shift (CLS) and full compliance with `prefers-reduced-motion`.                                                       |
