# Product Requirements Document (PRD)
# Web Portal (Super Admin & Owner Console) and Landing Page

- **Document Version**: 1.1.0
- **Status**: Draft / Proposed
- **Target Applications**:
  - `web/` (Vite + Vue 3 + TypeScript + Tailwind CSS v4 + `shadcn-vue` + Pinia + Vue Router 4 + `vite-ssg` inside this monorepo, deployed independently from the Go API binary)
  - `casier-app` (Desktop/Mobile POS Client — session & store switcher integration)
- **Target Roles**: `super_admin`, `owner`, `admin`, `kasir`
- **Language Policy**: English documentation and routes (`/`, `/pricing`, `/download`, `/signup`, `/help`, `/login`, `/app/*`, `/internal/ops/*`); Indonesian merchant-facing UI copy (shown in quotes below).

---

## 1. Executive Summary & Problem Statement

Currently, `casier-app` focuses on being the operational cashier application (Desktop & Tablet/Mobile). However, several managerial and commercial workflows require a dedicated Web Portal and Marketing Landing Page:

1. **Marketing Landing Page (`/`, `/pricing`, `/download`, `/signup`, `/help`)**: Product showcase, package education (Perpetual Offline vs. Online Subscription), desktop installer downloads, and self-serve store registration for prospective owners.
2. **Super Admin Console (`/internal/ops/*`)**: Internal vendor panel to create new owners/stores, manage licenses and device seat quotas, and switch offline/online modes centrally without running terminal/CLI scripts.
3. **Owner Web Console (`/app/*`)**: Browser-based portal allowing store owners and branch managers to add cashier staff, adjust prices/catalog, and monitor multi-branch revenue from a laptop or smartphone without opening a physical POS terminal.
4. **Multi-Store Flow**: How the system handles a single user who belongs to multiple stores at login and when switching stores mid-operation.

---

## 2. Clarification: Multi-Store Selection at Login (`StorePicker`)

> [!NOTE]
> **Good News**: Automatic multi-store detection at login **is already implemented and active** in `casier-app` (`src/views/LoginView.tsx`).

### Current Behavior
1. **User Login**: The user enters username/email and password.
2. **Server Response**: `POST /auth/login` returns the user's stores (`stores: AuthStore[]`) and `nextStep` (`"select_store"` or `"open_console"`).
3. **Automatic Branching**:
   - **If `nextStep === "open_console"` (1 store)**: Immediately opens that store without extra prompts.
   - **If `nextStep === "select_store"` (≥ 2 stores)**: The login screen switches to the **"Pilih Toko" (`StorePicker`)** card:
     - Lists each store name and the user's role in that store (e.g., *"Kopi Senja Cabang 1 (owner)"* and *"Kopi Senja Cabang 2 (owner)"*).
     - Clicking a store activates it by sending the `X-Store-Id` header on subsequent API calls.

### Additional Enhancement Needed in `casier-app`
- **In-App "Ganti Toko" (*Switch Store*)**: Currently users must log out to switch stores after login. Adding a *Switch Store* control in the header/settings will let owners switch branches without re-entering their password.

---

## 3. Core Modules of the Web Portal & Landing Page

```text
┌────────────────────────────────────────────────────────────────────────┐
│                          RELAYPOS ECOSYSTEM                            │
├──────────────────────────┬─────────────────────────┬───────────────────┤
│      LANDING PAGE        │    OWNER WEB CONSOLE    │SUPER ADMIN CONSOLE│
│ (Public / Prospects)     │ (Store Owner / Branch)  │(Vendor / Internal)│
├──────────────────────────┼─────────────────────────┼───────────────────┤
│ • Pricing & Comparison   │ • Branch Revenue Charts │ • Tenant Directory│
│ • Interactive POS Demo   │ • Staff & Role Mgmt     │ • Create Store    │
│ • Self-Serve Signup      │ • Multi-Store Switcher  │ • License & Seats │
│ • Downloads & FAQ        │ • Catalog & Stock       │ • Audit Log       │
└──────────────────────────┴─────────────────────────┴───────────────────┘
```

### 3.1 Module 1: Public Marketing Website

#### Purpose
Introduce Tunaique, clearly explain Perpetual Offline vs. Online Subscription plans, serve desktop installer downloads, and convert prospective merchants into trial stores.

#### Key Routes & Features
1. **Hero & Showcase (`/`)**:
   - Value proposition: *"Kasir Modern yang Tetap Jalan Tanpa Internet."* (*Offline is the Floor, Online is the Superpower.*)
   - Primary CTAs: *"Coba Gratis 30 Hari"* (`/signup`) and *"Lihat Paket Beli Putus"* (`/#pricing`).
   - Interactive 3-column POS preview with a live `Online Sync` / `Mode Offline` status toggle.
2. **Interactive Pricing & Mode Comparison (`/pricing` & `#pricing`)**:
   - **Perpetual Offline (*Beli Putus*)**: One-time lifetime license, zero internet dependency, local SQLite storage.
   - **Online Subscription (*Langganan Bulanan/Tahunan*)**: Owner Web Console access, multi-branch sync, automated cloud backup.
   - Segmented toggle: *Beli Putus (Offline)* vs *Langganan (Online)*.
3. **Desktop Downloads (`/download`)**:
   - Consumes the Go backend's existing `GET /updates/latest.json` and `GET /updates/files/:name` endpoints to render live Windows/macOS/Linux installer links, with a graceful static fallback when unconfigured.
4. **Self-Serve Store Onboarding (`/signup`)**:
   - Simple registration form aligned directly with `POST /auth/register`:
     - **Owner Full Name** (`owner.fullName`, required)
     - **Username** (`owner.username`, required)
     - **Email** (`owner.email`, required)
     - **Password** (`owner.password`, required)
     - **WhatsApp Number** (`store.whatsapp`)
     - **Store Name** (`store.name`, required)
     - **City / Province** (`store.city`, `store.province`)
   - Sends an `Idempotency-Key` header and atomically creates the store, owner account, membership, defaults, and **30-day free trial license** in a single transaction.
   - **Deployment Notes**: Requires `ALLOW_REGISTRATION=true` in production. Pair with bot protection (e.g., Cloudflare Turnstile) before opening public registration.
5. **FAQ & Help Center (`/help`)**:
   - Covers thermal printer compatibility (58/80mm), USB barcode scanners, Offline-to-Online upgrades, Offline Floor behavior on lapsed subscriptions, and HPP data privacy.

---

### 3.2 Module 2: Super Admin Console (`/internal/ops/*`)

#### Purpose
Enable internal Tunaique vendor operations to manage tenants, licenses, seat quotas, and sync health without direct database access or CLI scripts.

#### Key Features
1. **Tenant & Store Management** (`GET/POST/PATCH /admin/stores*`):
   - Searchable directory of all registered stores/tenants.
   - Manual store provisioning for offline or enterprise clients, linking an existing Owner or creating a new one.
2. **License & Seat Engine** (`GET/PUT /admin/stores/:storeId/license`, `POST /admin/stores/:storeId/license/revoke`):
   - Switch store mode: **Offline (Perpetual)** (`expiresAt: null`) or **Online (Subscription)**.
   - Configure terminal quota (`deviceSeats`, e.g. 1, 2, or 5 registers).
   - Set subscription duration (months/years) or perpetual (no expiry).
   - Emergency **Deactivate Terminal** action (`POST /admin/stores/:storeId/devices/:deviceId/release-seat`) with type-to-confirm friction.
3. **Audit Log & Tenant Status** (`GET /admin/stores/:storeId/audit`, `GET /admin/license-keys`):
   - Displays last cloud sync timestamp and semantic license status (`Active`, `Perpetual`, `Grace Period`, `Offline Floor`, `Expired`, `Revoked`).

#### Security & Phased Auth
The Go backend (`internal/adapter/http/router.go`) authenticates `/admin/*` via Bearer JWTs carrying the `isSuperAdmin` claim. There are no `HttpOnly` cookie session or TOTP/MFA endpoints yet:
- **Phase 1 (Launch)**: Isolated Pinia memory-only token store (never `localStorage`), lazy-loaded async Vite chunk, generic `404` for unauthenticated `/internal/ops/*` visits, plus edge MFA/Zero-Trust protection (Cloudflare Access / Tailscale / IP allowlist) on `ops.tunaique.app`.
- **Phase 2 (Hardening)**: Backend TOTP/MFA endpoints and dedicated `HttpOnly; Secure; SameSite=Strict` session cookies (or BFF).

---

### 3.3 Module 3: Owner Web Console (`/login`, `/app/*`)

#### Purpose
Give store owners and branch managers a calm browser console to monitor branch performance and manage staff/catalogs from a laptop or phone.

#### Key Features
1. **Multi-Store Switcher**:
   - Top bar dropdown listing all stores owned/managed by the user, supporting instant switching between branches or `"Semua Cabang"` without re-authenticating (`X-Store-Id` updated automatically).
2. **Staff & Role Management** (`GET/POST/PATCH/DELETE /users*`, `/users/:id/memberships*`):
   - Add cashiers (`kasir`), branch admins (`admin`), or partner owners (`owner`).
   - Assign staff to specific branches, reset passwords, and deactivate departed staff immediately.
3. **Multi-Device Revenue & Reports Dashboard**:
   - Single-store and multi-store KPIs, sales trend charts (`GET /reports/multi-store/dashboard`, `GET /reports/multi-store/sales-trend`).
   - **Per-Device / Per-Terminal Revenue Breakdown** (`GET /reports/device-performance`).
   - Top-selling products (`GET /reports/top-products`) and gross profit/HPP (role-gated).
4. **Centralized Catalog & Stock** (`GET/POST/PATCH/DELETE /products*`):
   - Manage selling price, minimum floor price, HPP cost (role-gated), and branch stock from the browser.

---

## 4. Access Control & Role Matrix (RBAC)

| Capability / Feature | `super_admin` | `owner` | `admin` | `kasir` |
| :--- | :---: | :---: | :---: | :---: |
| **Access Super Admin Console** | Yes | No | No | No |
| **Create Store / Configure License** | Yes | Request via Vendor | No | No |
| **Access Owner Web Console** | Audit Mode (read-only) | Yes | Yes (assigned branches) | No |
| **Add Partner `owner` Account** | Yes | Yes (own stores) | No | No |
| **Add `admin` / `kasir` Account** | Yes | Yes | Yes (`kasir` only) | No |
| **View Financial Reports & HPP** | No (tenant privacy) | Yes | Yes | Hidden |
| **Select Store at Login** | No | Yes (multi-store) | Yes (multi-store) | If multi-branch |

> [!IMPORTANT]
> **Backend-Enforced Tenant Privacy**: Financial and HPP masking in Audit Mode is enforced by the Go backend. `/reports/profit` and all store-scoped `/reports/*` endpoints require `requireStore` membership, so a `super_admin` without store membership cannot read tenant financial data. `/admin/*` endpoints must never bypass `requireStore` to expose raw sales totals, profit, or HPP.

---

## 5. Backend Readiness & Release Roadmap

### Already Implemented in Go Backend (`internal/adapter/http/router.go`)
The following endpoints are already live and ready for `web/` to consume:
- Public onboarding & updates: `POST /auth/register`, `GET /updates/latest.json`, `GET /updates/files/:name`
- Auth & multi-store login: `POST /auth/login` (returns `stores[]` + `nextStep`), `POST /auth/refresh`, `GET /auth/me`
- Owner console APIs: `/users/*`, `/users/:id/memberships/*`, `/products/*`, `/stores`, `/license/status`, `/sync/devices`, `/reports/device-performance`, `/reports/multi-store/dashboard`, `/reports/multi-store/sales-trend`, `/reports/top-products`
- Super Admin APIs: `GET/POST/PATCH /admin/stores*`, `GET/PUT /admin/stores/:storeId/license`, `POST /admin/stores/:storeId/license/revoke`, `GET /admin/stores/:storeId/devices`, `POST /admin/stores/:storeId/devices/:deviceId/release-seat`, `GET /admin/stores/:storeId/audit`, `GET /admin/license-keys`

### Phased Rollout
- **Phase 1 — `casier-app` Quick Wins**: In-app *Switch Store* button in header/settings and per-device revenue breakdown inside the desktop `/laporan` view.
- **Phase 2 — Marketing Website (`web/`)**: Public SEO-prerendered pages (`/`, `/pricing`, `/download`, `/signup`, `/help`) wired to `POST /auth/register` and `GET /updates/latest.json`.
- **Phase 3 — Owner Web Console (`web/`)**: `/login` with `StorePicker`, multi-store switcher, Overview dashboard, Staff & Roles, Products & Pricing, Branches & Licenses.
- **Phase 4 — Hidden Super Admin Console (`web/`)**: Lazy-loaded `/internal/ops/*` chunk, tenant directory, license/seat engine drawer, type-to-confirm terminal deactivation, and Audit Log (Phase 1 memory-only token + edge protection; Phase 2 backend TOTP + `HttpOnly` cookie session).
