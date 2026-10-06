# PRD — Backend API for POS System (Go + PostgreSQL)

**Status:** Draft v1 · **Author:** Backend PRD · **Date:** 2026-10-03
**Target consumer:** An AI coding agent (or engineer) implementing this from scratch.
**Frontend:** React 19 + TS + Vite SPA at repo root, deployed to GitLab Pages (`base: "./"`, HashRouter).

---

## 0. How to read this document

This PRD is written to be **unambiguously implementable**. Every section is either:

- **MUST** — required behaviour, verifiable by an acceptance test.
- **SHOULD** — strongly recommended; deviate only with a written reason.
- **MAY** — optional.

Anything not stated here is out of scope for v1. Do not invent extra endpoints, tables, or abstractions.

> **Critical instruction to the implementing agent:** Do **not** copy the frontend's business
> logic. Several frontend calculations are **incorrect** (see §12). This document is the
> single source of truth for money, stock, and profit math. Where frontend and PRD disagree,
> **the PRD wins** and the frontend must be fixed to match.

---

## 1. Product context

A Point-of-Sale system for small retail / F&B stores in Indonesia (currency **IDR**, locale
`id-ID`, timezone configurable per store, default `Asia/Jakarta`).

Current state of the repo: a fully-built **frontend-only SPA with 100% hardcoded mock data**.
Every list, chart, and report is a literal array inside a `.tsx` file. There is **no backend**,
no persistence, and auth is faked (`Session` writes a **plaintext password** into
`sessionStorage`). This PRD specifies the backend that replaces all of that.

### 1.1 Existing frontend feature inventory (source of truth for parity)

| Frontend route       | Component                                                     | Capability needed from backend                                                                                                         |
| -------------------- | ------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------- |
| `/login`             | `layout/Login.tsx`                                            | Real login, JWT session, logout                                                                                                        |
| `/forget-password`   | `layout/ForgotPassword.tsx`                                   | Password reset request + confirm                                                                                                       |
| `/` `/dashboard`     | `content/Dashboard.tsx`                                       | 4 summary cards + trend %, sales area chart (7/30/90d), revenue/profit/items-sold/expense summary, latest transactions, low-stock list |
| `/kasir`             | `content/Kasir.tsx` + `popup/PaymentModal.tsx`                | Product search/filter by category, cart, checkout with discount + PPN, cash & QRIS payment, change calculation, receipt print/PDF      |
| `/barang-stock`      | `content/BarangStock.tsx` + `popup/TambahBarang.tsx`          | Product CRUD, category & unit, low-stock alerts, Excel import + Excel export, image upload                                             |
| `/riwayat-transaksi` | `content/RiwayatTransaksi.tsx` + `popup/DetailTransaksi.tsx`  | Transaction list with date-range filter, search, status, pagination, detail with items, reprint receipt                                |
| `/laporan`           | `content/Laporan.tsx` + `template/LaporanDocument.tsx`        | Date-range filter, income/expense/profit summary, daily line/bar chart, payment-method pie, printable report                           |
| `/pengeluaran-toko`  | `content/PengeluaranToko.tsx` + `popup/TambahPengeluaran.tsx` | Expense CRUD, category, receipt image, Excel import, date filter, printable expense report                                             |
| `/pengaturan`        | `content/Pengaturan.tsx`                                      | Store profile, tax & discount config, rounding, invoice numbering, printer config, user management                                     |

### 1.2 Multi-store tenancy (decided)

The existing user mock data assigns a store per user (`namaToko: "Senja Store"`,
`"Baskara Store"`, and `-` for a global Administrator). Therefore the backend is
**multi-store**, with a `store_id` scope on all business data.

- A **user** is a global identity.
- A **user joins a store** via a membership row that carries the **role for that store**.
- One user MAY be a member of several stores with different roles in each.
- A user flagged `is_super_admin` has cross-store access and may create stores.

---

## 2. Goals & non-goals

### 2.1 Goals (v1)

1. Persist all POS data in PostgreSQL with correct money/stock integrity.
2. Server-authoritative checkout: the client sends a cart, the server computes all money.
3. Correct, server-side aggregation for dashboard and reports.
4. Secure auth (hashed passwords, short-lived JWT, refresh rotation, RBAC).
5. **Offline-first operation with reliable sync** (§7) — a POS must not stop selling when
   the internet drops. This is a hard requirement, not a stretch goal. Supported indefinitely;
   the only hard bound is invoice-number supply (§7.3, §7.12).
6. **Shift control / Z-report** (§6.7) — without it an owner cannot answer how much cash
   should be in the drawer at closing time, and the `variance` figure is the primary anti-theft
   control. Promoted into v1 for that reason.
7. OpenAPI 3.1 spec as the contract, with the frontend migrated onto it.
8. Dockerised, CI-buildable, migration-managed deployment.

### 2.2 Non-goals (v1)

- Online/e-commerce, marketplace, multi-branch stock transfer between stores.
- Loyalty points, gift cards, vouchers.
- Customer-facing kiosk or self-checkout.
- **Dynamic QRIS.** v1 records QRIS as a **static** QR (customer types the amount); QRIS MPM
  with a per-transaction encoded amount and webhook confirmation is deferred to v1.1 behind the
  `QRISProvider` interface (§7.11). What v1.1 will need is already recorded there.
- **Per-item or per-category discounts.** v1 supports an **order-level** discount only
  (`transactions.discount_type` / `discount_value`). Adding item-level discounts would require
  reworking the §6.1 formula, the receipt layout, and the `transaction_items.line_total`
  semantics, and would silently invalidate the rounding test vectors in §5.1.
- Loyalty points, gift cards, vouchers, shift-to-shift stock transfer, and returns-to-supplier.
  (Cash-session _control_ is in v1; these are not.)

---

## 3. Technology stack (mandatory)

| Concern             | Choice                                                                                                                          | Rationale                                                                                                        |
| ------------------- | ------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- |
| Language            | **Go 1.24+** (toolchain verified on 1.27)                                                                                       | —                                                                                                                |
| HTTP router         | **Gin** (`github.com/gin-gonic/gin`)                                                                                            | Team familiarity, `ShouldBindJSON` + validator tags, `Group()` for role-scoped routes. Context caveats in §4.1.1 |
| ORM / queries       | **sqlc only**                                                                                                                   | §3.1 — no ORM. Hand-written SQL is a requirement of §6.4/§9.10, not a preference                                 |
| DB driver           | **pgx v5** (`github.com/jackc/pgx/v5`, `pgxpool`)                                                                               | Native PG types, `LISTEN/NOTIFY`, `COPY` for Excel import                                                        |
| Query layer         | **sqlc** + hand-written SQL                                                                                                     | Type-safe generated code, no ORM, migrations & queries are reviewable                                            |
| Migrations          | **golang-migrate** (`github.com/golang-migrate/migrate/v4`) **or** `pressly/goose`. Pick one, not both.                         | Versioned, up/down                                                                                               |
| Migrations embedded | `embed.FS` so the binary migrates itself on boot                                                                                | Single-artifact deploy                                                                                           |
| Validation          | `github.com/go-playground/validator/v10`                                                                                        | Struct-tag validation on DTOs                                                                                    |
| Auth                | `github.com/golang-jwt/jwt/v5` + `golang.org/x/crypto/bcrypt`                                                                   | —                                                                                                                |
| Config              | `github.com/caarlos0/env/v11` or `github.com/kelseyhightower/envconfig`                                                         | 12-factor from env                                                                                               |
| Logging             | `log/slog` (stdlib)                                                                                                             | Structured JSON logs, no dep                                                                                     |
| Errors              | `github.com/pkg/errors` **or** stdlib `fmt.Errorf` + `%w`. **Do not use** a generic error framework.                            | —                                                                                                                |
| Excel               | `github.com/xuri/excelize/v2`                                                                                                   | Import + export server-side                                                                                      |
| File storage        | **No SDK.** Define an internal `Storage` interface; ship `LocalDisk` (default) + `S3`. Selected by `STORAGE_DRIVER`.            | Avoids making MinIO a hard dependency for ~300 product photos                                                    |
| PDF                 | **Deferred.** v1 returns receipt/report data as JSON + a print-optimised HTML view; the frontend keeps using html2canvas+jspdf. | Avoid Go PDF layout effort for v1                                                                                |
| API docs            | `oapi-codegen` + committed `api/openapi.yaml`                                                                                   | Generate server interfaces & client                                                                              |
| Testing             | `testify`, `testcontainers-go` for Postgres, `httptest`                                                                         | —                                                                                                                |

### 3.1 Explicit anti-requirements

- **NO ORM.** No GORM, Ent, or BeeORM. sqlc only.
- **NO** generic repository framework / dependency-injection container. Plain interfaces + structs.
- **NO** code generation beyond sqlc and oapi-codegen.
- Money is **never** `float64`. See §5.1.

---

## 4. Project layout

```
backend/
├── cmd/
│   └── api/main.go                  # wiring, graceful shutdown, embedded migrations
├── api/
│   └── openapi.yaml                 # THE contract (committed, hand-written)
├── db/
│   ├── migrations/                  # 0001_init.up.sql / .down.sql ...
│   └── queries/                     # sqlc .sql files, one per domain
├── internal/
│   ├── config/config.go             # env parsing, validation
│   ├── domain/                      # pure entities + domain errors. No imports of pgx/http.
│   │   ├── product.go  transaction.go  expense.go  user.go  setting.go  ...
│   │   └── errors.go
│   ├── usecase/                     # business logic; depends on domain + repo interfaces
│   │   ├── auth.go  checkout.go  product.go  report.go  expense.go  sync.go
│   ├── repository/                  # interfaces only (consumed by usecase)
│   ├── adapter/
│   │   ├── http/                    # Gin router, handlers, middleware, DTOs
│   │   │   ├── router.go middleware/ handler/ dto/ response/
│   │   └── postgres/                # sqlc-generated + hand-written impls
│   ├── platform/
│   │   ├── db/                      # pgxpool, tx helper, health
│   │   ├── logger/
│   │   ├── storage/                 # Storage interface + LocalDisk and S3 impls (§5.4)
│   ├── qris/                     # QRISProvider: StaticQRISProvider (v1) + acquirer (v1.1)
│   │   └── httpx/                   # idempotency, pagination, problem+json
│   └── pkg/
│       ├── money/                   # IDR integer helpers, rounding
│       ├── invoice/                 # invoice number formatting + block allocation
│       └── validation/
├── docs/
│   └── PRD-BACKEND.md               # this file
├── Dockerfile
├── docker-compose.yml               # postgres + minio + api
├── Makefile                         # generate, migrate, test, run, lint
└── .golangci.yml
```

### 4.1 Layering rules (MUST)

```
http handler → usecase → repository interface → postgres adapter (sqlc) → PostgreSQL
```

- Handlers **MUST NOT** touch sqlc/pgx. They decode DTOs, call one usecase method, encode a response.
- Usecases **MUST NOT** import `net/http`, `net/http/...`, gin, or pgx. They may import `domain`.
- Domain **MUST NOT** import anything outside stdlib.
- Repository implementations **MUST NOT** contain business rules beyond "reject on FK/integrity violation".
- All cross-package errors are `domain.Err*` sentinels; the http layer maps them to status codes (§8.6).

#### 4.1.1 Gin rules (MUST)

Gin is the only place in the codebase allowed to know about `*gin.Context`. Two rules close the
gaps that come with choosing it:

1. **Extract the stdlib context as the first statement and never pass `*gin.Context` down.**

   ```go
   func (h *ProductHandler) Create(c *gin.Context) {
       ctx := c.Request.Context() // <- the only context the usecase ever sees
       var in dto.CreateProductRequest
       if err := c.ShouldBindJSON(&in); err != nil { /* ... */ }
       out, err := h.uc.Create(ctx, h.actor(c), in)
       c.JSON(http.StatusCreated, out)
   }
   ```

   From line 2 onward the handler deals only with `ctx`. This is what keeps `pgx` and the
   `context.Context`-based interfaces in §4.1.2 working unchanged.

2. **Never retain `*gin.Context` beyond the handler's lifetime.**

   ⚠️ `gin.Context` is **pooled and reused across requests**. Storing it in a struct, passing
   it to a goroutine, or using it after the handler returns can read another request's data. This
   has no equivalent in `net/http`, which is the one genuine regression versus chi.

3. Request-scoped values (`Actor`, store id, device id) go through `c.Set`/`c.Get` **or** the
   stdlib context — pick one. Recommended: `c.Set` in middleware, then a single typed accessor
   `h.actor(c)` that converts to the `domain.Actor` value §4.1.2 expects.

Role-scoped routing uses groups, which is the one thing Gin does cleanly:

```go
admin := r.Group("/products", Authenticate(), RequireStore(), RequireRole("admin"))
admin.PATCH("/:id", h.Update)
admin.DELETE("/:id", h.Delete)
r.POST("/products", Authenticate(), RequireStore(), RequireRoleAny("owner", "admin", "kasir"), h.Create)
```

#### 4.1.2 Core interfaces (normative shape)

Providing these up front removes the bikeshedding that otherwise produces six incompatible
repository shapes in week two. Field and method names are normative; implementations are not.

```go
// internal/repository/repository.go
type Repository interface {
    Store    StoreRepo
    User     UserRepo
    Product  ProductRepo
    Category CategoryRepo     // categories and units
    Stock    StockRepo
    Txn      TxnRepo
    Expense  ExpenseRepo
    Setting  SettingRepo
    Cash     CashSessionRepo
    Sync     SyncRepo
}

// Every method takes store_id as an explicit parameter. There is deliberately
// NO FindByID(id) without it: that is the tenant-isolation boundary (section 11.2).
type ProductRepo interface {
    Create(ctx context.Context, storeID uuid.UUID, p domain.Product) error
    Get(ctx context.Context, storeID, id uuid.UUID) (*domain.Product, error)
    Update(ctx context.Context, storeID, id uuid.UUID, patch domain.ProductPatch) error
    SoftDelete(ctx context.Context, storeID, id uuid.UUID) error
    List(ctx context.Context, storeID uuid.UUID, f domain.ProductFilter) (domain.Page[domain.Product], error)
    LowStock(ctx context.Context, storeID uuid.UUID) ([]domain.Product, error)
    LockForUpdate(ctx context.Context, tx pgx.Tx, storeID uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]int, error)
}

// Checkout is ONE transactional method, not a sequence of repository calls.
// The usecase cannot be allowed to interleave anything between the money
// computation and the stock decrement.
type TxnRepo interface {
    Checkout(ctx context.Context, in domain.CheckoutInput) (*domain.Transaction, error)
    Get(ctx context.Context, storeID, id uuid.UUID) (*domain.Transaction, error)
    List(ctx context.Context, storeID uuid.UUID, f domain.TxnFilter) (domain.Page[domain.Transaction], error)
    Void(ctx context.Context, in domain.VoidInput) (*domain.Transaction, error)
    Refund(ctx context.Context, in domain.RefundInput) (*domain.Transaction, error)
    // Reports return domain aggregates. Aggregation happens in SQL, never in Go.
    Profit(ctx context.Context, storeID uuid.UUID, from, to time.Time) (domain.ProfitReport, error)
    SalesTrend(ctx context.Context, storeID uuid.UUID, days int) ([]domain.TrendPoint, error)
    Dashboard(ctx context.Context, storeID uuid.UUID, day time.Time) (domain.Dashboard, error)
}

type SyncRepo interface {
    Push(ctx context.Context, storeID, deviceID uuid.UUID, ops []domain.SyncOp) ([]domain.SyncResult, error)
    Changes(ctx context.Context, storeID uuid.UUID, since int64, limit int, full bool) (domain.ChangeSet, error)
    AllocateBlock(ctx context.Context, storeID, deviceID uuid.UUID, count int) (*domain.NumberBlock, error)
}

// internal/usecase/transaction.go -- domain errors only, no HTTP types
type CheckoutUsecase interface {
    Execute(ctx context.Context, actor Actor, in CheckoutInput) (*TransactionResult, error)
}
```

`domain.Page[T]` is generic so the keyset and offset strategies (§8.4) can both return it.
`Actor` carries `{ UserID, StoreID, Role, DeviceID }` resolved once by middleware.

**Idempotency and audit are usecase concerns, not repository ones.** The usecase owns the
`Idempotency-Key` check (§8.5.1) and writes `audit_logs`; the repository stays ignorant of both.

---

## 5. Database design

PostgreSQL 16+. All tables inherit common columns. Use `uuid` PKs generated with **UUIDv7**
(time-ordered, so index locality is good and offline clients can generate them safely — §7.2).

### 5.0 Common column conventions

| Convention            | Rule                                                                                                                                                                                             |
| --------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| PK                    | `id uuid PRIMARY KEY DEFAULT uuidv7()` — requires `pg_uuidv7` extension (or generate in Go with `github.com/google/uuid` v7; **prefer Go-side generation** so offline clients match the format). |
| Timestamps            | `timestamptz`. Columns: `created_at`, `updated_at` (both `NOT NULL DEFAULT now()`), `deleted_at timestamptz NULL` for soft delete.                                                               |
| Money                 | `bigint`, whole rupiah. Naming: `*_price`, `*_amount`, `*_total`. Never `numeric` for IDR, never float.                                                                                          |
| Quantity              | `integer`. MUST be `> 0` on line items; `products.stock` is integer (normal stock `>= 0`, signed/negative temporarily during offline oversell reconciliation — §7.7).                            |
| Soft delete           | `deleted_at`. **All** list queries MUST filter `deleted_at IS NULL`.                                                                                                                             |
| Row-level store scope | `store_id uuid NOT NULL REFERENCES stores(id)` on every business table.                                                                                                                          |
| Sync                  | Business tables that clients replicate carry `server_seq bigint NOT NULL` (see §7.4).                                                                                                            |
| Enum-ish strings      | `text` + `CHECK` constraint, **not** PG `ENUM` (adding enum values is a migration hazard).                                                                                                       |
| Names                 | `lower_snake_case`. JSON tags are `lowerCamelCase`.                                                                                                                                              |

### 5.1 Money rules (MUST)

- IDR has no subunit in practice. All money is `bigint` rupiah. `12000` = Rp 12.000.
- The API transports money as **JSON numbers of whole rupiah** (`12000`), matching the frontend,
  which already uses `number`. Add `|json:"amount"`.
- Never accept or emit formatted strings like `"Rp 12.000"` from the API. Formatting is a
  frontend concern (`FilterData.formatPrice`, `Intl.NumberFormat("id-ID")`).
- Rounding: **half-up** to whole rupiah. Implement once in `internal/pkg/money`; never inline.

**Integer math only — `float64` must never appear in a money path.** Go's `math.Round` rounds half
_away from zero_ (not half-up for negatives, though all amounts here are non-negative), and
`float64` cannot represent `0.145` exactly, so `0.145 * 100` is `14.499999999999998`. Use integer
division with an explicit remainder bump:

```go
// Percent returns round_half_up(amount * rate / 100) with no float involved.
func Percent(amount, rate int64) int64 {
    return (amount*rate + 50) / 100
}

// RoundTo rounds half-up to the nearest multiple of step (0 = no rounding).
func RoundTo(amount, step int64) int64 {
    if step <= 0 { return amount }
    return ((amount + step/2) / step) * step
}
```

`amount*rate` cannot overflow: money tops out around 9×10¹² rupiah for any real store, so the
product stays far inside `int64`. Add a guard anyway if the API ever accepts untrusted magnitudes.

**Normative test vectors** — table-driven, and they distinguish half-up from half-even:

| #   | amount | rate | expected | note                                   |
| --- | ------ | ---- | -------- | -------------------------------------- |
| 1   | 26000  | 11   | 2860     | exact                                  |
| 2   | 26000  | 10   | 2600     | exact, the §9.7 worked example         |
| 3   | 100    | 50   | 50       | exact half                             |
| 4   | 101    | 50   | 51       | ← **half-up**, half-even would give 50 |
| 5   | 1      | 50   | 1        | ← **half-up**, half-even would give 0  |
| 6   | 250    | 1    | 3        | 2.5 → 3, half-up not truncation        |
| 7   | 249    | 1    | 2        | 2.49 → 2                               |

Rounding vectors for `RoundTo` with `step=100`: `1249→1000`, `1250→1300`, `1249→1200` for `step=10`,
`49999→50000`, `50000→50000`. Rows 4 and 5 are the ones that fail under `math.Round` semantics
or a banker's-rounding helper, so they must be present in `internal/pkg/money/money_test.go`.

- **v1 is IDR-only (decided).** `stores.currency` is retained but no FX rate is stored, no
  conversion is performed anywhere, and foreign amounts MUST NOT be recorded. A foreign sale is
  converted by the cashier at a manual rate and the rate noted in `transactions.note`.
- This is a hard constraint, not a default. If a second currency is ever needed it MUST be
  **additive** — never reinterpret the `bigint` columns, or historical amounts become ambiguous
  (is `15000` fifteen thousand rupiah or one USD?):

  ```sql
  -- v1.1+ only, if ever required
  ALTER TABLE transactions ADD COLUMN amount_original  bigint;
  ALTER TABLE transactions ADD COLUMN currency_original char(3);
  ```

  PPN is also tied to Indonesian tax rules, so per-currency tax modelling is a compliance
  problem rather than an engineering one.

### 5.2 Reference / extension setup

```sql
CREATE EXTENSION IF NOT EXISTS "pgcrypto";     -- gen_random_uuid (fallback)
CREATE EXTENSION IF NOT EXISTS "pg_trgm";      -- trigram search on product names
```

### 5.3 Entity-relationship diagrams (visual overview)

Read this before §5.4. Twenty-two tables, grouped into seven concerns. The diagrams below are the
mental model; §5.4 remains the normative column-level definition.

#### 5.3.1 Cluster overview — how the 22 tables group

```mermaid
flowchart TB
  subgraph T1["1 - Tenancy and Identity"]
    direction LR
    stores["stores"]
    users["users"]
    store_members["store_members"]
    role_note["role lives on the join"]
  end

  subgraph T2["2 - Devices and tokens"]
    direction LR
    devices["devices"]
    refresh_tokens["refresh_tokens"]
  end

  subgraph T3["3 - Catalogue"]
    direction LR
    categories["categories"]
    units["units"]
    products["products"]
  end

  subgraph T4["4 - Inventory ledger"]
    direction LR
    stock_movements["stock_movements"]
  end

  subgraph T5["5 - Sales"]
    direction LR
    customers["customers"]
    transactions["transactions"]
    transaction_items["transaction_items"]
  end

  subgraph T6["6 - Expenses"]
    direction LR
    expense_categories["expense_categories"]
    expenses["expenses"]
  end

  subgraph T8["8 - Shift control"]
    direction LR
    cash_sessions["cash_sessions"]
    offline_creds["offline_sync_credentials"]
  end

  subgraph T7["7 - Platform"]
    direction LR
    settings["settings"]
    invoice_counters["invoice_counters"]
    number_blocks["number_blocks"]
    idempotency_keys["idempotency_keys"]
    sync_conflicts["sync_conflicts"]
    audit_logs["audit_logs"]
  end

  stores --> devices
  users --> refresh_tokens
  devices --> refresh_tokens

  stores --> categories
  stores --> units
  categories --> products
  units --> products

  products --> stock_movements

  stores --> customers
  customers --> transactions
  transactions --> transaction_items
  products --> transaction_items

  stores --> expense_categories
  expense_categories --> expenses

  stores --> settings
  stores --> invoice_counters
  invoice_counters --> number_blocks
  devices --> number_blocks
  stores --> idempotency_keys
  stores --> sync_conflicts
  stores --> audit_logs

  users --> cash_sessions
  stores --> cash_sessions
  devices --> cash_sessions
  stores --> offline_creds
  devices --> offline_creds
```

`store_id` appears on every box in groups 2-7 and is **omitted** from `users` and
`store_members` - that is the tenant-isolation boundary described in §11.2.
`stock_movements` is deliberately a dead-end leaf: it is written on every stock change and read
for history, but nothing in the catalogue points back at it.

#### 5.3.2 Full relationship map

Solid lines are real foreign keys. Cardinality uses `||` = exactly one,
`o|` = zero or one, `o{` = zero or more.

```mermaid
erDiagram
    STORES           ||--o{ STORE_MEMBERS      : "has membership"
    STORES           ||--o{ DEVICES            : "registers terminal"
    STORES           ||--o{ CATEGORIES         : "owns"
    STORES           ||--o{ UNITS              : "owns"
    STORES           ||--o{ PRODUCTS           : "owns"
    STORES           ||--o{ CUSTOMERS          : "owns"
    STORES           ||--o{ TRANSACTIONS       : "records"
    STORES           ||--o{ EXPENSES           : "records"
    STORES           ||--o{ EXPENSE_CATEGORIES : "owns"
    STORES           ||--o{ SETTINGS           : "configures"
    STORES           ||--o{ INVOICE_COUNTERS   : "numbers invoices"
    STORES           ||--o{ NUMBER_BLOCKS      : "allocates blocks"
    STORES           ||--o{ IDEMPOTENCY_KEYS   : "scopes"
    STORES           ||--o{ SYNC_CONFLICTS     : "records"
    STORES           ||--o{ AUDIT_LOGS         : "records"
    STORES           ||--o{ CASH_SESSIONS       : "runs shift"
    STORES           ||--o{ OFFLINE_SYNC_CREDENTIALS : "authorises device"

    USERS            ||--o{ CASH_SESSIONS       : "opens and closes"
    DEVICES          ||--o{ CASH_SESSIONS       : "holds drawer"
    DEVICES          ||--o{ OFFLINE_SYNC_CREDENTIALS : "holds"

    USERS            ||--o{ STORE_MEMBERS      : "joins store"
    USERS            ||--o{ REFRESH_TOKENS     : "authenticates"
    USERS            ||--o{ AUDIT_LOGS         : "acts"

    DEVICES          ||--o{ NUMBER_BLOCKS      : "consumes block"
    DEVICES          ||--o{ REFRESH_TOKENS     : "was issued to"

    CATEGORIES       ||--o{ PRODUCTS           : "classifies"
    UNITS            ||--o{ PRODUCTS           : "measures"

    PRODUCTS         ||--o{ STOCK_MOVEMENTS    : "movement ledger"
    PRODUCTS         ||--o{ TRANSACTION_ITEMS  : "sold as line item"

    CUSTOMERS        ||--o{ TRANSACTIONS       : "places"

    TRANSACTIONS     ||--|{ TRANSACTION_ITEMS  : "contains 1..N"
    TRANSACTIONS     ||--o{ STOCK_MOVEMENTS    : "ref_id soft-ref"
    TRANSACTIONS     ||--o{ USERS              : "cashier_id"
    TRANSACTIONS     ||--o{ CUSTOMERS          : "customer_id nullable"

    EXPENSE_CATEGORIES ||--o{ EXPENSES         : "categorises"

    DEVICES          ||--o{ AUDIT_LOGS         : "synced by"
```

#### 5.3.3 Tenancy, identity & devices

```mermaid
erDiagram
    STORES {
        uuid        id PK
        text        name
        text        address
        text        phone
        text        whatsapp
        text        npwp
        text        logo_url
        text        timezone
        char        currency
        bool        tax_enabled
        numeric     tax_rate
        int         price_rounding
        text        invoice_prefix
        text        invoice_reset
        bool        is_active
        ts          created_at
        ts          updated_at
        ts          deleted_at
    }

    USERS {
        uuid    id PK
        text    username UK "unique, lower-cased"
        text    email UK "unique, lower-cased"
        text    full_name
        text    password_hash "bcrypt cost 12"
        text    phone
        bool    is_super_admin
        text    status "active|inactive"
        ts      last_login_at
        ts      created_at
        ts      deleted_at
    }

    STORE_MEMBERS {
        uuid    id PK
        uuid    store_id FK
        uuid    user_id FK
        text    role "owner|admin|kasir"
        text    status
        ts      created_at
        ts      deleted_at
    }

    DEVICES {
        uuid    id PK
        uuid    store_id FK
        text    name "unique per store"
        text    platform "web|android|ios|desktop"
        text    app_version
        ts      last_sync_at
        bool    sync_blocked "owner kill switch"
        ts      created_at
        ts      deleted_at
    }

    REFRESH_TOKENS {
        uuid    id PK
        uuid    user_id FK
        uuid    store_id FK "nullable"
        uuid    device_id FK "nullable"
        text    token_hash "sha256, never the token"
        ts      expires_at
        ts      revoked_at
        ts      created_at
    }
```

Key point: a **user is global**, a **role is per store**. `users` has no `store_id`; the
`store_members` join carries both `store_id` and `role`. One owner can therefore run three
stores with a different role in each, which is exactly what the frontend's per-user `namaToko`
implies.

#### 5.3.4 Catalogue & inventory

```mermaid
erDiagram
    CATEGORIES {
        uuid    id PK
        uuid    store_id FK
        text    name
        text    slug UK "unique per store"
        bool    is_active
        bigint  server_seq "sync feed"
        ts      created_at
        ts      deleted_at
    }

    UNITS {
        uuid    id PK
        uuid    store_id FK
        text    name "unique per store"
        bigint  server_seq
        ts      created_at
        ts      deleted_at
    }

    PRODUCTS {
        uuid    id PK
        uuid    store_id FK
        uuid    category_id FK "nullable"
        uuid    unit_id FK "nullable"
        text    code UK "unique per store"
        text    barcode
        text    name
        bigint  buy_price "for COGS"
        bigint  sell_price
        int     stock "CHECK stock >= 0, cached"
        int     min_stock
        bool    is_active
        text    image_url
        text    description
        bigint  server_seq
        ts      created_at
        ts      deleted_at
    }

    STOCK_MOVEMENTS {
        uuid    id PK
        uuid    store_id FK
        uuid    product_id FK
        text    type "sale|sale_return|purchase|adjustment|opname|initial|void_restore"
        int     qty_delta "signed: negative = out"
        int     stock_after "projection after this move"
        text    ref_type "transaction|manual"
        uuid    ref_id "SOFT ref, no FK"
        text    note
        uuid    created_by FK
        uuid    device_id FK
        ts      client_created_at "untrusted device clock"
        ts      created_at "authoritative server stamp"
        bigint  server_seq
    }
```

**The most important relationship in this diagram** is `products.stock` ↔
`stock_movements.qty_delta`. There is no FK and no trigger enforcing it — it is a _procedural_
invariant maintained by one helper function (§5.5). A signed-delta ledger is commutative, which
is precisely what makes out-of-order offline sync safe (§7.7).

#### 5.3.5 Sales

```mermaid
erDiagram
    CUSTOMERS {
        uuid    id PK
        uuid    store_id FK
        text    name "default Pelanggan Umum"
        text    phone
        text    email
        text    address
        text    note
        bigint  server_seq
        ts      created_at
        ts      deleted_at
    }

    TRANSACTIONS {
        uuid    id PK
        uuid    store_id FK
        text    invoice_no UK "unique per store"
        uuid    customer_id FK "nullable"
        text    customer_name "SNAPSHOT"
        uuid    cashier_id FK
        text    cashier_name "SNAPSHOT"
        bigint  subtotal
        text    discount_type "percent|fixed"
        bigint  discount_value "10 for percent, 10000 for fixed"
        bigint  discount_amount
        bool    tax_enabled
        numeric tax_rate
        bigint  tax_amount
        bigint  total
        bigint  paid_amount
        bigint  change_amount
        text    payment_method "cash|qris"
        text    status "paid|voided|refunded|partial_refund"
        text    note
        bool    is_synced_offline
        text    sync_warning "oversell|qris_offline_unverified|..."
        date    business_date "WHEN THE SALE HAPPENED"
        ts      client_created_at "device clock, untrusted"
        ts      created_at "WHEN SERVER RECEIVED IT"
        bigint  server_seq
    }

    TRANSACTION_ITEMS {
        uuid    id PK
        uuid    store_id FK
        uuid    transaction_id FK "ON DELETE CASCADE"
        uuid    product_id FK "nullable, may be hard-deleted"
        text    product_code "SNAPSHOT"
        text    product_name "SNAPSHOT"
        bigint  price "SNAPSHOT of sell_price"
        bigint  buy_price "SNAPSHOT, makes COGS computable"
        int     qty "CHECK qty > 0"
        bigint  line_total "price x qty, pre-discount"
        int     refunded_qty
        ts      created_at
    }
```

Four snapshot columns (`customer_name`, `cashier_name`, `product_name`, `price` + `buy_price`)
exist so that editing or deleting a product tomorrow cannot corrupt a receipt printed today, or
last month's profit. See §12.3.

#### 5.3.6 Expenses

```mermaid
erDiagram
    EXPENSE_CATEGORIES {
        uuid    id PK
        uuid    store_id FK
        text    name
        text    slug UK "unique per store"
        bool    is_active
        bigint  server_seq
        ts      created_at
        ts      deleted_at
    }

    EXPENSES {
        uuid    id PK
        uuid    store_id FK
        uuid    category_id FK "nullable"
        text    category_name "SNAPSHOT"
        text    description
        bigint  amount "CHECK amount > 0"
        date    spent_on "business date, store TZ"
        text    paid_from "cash|qris|transfer|external"
        text    receipt_image_url
        uuid    created_by FK
        text    created_by_name "SNAPSHOT"
        ts      client_created_at
        ts      created_at
        bigint  server_seq
    }
```

#### 5.3.7 Platform: config, sync, idempotency, audit

```mermaid
erDiagram
    CASH_SESSIONS {
        uuid    id PK
        uuid    store_id FK
        uuid    device_id FK "terminal drawer"
        uuid    opened_by FK
        ts      opened_at
        bigint  opening_float
        uuid    closed_by FK "nullable"
        ts      closed_at "nullable"
        bigint  counted_cash "nullable"
        bigint  counted_qris "nullable"
        bigint  expected_cash "from server_seq bracket"
        bigint  variance "counted - expected"
        text    status "open|closed"
        bigint  open_seq
        bigint  close_seq "nullable"
    }

    OFFLINE_SYNC_CREDENTIALS {
        uuid    id PK
        uuid    store_id FK
        uuid    device_id FK
        text    token_hash "sha256, never the token"
        ts      expires_at "365d, not 30d"
        ts      revoked_at "nullable"
        ts      last_used_at
    }

    SETTINGS {
        uuid    id PK
        uuid    store_id FK
        text    group_name "store|tax|receipt|printer"
        text    key
        jsonb   value
        ts      created_at
        ts      updated_at
    }

    INVOICE_COUNTERS {
        uuid    store_id PK,FK
        text    period_key PK "'2026-10-03'|'2026-10'|'all'"
        text    prefix PK
        bigint  last_number
        ts      updated_at
    }

    NUMBER_BLOCKS {
        uuid    id PK
        uuid    store_id FK
        uuid    device_id FK
        text    period_key
        text    prefix
        bigint  start_no
        bigint  end_no
        bigint  used_count
        ts      created_at
        ts      committed_at "nullable"
    }

    IDEMPOTENCY_KEYS {
        text    key PK
        uuid    store_id FK
        text    endpoint PK
        text    request_hash "mismatch => 409"
        int     status_code
        jsonb   response_body
        ts      created_at
    }

    SYNC_CONFLICTS {
        uuid    id PK
        uuid    store_id FK
        text    entity_type
        uuid    entity_id
        text    reason "stale_update|deleted_remotely|oversell|validation"
        jsonb   local_payload
        jsonb   remote_payload
        ts      resolved_at "nullable"
        uuid    resolved_by FK
        ts      created_at
    }

    AUDIT_LOGS {
        uuid    id PK
        uuid    store_id FK "nullable"
        uuid    actor_id FK "nullable"
        text    action "transaction.void, product.update"
        text    entity_type
        uuid    entity_id
        jsonb   before_data "DIFF not snapshot"
        jsonb   after_data
        inet    ip_address
        text    user_agent
        ts      created_at
    }
```

#### 5.3.8 Plain-text view (for renderers without Mermaid)

```
stores ──┬── store_members ──── users ──┬── refresh_tokens ──── devices
         │                                  ├── transactions (cashier_id)
         │                                  ├── expenses (created_by)
         │                                  └── audit_logs (actor_id)
         ├── devices ──┬── number_blocks
         │             └── refresh_tokens
         ├── categories ──────────┐
         ├── units ───────────────┤
         │                       ▼
         │                   products ──┬── stock_movements   (append-only ledger)
         │                              └── transaction_items (snapshots)
         ├── customers ─────────────────────┐
         │                                  ▼
         ├── transactions ──────────────────┴── transaction_items  (1..N)
         ├── cash_sessions        (one open per store)
         ├── offline_sync_credentials
         ├── expense_categories ── expenses
         ├── settings
         ├── invoice_counters
         ├── idempotency_keys
         ├── sync_conflicts
         └── audit_logs
```

#### 5.3.9 Reading order for implementation

1. `stores` → `users` → `store_members` — nothing else can be scoped without these.
2. `devices` — needed before sync, needed for audit attribution.
3. `categories`, `units` → `products` → `stock_movements` — the inventory core.
4. `customers` → `transactions` → `transaction_items` — the checkout path.
5. `expense_categories` → `expenses`.
6. `cash_sessions` — after `transactions` exists, since `expected_cash` is derived from it.
7. `settings`, `invoice_counters`, `number_blocks`, `offline_sync_credentials`,
   `idempotency_keys`, `sync_conflicts`, `audit_logs` — cross-cutting, added alongside
   their first consumer.

**Every table carries `store_id` except `users` and `store_members`** (the latter keys on both).
This is the tenant-isolation boundary enforced by §11.2.

### 5.4 Schema

#### stores

```sql
CREATE TABLE stores (
  id            uuid PRIMARY KEY,
  name          text NOT NULL,
  address       text NOT NULL DEFAULT '',
  phone         text NOT NULL DEFAULT '',
  whatsapp      text NOT NULL DEFAULT '',
  npwp          text NOT NULL DEFAULT '',
  logo_url      text NOT NULL DEFAULT '',
  timezone      text NOT NULL DEFAULT 'Asia/Jakarta',
  currency      char(3) NOT NULL DEFAULT 'IDR',
  -- tax & rounding config (mirrored from settings for read-hot paths)
  tax_enabled   boolean NOT NULL DEFAULT true,
  tax_rate      numeric(5,4) NOT NULL DEFAULT 0.1100 CHECK (tax_rate >= 0 AND tax_rate <= 1),
  price_rounding integer NOT NULL DEFAULT 0 CHECK (price_rounding IN (0,10,50,100,1000)),
  -- invoice template (§6.6). {prefix} {YYYY} {YY} {MM} {DD} {YYYYMM} {YYYYMMDD} {seq[:width]}
  invoice_format   text NOT NULL DEFAULT 'INV-{YYYYMMDD}-{seq:4}',
  invoice_seq_width int  NOT NULL DEFAULT 4 CHECK (invoice_seq_width BETWEEN 1 AND 10),
  is_active    boolean NOT NULL DEFAULT true,
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now(),
  deleted_at    timestamptz
);
```

> `price_rounding` values come from `pembulatanOptions` (`none|10|50|100|1000`, stored as 0 for `none`).
>
> **Invoice numbering is a template, not a fixed prefix** (§6.6), because `Pengaturan.tsx` already
> exposes a free-text `DokumenData.formatNomor` field. Placeholders: `{prefix}`, `{YYYY}`, `{YY}`,
> `{MM}`, `{DD}`, `{YYYYMM}`, `{YYYYMMDD}`, `{seq}`, and `{seq:N}` for zero-padded width.
> Examples: `INV-{YYYYMMDD}-{seq:4}` → `INV-20261003-0042`; `INV/{YYYY}/{MM}/{seq:4}` →
> `INV/2026/10/0042`; `TRX-{YY}{MM}-{seq:3}` → `TRX-2610-042`.
>
> `invoice_prefix` is **not** stored. The reset period is **derived from the template** (§6.6) —
> storing it separately is the mechanism by which duplicate invoice numbers get created.

#### users (global identity)

```sql
CREATE TABLE users (
  id            uuid PRIMARY KEY,
  username      text NOT NULL,
  email         text NOT NULL,
  full_name     text NOT NULL,
  password_hash text NOT NULL,                 -- bcrypt cost 12. NEVER returned by any endpoint.
  phone         text NOT NULL DEFAULT '',
  avatar_url    text NOT NULL DEFAULT '',
  is_super_admin boolean NOT NULL DEFAULT false,
  status        text NOT NULL DEFAULT 'active' CHECK (status IN ('active','inactive')),
  last_login_at timestamptz,
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now(),
  deleted_at    timestamptz
);
CREATE UNIQUE INDEX users_username_key ON users (lower(username)) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX users_email_key    ON users (lower(email))    WHERE deleted_at IS NULL;
```

> **Username uniqueness & login:** `users.username` is globally unique for direct username login. To prevent tenant collisions on generic handles (e.g. `kasir`, `admin`), store user provisioning should either use unique emails as primary credentials or prefix usernames with a store identifier (e.g. `kasir@senja`). The login endpoint accepts either `username` or `email`.

#### store_members (role per store)

```sql
CREATE TABLE store_members (
  id         uuid PRIMARY KEY,
  store_id   uuid NOT NULL REFERENCES stores(id),
  user_id    uuid NOT NULL REFERENCES users(id),
  role       text NOT NULL CHECK (role IN ('owner','admin','kasir')),
  status     text NOT NULL DEFAULT 'active' CHECK (status IN ('active','inactive')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz,
  UNIQUE (store_id, user_id)
);
```

#### refresh_tokens

```sql
CREATE TABLE refresh_tokens (
  id          uuid PRIMARY KEY,
  user_id     uuid NOT NULL REFERENCES users(id),
  store_id    uuid REFERENCES stores(id),      -- NULL = account-wide token
  device_id   uuid REFERENCES devices(id),
  token_hash  text NOT NULL,                    -- sha256 of the opaque token, never the token
  expires_at  timestamptz NOT NULL,
  revoked_at  timestamptz,
  created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX refresh_tokens_user_idx ON refresh_tokens (user_id) WHERE revoked_at IS NULL;
```

#### devices (one row per POS terminal)

```sql
CREATE TABLE devices (
  id            uuid PRIMARY KEY,
  store_id      uuid NOT NULL REFERENCES stores(id),
  name          text NOT NULL,                  -- "Kasir Utama"
  platform      text NOT NULL DEFAULT 'web' CHECK (platform IN ('web','android','ios','desktop')),
  app_version   text NOT NULL DEFAULT '',
  last_sync_at  timestamptz,
  -- owner kill switch: when true this terminal is forced online-only and may not
  -- open new sales until it reconnects (§7.12). Use after a very long outage.
  sync_blocked  boolean NOT NULL DEFAULT false,
  blocked_reason text NOT NULL DEFAULT '',
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now(),
  deleted_at    timestamptz
);
CREATE UNIQUE INDEX devices_store_name_key ON devices (store_id, lower(name)) WHERE deleted_at IS NULL;
```

#### categories

```sql
CREATE TABLE categories (
  id         uuid PRIMARY KEY,
  store_id   uuid NOT NULL REFERENCES stores(id),
  name       text NOT NULL,
  slug       text NOT NULL,
  is_active  boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz,
  server_seq bigint NOT NULL DEFAULT nextval('global_seq')
);
CREATE UNIQUE INDEX categories_store_slug_key ON categories (store_id, slug) WHERE deleted_at IS NULL;
CREATE INDEX categories_store_seq_idx ON categories (store_id, server_seq);
```

#### units

```sql
CREATE TABLE units (
  id         uuid PRIMARY KEY,
  store_id   uuid NOT NULL REFERENCES stores(id),
  name       text NOT NULL,                     -- Botol, Cup, Pcs, Bungkus
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz,
  server_seq bigint NOT NULL DEFAULT nextval('global_seq')
);
CREATE UNIQUE INDEX units_store_name_key ON units (store_id, lower(name)) WHERE deleted_at IS NULL;
CREATE INDEX units_store_seq_idx ON units (store_id, server_seq);
```

#### products

```sql
CREATE TABLE products (
  id          uuid PRIMARY KEY,
  store_id    uuid NOT NULL REFERENCES stores(id),
  code        text NOT NULL,                    -- "BRG-001"
  barcode     text NOT NULL DEFAULT '',
  name        text NOT NULL,
  category_id uuid REFERENCES categories(id),
  unit_id     uuid REFERENCES units(id),
  buy_price   bigint NOT NULL DEFAULT 0 CHECK (buy_price >= 0),
  sell_price  bigint NOT NULL DEFAULT 0 CHECK (sell_price >= 0),
  stock       integer NOT NULL DEFAULT 0,
  min_stock   integer NOT NULL DEFAULT 0 CHECK (min_stock >= 0),
  is_active   boolean NOT NULL DEFAULT true,    -- UI: Aktif / Nonaktif
  image_url   text NOT NULL DEFAULT '',
  description text NOT NULL DEFAULT '',
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now(),
  deleted_at  timestamptz,
  server_seq  bigint NOT NULL DEFAULT nextval('global_seq')
);
CREATE UNIQUE INDEX products_store_code_key ON products (store_id, lower(code)) WHERE deleted_at IS NULL;
CREATE INDEX products_store_name_trgm ON products USING gin (name gin_trgm_ops);
CREATE INDEX products_store_seq_idx    ON products (store_id, server_seq);
CREATE INDEX products_low_stock_idx    ON products (store_id) WHERE deleted_at IS NULL AND is_active;
```

> `products.stock` is a **cached projection** of the `stock_movements` ledger (§5.4). It is
> maintained inside the same transaction as every movement. Online sales enforce `stock >= qty`
> (preventing overselling); offline sync oversells (§7.7) allow stock to temporarily become negative
> to maintain exact mathematical equality with `stock_movements` until restock/adjustment is applied.
>
> Seed categories on store creation: `Makanan`, `Minuman`, `Cemilan`, `Sembako`, `Lainnya`
> (from `Kasir.tsx` `categoryProducts` + the `"Lainnya"` / `"Sembako"` values seen in mocks).
> Seed units: `Pcs`, `Botol`, `Cup`, `Bungkus`, `Box`.

#### stock_movements (append-only ledger)

```sql
CREATE TABLE stock_movements (
  id          uuid PRIMARY KEY,
  store_id    uuid NOT NULL REFERENCES stores(id),
  product_id  uuid NOT NULL REFERENCES products(id),
  type        text NOT NULL CHECK (type IN
                ('sale','sale_return','purchase','adjustment','opname','initial','void_restore')),
  qty_delta   integer NOT NULL,                 -- signed: negative = stock out
  stock_after integer NOT NULL,                 -- projected stock AFTER this movement
  ref_type    text NOT NULL DEFAULT '',         -- 'transaction' | 'purchase_order' | 'manual'
  ref_id      uuid,
  note        text NOT NULL DEFAULT '',
  created_by  uuid REFERENCES users(id),
  client_created_at timestamptz,                -- device's untrusted clock
  created_at  timestamptz NOT NULL DEFAULT now(),  -- server's authoritative stamp
  device_id   uuid REFERENCES devices(id),
  server_seq  bigint NOT NULL DEFAULT nextval('global_seq')
);
CREATE INDEX stock_movements_product_idx ON stock_movements (product_id, created_at DESC);
CREATE INDEX stock_movements_seq_idx      ON stock_movements (store_id, server_seq);
```

> The ledger is **commutative** (a sequence of signed additions), which is precisely why it makes
> offline sync safe: movements can arrive out of order or late and the total is still correct.

#### customers

```sql
CREATE TABLE customers (
  id         uuid PRIMARY KEY,
  store_id   uuid NOT NULL REFERENCES stores(id),
  name       text NOT NULL DEFAULT 'Pelanggan Umum',
  phone      text NOT NULL DEFAULT '',
  email      text NOT NULL DEFAULT '',
  address    text NOT NULL DEFAULT '',
  note       text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz,
  server_seq bigint NOT NULL DEFAULT nextval('global_seq')
);
CREATE INDEX customers_store_idx ON customers (store_id, name);
CREATE INDEX customers_store_seq_idx ON customers (store_id, server_seq);
```

#### transactions

```sql
CREATE TABLE transactions (
  id            uuid PRIMARY KEY,
  store_id      uuid NOT NULL REFERENCES stores(id),
  invoice_no    text NOT NULL,                  -- "INV-20251115-0042"
  customer_id   uuid REFERENCES customers(id),
  customer_name text NOT NULL DEFAULT 'Pelanggan Umum',  -- snapshot
  cashier_id    uuid NOT NULL REFERENCES users(id),
  cashier_name  text NOT NULL,                  -- snapshot

  subtotal         bigint NOT NULL CHECK (subtotal      >= 0),
  discount_type    text   NOT NULL DEFAULT 'percent' CHECK (discount_type IN ('percent','fixed')),
  discount_value   bigint NOT NULL DEFAULT 0 CHECK (discount_value >= 0),  -- 10 (%) or 10000 (Rp)
  discount_amount  bigint NOT NULL DEFAULT 0 CHECK (discount_amount >= 0),

  tax_enabled  boolean NOT NULL,
  tax_rate     numeric(5,4) NOT NULL,
  tax_amount   bigint NOT NULL DEFAULT 0 CHECK (tax_amount >= 0),

  total         bigint NOT NULL CHECK (total >= 0),
  paid_amount   bigint NOT NULL CHECK (paid_amount >= 0),
  change_amount bigint NOT NULL DEFAULT 0 CHECK (change_amount >= 0),

  payment_method text NOT NULL CHECK (payment_method IN ('cash','qris')),
  status         text NOT NULL DEFAULT 'paid'
                 CHECK (status IN ('paid','voided','refunded','partial_refund')),
  note         text NOT NULL DEFAULT '',

  -- business_date is WHEN THE SALE HAPPENED, derived from client_created_at in the
  -- store timezone and clamped to [today-90d, today]. Every report buckets on this
  -- (§6.4). created_at is WHEN THE SERVER RECEIVED IT - used only for sync
  -- ordering, audit and latency metrics. Conflating them silently mis-dates every
  -- sale made during a multi-day outage.
  business_date     date NOT NULL,
  client_created_at timestamptz,
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now(),
  deleted_at    timestamptz,
  server_seq    bigint NOT NULL DEFAULT nextval('global_seq'),

  -- offline reconciliation (§7.6)
  is_synced_offline boolean NOT NULL DEFAULT false,
  sync_warning      text NOT NULL DEFAULT ''
);
CREATE UNIQUE INDEX transactions_store_invoice_key ON transactions (store_id, invoice_no);
CREATE INDEX transactions_store_created_idx ON transactions (store_id, created_at DESC);
CREATE INDEX transactions_business_date_idx    ON transactions (store_id, business_date DESC);
CREATE INDEX transactions_store_seq_idx    ON transactions (store_id, server_seq);
CREATE INDEX transactions_cashier_idx      ON transactions (store_id, cashier_id, business_date DESC);
```

> `invoice_no` uniqueness is per-store, and invoice numbers are allocated by the **server**
> (§7.3) so this unique index is enforceable even with offline devices.

#### transaction_items (with snapshots)

```sql
CREATE TABLE transaction_items (
  id             uuid PRIMARY KEY,
  store_id       uuid NOT NULL REFERENCES stores(id),
  transaction_id uuid NOT NULL REFERENCES transactions(id) ON DELETE CASCADE,
  product_id     uuid REFERENCES products(id) ON DELETE SET NULL, -- nullable: product may be hard-deleted later
  product_code   text NOT NULL,                     -- snapshot
  product_name   text NOT NULL,                     -- snapshot
  price          bigint NOT NULL CHECK (price >= 0),   -- snapshot of sell_price
  buy_price      bigint NOT NULL DEFAULT 0,            -- snapshot, for COGS/profit
  qty            integer NOT NULL CHECK (qty > 0),
  line_total     bigint NOT NULL CHECK (line_total >= 0),  -- price * qty, pre-discount
  created_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX transaction_items_tx_idx      ON transaction_items (transaction_id);
CREATE INDEX transaction_items_product_idx ON transaction_items (product_id);
```

> **Why snapshots:** `BarangStock.tsx` lets a user edit a product's price/name/code at any time.
> Without snapshots, reprinting a 6-month-old receipt and computing last month's profit would show
> today's values. `buy_price` snapshot is what makes true profit (§12.3) computable.
> `line_total` is **pre**-discount and **pre**-tax, matching the frontend's `price * qty`.

#### expenses

```sql
CREATE TABLE expenses (
  id          uuid PRIMARY KEY,
  store_id    uuid NOT NULL REFERENCES stores(id),
  category_id uuid REFERENCES expense_categories(id),
  category_name text NOT NULL,                   -- snapshot
  description text NOT NULL,
  amount      bigint NOT NULL CHECK (amount > 0),
  spent_on    date NOT NULL,                     -- business date (local to store timezone)
  -- Does this expense come out of the physical cash drawer? Required for the
  -- Z-report to mean anything (§6.6). cash | qris | transfer | external
  paid_from   text NOT NULL DEFAULT 'external'
              CHECK (paid_from IN ('cash','qris','transfer','external')),
  receipt_image_url text NOT NULL DEFAULT '',
  created_by  uuid REFERENCES users(id),
  created_by_name text NOT NULL DEFAULT '',
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now(),
  deleted_at  timestamptz,
  client_created_at timestamptz,
  server_seq  bigint NOT NULL DEFAULT nextval('global_seq')
);
CREATE INDEX expenses_store_date_idx ON expenses (store_id, spent_on DESC);
CREATE INDEX expenses_store_seq_idx  ON expenses (store_id, server_seq);
```

#### expense_categories

```sql
CREATE TABLE expense_categories (
  id         uuid PRIMARY KEY,
  store_id   uuid NOT NULL REFERENCES stores(id),
  name       text NOT NULL,
  slug       text NOT NULL,
  is_active  boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz,
  server_seq bigint NOT NULL DEFAULT nextval('global_seq')
);
CREATE UNIQUE INDEX expense_categories_store_slug_key
  ON expense_categories (store_id, slug) WHERE deleted_at IS NULL;
CREATE INDEX expense_categories_store_seq_idx ON expense_categories (store_id, server_seq);
```

> Seed per store from `TambahPengeluaran.tsx` `categoryOptions`:
> `listrik` Listrik, `air` Air, `internet` Internet, `sewa_toko` Sewa Toko, `gaji` Gaji,
> `transportasi` Transportasi, `perlengkapan` Perlengkapan, `operasional` Operasional.
> (The mock list also shows these exact labels in `PengeluaranToko.tsx`.)

#### settings (key/value, per store)

```sql
CREATE TABLE settings (
  id         uuid PRIMARY KEY,
  store_id   uuid NOT NULL REFERENCES stores(id),
  group_name text NOT NULL,                      -- 'store'|'tax'|'receipt'|'printer'
  key        text NOT NULL,
  value      jsonb NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (store_id, group_name, key)
);
```

**`stores` is the single source of truth** for `tax_*`, `price_rounding`, `invoice_format` and
`invoice_seq_width`, because checkout reads them on the hot path. Those keys are therefore
**NOT duplicated as `settings` rows** — an earlier draft mirrored them, creating two sources of
truth that could silently diverge the moment anyone wrote `UPDATE stores` directly. `settings`
holds only values that have no hot-path column.

Defaults, matching `Pengaturan.tsx`:

| group   | key                 | default                                          |
| ------- | ------------------- | ------------------------------------------------ |
| tax     | `max_discount`      | `null` (no cap)                                  |
| tax     | `discount_type`     | `"percent"`                                      |
| receipt | `auto_print`        | `true`                                           |
| receipt | `footer_note`       | `""` (e.g. "Terima kasih atas kunjungan Anda")   |
| printer | `paper_size`        | `"thermal-88"` (also `thermal-58`, `thermal-80`) |
| printer | `margin`            | `0`                                              |
| offline | `max_offline_days`  | `0` (no limit)                                   |
| offline | `stale_after_hours` | `6`                                              |
| offline | `on_exceed`         | `"warn"` (`warn` or `block`)                     |

**Not stored here** — read from `stores` instead: `tax_enabled`, `tax_rate`, `price_rounding`,
`invoice_format`, `invoice_seq_width`, `name`, `address`, `phone`, `whatsapp`, `npwp`, `logo_url`,
`timezone`. `GET /settings` composes both into the four response groups (`store`, `tax`, `receipt`,
`printer`) so the frontend contract is unchanged; `PATCH /settings` routes writes for the
`stores`-owned keys straight to the `stores` columns.

> There is **no** denormalised copy to keep in sync: the duplication that an earlier draft of this
> spec proposed has been removed precisely because "update both in the same transaction" is a
> promise rather than a constraint, and one direct `UPDATE` would break it.

#### invoice_counters & number_blocks (offline invoice allocation)

```sql
CREATE SEQUENCE global_seq;

CREATE TABLE invoice_counters (
  store_id   uuid NOT NULL REFERENCES stores(id),
  period_key text NOT NULL,          -- '2026-10-03' | '2026-10' | '2026' | 'all'
  prefix     text NOT NULL,
  last_number bigint NOT NULL DEFAULT 0,
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (store_id, period_key, prefix)
);

CREATE TABLE number_blocks (
  id         uuid PRIMARY KEY,
  store_id   uuid NOT NULL REFERENCES stores(id),
  device_id  uuid NOT NULL REFERENCES devices(id),
  period_key text NOT NULL,
  prefix     text NOT NULL,
  start_no   bigint NOT NULL,
  end_no     bigint NOT NULL,
  -- default block size is 1000 (see §7.3 sizing table). A 50-number block
  -- exhausts in half a day on a busy store, which bricks offline sales.
  block_size int NOT NULL DEFAULT 1000 CHECK (block_size BETWEEN 100 AND 5000),
  used_count bigint NOT NULL DEFAULT 0,
  created_at timestamptz NOT NULL DEFAULT now(),
  committed_at timestamptz
);
-- No overlap: a given (store, period, prefix) number can only be inside one live block.
CREATE UNIQUE INDEX number_blocks_no_overlap
  ON number_blocks (store_id, period_key, prefix, start_no);
```

#### cash_sessions (Z-report / shift reconciliation)

```sql
CREATE TABLE cash_sessions (
  id            uuid PRIMARY KEY,
  store_id      uuid NOT NULL REFERENCES stores(id),
  device_id     uuid REFERENCES devices(id),     -- physical register/terminal drawer
  opened_by     uuid NOT NULL REFERENCES users(id),
  opened_at     timestamptz NOT NULL,
  opening_float bigint NOT NULL DEFAULT 0 CHECK (opening_float >= 0),

  closed_by     uuid REFERENCES users(id),
  closed_at     timestamptz,
  counted_cash  bigint CHECK (counted_cash >= 0),
  counted_qris  bigint CHECK (counted_qris >= 0),
  expected_cash bigint,
  variance      bigint,                          -- counted_cash - expected_cash
  status        text NOT NULL DEFAULT 'open' CHECK (status IN ('open','closed')),
  note          text NOT NULL DEFAULT '',

  -- server_seq watermarks bracket exactly the transactions this session saw,
  -- so an offline sale that lands late cannot silently skew the variance (§6.6)
  open_seq  bigint NOT NULL DEFAULT nextval('global_seq'),
  close_seq bigint,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
-- One open session per device per store. Allows multiple registers (Kasir 1, Kasir 2) to run shifts simultaneously.
CREATE UNIQUE INDEX cash_sessions_one_open ON cash_sessions (store_id, device_id) WHERE status = 'open';
CREATE INDEX cash_sessions_store_date_idx ON cash_sessions (store_id, opened_at DESC);
```

> `expected_cash` MUST be computed from cash transactions on this `device_id` whose `server_seq` falls in
> `[open_seq, close_seq]` — **not** from a wall-clock window. See §6.7.

#### offline_sync_credentials (long-lived device auth)

```sql
CREATE TABLE offline_sync_credentials (
  id          uuid PRIMARY KEY,
  store_id    uuid NOT NULL REFERENCES stores(id),
  device_id   uuid NOT NULL REFERENCES devices(id),
  token_hash  text NOT NULL,                 -- sha256 of the opaque token
  -- 365 days, NOT 30. A device offline >30 days would otherwise lose its refresh
  -- token, get 401 on every sync call, and be bricked until an owner physically
  -- re-authenticates it (§7.8).
  expires_at  timestamptz NOT NULL,
  revoked_at  timestamptz,
  last_used_at timestamptz,
  created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX offline_sync_cred_device_key
  ON offline_sync_credentials (device_id) WHERE revoked_at IS NULL;
```

> Accepted by **only** `/sync/*` endpoints. Revocable per device from the owner
> console, so a lost machine can be cut off without affecting other terminals.

#### idempotency_keys

```sql
CREATE TABLE idempotency_keys (
  key          text NOT NULL,
  store_id     uuid NOT NULL REFERENCES stores(id),
  endpoint     text NOT NULL,
  request_hash text NOT NULL,          -- sha256 of canonical body; mismatch ⇒ 409
  status_code  int  NOT NULL,
  response_body jsonb NOT NULL,
  created_at   timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (key, endpoint)
);
CREATE INDEX idempotency_keys_created_idx ON idempotency_keys (created_at);  -- GC sweep
```

#### sync_conflicts

```sql
CREATE TABLE sync_conflicts (
  id            uuid PRIMARY KEY,
  store_id      uuid NOT NULL REFERENCES stores(id),
  entity_type   text NOT NULL,          -- 'product'|'category'|'unit'|'expense'|'transaction'
  entity_id     uuid NOT NULL,
  reason        text NOT NULL,          -- 'stale_update'|'deleted_remotely'|'oversell'|'validation'
  local_payload  jsonb NOT NULL,
  remote_payload jsonb NOT NULL,
  resolved_at   timestamptz,
  resolved_by   uuid REFERENCES users(id),
  created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX sync_conflicts_open_idx ON sync_conflicts (store_id) WHERE resolved_at IS NULL;
```

#### audit_logs

```sql
CREATE TABLE audit_logs (
  id          uuid PRIMARY KEY,
  store_id    uuid REFERENCES stores(id),
  actor_id    uuid REFERENCES users(id),
  action      text NOT NULL,        -- 'product.update', 'transaction.void', ...
  entity_type text NOT NULL,
  entity_id   uuid,
  before_data jsonb,
  after_data  jsonb,
  ip_address  inet,
  user_agent  text NOT NULL DEFAULT '',
  created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX audit_logs_store_idx ON audit_logs (store_id, created_at DESC);
```

> **Retention: 24 months**, then swept by the background job alongside
> `idempotency_keys`. The permanent financial record is `transactions` +
> `transaction_items`, which are never deleted; `audit_logs` is only change history,
> so it does not need tax-law longevity. Confirm the retention period with the
> store's accountant (§15).
>
> **`before_data` / `after_data` MUST store a DIFF of changed fields, not a full row
> snapshot.** Two full JSONB row copies per update bloats this table by roughly an
> order of magnitude on typical edits.
>
> Audit only meaningful mutations — `transaction.void`, `transaction.refund`,
> `product.price_change`, `product.stock_adjust`, `member.role_change`,
> `auth.login`, `auth.login_failed`. **Do not audit GET requests.**

#### Product image storage (contract)

`image_url` and `logo_url` store a **relative key**, never an absolute URL:

```
products/BRG-001.jpg        →  /media/products/BRG-001.jpg
stores/1a2b/logo.png         →  /media/stores/1a2b/logo.png
```

Resolved to a fetchable URL at read time via `Storage.URLFor(key)`. This makes switching
`STORAGE_DRIVER` from `local` to `s3` a **zero-migration** change — no `UPDATE` over every row,
just re-point the base and optionally re-upload. It is also mandatory once receipt and report
rendering needs to embed images.

```go
type Storage interface {
    Put(ctx context.Context, key string, r io.Reader) error
    Get(ctx context.Context, key string) (io.ReadCloser, error)
    Delete(ctx context.Context, key string) error
    URLFor(key string) string   // local: /media/{key}   s3: presigned URL
}
```

Two implementations, ~80 lines total, selected by `STORAGE_DRIVER=local|s3`. **v1 default is
`local`** — running MinIO as a hard dependency for a 2 MB logo and ~300 product photos is real
operator overhead for no benefit at this scale. Validate uploads by **magic bytes**, not the
client-supplied `Content-Type`, and enforce ≤ 2 MB (§11.2).

### 5.5 `stock` invariant, concurrency, and the movement helper (MUST)

`products.stock` MUST always equal `SUM(qty_delta) FROM stock_movements WHERE product_id = X` —
**including when negative**, which is legitimate after an offline oversell (§7.7). Note this differs
from the `CHECK (stock >= 0)` in the `products` DDL (§5.4): the clamp happens _before_ the update,
so the constraint holds and the ledger still reconciles.

There MUST be exactly **one** function in the codebase that writes `products.stock`. A test
asserts ledger/counter equality across a randomised operation sequence (§11.5).

#### 5.5.1 The helper

```go
// ApplyStockChange MUST be the only writer of products.stock.
// mode: MovementOnline rejects oversell; MovementOfflineSync clamps to 0 (section 7.7).
func (r *StockRepo) ApplyStockChange(ctx context.Context, q pgx.Tx, m domain.Movement) (int, error) {
    // 1. lock the product row. Callers MUST pass products in ascending id order.
    var current int
    err := q.QueryRow(ctx,
        `SELECT stock FROM products WHERE id = $1 FOR UPDATE`, m.ProductID).Scan(&current)
    if errors.Is(err, pgx.ErrNoRows) {
        return 0, domain.ErrNotFound
    }

    projected := current + m.QtyDelta

    switch m.Mode {
    case domain.MovementOnline:
        if projected < 0 {
            return 0, domain.ErrInsufficientStock   // section 6.1 rejects the sale
        }
    case domain.MovementOfflineSync:
        if projected < 0 {
            // Sale is real: money changed hands. Clamp, annotate, flag it.
            m.Note = fmt.Sprintf("%s oversell: intended %d, clamped from %d",
                m.Note, projected, current)
            projected = 0
            // caller sets transactions.sync_warning = 'oversell' (section 7.7)
        }
    }

    // 2. write the movement with the projected value
    if _, err := q.Exec(ctx, `INSERT INTO stock_movements
        (id, store_id, product_id, type, qty_delta, stock_after, ref_type, ref_id,
         note, created_by, device_id, client_created_at)
        VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
        m.ID, m.StoreID, m.ProductID, m.Type, m.QtyDelta, projected,
        m.RefType, m.RefID, m.Note, m.CreatedBy, m.DeviceID, m.ClientCreatedAt); err != nil {
        return 0, err
    }

    // 3. update the counter from the same value, not by re-reading
    if _, err := q.Exec(ctx,
        `UPDATE products SET stock = $2, updated_at = now() WHERE id = $1`,
        m.ProductID, projected); err != nil {
        return 0, err
    }
    return projected, nil
}
```

**Why online and offline diverge** is deliberate and load-bearing:

| Path                   | Behaviour                             | Rationale                                                                                     |
| ---------------------- | ------------------------------------- | --------------------------------------------------------------------------------------------- |
| Online checkout (§6.1) | **reject** → `409 INSUFFICIENT_STOCK` | Server has live stock; there is no reason to accept an impossible sale                        |
| Offline sync (§7.7)    | **clamp + flag**                      | The sale already happened and money changed hands. Rejecting it would lose a real transaction |

#### 5.5.2 Isolation level, lock ordering, deadlock retry

- **Isolation:** `READ COMMITTED` (the Postgres default) plus `SELECT … FOR UPDATE`. No
  stronger level is needed, and `SERIALIZABLE` would add retry storms under concurrent checkout.
- **Lock order is global and mandatory:** always lock products in **ascending `product_id` order**,
  in every code path — checkout, void, refund, stock-adjust, and sync push. Two cashiers with
  overlapping baskets acquire the same order, so they queue instead of deadlocking.
- **Retry `40001` (serialization failure) and `40P01` (deadlock detected)** up to **3 attempts**
  with jittered backoff (10/30/90 ms). Wrap the usecase, not the repository method.
- Never hold a product lock while awaiting an HTTP call, a channel send, or an external process.
- The same ordering rule applies to `cash_sessions` rows and `invoice_counters` rows:
  `store_id` first, then the entity id.

#### 5.5.3 Locking multiple rows

```sql
-- ascending id order, always
SELECT id, stock FROM products
WHERE id = ANY($1) ORDER BY id FOR UPDATE;
```

The `ORDER BY` is not cosmetic: without it Postgres returns rows in whatever order the plan
produces and two concurrent baskets can deadlock. Enforce it in the sqlc query, not in Go.

---

## 6. Business rules (normative)

All formulas are half-up to whole rupiah. Reproduce exactly.

### 6.1 Checkout — `POST /transactions/checkout`

Client sends **only intent**. The server NEVER trusts client-sent totals.

**Input:** `{ items: [{ product_id, qty, price? }], discount_type, discount_value,
tax_enabled?, customer_id?, payment_method, paid_amount, note?, client_created_at?, device_id? }`

- If `price` is supplied, it MUST equal the product's current `sell_price`, else
  `409 PRICE_CHANGED` with the current price. (Client may show "harga berubah".)
  _Self-checkout terminals MAY omit `price`; browser clients MUST send it for UX._

**Computation, in this exact order:**

```
1. subtotal      = Σ (price × qty)                     # per item, line_total
2. discount_amount = discount_type == 'percent'
                       ? round_half_up(subtotal × discount_value / 100)
                       : min(discount_value, subtotal)
3. after_discount  = subtotal − discount_amount        # already ≥ 0 by step 2
4. discount_value must satisfy:
     - percent: 0 ≤ discount_value ≤ 100
     - fixed:   0 ≤ discount_value
     - if settings.tax.max_discount is set, discount_amount ≤ max_discount, else 409
5. taxable_base     = after_discount
6. tax_amount       = tax_enabled ? round_half_up(taxable_base × tax_rate) : 0
                     # tax_rate from store, default 0.11
7. total            = after_discount + tax_amount
8. if settings.tax.rounding > 0:
                       total = round_to_nearest(total, settings.tax.rounding)
                       tax_amount = total − after_discount      # keep the identity exact
9. paid_amount:
     - cash : paid_amount ≥ total, else 422 INSUFFICIENT_PAYMENT
     - qris : paid_amount is forced to total (client MAY send anything; server ignores it)
10. change_amount    = cash ? paid_amount − total : 0
```

**Persist, in one transaction:**

1. Re-read each product `FOR UPDATE` (lock ordered by `product_id` ascending to avoid deadlocks).
2. Validate: exists, `deleted_at IS NULL`, `is_active`.
3. Validate `stock >= qty` for each, else `409 INSUFFICIENT_STOCK` listing the offending
   `{ product_id, name, requested, available }`.
4. Insert `transactions` with an **allocated** `invoice_no` (§7.3).
5. Insert `transaction_items` with `price`, `buy_price`, `product_code`, `product_name` snapshots.
6. For each item insert `stock_movements` (`type='sale'`, `qty_delta = -qty`, `ref_type='transaction'`,
   `ref_id = transaction.id`) and update `products.stock`.
7. Insert `audit_logs` (`transaction.create`).
8. Commit. Return `201` with the full transaction, **including** the server-computed
   `subtotal`, `discount_amount`, `tax_amount`, `total`, `change_amount` and `invoice_no`.

**Idempotency:** the request MUST carry an `Idempotency-Key` header (§8.5). Replaying the same key
returns the original `201` body and MUST NOT decrement stock twice.

### 6.2 Void & refund

- **Void** (`POST /transactions/:id/void`) — allowed only for `status='paid'`, and only by
  `owner`/`admin`, or by the original `cashier_id` within the **same business day**. Sets
  `status='voided'`, writes an `audit_logs` row, and for each item inserts
  `stock_movements (type='void_restore', qty_delta = +qty)` restoring stock. Idempotent.
- **Refund** (`POST /transactions/:id/refund`) — body `{ items?: [{item_id, qty}], reason }`.
  Full refund when `items` is omitted. Sets `status='refunded'` (or `'partial_refund'`),
  restores only the refunded quantities. Idempotent per item via a `refunded_qty` counter kept on
  `transaction_items` (add `refunded_qty integer NOT NULL DEFAULT 0` to `transaction_items`).

#### Which day does a void or refund land on? (MUST)

**The adjustment posts to the CURRENT `business_date`, linked to the original transaction.** The
original row is never mutated except for its `status`.

Rationale: historical reports stay immutable. A report for 3 Oct must not change because someone
voided a sale on 8 Oct — otherwise month-end figures shift underneath the accountant with no
trace, and a re-printed report no longer matches the original. The cash impact, by contrast,
belongs in the drawer where it physically happened, so the Z-report for the closing session must
see it (§6.7).

Implementation:

- `stock_movements` for a `void_restore` / `sale_return` carry **today's** `created_at` and are
  included in today's inventory valuation, not the original date's.
- `transactions.business_date` is **not** rewritten.
- `GET /transactions/:id` returns the original `businessDate` plus an `adjustments[]` array of
  `{ type, atBusinessDate, amount, actor }` so the UI can show "voided on 8 Oct".
- `GET /reports/profit` excludes `status IN ('voided','refunded')` from revenue and adds the
  refund as a negative on **its own** `business_date`. Both sides are therefore visible in the
  period where they actually occurred.

This is a deliberate accounting choice. If the store's accountant instead requires restating the
original period, that is a one-line change here — but it must be a conscious decision, not an
accident of whichever query was written first.

### 6.3 Product rules

- `code` MUST be unique per store (case-insensitive), enforced by the unique index — never by
  application logic alone.
- **When the client omits `code`**, the server auto-generates `BRG-%03d` and **MUST retry on
  unique violation** up to 5 times with an incrementing suffix. Two cashiers creating a product
  at the same moment both compute `count+1`; without the retry one of them gets a spurious 409
  for something the client never asked for.
- **When the client supplies `code`**, a collision is a genuine `409 DUPLICATE` and MUST NOT be
  retried automatically — the user chose that code and needs to be told.
- `sell_price` SHOULD be `>= buy_price`; a violation is **allowed** but MUST NOT be blocked.
- `is_active = false` ⇒ product is hidden from the Kasir grid and cannot be sold
  (`422 PRODUCT_INACTIVE`), but remains visible in reports and history.
- **Deleting** a product that appears in any `transaction_items`: MUST NOT hard-delete.
  Soft-delete only, so historical receipts and profit stay correct. Return `200` with
  `{ "softDeleted": true }`.
- `low_stock` = `stock < min_stock AND is_active AND deleted_at IS NULL`.
- Stock can be changed directly **only** through `POST /products/:id/stock-adjust`, which writes a
  `stock_movements` row (`type='adjustment'` or `'opname'`, `note` required).

### 6.4 Report definitions (normative — differs from frontend)

For period `[from, to]` (inclusive dates, interpreted in the **store's timezone**).

**Every aggregation below filters on `transactions.business_date`, never `created_at`.**
A sale taken offline on 3 Oct and synced on 8 Oct happened on 3 Oct; bucketing it by
`created_at` would mis-date it by five days and corrupt revenue, tax and daily averages
for the whole outage window (§6.5).

```
revenue      = Σ transactions.total WHERE status='paid' AND business_date in period
discount_total = Σ transactions.discount_amount
tax_total    = Σ transactions.tax_amount
cogs         = Σ transaction_items.buy_price × qty
              (only for items of non-voided transactions in the period)
gross_profit = (revenue − tax_total) − cogs     -- "laba kotor": margin before opex
opex         = Σ expenses.amount                WHERE spent_on in period
net_profit   = gross_profit − opex              -- "laba bersih"
transaction_count = COUNT(transactions)        WHERE status='paid' AND date in period
items_sold   = Σ transaction_items.qty          (non-voided)
avg_transaction = revenue / transaction_count  (0 when count = 0)
mdr_total    = Σ provider fee, 0 in v1 (static QRIS). See §7.11 for v1.1.
```

- `net_profit` **MAY** be negative. Return it as-is; never clamp.
- **Payment breakdown** groups by `payment_method` and reports **`amount`** (sum of `total`) and
  **`count`** separately. The frontend currently conflates these (§12.4).
- **Sales trend** (`?days=7|30|90`) MUST return **one row per day including days with no data**
  (`date`, `revenue`, `expense`, `transaction_count`), so the chart has no gaps.
- Every report response MUST include the `period` echoed back and a `generated_at` timestamp.

### 6.5 Timezone & business-date rule (MUST)

The server stores UTC. Two distinct dates exist per transaction and **they are not
interchangeable**:

| Column          | Meaning                                                                                     | Used for                                                             |
| --------------- | ------------------------------------------------------------------------------------------- | -------------------------------------------------------------------- |
| `business_date` | When the sale **actually happened**, derived from `client_created_at` in the store timezone | **all** report bucketing, `?from`/`?to` filters, dashboard, Z-report |
| `created_at`    | When the **server received** it                                                             | sync ordering, audit, ingestion-latency metrics                      |

Derivation at checkout:

```
business_date = (client_created_at AT TIME ZONE store.timezone)::date
              -- when the client sent no client_created_at (online sale),
              -- fall back to (now() AT TIME ZONE store.timezone)::date
business_date = GREATEST(business_date, (now() AT TIME ZONE store.timezone)::date - 90)
business_date = LEAST (business_date,  (now() AT TIME ZONE store.timezone)::date)
```

The 90-day clamp bounds how wrong a badly-drifted device clock can be. Beyond that a
sale is rejected with `422 BUSINESS_DATE_OUT_OF_RANGE` rather than silently distorting
a report.

`expenses.spent_on` is a plain `date` supplied by the user and already store-local; it needs
no conversion.

Set the `pg` session `TimeZone` from the resolved store on every request. Index
`transactions (store_id, business_date DESC)` supports every report range scan.

### 6.6 Invoice number template (MUST)

`stores.invoice_format` is a template string. Supported placeholders:

| Placeholder             | Expands to                                                        |
| ----------------------- | ----------------------------------------------------------------- |
| `{prefix}`              | the literal `INV` (constant, not a column)                        |
| `{YYYY}` `{YY}`         | `2026`, `26`                                                      |
| `{MM}` `{DD}`           | `10`, `03`                                                        |
| `{YYYYMM}` `{YYYYMMDD}` | `202610`, `20261003`                                              |
| `{seq}`                 | sequence number, zero-padded to `invoice_seq_width`               |
| `{seq:N}`               | sequence number, zero-padded to `N` (overrides the store default) |

Everything else is a literal separator.

```
INV-{YYYYMMDD}-{seq:4}   ->  INV-20261003-0042
INV/{YYYY}/{MM}/{seq:4}  ->  INV/2026/10/0042
TRX-{YY}{MM}-{seq:3}     ->  TRX-2610-042
```

**The reset period is derived from the template. It is NOT a stored setting.**

```go
// periodKey is a pure function of the format. Storing the period separately is
// exactly how duplicate invoice numbers get created.
func periodKey(format string, t time.Time) string {
    switch {
    case strings.Contains(format, "{YYYYMMDD}"): return t.Format("2006-01-02")
    case strings.Contains(format, "{DD}"):      return t.Format("2006-01-02")
    case strings.Contains(format, "{YYYYMM}"):  return t.Format("2006-01")
    case strings.Contains(format, "{MM}"):      return t.Format("2006-01")
    case strings.Contains(format, "{YYYY}"):    return t.Format("2006")
    case strings.Contains(format, "{YY}"):      return t.Format("06")
    default:                                    return "all"   // never resets
    }
}
```

`invoice_counters` is keyed on `(store_id, period_key, prefix)` so a daily format resets
each day and a format with no date placeholder runs forever.

> ⚠️ **Daily resets vs offline blocks:** If `invoice_format` resets daily (e.g. contains `{YYYYMMDD}` or `{DD}`),
> allocated offline blocks expire when the calendar day changes. For stores requiring multi-day offline operation,
> recommend monthly (`INV-{YYYYMM}-{seq:4}`) or continuous non-resetting templates, or ensure offline devices format
> their invoices using the block's issuing `period_key` to avoid colliding with online devices (§7.3).

Two guards on `PATCH /settings` when `invoice_format` changes:

1. **Preview.** Validate the template, then render it with a sample sequence and return
   it so the operator sees the output before saving.
2. **Reject shape-changing edits.** Run the new template over a sample of existing
   `invoice_no` values for the current period. If they no longer match, return
   `409 INVOICE_FORMAT_CONFLICT` naming the affected rows. Without this, changing the
   format after issuing `INV-20261003-0042` can produce a colliding number, which
   trips `transactions_store_invoice_key` — a production outage, not a cosmetic bug.

### 6.7 Cash sessions / Z-report (MUST)

**Why this is in v1 and not deferred.** Without it a store owner cannot answer the only
question they ask at closing time: _how much cash should be in the drawer right now?_
The `variance` field is also the primary anti-theft control.

**Open** — `POST /cash-sessions` with `{ deviceId, openingFloat }`, one open session per terminal/drawer
(enforced by `UNIQUE (store_id, device_id) WHERE status = 'open'`, allowing multiple registers to run
shifts concurrently; a second open on the same terminal returns `409 STATE_CONFLICT`):

```
opening_float      >= 0, whole rupiah, supplied by the cashier (float for change)
open_seq           = nextval('global_seq')   -- brackets everything this session sees
```

**Expected cash at close** — computed over the `server_seq` bracket for that terminal/cashier, **never** a
wall-clock window:

```
expected_cash = opening_float
              + Σ paid_amount - Σ change_amount
                  WHERE payment_method = 'cash'
                    AND device_id = session.device_id
                    AND server_seq > open_seq AND server_seq <= close_seq
                    AND status = 'paid'
              - Σ refunds paid in cash on this device within the same bracket
              - Σ expenses.amount WHERE paid_from = 'cash' AND created_by = session.opened_by AND spent_on in the session
```

Subtracting `paid_from = 'cash'` expenses is why that column exists (§5.4). Without it
the variance is meaningless by lunchtime.

**Close** — `POST /cash-sessions/:id/close` with `{ countedCash, countedQris, note }`:

```
variance    = counted_cash - expected_cash
close_seq   = nextval('global_seq')
```

Idempotent: a second close returns the stored result.

⚠️ **The offline hazard.** A session opened offline, closed offline, then synced, could
naively be recomputed against transactions that arrived _after_ the wall-clock close.
The `server_seq` bracket prevents that. Any transaction whose `business_date` falls
inside the session's wall-clock window but whose `server_seq` is **outside** the bracket
MUST be flagged `sync_warning = 'session_reconciliation'` and surfaced in
`GET /reports/inventory-alerts` so the owner reviews it manually.

---

## 7. Offline-first & sync

### 7.1 Requirement

The system MUST support completing a sale with **no network**, and reconcile correctly when the
network returns.

**Stated honestly:** offline is bounded by _invoice number supply_, not by time or data volume.
A device can sell indefinitely as long as it holds unconsumed numbers in its allocated block
(§7.3), and no sale is ever blocked by connectivity. §7.12 defines the staleness policy and the
owner kill switch for pathological cases. Rationale: this is a small-store POS in Indonesia; connectivity is unreliable and
losing the ability to take money is unacceptable.

### 7.2 Identity: client-generated UUIDv7

All client-creatable entities get their `id` **client-side** as UUIDv7. Consequences:

- The server MUST accept a client-supplied `id` on create, and MUST reject it if that `id` already
  exists (that is the duplicate-detection signal, §7.5).
- UUIDv7 is time-ordered, so `ORDER BY id` ≈ chronological and B-tree locality stays good.
- Go: `github.com/google/uuid` `uuid.NewV7()`. JS: `crypto.randomUUID()` is v4 — the frontend
  needs a tiny UUIDv7 helper; note this as a frontend task.

### 7.3 Invoice numbers: server-allocated blocks

Sequential invoice numbers (`INV-20251115-0001`) **cannot** be generated independently by two
offline devices. Solution — **block allocation**:

1. A device calls `POST /sync/invoice-blocks { device_id, store_id, count }` when its remaining
   supply drops **below 20 %**, not when it runs out. Default `count` is **1000**
   (permitted range 100–5000). A 50-number block exhausts in half a day on a busy store and
   silently bricks offline sales, which is why this is sized generously:

   | Block size         | 30 sales/day | 100/day     | 200/day    |
   | ------------------ | ------------ | ----------- | ---------- |
   | 50                 | 1.6 days ❌  | 12 hours ❌ | 6 hours ❌ |
   | 500                | 16 days      | 5 days      | 2.5 days   |
   | **1000 (default)** | **33 days**  | **10 days** | **5 days** |

   With proactive 20 % top-ups on every sync, a 1000-block covers a 5-day outage on a store
   doing 200 sales a day. §7.12 covers the case where even that is not enough.

2. The server, in one transaction, locks the `invoice_counters` row for
   `(store_id, period_key, prefix)`, reads `last_number`, and allocates `[last+1 … last+count]`,
   advancing `last_number` by `count` and inserting a `number_blocks` row.
3. The device caches the block and generates `INV-{period}-{n}` locally, incrementing offline with
   no further contact.
4. The device tops up when remaining < 20 % (§7.3 step 1). This **requires network**, so blocks
   MUST be fetched while online. Remaining count is shown in the owner console (§7.10).
5. On reconnect the device calls `POST /sync/invoice-blocks/:id/commit { used: 17 }` so the server
   can reclaim the unused tail for other devices.
6. **Date boundary rollover:** If the store template resets daily (`{YYYYMMDD}`), an offline device's
   block would strictly expire at midnight because the server counter for the new day starts fresh.
   To preserve multi-day offline capability:
   - The recommended store setting is monthly (`INV-{YYYYMM}-{seq:4}`) or non-resetting continuous;
   - If daily numbering is enforced, offline devices MUST generate invoices using their allocated block's
     issuing `period_key` (e.g. continuing with yesterday's block date until reconnected), or the store
     template must include a terminal identifier (`{dev}`), preventing collisions with numbers minted
     online on the new calendar day.

Guarantee: two devices can never hold the same number ⇒ `transactions_store_invoice_key` holds
even fully offline.

### 7.4 The `server_seq` change feed

A single global sequence:

```sql
CREATE SEQUENCE global_seq;
```

Every replicated row gets `server_seq bigint NOT NULL DEFAULT nextval('global_seq')`.
Soft-deleted rows keep their row (with `deleted_at` set) **and** get a fresh `server_seq`, so
deletes propagate as tombstones.

#### 7.4.1 Cursor safety (MUST — prevents silent, permanent data loss)

`nextval()` fires at **INSERT**, but the row becomes visible only at **COMMIT**. Those are not the
same order. With concurrent checkouts, out-of-order commit is routine:

```
T+0.00s  Txn A: INSERT -> server_seq = 100, then does work
T+0.10s  Txn B: INSERT -> server_seq = 101, commits immediately
T+0.20s  Device pulls since=99 -> sees only 101 -> advances cursor to 101
T+5.00s  Txn A commits, carrying server_seq = 100
         Device pulls since=101 -> 100 < cursor -> NEVER DELIVERED
```

Transaction A is permanently invisible to that device. **No error, no conflict row, no log line.**
A correct-looking implementation of §7.4 as originally written loses data.

Two mandatory mitigations:

**1. Safety lag on the read watermark.** Never advance the cursor past in-flight work:

```sql
-- server-computed, never client-supplied
WHERE server_seq > $since AND server_seq <= $since + $lag
-- $lag = 60s, covers the longest expected transaction
```

The device MUST checkpoint only up to the cursor the server returns, and MUST NOT self-advance
past the highest `server_seq` it actually received.

**2. Nightly full reconciliation.** `GET /sync/changes?since=0&full=true` re-reads every
replicated table in pages. Turns any residual gap into a self-healing one within 24 h rather than
an invisible permanent loss. Schedule it from the owner console or a cron job.

Alternative considered and rejected: assigning `server_seq` at commit time. Postgres offers no
clean hook, and serialising sequence assignment via a locked counter row reduces checkout
concurrency for no real benefit once the lag and reconciliation are in place.

A device offline for 5 days accumulates a large `since`; the lag is a fixed offset and does not
change with backlog size, so it costs nothing extra on catch-up.

A device pulls with:

```
GET /sync/changes?since=<server_seq>&limit=500
→ { "changes": { "products": [...], "categories": [...], "transactions": [...], "expenses": [...], "units": [...] },
    "cursor": 12345, "hasMore": true }
```

- Response `cursor` is the **max `server_seq` returned**, not the global max, so a device never
  skips rows that were filtered out by its own filter logic. Server MUST compute the cursor from
  the returned rows.
- `limit` max `1000`, default `500`.
- Devices MUST checkpoint the cursor **only after** durably applying the batch.
- Replicated tables: `products`, `categories`, `units`, `expense_categories`, `expenses`,
  `transactions`. **`stock_movements` is NOT replicated** — devices derive local stock from
  replicated `products.stock` plus their own pending outbox.

⚠️ **Concurrency hazard on `server_seq`:** In PostgreSQL, `nextval()` values are allocated
non-transactionally at statement execution time, not commit time. A long-running transaction with a
lower `server_seq` can commit _after_ a fast transaction with a higher `server_seq`. If a polling
terminal reads the higher sequence and advances its cursor, it will **permanently miss the earlier
transaction** once it finally commits.
**Mitigation:** The `GET /sync/changes` query MUST exclude uncommitted or in-flight writes using a
safety grace buffer (e.g. `WHERE store_id = $1 AND server_seq > $2 AND created_at < NOW() - INTERVAL '2 seconds'`)
or use advisory locks on sequence assignment so sequence order strictly reflects commit order.

### 7.5 Push: `POST /sync/push`

Body: `{ device_id, ops: [ { op_id, type, entity, id, client_created_at, payload } ] }`
(also usable standalone as `POST /sync/push` for bulk Excel import).

`op_id` is a client-generated UUIDv7 and **is** the idempotency key.

Supported `type` values: `product.create`, `product.update`, `product.delete`,
`category.create`, `category.update`, `category.delete`, `unit.create`, `unit.delete`,
`expense.create`, `expense.update`, `expense.delete`, `transaction.create` (checkout).

Server MUST process ops **in order within one request**, each op in its own savepoint, and
MUST NOT abort the whole batch because one op failed.

⚠️ **Client-side precondition — single-writer.** A POS browser may briefly hold two tabs
on the same origin. Both writing concurrently causes duplicate invoice numbers and double stock
decrements, and no server-side idempotency key can prevent it, because each tab generates its
_own_ op id. The client MUST serialise all local writes behind a Web Lock:

```js
await navigator.locks.request("pos-write", () => applyOutboxOp(op));
```

Hold the lock around the whole outbox drain loop, not merely each single op, so a checkout and a
concurrent stock adjustment cannot interleave.

Response — per-op status, echoing input order:

```json
{
  "results": [
    { "op_id": "...", "status": "applied", "server_seq": 9001, "data": {} },
    { "op_id": "...", "status": "duplicate", "server_seq": 8990, "data": {} },
    {
      "op_id": "...",
      "status": "conflict",
      "reason": "stale_update",
      "remote": {},
      "conflict_id": "..."
    },
    {
      "op_id": "...",
      "status": "rejected",
      "code": "VALIDATION_ERROR",
      "message": "sell_price must be >= 0"
    }
  ],
  "cursor": 9001
}
```

Status semantics:

| status      | Meaning                                              | Client action                                                 |
| ----------- | ---------------------------------------------------- | ------------------------------------------------------------- |
| `applied`   | Committed; `server_seq` assigned                     | Drop from outbox                                              |
| `duplicate` | `id` or `op_id` already exists                       | Drop from outbox; optionally reconcile local copy from `data` |
| `conflict`  | Diverged; server version retained, conflict recorded | Update local to `remote`, surface a notice to the user        |
| `rejected`  | Permanently invalid (bad enum, negative qty)         | Drop from outbox, show error — **never** retry                |

The server MUST distinguish transient from permanent failure: a DB/network error aborts the whole
push with `503` and the client retries the **entire** batch.

⚠️ **Per-op savepoints and whole-batch abort are not in tension — do not "fix" it.**
Individual ops may already have committed by the time a later op hits a database error, so a
`503` can follow partial commits. This is **safe** because per-op dedup is by `op_id` (§8.5.2):
on retry, already-applied ops come back `duplicate` and the remainder are applied. The batch is
never applied twice.

Removing the savepoints to make the batch atomic would be the actual bug — it would force a
single long transaction over up to 200 ops, holding product locks for the whole push.

### 7.6 Conflict policy per entity

| Entity                          | Policy                                                                                                                                                                                                                                                                                                 |
| ------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `transaction`                   | **Append-only.** Always accepted, never edited remotely. No conflict possible. Late arrivals are normal and expected.                                                                                                                                                                                  |
| `product` / `category` / `unit` | **Last-write-wins by `updated_at`**, but only if the incoming `updated_at` is newer than the stored one. Otherwise `conflict: stale_update`. A `product.delete` arriving for an already-deleted product is `duplicate`. A `product.update` for a soft-deleted product is `conflict: deleted_remotely`. |
| `expense`                       | Same LWW as product.                                                                                                                                                                                                                                                                                   |

**A `transaction.create` referencing a soft-deleted product is still applied.** The sale happened;
`transaction_items` carries `product_code` / `product_name` / `price` snapshots, so the receipt and
the ledger remain correct regardless of the product row. The transaction is flagged
`sync_warning = 'product_deleted'` so the owner can review it, and the product is excluded from
future carts. Rejecting it would discard a real sale and lose money.

**A `product.update` for an already soft-deleted product** is `conflict: deleted_remotely` (§7.5) —
the edit is recorded in `sync_conflicts` for manual resolution rather than silently reviving the row.

### 7.7 Oversell reconciliation (MUST)

Offline, a device can sell more units than the server believes exist. To maintain commutative
financial and inventory integrity without breaking the §5.5 invariant:

1. On checkout op push, if stock would go negative, **still apply the transaction**:
   - Insert `stock_movements` with `qty_delta = -qty`.
   - Update `products.stock = stock - qty` (allowing negative values until restock/adjustment arrives).
   - Set `transactions.sync_warning = 'oversell'` + `is_synced_offline = true`.
   - This keeps `products.stock` and `SUM(qty_delta)` in exact mathematical parity.
2. Insert one `sync_conflicts` row (`reason='oversell'`, local vs remote payload).
3. Return `status: "applied"` (the sale is real — money changed hands) with `server_seq`.
4. Expose it: `GET /reports/inventory-alerts` returns oversold products (`stock < 0`), and the Dashboard
   low-stock widget MUST surface "N transaksi offline menyebabkan stok negatif".

**Never silently reject an offline sale.**

### 7.8 Auth while offline (MUST)

JWTs are self-contained, so **signature verification works with no network**.

- Access token TTL: **24h** (must exceed a typical shift so a full offline day works).
- Refresh token TTL: 30 days, rotated on every use, stored server-side as a SHA-256 hash so it is
  revocable. Refresh requires network — acceptable, since it happens at shift start.
- **A device that is offline >30 days MUST still be able to sync.** With only access (24h) and
  refresh (30d) tokens, a device returning after 31 days gets `401` on every call and is
  **bricked** until an owner physically re-authenticates it. Therefore registered devices are
  also issued an `offline_sync_credentials` row (§5.4) valid **365 days**, device-bound and
  revocable, accepted on `/sync/*` endpoints only. See the table in §7.8.
- On an auth failure while offline, the device uses its last valid access token if unexpired.
- Password changes and user deactivation MUST NOT be able to revoke an already-issued offline
  token within its TTL. This is an accepted, documented trade-off.

| Credential                     | TTL       | Scope                                                          |
| ------------------------------ | --------- | -------------------------------------------------------------- |
| Access token (JWT)             | 24 h      | all endpoints; must exceed a shift so a full offline day works |
| Refresh token                  | 30 d      | rotates on use, revocable, hashed at rest                      |
| **`offline_sync_credentials`** | **365 d** | **`/sync/*` only**, device-bound, revocable per device         |

The 24 h access TTL is deliberate: it must exceed a normal shift, or a cashier who goes
offline mid-shift cannot finish the day.

### 7.9 Local storage engine (frontend, but the backend constrains it)

Options considered:

| Option                             | Bundle       | Query power            | Durability                          | Verdict                      |
| ---------------------------------- | ------------ | ---------------------- | ----------------------------------- | ---------------------------- |
| **IndexedDB** + typed repositories | 0 KB         | hand-rolled            | good (native)                       | **v1 pick**                  |
| OPFS SQLite (wa-sqlite)            | ~250 KB WASM | real SQL               | excellent (on-disk)                 | v1.1 if offline reports grow |
| sql.js (SQLite→WASM)               | ~1.5 MB      | real SQL               | **bad** — in-memory, must serialise | reject                       |
| PGlite (Postgres→WASM)             | ~3 MB        | real SQL, same dialect | good                                | reject, overkill             |

**v1 is IndexedDB.** Not the most elegant option — the least fragile. No WASM, no serialisation
step where a crash loses the buffer, universal support. The offline data set is small:

```
products      ~300 rows, read-heavy, held in memory on boot
outbox        append-only  <- the only thing that must never be lost
sync_state    cursor, invoice block, lastSyncAt
transactions  today's unsynced sales only
```

Offline reports are explicitly **out of scope**: a device needs "today so far", which is a
`reduce` over a few hundred rows. **Upgrade trigger:** if offline 90-day reporting or
server-identical product search is ever required, swap the repository implementation for
OPFS SQLite. Keep storage behind an interface (`ProductRepo`, `OutboxRepo`, `SyncStateRepo`) so
that swap stays cheap.

### 7.10 Sync UX (MUST)

Two distinct audiences. **Conflating them is the design mistake.**

#### 7.10.1 Cashier — ambient only

The cashier is standing in front of a customer. Every sync decision is pre-made.

- One header badge: `● Offline · 3 jam` and `↑ 12 menunggu sinkronisasi`.
- **Never block a sale.** Not at 3 hours, not at 3 weeks.
- On reconnect, one quiet auto-dismiss toast: `Sinkronisasi selesai · 12 transaksi terkirim`.
- The **only** cashier-facing interruption is a stale-stock hint when an item is added to cart:
  `⚠️ Stok ini mungkin tidak akurat — perangkat offline 6 jam`.

⚠️ **Anti-pattern, stated explicitly because it is the common failure:** never put a sync
spinner on the Bayar button. That converts a 150 ms sale into a network-dependent operation and
destroys the entire reason offline mode exists.

#### 7.10.2 Owner — an explicit console

New route `/pengaturan/sinkronisasi`, five panels:

1. **Device status** — name, last sync, pending count, app version, staleness, block status.

   | Perangkat     | Terakhir sinkron | Antrean | Versi | Status      |
   | ------------- | ---------------- | ------- | ----- | ----------- |
   | Kasir Utama   | 2 menit lalu     | 0       | 1.4.0 | ✓ Bersih    |
   | Kasir 2       | 6 jam lalu       | 12      | 1.4.0 | ⚠ Expired   |
   | Tablet Gudang | 3 hari lalu      | 4       | 1.3.2 | ⛔ Diblokir |

2. **Conflict inbox** — the most important screen. Side-by-side, never a raw diff, and always
   showing which device and how stale:

   ```
   Kopi Susu Gula Aren          [Perangkat 2 · offline 6 jam]
   ┌─ Server (2 menit lalu) ─────┬─ Perangkat 2 ─────┐
   │ Harga jual   Rp 15.000         │ Rp 14.000           │
   │ Stok         45                │ 44                  │
   └──────────────────────────────┘
     [ Pakai server ]  [ Pakai perangkat ]  [ Gabung manual ]
   ```

   Without the staleness caption the owner is being asked to guess which value to trust.

3. **Oversell review** — sales that drove stock negative, each with a one-click
   _Buat penyesuaian stok_. Without this screen the §7.7 data is write-only.
4. **Invoice blocks** — `Sisa 34 / 1000` per device. This is the one genuine offline limit,
   so it MUST be visible.
5. **Kill switch** — per-device force online-only, plus the policy in §7.12.

#### 7.10.3 Device state machine

```
clean → pending → syncing → clean
            ↓       ↓
        conflict     error (backoff 1s→5min, ±20% jitter)
no network at any point → offline (outbox preserved verbatim)
```

**Trigger sync** on: app start · `online` event · tab becomes visible · 30 s timer while
pending · after each sale (debounced 5 s).

**`navigator.onLine` is unreliable** — it reports whether a network interface exists, not
whether the API is reachable. Use it only as a hint for _when to attempt_; treat a failed
attempt as offline.

**Service worker** precaches the app shell **only**. Do **not** cache API `GET` responses — that
serves stale prices and stock from the HTTP cache, which is worse than no cache. Data comes from
IndexedDB exclusively.

### 7.11 QRIS provider abstraction (static in v1)

v1 records QRIS as a **static** QR: the customer scans a printed code and types the amount.
`PaymentModal.tsx` currently mocks `"DUMMY-QRIS-PAYMENT-123456789"`. Dynamic QR (QRIS MPM,
amount encoded per transaction, webhook-confirmed) is **deferred to v1.1**, behind this
interface so v1 pays nothing for it:

```go
type QRISProvider interface {
    CreateQR(ctx context.Context, req QRRequest) (*QRResponse, error)
    QueryStatus(ctx context.Context, externalID string) (*QRStatus, error)
    VerifyWebhook(r *http.Request) (*WebhookEvent, error)
}
```

Two implementations: `StaticQRISProvider` (the v1 no-op) and the acquirer SDK. Checkout depends
only on the interface.

**⚠️ The offline tension, decided.** A dynamic QR requires a live gateway call, so it is
**impossible while offline**. v1 policy:

| Option                                                 | Trade-off                                                                                                             |
| ------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------------- |
| (a) cash only when offline                             | loses QRIS sales — bad, QRIS is dominant in Indonesia                                                                 |
| **(b) static QR offline, customer types amount**       | **chosen** — keeps selling; standard practice for small stores, which usually have a printed static QR on the counter |
| (c) generate the dynamic QR retroactively on reconnect | accounting gets weird, the customer has already left                                                                  |

An offline QRIS sale is committed with `sync_warning = 'qris_offline_unverified'` so the owner can
spot-check it later.

**What v1.1 needs** (recorded now so the schema is not designed blind): a `pending` value in
`transactions.status`, a `payments` table (`provider`, `external_id`, `qr_string`, `expires_at`,
`mdr_rate`, `mdr_amount`, `paid_at`, `settlement_batch`, `raw_webhook`), a signature-verifying
idempotent `POST /webhooks/qris`, a polling fallback for lost webhooks, and an MDR line in
§6.4. `mdr_total` is already stubbed there at 0.

### 7.12 Maximum offline duration & staleness policy

**Offline duration is not capped by the protocol.** Recording sales, expenses and catalogue edits
works indefinitely; §7.3 block supply is the only hard limit, and §7.8's 365-day credential
removes the authentication cliff. Three safeguards:

1. **Proactive refill** — blocks topped up below 20 % remaining on every sync (§7.3).
2. **Staleness telemetry** — the server marks a device `stale` when `last_sync_at` exceeds the
   store threshold. The client shows a persistent warning:
   `Offline 3 hari — harga & stok mungkin tidak akurat.` Being honest about what the operator is
   working with beats silently serving stale prices.
3. **Administrative kill switch** — an owner can force a specific device online-only. The escape
   hatch for a terminal returning from a month in a drawer with absurd divergence.

Per-store policy, exposed via `GET/PATCH /settings` under group `offline`:

| Key                 | Default | Meaning                                                                                                         |
| ------------------- | ------- | --------------------------------------------------------------------------------------------------------------- |
| `max_offline_days`  | `0`     | `0` = no limit. Devices offline longer are still allowed to sell.                                               |
| `stale_after_hours` | `6`     | Drives the "stock may be inaccurate" hint                                                                       |
| `on_exceed`         | `warn`  | `warn` = sell freely + persistent warning; `block` = refuse new sales past `max_offline_days` until reconnected |

What genuinely degrades over time is **stock accuracy**, and that is inherent to offline, not a
defect: day 1 local stock is nearly right, day 5 two devices selling the same product offline
oversell heavily. The ledger makes it _recoverable_ (§7.7); it cannot be made _preventable_.
So the design detects and surfaces rather than pretending to prevent.

---

## 8. API conventions

Base path `/api/v1`. All request/response bodies are JSON, `Content-Type: application/json`,
UTF-8, `snake_case` **in** and `lowerCamelCase` **out** — _see note_.

> **Naming decision:** accept `snake_case` on input and emit `lowerCamelCase` on output, because
> the existing TypeScript DTOs are camelCase (`minStock`, `sellPrice`, `invoiceNo`) and switching
> them would be a large, pointless frontend diff. Implement via struct tags: `json:"sellPrice"`
> plus a `mapstructure:"sell_price"` for query/CSV binding. **Document this asymmetry in
> `api/openapi.yaml`.**
>
> **oapi-codegen note:** To avoid duplicating every entity into separate `snake_case` Request and
> `camelCase` Response schemas in `openapi.yaml`, the implementation can either (1) define canonical
> camelCase models in OpenAPI with an HTTP middleware normalizing incoming snake_case keys, or
> (2) declare distinct `XxxRequest` and `XxxResponse` schemas in `openapi.yaml`.

### 8.1 Success envelope

Single resources are returned bare. Collections always use:

```json
{ "data": [ ... ],
  "meta": { "page": 1, "perPage": 20, "total": 137, "totalPages": 7 } }
```

### 8.2 Error envelope (RFC 9457 `application/problem+json`)

```json
{
  "type": "https://api.senja.store/problems/insufficient-stock",
  "title": "Insufficient stock",
  "status": 409,
  "code": "INSUFFICIENT_STOCK",
  "detail": "Stok tidak mencukupi untuk 2 produk.",
  "instance": "/api/v1/transactions/checkout",
  "errors": [
    { "field": "items[0].qty", "message": "requested 5, available 3" }
  ],
  "requestId": "01JC…"
}
```

`code` is a stable machine-readable enum — the single most important contract for the frontend.

### 8.3 Error code catalogue (normative)

| HTTP | `code`                   | Meaning                                                                                                                                                   |
| ---- | ------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 400  | `VALIDATION_ERROR`       | Body/query failed validation. `errors[]` populated.                                                                                                       |
| 401  | `UNAUTHENTICATED`        | Missing/invalid/expired access token.                                                                                                                     |
| 401  | `INVALID_CREDENTIALS`    | Wrong username or password. **Deliberately vague** — do not reveal which.                                                                                 |
| 403  | `FORBIDDEN`              | Authenticated but lacking the required role/permission.                                                                                                   |
| 403  | `STORE_ACCESS_DENIED`    | Valid user, but not a member of the target store.                                                                                                         |
| 404  | `NOT_FOUND`              | Resource absent, or soft-deleted, or outside the caller's stores. **Do not distinguish** from "exists but not yours" — return 404 to prevent enumeration. |
| 409  | `DUPLICATE`              | Unique violation (e.g. `products.code`). Include the conflicting field.                                                                                   |
| 409  | `INSUFFICIENT_STOCK`     | Checkout blocked. `errors[]` lists products.                                                                                                              |
| 409  | `PRICE_CHANGED`          | Client-sent price ≠ current price. Include `currentPrice`.                                                                                                |
| 409  | `IDEMPOTENCY_KEY_REUSED` | Same key, different request body.                                                                                                                         |
| 409  | `STATE_CONFLICT`         | Illegal state transition (e.g. refunding a voided sale).                                                                                                  |
| 413  | `PAYLOAD_TOO_LARGE`      | Upload above the configured limit (images 2MB, Excel 10MB).                                                                                               |
| 415  | `UNSUPPORTED_MEDIA_TYPE` | Non-image/non-XLSX upload.                                                                                                                                |
| 422  | `INSUFFICIENT_PAYMENT`   | Cash tendered < total.                                                                                                                                    |
| 422  | `PRODUCT_INACTIVE`       | Attempt to sell an inactive product.                                                                                                                      |
| 422  | `BIZ_RULE_VIOLATION`     | Other domain rule (max discount exceeded, void window passed).                                                                                            |
| 429  | `RATE_LIMITED`           | Include `Retry-After`.                                                                                                                                    |
| 500  | `INTERNAL_ERROR`         | Never leak internals; include `requestId`.                                                                                                                |
| 503  | `SERVICE_UNAVAILABLE`    | DB down. Safe to retry.                                                                                                                                   |

### 8.4 Pagination, filtering, sorting

**Two pagination strategies. Which one applies is per-resource, not global.**

| Strategy                                    | Applies to                                                                          | Why                                                           |
| ------------------------------------------- | ----------------------------------------------------------------------------------- | ------------------------------------------------------------- |
| **Offset** `?page=&perPage=` + `meta.total` | `/products`, `/users`, `/customers`, `/categories`, `/units`, `/expense-categories` | small, slow-changing sets; page numbers are useful to a human |
| **Keyset (cursor)** `?cursor=&limit=`       | `/transactions`, `/audit-logs`, `/cash-sessions`, `/sync/conflicts`                 | append-only and time-ordered                                  |

Offset pagination on an **append-only, time-ordered** table is a correctness bug, not a
preference. A sale inserted while the user is on page 2 shifts every subsequent row by one, so
they see row 41 twice and never see row 80. Implement keyset for those four:

```sql
WHERE (business_date, id) < ($cursor_date, $cursor_id)
ORDER BY business_date DESC, id DESC
LIMIT $limit
```

The opaque `cursor` is a base64url encoding of `(business_date, id)`. Returning `hasMore` and
`nextCursor`; **no** `total` — an exact `COUNT(*)` over a large `transactions` table is itself a
performance problem, and for an append-only feed the total is not a meaningful number anyway.

Common to both:

- Date filters: `?from=YYYY-MM-DD&to=YYYY-MM-DD`, **inclusive both ends**, store timezone,
  applied to `business_date` for transactions (§6.5). Validate `from <= to` else `400`.
- Search: `?search=` → trigram `ILIKE` on `name` and `code` (barcode exact match first).
- Sort: `?sort=name` / `-createdAt`; allow-list per resource. Ignored when a cursor is supplied,
  since a cursor only makes sense with one deterministic order.

### 8.5 Idempotency (MUST for all non-GET)

There are **two distinct mechanisms** that MUST NOT share a key space. Conflating them is a
silent data-loss bug (see the warning below).

#### 8.5.1 Request-level — `Idempotency-Key` header

Header `Idempotency-Key: <uuid>`, scope `(key, endpoint)`. Stores request hash + response.

- Replay, same key + same body → return the stored response and status, plus
  `Idempotency-Replayed: true`.
- Replay, same key + **different** body → `409 IDEMPOTENCY_KEY_REUSED`.
- Rows older than 7 days are swept by a background job.
- Required on: `POST /transactions/checkout`, void, refund, `POST /products/:id/stock-adjust`.
- Optional but recommended on every POST/PATCH/DELETE.

#### 8.5.2 Operation-level — `op_id` (sync)

Within `POST /sync/push` there is no header key. Each operation is deduplicated **inside the
handler** by checking whether its `op_id` (or the target entity `id`) already exists — never via
the `idempotency_keys` table.

⚠️ **Why these must stay separate.** `POST /sync/push` is a single endpoint. If a device
reused its per-op UUID as the `Idempotency-Key` header, a retried push would match the stored
`(key, '/sync/push')` row and return **the first batch's entire response** — for a batch
containing entirely different operations. Rows would be reported `duplicate` that were never seen.

**Therefore:**

| Mechanism       | Key                         | Scope                 | Storage                        |
| --------------- | --------------------------- | --------------------- | ------------------------------ |
| Request-level   | `Idempotency-Key` header    | one HTTP request      | `idempotency_keys` table       |
| Operation-level | `op_id` in the request body | one op within a batch | in-transaction existence check |

A client retrying a failed push MUST generate a **fresh** `Idempotency-Key` per HTTP attempt
while keeping every `op_id` stable. Per-op `duplicate` status in the response (§7.5) is what
makes this safe.

### 8.6 Status code mapping (usecase → HTTP)

Handled centrally in `internal/adapter/http/response`:

| `domain.Err*`                                                                                                                                                                                           | HTTP     |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------- |
| `ErrNotFound`, `ErrForbidden`, `ErrValidation`, `ErrDuplicate`, `ErrInsufficientStock`, `ErrPriceChanged`, `ErrIdempotencyMismatch`, `ErrStateConflict`, `ErrInsufficientPayment`, `ErrInactiveProduct` | per §8.3 |

### 8.7 Headers

| Header                        | Direction | Notes                                                                                                                                                                                      |
| ----------------------------- | --------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `Authorization: Bearer <jwt>` | in        | Required except `/auth/*`, `/healthz`, `/openapi.yaml`                                                                                                                                     |
| `Idempotency-Key`             | in        | §8.5                                                                                                                                                                                       |
| `X-Store-Id`                  | in        | Target store when the user is a member of several. Required on all store-scoped endpoints. Alternative: `/stores/{storeId}/...` path prefix — **pick the header form** to keep URLs short. |
| `X-Device-Id`                 | in        | POS terminal identity; used for sync and invoice blocks                                                                                                                                    |
| `X-Request-Id`                | both      | Echoed or generated (ULID); included in every log line and error body                                                                                                                      |
| `RateLimit-*`                 | out       | —                                                                                                                                                                                          |

---

## 9. Endpoint specification

Roles: **owner** > **admin** > **kasir**. Permission matrix in §9.10.

### 9.1 Auth

| Method | Path                    | Auth   | Notes                                                                                                                                                                                                                  |
| ------ | ----------------------- | ------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| POST   | `/auth/register`        | none   | Creates store + owner in one shot. First-run bootstrap. Body: store name/address/phone/npwp, owner username/email/fullName/password. Returns store + tokens.                                                           |
| POST   | `/auth/login`           | none   | Body `{ username \| email, password, deviceId? }`. → `{ accessToken, refreshToken, expiresIn, user, stores[] }`. Rate-limit 5/min/IP. Always run a dummy bcrypt compare when the user is absent to avoid timing leaks. |
| POST   | `/auth/refresh`         | none   | Body `{ refreshToken }`. Rotates the refresh token; revokes the old one.                                                                                                                                               |
| POST   | `/auth/logout`          | bearer | Revokes the presented refresh token. Idempotent.                                                                                                                                                                       |
| GET    | `/auth/me`              | bearer | → `{ user, memberships: [{ store, role }] }`                                                                                                                                                                           |
| POST   | `/auth/forgot-password` | none   | Always `202` with a generic message, whether or not the email exists.                                                                                                                                                  |
| POST   | `/auth/reset-password`  | none   | Body `{ token, newPassword }`. Token = signed short-lived JWT (`purpose=reset`, 30 min).                                                                                                                               |
| POST   | `/auth/change-password` | bearer | Body `{ currentPassword, newPassword }`. Revokes all other refresh tokens.                                                                                                                                             |

### 9.2 Stores

| Method | Path               | Auth                                      |
| ------ | ------------------ | ----------------------------------------- | --- | ------------------------------------------------------ |
| GET    | `/stores`          | bearer (returns only memberships)         |
| POST   | `/stores`          | super_admin                               |
| GET    | `/stores/:id`      | member                                    |
| PATCH  | `/stores/:id`      | owner/admin                               |
| POST   | `/stores/:id/logo` | owner/admin (multipart, ≤2MB, `image/jpeg | png | svg+xml` — matches the frontend's existing validation) |

Creating a store MUST, in the same transaction, seed `categories`, `units`, `expense_categories`, and `settings` defaults from §5.4.

### 9.3 Users & members

| Method | Path                                          | Auth                                                                                                           |
| ------ | --------------------------------------------- | -------------------------------------------------------------------------------------------------------------- |
| GET    | `/users?storeId=&search=&role=&status=&page=` | owner/admin                                                                                                    |
| POST   | `/users`                                      | owner/admin                                                                                                    |
| GET    | `/users/:id`                                  | self, or owner/admin                                                                                           |
| PATCH  | `/users/:id`                                  | self (name/email/phone only), owner/admin (all)                                                                |
| DELETE | `/users/:id`                                  | owner/admin — soft delete; **MUST** refuse to remove the last active `owner` of a store (`409 STATE_CONFLICT`) |
| POST   | `/users/:id/reset-password`                   | owner/admin — admin sets a new password                                                                        |
| POST   | `/users/:id/memberships`                      | owner/admin — add user to store with role                                                                      |
| PATCH  | `/users/:id/memberships/:storeId`             | owner/admin — change role / activate / deactivate                                                              |
| DELETE | `/users/:id/memberships/:storeId`             | owner/admin                                                                                                    |

`password_hash` MUST NOT appear in any response body. Write a test asserting this.

### 9.4 Categories & units

| Method       | Path              | Auth           |
| ------------ | ----------------- | -------------- |
| GET/POST     | `/categories`     | bearer / admin |
| PATCH/DELETE | `/categories/:id` | admin          |
| GET/POST     | `/units`          | bearer / admin |
| PATCH/DELETE | `/units/:id`      | admin          |

Deleting a category that still has products → `409 STATE_CONFLICT`. Soft-delete only.
`slug` auto-derived from `name` with collision suffix.

### 9.5 Products

| Method | Path                                                                     | Auth   | Notes                                                                                                                                                                           |
| ------ | ------------------------------------------------------------------------ | ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| GET    | `/products?search=&categoryId=&isActive=&lowStock=&page=&perPage=&sort=` | bearer | Response adds computed `isLowStock: boolean`.                                                                                                                                   |
| POST   | `/products`                                                              | kasir+ | Auto `code` if absent.                                                                                                                                                          |
| GET    | `/products/:id`                                                          | bearer |                                                                                                                                                                                 |
| PATCH  | `/products/:id`                                                          | kasir+ | Must **not** accept `stock` — use stock-adjust. Return `400` with `code=VALIDATION_ERROR`, `field=stock` if sent, so the mistake is explicit.                                   |
| DELETE | `/products/:id`                                                          | admin  | Soft delete; `409` if the product is referenced by an **unvoided, unrefunded** transaction? — **No.** Allow it; snapshots keep history correct. Return `{ softDeleted: true }`. |
| POST   | `/products/:id/stock-adjust`                                             | kasir+ | Body `{ type: 'adjustment'\|'opname'\|'initial', targetQty?, delta?, note }`. `note` required. Writes ledger + updates `stock`. Requires `Idempotency-Key`.                     |
| GET    | `/products/low-stock`                                                    | bearer | Items where `stock < min_stock`.                                                                                                                                                |
| GET    | `/products/export?format=xlsx\|csv`                                      | bearer | Honours active filters. XLSX columns MUST match §10.1 exactly.                                                                                                                  |
| POST   | `/products/import`                                                       | admin  | multipart `.xlsx`/`.xls` ≤10MB. Validates every row, inserts valid ones, and returns a per-row report (see §10.2). Idempotent via `Idempotency-Key`.                            |
| GET    | `/products/import-template`                                              | bearer | Streams `template-import-barang.xlsx`.                                                                                                                                          |

### 9.6 Customers

| Method           | Path                       | Auth   |
| ---------------- | -------------------------- | ------ |
| GET              | `/customers?search=&page=` | bearer |
| POST             | `/customers`               | kasir+ |
| GET/PATCH/DELETE | `/customers/:id`           | kasir+ |

### 9.7 Transactions

| Method | Path                                                                                         | Auth                             | Notes                                                                                                                                                        |
| ------ | -------------------------------------------------------------------------------------------- | -------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| POST   | `/transactions/checkout`                                                                     | kasir+                           | §6.1. Requires `Idempotency-Key`.                                                                                                                            |
| GET    | `/transactions?from=&to=&status=&paymentMethod=&invoice=&customerId=&cashierId=&page=&sort=` | bearer                           | Default range: today. Sorted `-createdAt`.                                                                                                                   |
| GET    | `/transactions/:id`                                                                          | bearer                           | Includes `items[]`, `payments`, `stockMovements[]`.                                                                                                          |
| POST   | `/transactions/:id/void`                                                                     | owner/admin, or same-day cashier | §6.2. Requires `Idempotency-Key`.                                                                                                                            |
| POST   | `/transactions/:id/refund`                                                                   | owner/admin                      | §6.2.                                                                                                                                                        |
| GET    | `/transactions/:id/receipt?format=json\|html\|pdf`                                           | bearer                           | v1: `json` (data for the frontend template) and `html` (print-optimised 58/80/88mm page honouring `settings.printer.paper_size`). `pdf` returns `501` in v1. |
| GET    | `/transactions/export?format=xlsx\|csv`                                                      | owner/admin                      | Honours filters.                                                                                                                                             |

Checkout **response** (`201`):

```json
{
  "id": "0198...",
  "invoiceNo": "INV-20261003-0042",
  "storeId": "...",
  "customerId": null,
  "customerName": "Pelanggan Umum",
  "cashierId": "...",
  "cashierName": "Ade Nur Faizal",
  "subtotal": 26000,
  "discountType": "percent",
  "discountValue": 10,
  "discountAmount": 2600,
  "taxEnabled": true,
  "taxRate": 0.11,
  "taxAmount": 2574,
  "total": 25974,
  "paidAmount": 30000,
  "changeAmount": 4026,
  "paymentMethod": "cash",
  "status": "paid",
  "note": "",
  "businessDate": "2026-10-03",
  "isSyncedOffline": false,
  "syncWarning": "",
  "createdAt": "2026-10-03T09:42:11+07:00",
  "items": [
    {
      "id": "...",
      "productId": "...",
      "productCode": "BRG-003",
      "productName": "Ocha 500ml",
      "price": 8000,
      "buyPrice": 4000,
      "qty": 2,
      "lineTotal": 16000,
      "refundedQty": 0
    }
  ]
}
```

### 9.8 Expenses

| Method           | Path                                            | Auth           | Notes                                                                                                                                                                                |
| ---------------- | ----------------------------------------------- | -------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| GET              | `/expenses?from=&to=&categoryId=&search=&page=` | bearer         | Default range: this month.                                                                                                                                                           |
| POST             | `/expenses`                                     | kasir+         | `spent_on` REQUIRED, not in the future (> store "today"), back-dating up to 90 days. `paid_from` REQUIRED (default `external`); `cash` reduces the Z-report expected balance (§6.7). |
| GET/PATCH/DELETE | `/expenses/:id`                                 | kasir+ / admin |                                                                                                                                                                                      |
| POST             | `/expenses/:id/receipt`                         | kasir+         | multipart image ≤2MB.                                                                                                                                                                |
| POST             | `/expenses/import`                              | admin          | Excel, §10.3.                                                                                                                                                                        |
| GET              | `/expenses/export?format=xlsx\|csv`             | owner/admin    |                                                                                                                                                                                      |
| GET              | `/expenses/import-template`                     | bearer         |                                                                                                                                                                                      |
| GET/POST         | `/expense-categories`                           | bearer / admin |                                                                                                                                                                                      |
| PATCH/DELETE     | `/expense-categories/:id`                       | admin          |                                                                                                                                                                                      |

### 9.9 Settings

| Method | Path        | Auth        | Notes                                                                     |
| ------ | ----------- | ----------- | ------------------------------------------------------------------------- |
| GET    | `/settings` | bearer      | Returns `{ store, tax, receipt, printer }`.                               |
| PATCH  | `/settings` | owner/admin | Partial update per group; syncs `stores` columns in the same transaction. |

### 9.10 Reports

All require bearer. All accept `from`/`to` (defaults per §6.4) and honour store timezone.

| Method | Path                                                                       | Returns                                                                                                                                                                                                                       |
| ------ | -------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| GET    | `/reports/dashboard?date=`                                                 | The whole dashboard in one call — `{ summaryCards: { todaySales, todaySalesCount, todayItemsSold, avgTransaction, salesTrendPct, ... }, revenue, netProfit, itemsSold, expenses, recentTransactions[5], lowStockItems[10] }`. |
| GET    | `/reports/sales-trend?days=7\|30\|90`                                      | `[{ date, revenue, expense, transactionCount }]`, gap-filled.                                                                                                                                                                 |
| GET    | `/reports/profit?from=&to=`                                                | `{ revenue, discountTotal, taxTotal, cogs, grossProfit, opex, netProfit, transactionCount, itemsSold, avgTransaction }`                                                                                                       |
| GET    | `/reports/payment-breakdown?from=&to=`                                     | `[{ method, amount, count, percentage }]`                                                                                                                                                                                     |
| GET    | `/reports/expense-breakdown?from=&to=`                                     | `[{ categoryId, categoryName, amount, percentage }]`                                                                                                                                                                          |
| GET    | `/reports/top-products?from=&to=&limit=10`                                 | `[{ productId, code, name, qty, revenue, profit }]`                                                                                                                                                                           |
| GET    | `/reports/cashier-performance?from=&to=`                                   | `[{ cashierId, name, transactionCount, revenue, avgTransaction }]` — owner/admin only                                                                                                                                         |
| GET    | `/reports/inventory-value`                                                 | `{ totalItems, totalValueAtCost, totalValueAtRetail, byCategory[] }`                                                                                                                                                          |
| GET    | `/reports/inventory-alerts`                                                | `{ lowStock[], outOfStock[], oversold[] }` — surfaces §7.7 reconciliation                                                                                                                                                     |
| GET    | `/reports/export?type=profit\|sales\|expenses\|inventory&format=xlsx\|csv` | owner/admin                                                                                                                                                                                                                   |

Every percentage figure MUST be computed server-side. The frontend currently hardcodes them
(§12.5) — that is a bug, not a design choice.

### 9.11 Sync

| Method | Path                              | Auth        | Notes                                                                                                                                  |
| ------ | --------------------------------- | ----------- | -------------------------------------------------------------------------------------------------------------------------------------- |
| POST   | `/sync/devices/register`          | bearer      | Body `{ name, platform, appVersion }` → `{ deviceId }`, idempotent by `(store, name)`.                                                 |
| GET    | `/sync/status`                    | bearer      | `{ serverTime, latestSeq, serverVersion, maintenance }`                                                                                |
| POST   | `/sync/push`                      | bearer      | §7.5. Max 200 ops per request.                                                                                                         |
| GET    | `/sync/changes?since=&limit=`     | bearer      | §7.4.                                                                                                                                  |
| POST   | `/sync/invoice-blocks`            | bearer      | §7.3. Body `{ deviceId, count }` (1–500).                                                                                              |
| POST   | `/sync/invoice-blocks/:id/commit` | bearer      | §7.3 step 5.                                                                                                                           |
| GET    | `/sync/devices`                   | bearer      | Device list with `lastSyncAt`, pending count, `stale` flag, `invoiceBlockRemaining`, `syncBlocked`. Backs the owner console (§7.10.2). |
| POST   | `/sync/devices/:id/block`         | owner/admin | Owner kill switch: `{ reason }` sets `sync_blocked = true`. Device may not open new sales until unblocked.                             |
| POST   | `/sync/devices/:id/unblock`       | owner/admin | Clears `sync_blocked`.                                                                                                                 |
| GET    | `/sync/conflicts?resolved=false`  | owner/admin | Conflict inbox feed for the console (§7.10.2).                                                                                         |
| POST   | `/sync/conflicts/:id/resolve`     | owner/admin | `{ resolution: 'keep_server'\|'keep_local'\|'manual', payload? }`.                                                                     |

### 9.12 Health & meta

`GET /healthz` (liveness, no deps) · `GET /readyz` (pings Postgres) ·
`GET /openapi.yaml` (served statically) · `GET /` (service name + version).

### 9.13 Cash sessions (Z-report)

| Method | Path                             | Auth        | Notes                                                                   |
| ------ | -------------------------------- | ----------- | ----------------------------------------------------------------------- |
| GET    | `/cash-sessions/current`         | bearer      | The store's open session, or `404` if none.                             |
| GET    | `/cash-sessions?from=&to=&page=` | owner/admin | History including `variance`.                                           |
| POST   | `/cash-sessions`                 | kasir+      | `{ openingFloat }`. `409 STATE_CONFLICT` if one is already open (§6.7). |
| GET    | `/cash-sessions/:id`             | bearer      | Includes live `expectedCash`.                                           |
| POST   | `/cash-sessions/:id/close`       | kasir+      | `{ countedCash, countedQris, note }`. Computes `variance`. Idempotent.  |

### 9.14 Audit logs

| Method | Path                                                                 | Auth        | Notes                                                                                                                         |
| ------ | -------------------------------------------------------------------- | ----------- | ----------------------------------------------------------------------------------------------------------------------------- |
| GET    | `/audit-logs?entityType=&entityId=&actorId=&action=&from=&to=&page=` | owner/admin | Read API only. **No UI in v1** — building the endpoint now means the screen is a pure front-end task later, with no backfill. |
| GET    | `/audit-logs/:id`                                                    | owner/admin | Single entry with the field-level diff.                                                                                       |

Retention 24 months (§5.4). Never returns password hashes or token material.

---

## 10. Import / export contracts

### 10.1 Product export columns (must match `BarangStock.tsx` exactly)

`No`, `Kode Barang`, `Nama Barang`, `Kategori`, `Satuan`, `Harga Beli`, `Harga Jual`, `Stok`,
`Minimum Stok`, `Status` (`Aktif`/`Nonaktif`), `Barcode`, `Deskripsi`.

### 10.2 Product import

- Accepts the same headers as §10.1 (header row required; ignore `No`).
- `Kategori`/`Satuan` that don't exist are **created** as new categories/units.
- `Harga Beli`/`Harga Jual`/`Stok` parsed as integers; `"12.000"` and `"Rp 12.000"` are accepted
  (strip non-digits) — the frontend is Indonesian-locale and users will type formatted numbers.
- Blank `Kode Barang` → auto-generate. Duplicate in-file or in-DB → row error.
- Whole file is validated first, then inserted in **one transaction**.
- Response:

```json
{
  "total": 120,
  "success": 117,
  "failed": 3,
  "errors": [
    {
      "row": 42,
      "field": "Harga Jual",
      "message": "harus angka bulat",
      "value": "abc"
    }
  ]
}
```

- Initial stock from an import writes `stock_movements (type='initial')`, never a bare `stock` update.

### 10.3 Expense import

Headers: `Tanggal`, `Jam`, `Kategori`, `Deskripsi`, `Nominal`.
`Tanggal` accepts `DD/MM/YYYY`, `YYYY-MM-DD`; `Jam` is `HH:MM` (optional, default `00:00`).
`Kategori` maps to `expense_categories` slugs, creating unknown ones.
Per-row error report as §10.2.

---

## 11. Non-functional requirements

### 11.1 Performance

| Operation                            | Target (p95)                                       |
| ------------------------------------ | -------------------------------------------------- |
| `POST /transactions/checkout`        | **< 150 ms** (this is the latency a cashier feels) |
| `GET /products` (20 rows, filtered)  | < 100 ms                                           |
| `GET /reports/dashboard`             | < 300 ms                                           |
| `GET /reports/profit` (90-day range) | < 500 ms                                           |
| `POST /sync/push` (200 ops)          | < 2 s                                              |

- **All money math and all report aggregation happen in PostgreSQL**, never by streaming rows into Go
  and summing there. Write real SQL (`generate_series` for gap-filling, `date_trunc` for bucketing,
  `SUM(...) FILTER (WHERE ...)`).
- `pgxpool` defaults are fine for v1; set `MaxConns` from config.
- Add `EXPLAIN (ANALYZE, BUFFERS)` output to the PR for every new report query.

### 11.2 Security

- bcrypt cost 12 for passwords. Minimum length 8. Never log a password or token.
- Access token: JWT HS256 (or RS256 if a separate auth service ever appears), claims
  `sub`, `sid` (store), `role`, `jti`, `iat`, `exp`. TTL 24h (§7.8).
- Refresh token: **opaque** 32-byte random, stored hashed (SHA-256), rotated on use, revocable.
- Middleware chain, in order: `RequestID` → `Logger` (slog JSON) → `gin.Recovery()` → `CORS` →
  `RateLimit` → `Authenticate()` → `RequireStore()` → `RequireRole(...)` → handler.
  Built-in Gin middleware MAY be used for Recovery, Logger-with-skips and gzip; **auth, tenancy and
  rate limiting MUST be hand-written**, because §3 mandates stateless JWT with Postgres-backed
  rotating refresh tokens, which no off-the-shelf Gin middleware implements correctly.
- **Tenant isolation is mandatory:** every query MUST be filtered by the caller's `store_id`.
  This is enforced by making the store id a required parameter of every repository method — no
  repository method may fetch by id alone. Add a test that enumerates repository methods.
- CORS: allow-list of origins from config. Credentials off (bearer tokens, not cookies).
- Rate limits: login 5/min/IP; checkout 600/min/user; reports 60/min/user; sync 120/min/device.
- Upload validation by **magic bytes**, not by client-supplied `Content-Type`.
- Escape/sanitise nothing manually — use parameterised SQL everywhere (sqlc guarantees this).

### 11.3 Observability

- `GET /metrics` in Prometheus text format: request count/duration by route+status,
  DB pool stats, checkout latency histogram, sync push/pull counters, `sync_conflicts` open count.
- Structured logs: `requestId`, `userId`, `storeId`, `deviceId`, `route`, `status`, `durationMs`.
  Checkout MUST log the `transactionId` and `invoiceNo`.
- Never log request bodies on auth endpoints.

### 11.4 Reliability & operations

- Graceful shutdown: 30s drain, in-flight requests finish, then pool closes.
- `POST /sync/push` and checkout MUST be safe to retry (§7.5, §8.5).
- DB connections retried with backoff at boot; the process stays un-ready until connected.
- Docker: multi-stage build, non-root user, distroless or `alpine`.
- `Makefile` targets: `generate` (sqlc + oapi-codegen), `migrate-up`, `migrate-down`,
  `migrate-status`, `run`, `test`, `test-integration`, `lint`, `build`.
- CI: `golangci-lint` + `go vet` + unit tests + integration tests (testcontainers) + `sqlc vet`.

### 11.5 Testing (MUST)

| Level                | Coverage                                                                                                                                                                                                                                  |
| -------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Unit                 | `money` rounding, discount/tax formulas, invoice formatting, permission matrix, timezone bucketing. Table-driven.                                                                                                                         |
| Integration          | Every repository method against real Postgres via testcontainers.                                                                                                                                                                         |
| Usecase              | Checkout happy path; insufficient stock; oversell clamp; duplicate idempotency key; void/refund restoring stock; LWW conflict resolution.                                                                                                 |
| HTTP                 | Every endpoint: status code, auth matrix, validation, error-code shape.                                                                                                                                                                   |
| Invariant            | After a randomised op sequence, assert `products.stock == SUM(stock_movements.qty_delta)` for every product, and `transactions.total == after_discount + tax_amount`.                                                                     |
| **Sync correctness** | **Out-of-order commit:** force txn B (`seq=101`) to commit before txn A (`seq=100`), then assert a device pulling with the cursor-safety lag (§7.4.1) receives **both**. This is the regression test for silent data loss and MUST exist. |
| Concurrency          | Two goroutines checking out overlapping baskets 100× under `READ COMMITTED`; assert zero `40P01` escapes after retry, and `stock_after` matches the ledger every time.                                                                    |
| Rounding             | Table-driven vectors from §5.1, including the half-up cases 101×50%→51 and 1×50%→1 that fail under half-even.                                                                                                                             |
| Idempotency          | Same `Idempotency-Key` + different body → `409`. Retried `/sync/push` with fresh header key but stable `op_id` → already-applied ops return `duplicate`, not re-applied.                                                                  |
| Sync                 | Offline→online convergence: apply N ops out of order, sync, assert server state equals local state.                                                                                                                                       |

---

### 11.6 Client-side data durability (frontend MUST, backend depends on it)

**The governing principle:**

> The local database is a **staging buffer**, not the system of record. The server is.

Therefore local data loss is _recoverable_ — the device re-downloads everything. **The single
exception is a sale taken but not yet synced.** That record exists only on that machine and the
money has already changed hands. Everything else in this section is secondary to protecting the
outbox.

| Risk                        | Reality                                                 | Required mitigation                                                 |
| --------------------------- | ------------------------------------------------------- | ------------------------------------------------------------------- |
| **Unsynced sale lost**      | irrecoverable                                           | atomic outbox write (§7.9), `synchronous = FULL`, retry until acked |
| Browser storage eviction    | Chrome silently drops IndexedDB/OPFS under pressure     | `await navigator.storage?.persist()`                                |
| Multi-tab corruption        | two tabs → duplicate invoice numbers, double-decrement  | `navigator.locks` single-writer (§7.5)                              |
| Crash mid-write             | partial record                                          | IndexedDB transaction atomicity                                     |
| No encryption at rest       | disk file is plaintext on a shared PC                   | optional SQLCipher; else document the risk                          |
| XSS → full compromise       | attacker JS reads the DB **including the access token** | strict CSP, no `dangerouslySetInnerHTML`, sanitise note fields      |
| Device stolen, app unlocked | full access to everything                               | app PIN / screen lock — no DB hardening fixes this                  |

Minimum client configuration:

```js
await navigator.storage?.persist(); // survive eviction
await navigator.locks.request("pos-write", run); // survive multi-tab
```

Write the outbox entry and the optimistic mutation **in one transaction** — never
queue-then-mutate, because a crash between the two loses the sale.

**Threat model.** This is adequate for small retail — theft, casual snooping, accidental loss
— not for a targeted attacker. Agreed residual risks: no encryption at rest by default, and a
compromised browser profile.

---

## 12. Known frontend defects (fix the frontend, not the backend)

These were found while reverse-engineering the client. The backend implements the **correct**
behaviour; the frontend must be changed to match. Each is listed with its file so the follow-up
task is unambiguous.

### 12.1 Checkout discount uses the wrong base

`PaymentModal.tsx`:

```ts
const discountAmount =
  discountType === "%" ? (total + 0) * (discount / 100) : discount;
const subtotal = total + discountAmount - ppn; // reverse-engineered back from total
```

`total` already contains PPN, so the percentage discount is applied to a tax-inclusive figure and
`subtotal` is fabricated by working backwards. **Backend (§6.1) computes from `subtotal`
upwards.** Frontend must send the raw cart and render the server's numbers.

### 12.2 Stock is never validated at checkout

`Kasir.tsx` caps quantity against a `stock` value from a hardcoded array, then
`onSave={(printReceipt) => { /* proses simpan transaksi di sini */ }}` — nothing is saved. The
server re-validates against live stock (§6.1 step 3). The frontend must handle `409 INSUFFICIENT_STOCK`.

### 12.3 "Profit" is not profit

`Laporan.tsx`: `const grossProfit = summary.income - summary.expense;` and `Dashboard.tsx` shows
"Keuntungan Rp 1.275.000". This ignores cost of goods sold entirely, so a store selling items at
cost would appear profitable. True profit requires COGS (§6.4), which is why
`transaction_items.buy_price` is snapshotted.

### 12.4 Payment breakdown conflates count and amount

`ReportData.cash` / `.qris` hold **transaction counts** (e.g. `cash: 3, qris: 2`), yet they feed a
pie chart and a rupiah tooltip. The backend returns `amount` and `count` separately (§9.10).

### 12.5 Dashboard percentages are fabricated

`Dashboard.tsx` hardcodes `trend: "+12,5%"`, `"+8,3%"`, etc., and generates the sales chart with
`Math.random()`. All of these become server-computed (§9.10).

### 12.6 Plaintext password in browser storage

`Login.tsx` → `Session.set({ password, ... })` persists the **plaintext password** in
`sessionStorage`, and `Pengaturan.tsx` renders a `TambahPenggunaData` list with visible
`password: "admin123"`. Replaced by JWT (§9.1); the `password` field disappears from all DTOs.

### 12.7 Invoice numbers collide and are unparseable

`PaymentModal.tsx` uses `INF-${Date.now()}` (note: `INF`, not `INV`, and a raw epoch ms), while
`Dashboard.tsx` uses `INV-20260904-001` and `RiwayatTransaksi.tsx` uses `TRX-2025-002`. Three
incompatible schemes. Standardised on `{prefix}-{period}-{seq}` with server-allocated blocks (§7.3).

### 12.8 Other data-quality issues in the mocks

- `Kasir.tsx` `products` array declares **two items with `id: 8`** (`"Senja"` and `"Roti Bakar
Coklat"`), and their codes collide. Harmless in mocks; fatal with a real unique index.
- Category values are inconsistent between screens: `"Sembako"` appears in `Dashboard.tsx` but not
  in `Kasir.tsx`'s `categoryProducts`.
- Expense categories are inconsistent: `PengeluaranToko.tsx` uses `"Listrik"`, `"Sewa"`,
  `"Operasional"` while `TambahPengeluaran.tsx` uses `listrik`, `sewa_toko`, `operasional`.
  Standardised on slugs (§5.4).

---

## 13. Implementation phases

Deliver in this order. Each phase ends with something runnable and tested.

| Phase                     | Deliverable                                                                                                                                                                                      | Exit criteria                                                                                                                                            |
| ------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **0. Scaffold**           | Module, `cmd/api`, Gin router, config, slog, pgxpool, embedded migrations, `/healthz`, Dockerfile, Makefile, CI, **and `api/openapi.yaml`**                                                      | `/healthz` 200 locally; `docker compose up` works; migrations apply and roll back; **OpenAPI spec validates and covers every endpoint in §9**            |
| **0b. Fixtures**          | `make seed` — one demo store, ~30 products across all categories, users per role, a cash session, and ~90 days of transactions **including deliberate voids, refunds, and offline-synced sales** | `make seed && make run` renders every dashboard and report with non-zero, plausible numbers                                                              |
| **1. Auth & tenancy**     | Migrations for users/stores/store_members/refresh_tokens/devices; login, refresh, logout, me, register, RBAC middleware, tenant-isolation guard                                                  | §9.1–9.3 integration-tested; repository tenant test passes                                                                                               |
| **2. Master data**        | categories, units, products CRUD, image upload, Excel import/export                                                                                                                              | §9.4–9.5 done; stock ledger + invariant test green                                                                                                       |
| **3. Checkout**           | `POST /transactions/checkout` with full §6.1 math, idempotency, receipt data endpoint                                                                                                            | Formula table-driven tests pass; stock invariant holds                                                                                                   |
| **4. Expenses**           | expenses CRUD, categories, `paid_from`, receipt image, Excel import/export                                                                                                                       | §9.8 + §10.3 done                                                                                                                                        |
| **4b. Shift control**     | `cash_sessions`, Z-report open/close, `variance`, `audit_logs` read API                                                                                                                          | §6.7 + §9.13 + §9.14 done; variance matches a hand-computed fixture                                                                                      |
| **5. Reports**            | All §9.10 endpoints as real SQL, gap-filled trend, COGS-aware profit                                                                                                                             | Each query has an `EXPLAIN` in the PR; p95 targets in §11.1 met                                                                                          |
| **6. Sync**               | devices, `server_seq` feed **with cursor safety lag (§7.4.1)**, push/pull, 1000-number invoice blocks, 365-day offline credentials, staleness + kill switch, oversell reconciliation, conflicts  | Offline→online convergence passes; a 5-day-outage fixture lands on the correct `business_date`; **an out-of-order-commit test proves no row is skipped** |
| **7. Settings & polish**  | settings, audit log, metrics, rate limits, OpenAPI polish, seed script                                                                                                                           | `/metrics` scrape works; OpenAPI validates                                                                                                               |
| **8. Frontend migration** | _(separate effort)_ Replace mocks with API calls, delete `Session` password, IndexedDB outbox, Web Locks, `storage.persist()`, PWA, and the §7.10 owner console                                  | Frontend builds and passes a manual offline-sale test plus a two-tab test                                                                                |

**Phase 8 is explicitly a separate PRD.** This document specifies only the backend contract, but
§7.9 and §12 define exactly what the frontend must absorb.

---

## 14. Definition of Done (per endpoint)

An endpoint is done only when all of the following hold:

1. Route registered in `api/openapi.yaml` with full request/response schemas and all error codes.
2. Handler + DTO + validator; no sqlc/pgx import in the handler package. Validation via Gin
   `ShouldBindJSON` + `go-playground/validator` struct tags; the handler extracts
   `c.Request.Context()` first (§4.1.1).
3. Usecase method with domain errors; no HTTP types in the usecase package.
4. Repository interface + Postgres implementation using sqlc-generated queries.
5. `store_id` scoping on every query.
6. Unit tests for the logic and integration tests for the query.
7. Audit log written for every mutating operation.
8. `Idempotency-Key` honoured if it is a POST/PATCH/DELETE.
9. Pagination, filtering, and sorting implemented where it is a collection.
10. Registered in the metrics middleware and visible at `/metrics`.
11. `golangci-lint` and `go vet` clean.
12. OpenAPI spec regenerated and committed; `oapi-codegen` output committed.
13. Any new money arithmetic covered by a §5.1 test vector.
14. Any new stock mutation routes through `StockRepo.ApplyStockChange` (§5.5.1) — verified by grep in review.
15. Any new replicated table has a `server_seq` **and** is covered by the cursor-safety test (§7.4.1).

---

## 15. Decision log

All eight questions previously listed here are now **decided**. Recorded with rationale so a
future reader does not relitigate them.

| #   | Topic                  | Decision                                                                                                                                                            | Where       |
| --- | ---------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------- |
| 1   | Z-report / cash drawer | **In v1.** Owner cannot answer the closing cash question without it, and `variance` is the main anti-theft control. Adds `cash_sessions`, `expenses.paid_from`      | §6.7, §9.13 |
| 2   | Multi-currency         | **IDR-only**, hard constraint. No FX table, no conversion. Future currency must be additive columns, never reinterpreted `bigint`s                                  | §5.1        |
| 3   | Max offline duration   | **No protocol cap.** Block supply is the only hard limit; 365-day device credentials remove the auth cliff. Staleness warnings + owner kill switch                  | §7.8, §7.12 |
| 4   | Invoice numbering      | **Template engine** (`{YYYYMMDD}`, `{seq:4}`, …) with the reset period _derived_ from it. Rejects shape-changing edits                                              | §6.6        |
| 5   | Image hosting          | **`Storage` interface, `local` disk default**, S3 available by env var. Relative keys in the DB so a driver switch needs zero migration                             | §5.4        |
| 6   | QRIS                   | **Static QR in v1.** Dynamic behind `QRISProvider` in v1.1. Offline QRIS uses the static QR and is flagged `qris_offline_unverified`                                | §7.11       |
| 7   | Customer management    | **Schema only, no UI.** `customer_id` is nullable with a name snapshot, so adding real customers later needs no migration. Optional name+phone captured at checkout | §5.4, §9.6  |
| 8   | Audit retention        | **24 months**, field **diffs not snapshots**, backend-only with a read API and no v1 UI                                                                             | §5.4, §9.14 |
| 9   | **Database engine**    | **PostgreSQL 16+**, confirmed. Not migrating to MySQL                                                                                                               | §3, §5.4    |

### 15.1 Bugs this exercise uncovered in the spec itself

| Finding                                                | Impact                                                                                                                                        | Fix                                                                                                  |
| ------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| Reports bucketed on `created_at` (server receipt time) | A sale made offline on 3 Oct and synced on 8 Oct reported under 8 Oct. Over a multi-day outage this mis-dates revenue, tax and daily averages | `transactions.business_date`; all reports rebucket on it (§6.5)                                      |
| Invoice blocks sized at 50                             | Exhausts in half a day on a busy store, silently bricking offline sales                                                                       | Default 1000, proactive top-up below 20 % (§7.3)                                                     |
| Access 24 h + refresh 30 d only                        | A device offline >30 days gets `401` on every sync and is bricked until physical re-auth                                                      | `offline_sync_credentials`, 365 d (§7.8)                                                             |
| No single-writer rule                                  | Two browser tabs → duplicate invoice numbers and double stock decrement, unpreventable server-side since each tab mints its own op id         | Web Lock precondition (§7.5)                                                                         |
| `invoice_reset` stored separately from the format      | Divergence is precisely how duplicate invoice numbers are created                                                                             | Period derived from the template (§6.6)                                                              |
| Concurrency commit race on `nextval('global_seq')`     | Out-of-order commit allows polling devices to skip in-flight transactions with lower sequence numbers                                         | Added safety grace buffer (`created_at < now() - INTERVAL '2s'`) to `/sync/changes` (§7.4)           |
| Daily-reset format vs offline block lifespan           | Daily template (`{YYYYMMDD}`) expires blocks at midnight, conflicting with multi-day offline targets                                          | Recommend monthly/continuous formats or bind offline numbers to block date (§6.6, §7.3)              |
| Stock constraint breaking ledger equality invariant    | Clamping `products.stock` to 0 while ledger holds `-qty` breaks the §5.5 mathematical invariant                                               | Remove `CHECK (stock >= 0)`; allow negative stock in lockstep with ledger (§5.4, §7.7)               |
| Store-wide single open cash session                    | Multiple registers (Kasir 1, Kasir 2) could not operate shifts simultaneously                                                                 | Added `device_id` to `cash_sessions` and unique index scoped to `(store_id, device_id)` (§5.4, §6.7) |
| Missing sync indexes on replicated tables              | Polling `/sync/changes` triggered full table scans on categories, units, customers, expense_categories                                        | Added `CREATE INDEX ... ON (store_id, server_seq)` to all replicated tables (§5.4)                   |
| Hard-delete blocked on `transaction_items` FK          | Product hard-deletion failed default RESTRICT FK constraint despite snapshot intention                                                        | Added `ON DELETE SET NULL` to `transaction_items.product_id` (§5.4)                                  |

### 15.2 What PostgreSQL commits this design to

Confirmed: **PostgreSQL 16+**, no MySQL migration. Four features in this spec are load-bearing
and have **no MySQL 8 equivalent**, so they are now locked in:

| Feature                                        | Used for                                             | MySQL 8 gap if ever revisited                          |
| ---------------------------------------------- | ---------------------------------------------------- | ------------------------------------------------------ |
| `AT TIME ZONE`                                 | business-date derivation and report bucketing (§6.5) | no `timestamptz`; conversion moves into Go             |
| `generate_series`                              | gap-filled sales trend, no chart holes (§9.10)       | recursive CTE, slower                                  |
| **Partial indexes** `WHERE deleted_at IS NULL` | ~15 tables in §5.4                                   | absent — every list query would scan soft-deleted rows |
| `pg_trgm`                                      | product name/code/barcode search (§9.5)              | FULLTEXT with different ranking semantics              |

The partial indexes are the deepest commitment: they are the reason soft delete stays cheap.
Also relied on, though replaceable: `numeric(5,4)` for tax rate, `jsonb` for settings and audit
diffs, `ON CONFLICT`, `COPY` for Excel import, and `LISTEN/NOTIFY`.

None of this affects offline capability, which is entirely client-side.

### 15.3 Still genuinely open

These do **not** block Phases 0–8.

1. **Audit retention confirmation.** 24 months is a judgement call. The permanent financial record
   is `transactions` + `transaction_items`, which are never deleted, so audit history is not
   tax-critical — but confirm with the store's accountant.
2. **QRIS acquirer choice.** v1 needs no decision. For v1.1 dynamic QRIS, the acquirer determines
   MDR rate (~0.3–0.7 %), settlement timing (T+1/T+2) and webhook signature scheme. Verify those
   against current acquirer documentation; they were not confirmed while writing this spec.
3. **App PIN / screen lock.** §11.6 flags that an unlocked stolen device defeats every other
   control. Whether v1 ships an in-app PIN or relies on OS-level locking is undecided.
4. **Invoice template default.** `INV-{YYYYMMDD}-{seq:4}` is the spec default. Confirm it matches
   what the store's accountant expects on printed receipts.
