# PRD — Frontend for SenjaPOS (React 19 + Tauri, offline-first)

| Field            | Value                                                       |
| ---------------- | ----------------------------------------------------------- |
| Status           | Draft for review. Nothing built yet.                        |
| Scope            | **Simple cashier.** 13 of 59 backend operations. 4 screens. |
| Backend contract | `api/openapi.yaml` + `PRD-BACKEND.md`                       |
| Supersedes       | the earlier 15-section draft of this file                   |

---

## 0. How to read this

Two authorities, not equal:

1. **The server code wins.** `internal/pkg/money`, `internal/usecase/checkout_plan.go`, and the
   registered routes in `internal/adapter/http/router.go` are the truth. `api/openapi.yaml` has
   drifted from them in four places (§6.4).
2. **`PRD-BACKEND.md` wins over intuition**, except for the 21 deviations in `README.md:147`.

**Nothing is being deleted from the backend.** The 46 unused operations stay in the code, tested
and registered. This document scopes the _frontend_. Deleting them would break
`internal/architecture/layering_test.go` (a registered route must be documented) and
`repository/tenant_test.go` (every repository method is enumerated) for zero runtime gain.

---

## 1. Scope

### 1.1 The 13 endpoints

| #   | Endpoint                          | Used for                                                                                                |
| --- | --------------------------------- | ------------------------------------------------------------------------------------------------------- |
| 1   | `POST /auth/login`                | Returns tokens **+ user + their stores** in one body (`usecase/auth.go:59-66`), so no store lookup call |
| 2   | `POST /auth/refresh`              | Access token lives 24h; an offline terminal needs this to drain its queue                               |
| 3   | `POST /auth/logout`               | Revoke the refresh token                                                                                |
| 4   | `GET /settings`                   | Tax rate, rounding step, invoice format, printer width, offline policy — one call at boot               |
| 5   | `GET /categories`                 | Filter tabs on the product grid                                                                         |
| 6   | `GET /products`                   | The grid. `?search=`, `?categoryId=`, paging                                                            |
| 7   | `POST /products`                  | Create. **Already accepts a client `id`** (`dto.ProductRequest.ID`), so it works offline                |
| 8   | `PATCH /products/:id`             | Edit, and `isActive: false` to retire — this replaces `DELETE`                                          |
| 9   | `POST /products/:id/stock-adjust` | Correct a miscount without opening a SQL client. Online-only                                            |
| 10  | `POST /transactions/checkout`     | The entire sale                                                                                         |
| 11  | `GET /transactions`               | History. Keyset paginated. **Totals only — no line items** (`postgres/transaction.go:229`)              |
| 12  | `GET /transactions/:id`           | Detail view, fetched when a row is tapped                                                               |
| 13  | `POST /transactions/:id/void`     | Cancel a miskeyed sale. Online-only                                                                     |

### 1.2 Cut, and why

| Cut                                                                   | Reason                                                                                                                                                                                                                                                                      |
| --------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `healthz`, `readyz`, `metrics`, `/`, `openapi.yaml`                   | Infra probes and docs, not screens. **Never delete from the server** — `docker-compose.yml` waits on `healthz`                                                                                                                                                              |
| `media/*path`                                                         | Only needed to serve images. Image upload is cut, so this is unused                                                                                                                                                                                                         |
| `auth/me`                                                             | `login` already returns the user                                                                                                                                                                                                                                            |
| `auth/register`                                                       | Seeded accounts (`make seed`). 1 endpoint to add back when you need self-signup                                                                                                                                                                                             |
| `auth/forgot-password`, `auth/reset-password`, `auth/change-password` | Recovery returns `501` — no SMTP (deviation #21). Password change is an owner task                                                                                                                                                                                          |
| `auth/dev/reset-link`                                                 | Dev-only, outside production by design                                                                                                                                                                                                                                      |
| all 5 store endpoints                                                 | `login` returns the stores; `GET /settings` returns the receipt header                                                                                                                                                                                                      |
| all 9 user + membership endpoints                                     | Back-office. Roles still work — `login` returns the role, so the UI hides admin-only buttons                                                                                                                                                                                |
| category create / update / delete                                     | The server mints both `id` and `slug` (`usecase/catalogue.go:44`), so a category created offline returns a **different id** than the local row and every product pointing at it needs remapping. Cut it and that whole problem disappears. Categories come from the server. |
| all 4 unit endpoints                                                  | `products.unit_id` is nullable. Render no unit                                                                                                                                                                                                                              |
| `expense-categories`                                                  | Expenses are not in this scope                                                                                                                                                                                                                                              |
| `DELETE /products/:id`                                                | `PATCH isActive: false` does it, and retiring beats deleting — the product keeps its history                                                                                                                                                                                |
| `GET /products/:id`                                                   | The grid already returns every field                                                                                                                                                                                                                                        |
| `low-stock`, `export`, `import`, `import-template`                    | Excel round-trip and an alert screen. The grid shows stock on every cell                                                                                                                                                                                                    |
| `products/:id/movements`                                              | Ledger view                                                                                                                                                                                                                                                                 |
| `products/:id/image`                                                  | Camera upload                                                                                                                                                                                                                                                               |
| `transactions/:id/receipt`                                            | **Print locally from SQLite** — you must anyway, or it won't work offline                                                                                                                                                                                                   |
| `transactions/:id/refund`                                             | Admin, online, per-item counters. Void covers the realistic mistake                                                                                                                                                                                                         |
| `transactions/export`                                                 | Excel out                                                                                                                                                                                                                                                                   |
| `PATCH /settings`                                                     | Config screen. Change tax/rounding via SQL or seed for now                                                                                                                                                                                                                  |

### 1.3 Non-goals

- Dashboard, reports, expenses, cash sessions, Z-report, users, settings screens — endpoints not
  registered yet (`x-implementation: phase-4/5/7`).
- Void, refund, and stock-adjust **while offline**. Void restores stock, and stock is a shared
  projection; allowing it from a stale local snapshot is how phantom inventory appears.
- Per-item discounts (`PRD-BACKEND.md` §2.2). Order-level only.
- Dynamic QRIS (§7.11). Static QR: the customer scans a printed code and types the amount.
- Image upload. Product photos stay server-side for now.
- Offline expense entry.
- Guest / no-login mode. Every route is behind auth, and an anonymous device has no `store_id` —
  it is a redesign, not a feature.

---

## 2. Stack

| Concern              | Choice                                          | Why                                                                                     |
| -------------------- | ----------------------------------------------- | --------------------------------------------------------------------------------------- |
| Framework            | **React 19 + TypeScript strict**                | Aligns with `PRD-BACKEND.md` and official `shadcn/ui` ecosystem                         |
| Build                | **Vite 8**                                      | Fast HMR, single build pipeline                                                         |
| Desktop              | **Tauri v2**                                    | Wraps the same bundle; native SQLite driver (`tauri-plugin-sql`) and OS printing        |
| Routing              | `react-router-dom`, HashRouter in desktop build | A file-loaded bundle cannot rely on server rewrites                                     |
| State                | **Zustand**                                     | Lightweight, testable outside of React component trees                                  |
| Styling              | **Tailwind CSS v4 + shadcn/ui**                 | Touch-friendly UI (min 44px targets), custom POS primitives in `src/components/ui/`     |
| Local DB (Desktop)   | **SQLite** — `tauri-plugin-sql`                 | Desktop is offline-first: local catalogue, atomic checkout writes, and outbox queue     |
| Web Target (Browser) | **Direct HTTP API**                             | Browser is always-online: direct API calls to backend without saving in local DB / OPFS |
| HTTP                 | **`fetch`**, one hand-written client            | Configured via `VITE_API_BASE_URL`, optional dev mock mode (`VITE_USE_MOCK`)            |
| UUID                 | **~30-line UUIDv7 helper**                      | `crypto.randomUUID()` is v4. §7.2 flags this as a frontend task                         |
| Tests                | **Vitest**                                      | Runs the §3.3 vectors as pure functions                                                 |

```
npm run build        → dist/         static web bundle, relative base, any server or subpath
npm run tauri build  → src-tauri/…   desktop bundles (.dmg, .app, .exe, .msi)
```

**The runtime differences are encapsulated in the platform / repository layer:**

```ts
// src/platform/index.ts — the entire platform fork.
export const isDesktop = isTauri();
export const repo = isDesktop ? desktopSqliteRepo : remoteHttpRepo;
export const print = isDesktop ? tauriPrint : windowPrint;
export const appFs = isDesktop ? tauriFs : null;
```

Business logic and UI views never call `isTauri()`. They interact uniformly with `repo`.

### 2.2 API client

One `api.ts`:

- **Switch on `code`, never on status** (§8.3). `409` is six different things:
  `DUPLICATE`, `INSUFFICIENT_STOCK`, `PRICE_CHANGED`, `IDEMPOTENCY_KEY_REUSED`, `STATE_CONFLICT`,
  and the `BIZ_RULE_VIOLATION` from the max-discount guard.
- Problem+json (§8.2) → typed `ApiError { code, status, detail, errors[], requestId }`.
- `Idempotency-Key` on every POST/PATCH. **Stable per outbox op**, not per HTTP attempt — the key
  _is_ the op's identity, so a retry resends the same one.
- No generated client. `oapi-codegen` was already rejected for the server (deviation #12), and the
  spec drift in §6.4 would bake itself into generated types.

---

## 3. Money — normative

> Port `internal/pkg/money.Price` exactly. No second opinion.

### 3.1 Representation

| Thing                 | TS type                                       | Never                                                                     |
| --------------------- | --------------------------------------------- | ------------------------------------------------------------------------- |
| Rupiah amounts        | `bigint`                                      | `number` — `0.1 + 0.2` in a tax path is a defect, and `number` invites it |
| Quantities            | `number`                                      | —                                                                         |
| `taxRate` on the wire | `string` (`"0.1100"`)                         | `parseFloat` — 0.11 has no exact binary form (`dto/transaction.go:100`)   |
| Tax rate internally   | `bigint` basis points, `RATE_SCALE = 10_000n` | a float                                                                   |

`parseRateBP("0.1100") → 1100n` via a decimal-string parser, ~10 lines, asserting exactly four
places. Extra precision is a bug to surface, not round away.

### 3.1.1 Serialization Boundary

JavaScript `JSON.stringify` throws a `TypeError` on raw `bigint`. When serializing money values into SQLite JSON payloads or HTTP request bodies (`CheckoutRequest`), all `bigint` fields MUST be transformed via `Number(val)` in the serialization adapter. This safely represents IDR up to $9 \times 10^{15}$ (JavaScript safe integer limit $2^{53} - 1$).

### 3.2 The pipeline

Ten steps, in order, from `internal/pkg/money`:

```
1  subtotal        = Σ (price × qty)
2  discount_amount = percent ? roundHalfUp(subtotal × value / 100)
                              : min(value, subtotal)
3  after_discount  = subtotal − discount_amount
4  guard           = percent ? 0 ≤ value ≤ 100 : 0 ≤ value
                     and if maxDiscount set: discount_amount ≤ maxDiscount
5  tax_amount      = roundHalfUp(after_discount × taxRateBP / RATE_SCALE)
6  total           = after_discount + tax_amount
7  rounding        = step > 0 ? floorTo(total, step) : total
8  rounding_disc   = total − rounding        # a DISCOUNT, never a pipeline stage
9  total           = total − rounding_disc
10 change          = cash ? max(paid − total, 0) : 0 ; qris forces paid = total
```

Three things that are not negotiable:

- **`roundHalfUp`, not `Math.round`.** `Math.round(-0.5)` is `-0`, and banker's rounding breaks
  `1 × 50% = 1`. Positive half-up is `Math.floor(x + 0.5)`, on `bigint`, never on a float.
- **Rounding only ever goes down.** Deviation #17: rounding a 60-rupiah sale _up_ to 100 charges
  33 extra and turns 7 rupiah of tax into 40.
- **Tax is never re-derived from a rounded total** (deviation #19). Assert
  `total == subtotal − discount_amount + tax_amount − rounding_discount` after every calculation
  in a debug build.

### 3.3 Required test

Port the §5.1 vectors **and** the Go table tests in `internal/pkg/money/money_test.go` as a Vitest
table — same inputs, same expected outputs. Then a property test over 1,800 combinations of
subtotal × discount × taxRate × roundingStep asserting the identity holds and
`total ≤ after_discount + tax_amount`.

`101 × 50% = 51` and `1 × 50% = 1` are in the set because they are the two that break under
half-even. If the two suites disagree on any vector, the build fails.

### 3.4 Display

`Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 })`.
Integer rupiah has no minor unit — never render `Rp 10.000,00`.

---

## 4. Offline

### 4.1 Local schema

SQLite, one migration file, versioned in `local_schema_version`.

```sql
products   (id TEXT PK, code, barcode, name, category_id,
            buy_price INTEGER, sell_price INTEGER, stock INTEGER, min_stock INTEGER,
            is_active INTEGER, dirty_op_id)
categories (id TEXT PK, name, is_active)
outbox     (seq INTEGER PK AUTOINCREMENT, op_id TEXT UNIQUE, kind TEXT, target_id TEXT,
            payload TEXT, status TEXT, attempts INTEGER, last_error TEXT, created_at TEXT)
sync_state (key TEXT PK, value TEXT)   -- invoice block, lastSyncAt, deviceId
local_txns (id TEXT PK, invoice_no, <full money>, status, synced_op_id, client_created_at)
```

- **`seq AUTOINCREMENT` is the drain order.** A sale queued before a stock adjustment replays
  first. Plain `INTEGER PRIMARY KEY` reuses ids after a delete; `AUTOINCREMENT` does not.
- **`products.stock` is local and may go negative.** That is the point: an offline oversell must
  show at the next sale, not be discovered a week later.
- `dirty_op_id` ties a local row to its queued op, so a successful sync clears exactly the rows it
  wrote.
- `local_txns` holds only unsynced sales plus today's synced ones. History beyond that is a server
  read.

### 4.2 The atomic write

`PRD-BACKEND.md` §11.6: **never queue-then-mutate.** One transaction:

```sql
BEGIN;
  INSERT INTO outbox (op_id, kind, target_id, payload, status) VALUES (?,?,?,?, 'pending');
  UPDATE products SET stock = stock - ?, dirty_op_id = ? WHERE id = ?;
  UPDATE local_txns SET status = 'queued' WHERE id = ?;
COMMIT;
```

A crash between "queued" and "mutated" loses a sale. A crash inside the transaction loses nothing.

### 4.3 Outbox kinds

Only three. Everything else is online-only.

| kind             | Drain endpoint                | Client id?                                |
| ---------------- | ----------------------------- | ----------------------------------------- |
| `txn.checkout`   | `POST /transactions/checkout` | yes — `body.id`                           |
| `product.create` | `POST /products`              | yes — `body.id` (`dto.ProductRequest.ID`) |
| `product.update` | `PATCH /products/:id`         | —                                         |

Product creation works offline today because the server already accepts a client id. That is why
category creation is cut instead: it does not (`usecase/catalogue.go:44`).

### 4.4 Drain loop

```ts
// One writer. §7.5's Web Lock is a browser primitive; Tauri is already single-instance.
// Hold the lock for the WHOLE loop — per-op locking lets a checkout and a stock
// adjustment interleave, the exact hazard §7.5 names.
for (const op of await outbox.claimBatch(20)) {
  await api.send(op); // Idempotency-Key === op.op_id, stable across retries
  await outbox.resolve(op); // drop, or mark needs_review
}
```

One request per op, not a batch endpoint — there is no `/sync/push`, and each op carries a stable
id so a retry after a partial failure is a no-op the server recognises.

### 4.5 Per-outcome handling

| Outcome                   | Action                                                                            |
| ------------------------- | --------------------------------------------------------------------------------- |
| `2xx`                     | Drop from outbox, reconcile the local row from the response body                  |
| `409 DUPLICATE`           | Already applied. Drop, reconcile                                                  |
| `409 PRICE_CHANGED`       | Only possible for an **online** sale — surface "harga berubah", do not auto-retry |
| `409 INSUFFICIENT_STOCK`  | Online only. Surface with the shortfall list                                      |
| `422` / `400`             | Permanently invalid → `failed`, **never retry**                                   |
| `401`                     | `POST /auth/refresh`. If refresh fails the outbox stays and selling continues     |
| `403` / `404`             | Role changed or the row is gone → `needs_review`, tell an owner                   |
| `5xx` / timeout / offline | Stay `pending`, exponential backoff with jitter                                   |

**Retry transient failures forever.** An unsynced sale is the one thing in this system that cannot
be recovered by re-downloading (§11.6).

### 4.6 Two known limits, stated honestly

1. **Offline invoice numbers are unresolved.** See §6.1.
2. **A stale price replays as a rejection.** If the owner changes a price during an outage, the
   replayed sale is `409 PRICE_CHANGED`'d at `checkout_plan.go:99` and the sale is lost. Not
   fixable in the frontend. Listed in §6.2 as a known limitation, deliberately not fixed in v1 —
   it needs the server to accept a money snapshot, which is a trust decision, not a bug fix.

---

## 5. Screens

### 5.1 `/login`

- **Online only.** A first login cannot be offline. A cached valid session skips straight through.
- `POST /auth/login` returns tokens, user and stores. If the user has more than one store, show a
  picker from that response — no extra request.
- Then `GET /settings`, then seed the local DB, then `/kasir`.
- Error copy from `INVALID_CREDENTIALS`, which is deliberately vague. Do not try to distinguish
  "no such user" from "wrong password".
- **No forgot-password link.** That endpoint returns `501` (deviation #21). Show "Hubungi owner
  untuk reset password" with a phone field. A cheerful form that silently discards the token tells
  a locked-out cashier help is on its way.
- No register link either — accounts are seeded. One endpoint to add back later.

### 5.2 `/kasir` — the till

One screen. No navigation away mid-sale.

```
┌──────────────┬─────────────────────────────┬──────────────────────┐
│ catalogue    │ cart                        │ payment              │
│ search       │ line items, qty steppers    │ subtotal             │
│ category tabs│ order-level discount  − / % │ tax                  │
│ product grid │ ─────────────────────────── │ rounding             │
│ name/price/  │ [ F8 Bayar ]                │ TOTAL (large)        │
│ stock        │                             │ cash / QRIS          │
├──────────────┴─────────────────────────────┴──────────────────────┤
│ ☁ Synced   ·   or   ⚠ 25 waiting   ·   or   ● Offline           │
└───────────────────────────────────────────────────────────────────┘
```

| Requirement                                                                            | Why                                                      |
| -------------------------------------------------------------------------------------- | -------------------------------------------------------- |
| Barcode field focused on load; Enter adds and refocuses                                | The common case is a scanner                             |
| Cells show name, price, stock; `stock ≤ 0` visibly blocked                             | §6.1 step 3 refuses an oversell online                   |
| Totals recompute through §3.2 on every keystroke                                       | One implementation                                       |
| Total renders from `bigint` via §3.4                                                   |                                                          |
| Cash keypad with quick-tender (exact, 20k, 50k, 100k) + computed change                | Indonesian notes                                         |
| QRIS shows the store's static QR, customer types the amount                            | §7.11. Offline QRIS is flagged `qris_offline_unverified` |
| Discount is order-level; `> maxDiscount` refused locally with the server's own message | §2.2                                                     |
| `F8` = pay, `F2` = focus search, `Esc` = clear cart                                    | A scanner is the keyboard                                |
| Receipt prints automatically when `autoPrint`                                          | §6.6                                                     |
| Offline: everything works; the status strip shows queue depth and `lastSyncAt`         | §2.1 goal 1                                              |

**Staleness:** when `lastSyncAt` exceeds `offline.staleAfterHours`, show
`Offline 3 hari — harga & stok mungkin tidak akurat.` **before** the first sale. Being honest about
what the operator is working with beats silently serving stale prices (§7.12).

**On exceed:** if `offline.maxOfflineDays` is set, passed, and `on_exceed: 'block'`, refuse new
sales with a message naming the limit. Unsynced sales still drain.

**Status strip wording** — four states only, no technical text: `☁ Synced`, `☁ Syncing…`,
`⚠ N changes waiting`, `● Offline`. Owners additionally get a `/sync` panel: queue depth, oldest
unsynced sale and its age, last success, next retry, per-op failures with the server's `detail`,
and the block-supply gauge. Cashiers get the strip only — conflating the two audiences is the
design mistake §7.10 warns about.

### 5.3 `/products`

Table: name, code, price, stock, active. Search, category filter, page.

- **Create / edit / retire only.** Retire is `PATCH isActive: false`; there is no delete button,
  because the product keeps its sales history.
- **Stock is read-only here.** Correction is `POST /products/:id/stock-adjust`, online-only, and
  it is the _only_ way to change stock besides selling — `ProductRepo` deliberately has no stock
  setter, so the ledger cannot drift.
- Creating a product works offline: the client mints the UUIDv7 id and the outbox replays it on
  reconnect.
- No image upload, no Excel import/export. Not in this scope.

### 5.4 `/history`

- `GET /transactions?from&to` — keyset, so no page numbers. Scroll or "load more".
- Row: time, invoice no, item count, total, payment method, status.
- **The list carries totals only, no line items.** Tap a row → `GET /transactions/:id`.
- Void is a button on a `paid` row, **online only**, with a confirm. Disabled with
  "Butuh koneksi" when offline — do not hide it, a cashier needs to know it exists.
- The `adjustments[]` array comes back on the detail call, so a sale voided yesterday shows
  "voided on <date>" without rewriting its original date (§6.2).

### 5.5 Receipt

Rendered from `local_txns`, not fetched — it has to work offline. Width 58/80/88 mm from
`settings.printer.paperSize`.

```
┌──────────────────────────┐
│      {store.name}        │
│      {store.address}     │
│      {store.phone}       │
├──────────────────────────┤
│ {invoiceNo}    {time}    │
│ Kasir: {cashierName}     │
├──────────────────────────┤
│ 2x  Kopi Susu      28.000│
│ 1x  Roti Bakar     12.000│
├──────────────────────────┤
│ Subtotal          40.000 │
│ Diskon (10%)     - 4.000 │
│ PPN 11%           3.960 │
│ Pembulatan           -60 │
│ TOTAL            39.900 │
│ Tunai            50.000 │
│ Kembali          10.100 │
├──────────────────────────┤
│ {footerNote}             │
└──────────────────────────┘
```

**Rounding gets its own line** (`dto/transaction.go:105`). Lumping it into the discount hides how
much the shop actually gave away.

**Print:** HTML plus the OS print dialog (`window.print()` / `tauri-plugin-print`) with
`@page { size: 80mm auto; margin: 0 }`. Zero dependencies, works in both targets.

> **ponytail:** no ESC/POS, so there is no paper-cut sensor and the last receipt of the day may
> sit in the slot. Add `escpos` + cut when a customer complains — a native lib per platform is a
> real cost for a hypothetical.

---

## 6. Backend dependencies

Two. Everything else is already live.

### 6.1 Offline Invoice Numbers & Receipt Traceability

To ensure a customer receipt printed offline can **always be found immediately during returns, complaints, or disputes**:

1. **Primary Strategy — Server-Allocated Blocks (`PRD-BACKEND.md` §7.3 & `openapi.yaml:2021`)**:
   - At login or boot, the terminal calls `POST /sync/invoice-blocks { deviceId, count: 1000 }`.
   - The server reserves a non-overlapping block and returns `{ prefix, periodKey, startNo, endNo, blockSize }`.
   - The terminal caches this in SQLite (`number_blocks`).
   - When selling offline, the terminal increments its counter and prints the **official sequential invoice number** (`INV-202610-0042`) directly on the paper receipt.
   - **Outcome:** The paper slip in the customer's hands and the server's record have the **exact same invoice number** from day 1.

2. **Full Receipt Traceability & Fallback Search**:
   - Every printed receipt includes a barcode / QR code encoding the permanent transaction UUID (`id`).
   - In `/history`, the cashier search bar supports:
     - Exact `invoice_no` (e.g. `INV-202610-0042`),
     - Barcode scan of the receipt's UUID `id`,
     - Any fallback offline reference (`offline_invoice_ref`).
   - If a customer brings back a receipt, the cashier either types the invoice number or scans the barcode with their handheld scanner — finding the exact transaction in 1 second.

### 6.2 Accepted limitations in v1

| Limitation                                                             | Why accepted                                                                                                                    |
| ---------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------- |
| Offline sale whose product price changed during the outage is rejected | Fixing it means the server accepts a client money snapshot — a trust decision. §4.6                                             |
| Offline for >30 days cannot sync                                       | `REFRESH_TOKEN_TTL=720h`. The 365-day `offline_sync_credentials` exists but is only accepted on `/sync/*`, which does not exist |
| No self-registration                                                   | Seeded accounts. 1 endpoint to add                                                                                              |
| No category creation in the app                                        | Server mints id + slug, so offline ids would not survive                                                                        |
| No image upload                                                        | Scope                                                                                                                           |

### 6.3 Spec drift to file

| Drift                                                                    | Reality                                                                                  |
| ------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------- |
| `GET /settings` marked `x-implementation: phase-7`                       | Implemented, `router.go:242`                                                             |
| `PATCH /settings` spec body grouped `{"tax":{…}}` with `tax.enabled`     | Flat `taxRate`/`priceRounding`; `tax_enabled` deleted (deviation #20)                    |
| `/transactions/checkout` description rounds the total and re-derives tax | Tax is exact, rounding is a discount (deviation #19) — `openapi.yaml:1253-1262` is stale |
| §6.5 clamps business dates to 90 days                                    | 365 (deviation #5)                                                                       |

A client generated from the spec today computes the wrong total. **File these; do not code around
them.**

---

## 7. Phases

| #   | Scope                                                                                                                  | Exit criterion                                               |
| --- | ---------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------ |
| 1   | Shell, routing, Tailwind CSS v4, `api.ts`, `ApiError`, SQLite schema + migrations (desktop), money port + §3.3 vectors | Vectors pass; the money suite is identical to Go's           |
| 2   | `/login`, `GET /settings`, seeding, token store                                                                        | Login → seeded till against a real server                    |
| 3   | `/kasir` online-only: grid, cart, discount, cash + static QRIS, receipt, print                                         | A real sale end to end                                       |
| 4   | Outbox, `txn.checkout` replay, atomic write, drain loop, status strip                                                  | Kill the network mid-session; every sale survives and drains |
| 5   | `/products`, `/history`, void                                                                                          | Full v1 surface online                                       |
| 6   | Offline product create/update, staleness policy, `/sync` panel                                                         | Two devices offline, both drain                              |
| 7   | **§6.1** — Invoice block allocation (`POST /sync/invoice-blocks`)                                                      | Offline number matches server row; scannable receipt barcode |
| 8   | Web target: direct API client adapter, verifying web browser execution without local DB                                | Web build operates as online-only POS                        |

---

## 8. Definition of Done

1. `npm run build` and `npm run tauri build` both succeed from clean.
2. `npm test` green, including the §3.3 vectors.
3. No `any`. No `parseFloat` on money. No `Math.round` on money. No `v-html`.
4. Every POST/PATCH carries an `Idempotency-Key` equal to the op's stable id.
5. Every queued op is inspectable. Silent failure is a P0 bug.
6. Killing the network mid-sale loses nothing on desktop — demonstrated, not asserted.
7. Offline receipt ≡ server row: same id, subtotal, discount, tax, rounding, total. Official invoice_no reconciled upon sync.
8. The §3.2 identity is asserted after every calculation in a debug build.
9. Two windows, same origin, no duplicate invoice numbers.
10. Every `409` handled by `code`, never by status.
11. Touch targets ≥ 44 px; the till is fully keyboard-operable.

---

## 9. Decision log

| #   | Decision                                     | Alternative                           | Why                                                                                                            |
| --- | -------------------------------------------- | ------------------------------------- | -------------------------------------------------------------------------------------------------------------- |
| 1   | React 19 + TS + Vite, Tauri v2               | Vue 3 / Electron                      | Native support for official shadcn/ui and matches PRD-BACKEND.md                                               |
| 2   | Desktop: SQLite + outbox; Web: Direct API    | OPFS / WASM on web                    | Desktop has native SQLite; Web is always-online and does not need browser storage / OPFS complexity            |
| 3   | 13 of 59 endpoints                           | Use the whole API                     | 46 operations belong to features that are not in scope, and three of them carry unresolved id-mapping problems |
| 4   | Retire via `isActive: false`                 | `DELETE /products/:id`                | Keeps sales history, one endpoint fewer                                                                        |
| 5   | Print the receipt locally                    | `GET /transactions/:id/receipt`       | Offline receipts are the common case, not the exception                                                        |
| 6   | One request per outbox op                    | `POST /sync/push`                     | The endpoint does not exist; a stable client id makes per-op retry safe anyway                                 |
| 7   | Full catalogue snapshot on reconnect         | `server_seq` delta feed               | A single-writer till does not do two-way collaboration (`README.md:191`)                                       |
| 8   | Offline product edits in, category edits out | Both offline                          | Products already take a client id; categories do not, and that is a server fix, not a client one               |
| 9   | Tailwind CSS v4 + POS primitives             | Generic component library             | POS needs touch-first (min 44px) layout with high contrast and explicit keypads                                |
| 10  | Accept the stale-price replay limitation     | Server trusts a client money snapshot | A trust decision for the backend owner, not a frontend default (§6.2)                                          |
