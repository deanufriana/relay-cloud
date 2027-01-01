# Tunaique Cloud (`tunaique-cloud`)

Go + PostgreSQL backend (`cmd/`, `internal/`, `db/`) and Vue 3 web portal/landing page (`web/`).
The full backend specification lives in [`docs/PRD-BACKEND.md`](docs/PRD-BACKEND.md); the HTTP
contract lives in [`docs/openapi.yaml`](docs/openapi.yaml) and is served at `GET /openapi.yaml`.
See [`docs/README.md`](docs/README.md) for the index of all docs and their status.

## Status

Phases 0–2 of §13 plus portal-enablement Phases A–D (live signup/trial, Super Admin console API,
reporting, and terminal registration/listing) and Offline Invoice Blocks (§7.3) are implemented.
Phase E (production hardening), customers CRUD (§9.6), and expenses (§9.8) are not built yet.

Open engineering items — coverage strategy, known caveats, security follow-ups, and remaining
export/test gaps — are collected in
[`docs/plan/ENGINEERING-BACKLOG.md`](docs/plan/ENGINEERING-BACKLOG.md).

| Area | State |
| ---- | ----- |
| Schema (27 tables, migrations up/down, embedded) | done |
| sqlc queries + generated code | done |
| Auth: register, login, refresh rotation, logout, me, password flows | done |
| Stores, store profile, invoice-template guards | done |
| Users and store memberships, RBAC | done |
| Health, readiness, metrics, signed media | done |
| Desktop updater: public `latest.json` + immutable versioned artifacts | desktop releases use GitHub Releases (`tunaique-releases`); optional Go `UPDATE_DIR` static route remains off by default |
| Categories and units CRUD (§9.4) | done |
| Products CRUD, low stock, delete, stock ledger (§9.5) | done |
| Stock adjust through the ledger, with idempotency (§9.5) | done |
| XLSX export and per-row import report (§10.1, §10.2) | done |
| Product image upload with magic-byte validation | done (deviation) |
| Checkout: §6.1 money pipeline, one transaction, locked products (§6.1) | done |
| `GET`/`PATCH /settings`, the tax and printer setup screen (§9.9) | done |
| Tax reduced to one knob; rounding expressed as a discount | done (deviation) |
| Business-date resolution with store-timezone bucketing and clamping (§6.5) | done |
| Offline invoice number blocks: allocate & commit with tail reclaim (§7.3) | done |
| Void and partial/full refund, both posting to today (§6.2) | done |
| Transaction list with keyset pagination and XLSX export (§8.4, §9.7) | done |
| Receipt as JSON and printable HTML; PDF deferred (§9.7) | done (deviation) |
| OpenAPI contract covering every §9 endpoint | done (later endpoints marked `x-implementation: phase-N`) |
| **Licensing: trial, tiers, per-terminal seats, signed offline claims, activation keys** | done, `GET /license/status` (carries `mode`: `offline`/`online`), owner-only **redeem**/revoke, super-admin **activate** and `POST /license/keys` minting single-use keys, Ed25519 claim the app verifies with no network. **Never blocks a sale**: it closes management features |
| **Reports (Phase D)** | done: dashboard, sales trend, profit, payment/expense breakdown, top products, cashier/device performance, inventory value/alerts, multi-store dashboard/trend |
| **Sync device registration & listing (§9.11)** | done: `POST /sync/devices/register`, `GET /sync/devices` (full delta sync feed scoped down) |
| **Customers (§9.6)** | **not built**, 4 endpoints, no phase-2/3 exit criterion |
| Expenses (§9.8) | not started (phase 4) |
| Tenant scope: `X-Store-Id` documented on every store-scoped operation, cross-tenant tests | done (portal Phase A) |

## Running it

```bash
cp .env.example .env          # then edit JWT_SECRET
docker compose up --build     # postgres 18 + api on :8080
make seed                     # demo store, four users, two terminals
```

Local Go, no Docker:

```bash
createdb senjapos             # any PostgreSQL 16+
export POSTGRES_USER=pos POSTGRES_PASSWORD=pos POSTGRES_DB=senjapos
make migrate-up
make seed
make run
```

Log in:

```bash
curl -s localhost:8080/api/v1/auth/login -H 'Content-Type: application/json' \
  -d '{"username":"senja.owner","password":"senja1234"}'
```

Seeded accounts are `senja.owner`, `senja.admin`, `senja.kasir`, `senja.kasir2`, all with
password `senja1234`.

## Layout

```
cmd/api          wiring, embedded migrations, graceful shutdown
cmd/grantlicense CLI to grant a store licence directly
cmd/licensekey   CLI to generate Ed25519 licence signing keys
cmd/migrate      explicit up/down/version
cmd/seed         demo data (never transactions: sales must go through checkout)
cmd/superadmin   CLI to grant/revoke super_admin flag on a user
docs/            openapi.yaml (contract), PRDs, design system, backlog
db/migrations    0001_init.up.sql / .down.sql through 0009_*
db/queries       sqlc queries, one file per domain
web/             Tunaique web portal & landing page (Vue 3 + Vite+ + shadcn-vue)
internal/
  adapter/http Gin router, hand-written middleware, DTOs, problem+json
  adapter/postgres sqlc-backed repositories
  domain       entities, error sentinels, RBAC. No http, no pgx
  usecase      business logic. No http types
  repository   interfaces consumed by usecases
  platform/    db, logger, storage, httpx
  pkg/         money, invoice, validation
```

Dependencies point one way: `http handler → usecase → repository interface → postgres → PostgreSQL`.

## Commands

| Target | What it does |
| ------ | ------------ |
| `make generate` | regenerate sqlc code (committed by design) |
| `make verify-sqlc` | fail if the committed sqlc output is stale |
| `make migrate-up` / `migrate-down` / `migrate-status` | migrations |
| `make run` | start the API |
| `make seed` | demo store and users |
| `make test` | unit tests, no database |
| `make test-integration` | repository and HTTP tests against a real PostgreSQL |
| `make test-all` | both of the above |
| `make lint` | `go vet` + golangci-lint; fails if the linter is missing |
| `make tools` | install the pinned `golangci-lint` and `sqlc` (versions pinned in `Makefile`) |
| `make verify` | runs `verify-sqlc`, `lint`, and `test-all` (unit + integration); CI also runs `gofmt -l`, `govulncheck`, and `web_check` (`make web-check` + `make web-build`) |
| `make cover` | combined coverage summary, generated sqlc code excluded |
| `make build` | binaries into `./bin` |
| `make web-dev` | start Tunaique web dev server (proxies `/api` to `:8080`) |
| `make web-mock` | start Tunaique web dev server in mock mode (no DB needed) |
| `make web-check` | web lint/format check, `vue-tsc` type-check, and unit tests |
| `make web-build` | production SSG prerendered web build |

## Rules the code enforces

These are not conventions; each has a test that fails when it is broken.

- **Money is integer rupiah.** `internal/pkg/money` is the only place money arithmetic
  happens, rounding is half-up, and the §5.1 vectors are table-driven, including
  `101 × 50% = 51` and `1 × 50% = 1`, the cases that break under half-even rounding.
  `tax_rate` is carried as basis points and rendered as an exact `numeric(5,4)` string, so
  no float ever enters a money path.
- **Tenancy is in the signature.** `internal/repository/tenant_test.go` enumerates every
  repository method and fails if a store-scoped one has no declared store scope, or if a
  declaration no longer matches the code.
- **Invoices come from a template.** The reset period is derived from the template, never
  stored, and a template change that would re-render issued numbers differently is refused
  with `409 INVOICE_FORMAT_CONFLICT`.
- **Audit entries hold diffs.** Never full row snapshots.
- **Uploads are signed and sandboxed.** Media is served behind a short-lived HMAC URL,
  because `<img src>` cannot send an `Authorization` header. SVG is served as an attachment
  with `Content-Security-Policy: sandbox`, so an uploaded logo cannot execute on the API
  origin.
- **One writer of `products.stock`.** `StockRepo.ApplyStockChange` is the only code that
  writes the column, and it writes the same projected value into
  `stock_movements.stock_after` and `products.stock` so the two cannot drift. `ProductRepo`
  has no stock setter at all, so a bare update cannot be added by accident, and PATCH
  rejects a `stock` field with a 400 naming it.
- **The ledger invariant is tested.** `TestStockInvariantUnderRandomOperations` runs 60
  deterministic pseudo-random operations across 8 products and asserts
  `products.stock == SUM(qty_delta)` for each.
- **Checkout is one transaction, and the lock is inside it.** `TxnRepo.Checkout` takes a
  *pure pricing function* rather than a pre-computed price. It locks the products ascending,
  runs the function against the locked rows, then writes. A caller that priced first would
  have read price and stock outside the transaction, so any edit or sale committing in
  between would be silently written over.
- **The money pipeline is pure and shared.** `money.Price` implements §6.1's ten steps in
  order with no database, no clock and no float, so Phase 6 can replay it for an offline sale
  and cannot drift. `buildCheckoutPlan` wraps it and is unit-tested directly.
- **`business_date` is the store's calendar, not the device's.** A sale at 23:30 WIB belongs
  to that day even though it is already tomorrow in UTC, and a tablet set to the wrong
  timezone cannot move a store's daily totals.
- **Tax has one knob and rounding is a discount.** `tax_rate = 0` is the only way to charge no
  tax, and `rounding_discount` is subtracted after tax so the tax figure on a receipt is the
  real tax. The receipt identity
  `total == subtotal - discountAmount + taxAmount - roundingDiscount` is asserted across a
  sweep of 1,800 combinations.
- **A 5xx says what went wrong in the log.** The access log records the cause and a panic
  records its stack; the response stays masked. Without this, an unattributable
  `cannot scan []uint8` cost hours.

## Deviations from PRD-BACKEND.md

Agreed before implementation, and each one is visible in the code:

| # | PRD | What this repo does | Why |
| - | --- | ------------------- | --- |
| 1 | §5.5.1 clamps oversold stock to 0 | allows negative stock | the clamp breaks the §5.5 invariant that §11.5 tests; §5.5, §7.7 and §15.1 all say allow negative |
| 2 | `transactions` has no `device_id` | column added | §6.7's Z-report filters by it, so without it the variance is uncomputable |
| 3 | 22 tables | 23, adding `transaction_refunds` | §6.2 needs a per-refund record; without one, partial refunds and `adjustments[]` cannot exist |
| 4 | `cash_sessions.device_id` nullable | `NOT NULL` | the `UNIQUE (store_id, device_id) WHERE status='open'` index is a no-op with NULLs |
| 5 | §6.5 rejects business dates older than 90 days | 365 days | a 90-day hard reject silently caps offline duration, contradicting the §7.12 / §15.3 "no protocol cap" decision |
| 6 | §9.11 says invoice blocks are `1–500` | 100–5000, default 1000 | §7.3 and the table CHECK constraint both say 100–5000 |
| 7 | §7.4.1 offers three cursor-safety mechanisms | one time-based grace window (`SYNC_FEED_GRACE`, 60s) | the `server_seq <= since + lag` form is dimensionally wrong, and a lag in sequence numbers is not a lag |
| 8 | `GET /settings` returns four groups | five, adding `offline` | §5.4 defines `offline.*` keys but §9.9 omits them from the response |
| 9 | §9.13 / §9.14 list `page=` for shifts and audit logs | keyset pagination | §8.4 states offset pagination on an append-only, time-ordered table is a correctness bug |
| 10 | §9.5 checkout accepts `tax_enabled?` | ignored; the store's setting wins | a client could otherwise turn off tax on its own sale |
| 11 | §9 has no media endpoint | `GET /media/*path`, signed | §5.4 stores relative keys but defines no way to fetch them, and `<img>` cannot send a bearer token |
| 12 | §14.12 commits oapi-codegen output | hand-written handlers, spec validated in CI | 99 operations of generated server stubs is ceremony with no benefit while the handler shapes are still moving |
| 13 | §5.1 lists `RoundTo(1249, 100) = 1000` | 1200 | the normative formula in the same section gives 1200, and half-up agrees; the table entry is a typo |
| 14 | §9 defines no product-image endpoint | `POST /products/:id/image` added | §1.1 lists image upload as a required capability and products carry `image_url`; without the route the UI cannot photograph a product |
| 15 | §8.5.1 implies idempotency records are found by `(key, endpoint)` | also scoped by `store_id` | `(key, endpoint)` is globally unique, so a tenant presenting another tenant's key would have received that tenant's stored response body |
| 16 | §6.1 step 4 answers 409 for an over-cap discount, but §8.3 has no matching code | 409 with code `BIZ_RULE_VIOLATION` | the status follows §6.1 and the code follows §8.3; §8.3 lists `BIZ_RULE_VIOLATION` as a 422, so the status and the code disagree in the PRD itself |
| 17 | §6.1 step 8 rounds the total with no floor | rounding is skipped below one step, and never lands under the pre-tax amount | rounding a 60-rupiah sale to 100 charges 33 extra and distorts the tax from 7 to 40; rounding a 145-rupiah sale down to 100 undercharges by 45 |
| 18 | §9.7 offers `format=json\|html\|pdf` on the receipt | json and html served; pdf returns `501 NOT_IMPLEMENTED` | §3 defers server-side PDF to v1.1; returning a 200 with a broken file would be worse than saying so |
| 19 | §6.1 step 8 rounds the total and re-derives tax from it | tax is exact; the round-down is an explicit `rounding_discount` line | re-deriving tax means the tax figure is fitted to the total, which distorts it (a 60-rupiah sale charged 100 turned 7 rupiah of tax into 40). Modelling rounding as a discount leaves the tax exact and the receipt identity trivial |
| 20 | §5.4 has `tax_enabled` and `tax_rate` | `tax_rate` only; `0` means no tax | two knobs for one decision is how a store ends up believing tax is off while charging it. Dropped the column in migration `0002` |
| 21 | §9.1 specifies a forgot-password flow | `202` via Resend (`501` when `RESEND_API_KEY` is unset) | Supports optional `locale` (`id`/`en`). Still answers `501` when no mail transport is configured instead of faking a `202`. `dev/reset-link` remains outside production |
| 22 | §9.5 requires `note` on `POST /products/:id/stock-adjust` | `note` is optional | keeps quick stock counts and adjustments low-friction; the movement ledger still records who, when, `type`, and `qty_delta` |

Two more PRD gaps worth naming, resolved rather than ignored:

- **§9 says "Permission matrix in §9.10"** but §9.10 is Reports. The matrix was derived from
  the Auth column of every endpoint table and is pinned in `internal/domain/auth_test.go`.
- **§5.1's `RoundTo` vectors** contradict its own formula; see row 13.
- **§10.1 pins the product export to `BarangStock.tsx` but says nothing about the transaction
  export.** The columns in `internal/usecase/txnexport.go` are this repo's choice; they are
  one row per line item, with the header money repeated, because a sheet that drops line
  items cannot be reconciled against the stock ledger.

## Portal enablement

Phases A (contract and tenant scope), B (live signup and trial), C (Super Admin tenant and licence
management), D (reporting), and Phase E browser-safe refresh cookies (`HttpOnly` `tunaique_refresh` +
double-submit `tunaique_csrf` / `X-CSRF-Token`) are implemented. Remaining hardening items (mail
provider for `/auth/forgot-password` and rollout feature flags) are tracked in
[`docs/plan/ENGINEERING-BACKLOG.md`](docs/plan/ENGINEERING-BACKLOG.md).

Run the back office as a super admin:

    go run ./cmd/superadmin -username <handle> -grant     # applies on that user's next login
    go run ./cmd/superadmin -username <handle> -revoke

Fixed:

- **`POST /users/{id}/reset-password` was wired to the self-service handler**, which also demands
  a reset token the route cannot have, so every admin password reset answered `400 field: token`.
  It now points at `UserHandler.ResetPassword`, and an owner resetting a member works.
- **`X-Store-Id` is now declared in `openapi.yaml`** on all 30 store-scoped operations, as a
  shared `StoreIdHeader` parameter. The router already enforced it; the contract never said so,
  which is exactly what BR-009 and BR-003 complain about.
- **`memberships[].taxRate` returned a float** (`0.11`) while the contract, the store projection
  and the transaction projection all use the exact decimal string. It is now `"0.1100"`, via the
  same `money.FormatRateBP` the store DTO uses.
- **`/auth/me` omitted `user.status`**, so a client could not tell an active account from a
  disabled one. The contract marks the field required; it is now sent.
- **`make test` failed on `TestLoadAcceptsMinimalValidEnv`** because the Makefile includes and
  exports `.env`, leaking a developer's `PORT` into the test process. The test now isolates it.
- **`TestCheckoutHonoursClientClock` only passed when run before 09:00 store-local.** It built the
  offline timestamp as `saleDay.Add(15h)`, which rolls into today once the wall clock passes 09:00.
  It now constructs the timestamp from the date.
- **Product image upload failed with `permission denied`.** The Dockerfile declared
  `VOLUME /app/data/media` without creating it, so Docker made the mountpoint root-owned while the
  process runs as `nonroot`. The directory is now created in the builder stage with uid 65532 and
  copied in with `--chown`.

  Existing deployments keep their root-owned volume: fix it once with
  `docker compose down && docker volume rm server_media`, or
  `docker run --rm -v server_media:/v alpine chown -R 65532:65532 /v`.

### Phase B — live signup and trial

**Public registration was open by accident.** The gate read
`if count > 0 && !AllowWhenNoStores`, which is true for *both* an "operator closed it" deployment
and an "operator said nothing" deployment, so the default fell through and allowed signups
forever. Verified against the running API: a deployment whose `.env` has `ALLOW_REGISTRATION`
commented out accepted a new tenant. The gate is now `count == 0 && AllowWhenNoStores`, which is
what "bootstrap only" means, and `TestRegistrationIsClosedUnlessExplicitlyEnabled` pins both
directions.

- **The trial licence is created inside the registration transaction.** It used to be written
  lazily by the first `GET /license/status` from a terminal, so a signup briefly left a store with
  no entitlement. Now `store.create` and `license.grant` are one commit with the store, its
  defaults and the owner. Exactly 30x24h from `startsAt`, one seat.
- **`POST /auth/register` honours `Idempotency-Key`.** Same key + same body replays; same key +
  different body is `409 IDEMPOTENCY_KEY_REUSED`. That needed migration `0008`:
  `idempotency_keys.store_id` had to become nullable, because a signup has no tenant to scope the
  key with and a zero-uuid write failed the foreign key. The lookup uses
  `IS NOT DISTINCT FROM` for the same reason.
- **`city` and `province`** on stores and on `RegisterRequest` (migration `0007`), nullable and
  un-backfilled. Free text: a province list would need a reference table the portal only displays.
- **`nextStep` on `AuthResult`** (`select_store` | `open_console`), so a client does not infer the
  next step from the store count. Additive, so an older client keeps working.
- **`ALLOW_REGISTRATION` was missing from `docker-compose.yml`.** The api service lists its
  environment explicitly, so an operator's `.env` value never reached the container: the
  documented switch did nothing under `docker compose`. It is listed now.
- **An empty `ALLOW_REGISTRATION=` counts as unset.** Compose and most runtimes deliver an unset
  variable as an empty string, and `os.LookupEnv` said "present", which turned the default
  deployment into *closed outright* — including first-run bootstrap. Only a real value
  (`true`, `false`) is an opinion now.

Not done in Phase B, listed rather than skipped silently: identifier-based rate limiting (the IP
limit on the route already applies), and email verification (there is no mail transport, and the
contract does not claim one).

### Phase C — Super Admin tenant and licence management

**`IsSuperAdmin` was dead code.** The column existed, the domain and every usecase branch on the
flag, and the authentication middleware hardcoded `IsSuperAdmin: false` while the access token
carried no claim for it. `cmd/grantlicense` said so in its own docstring: the super-admin HTTP
path was unwired, so `POST /license/keys` was unreachable in practice. The flag is now a JWT claim
(`sa`) read from `users.is_super_admin` at login, and `/admin/*` is gated on it.

That decision has a stated cost: revoking the flag takes effect on the next login, because a
token already in flight keeps the claim it was minted with. Reading the column per request would
fix that and cost a database round trip on every call.

- **Granting the flag is `go run ./cmd/superadmin -username <handle> -grant|-revoke`.** There is
  deliberately no HTTP route that grants it: the surface it unlocks can read every tenant and
  change every licence.
- **`GET /admin/stores`** is the tenant directory (BR-002): one row with owner, live licence and
  terminal picture, filters for search/licence state/mode/active/sync health/creation date, offset
  pagination capped at 100, ordered `(createdAt DESC, id DESC)`. The aggregates are lateral joins,
  so Postgres runs each once per output row instead of once per candidate before filtering.
  `total` rides along as `count(*) OVER ()`, with a second query only when the page is empty,
  because a window function cannot answer a page with no rows in it and a search matching nothing
  is the common case.
- **Bad filter values are `400`, not an empty page.** A directory that answers "no matches" for a
  typo is a directory an operator cannot trust.
- **`syncStatus=none` is a filter, not just a badge.** A badge a directory cannot filter on is a
  badge nobody can act on.
- **`POST /admin/stores`** provisions a tenant in one transaction: store, owner identity (or an
  existing `ownerId`, attached rather than duplicated), owner membership, store defaults and the
  entitlement. Idempotent through `Idempotency-Key`. No email is sent, because there is no mail
  transport.
- **`PUT`/`POST /admin/stores/{id}/license(+/revoke)`** assign, change and revoke, always audited
  with actor, old and new values. Only the offline tier may be perpetual; an online licence with no
  expiry is a `400`.
- **`license.state` keeps its published value `grace` for a not-yet-started licence, and
  `license.accessStatus` says `scheduled` instead.** The published value reads like a post-expiry
  window and is not one (BR-005); both fields exist so a client can tell them apart, and the UI
  should label from `accessStatus`.
- **`POST /admin/stores/{id}/devices/{deviceId}/release-seat`** frees a seat, revokes the
  terminal's offline credential and leaves the device row alone. It requires a reason *and*
  `confirmPendingDataLoss`, because whatever that till had not uploaded is stranded and only the
  operator can see it on the till. Audited as `license.seat.release`, separately from a sync block.
- **`GET /admin/license-keys`** is key history with no key material: the table stores only the
  hash and the query cannot select it.
- **`meta.total` and `meta.totalPages` are no longer omitted at zero.** An empty list used to
  report no total at all, so a client could not tell "no matches" from "a server that forgot to
  count".

- **Twelve `TestAdmin*` integration cases**: the whole `/admin` surface refused without the claim
  and refused to an ordinary store owner with a valid token for their own shop; the directory shape,
  sort order, filters and redaction; licence-state filtering that agrees with the badge; perpetual
  online refused; revocation requiring a reason and recording actor/old/new; provisioning atomicity
  with rollback on a duplicate username; attaching an existing owner without duplicating the
  identity; provisioning idempotency; the last-active-owner guard; device listing without
  credential material; seat release refusing without confirmation and revoking the terminal's
  credential; and redacted key history.

Added in Phase A:

- **`TestStoreScopedRoutesRejectForeignIDs`** walks every store-scoped route family with a foreign
  UUID and with a foreign `X-Store-Id`, on reads and writes, and then asserts that nothing landed.
  25 cases; `TestTenantIsolation` previously covered only `/stores/{id}` and the header on `/users`.
- **`TestRegistrationProvisionsStoreOwnerAndTrial`**, `TestRegistrationIsIdempotent`,
  `TestRegistrationRollsBackOnFailure` (a duplicate username must leave no store behind),
  `TestRegistrationDoesNotNeedADevice`, and the closed/open cases above.

### Phase D — reporting (BR-007)

The report routes were in the contract marked `phase-5` and had no implementation at all: there
was no handler, no usecase and no query. They are now built, and the arithmetic lives in
`domain.ComputeProfit` so the API, a future CLI and a test cannot drift apart.

- **One place decides what "profit" means.** `grossProfit = (revenue - tax) - cogs`,
  `netProfit = grossProfit - opex`, refunds netting revenue/tax/COGS in the period the money came
  back rather than restating the original sale. Nothing rounds, nothing clamps: a losing period
  reports a loss, because a clamped zero is a number an owner will decide on.
- **Voided sales are excluded everywhere**, not just from the count. Asserted against real
  checkouts and a real void, including in the trend.
- **Timelines are gap-filled.** Every day in the window is a point, including the quiet ones; a
  missing day and a zero day are different things and only one of them is honest. An inverted
  range is a `400` rather than silently swapped ends.
- **"Today" is the store's today**, resolved in the store's timezone. A shop in Bali and a server
  in UTC disagree about the day for eight hours a day.
- **COGS comes from the line-item `buy_price` snapshot**, not the current product row: a product
  repriced today must not rewrite last month's profit.
- **Payment amounts and counts stay separate**, with a derived average on top. The three alert
  families are disjoint: an oversold product is reported as oversold, not also as "low, negative".
- **The multi-store aggregate reads only the caller's active OWNER memberships.** A store id in
  the query is a filter on that list, never a way into it, and the endpoint accepts no store id at
  all.
- **`profit`, `inventory-value`, `cashier-performance`, and `device-performance` require `admin` or `owner` (`adminOnly`).** The other store reports (`dashboard`, `sales-trend`, `payment-breakdown`, `expense-breakdown`, `top-products`, `inventory-alerts`) are open to `kasir`.
- **Two inconsistencies the live run caught.** The dashboard was returning `domain.Transaction`
  directly, which published Go field names (`ID`, `StoreID`, `InvoiceNo`) and internal columns no
  other route exposes; it now re-projects through the same DTOs. And the multi-store rollup
  computed `grossProfit` as `revenue - cogs`, overstating profit by exactly the tax while sitting
  on the same screen as the report that got it right.

Not built in Phase D, listed rather than skipped silently: `GET /reports/export` still returns
the pre-existing implementation for sales and inventory only, and profit/expense export types are
not wired to the new reporting path. No `POST /sync` feed for report updates, and no
representative-size performance test: the queries are bounded single-statement aggregates and the
store sizes available here are one and two shops, so a performance claim would be unfounded.

Added in Phase D:

- **Ten `TestReports*`/`TestProfit*`/`TestInventoryAlerts*` cases**: the profit formula against
  real checkouts, voids out of every report, gap-filled timelines, an inverted range refused,
  payment amount and count kept apart, the three alert buckets disjoint and built from real flows
  rather than hand-edited rows, every report route refusing a foreign store, a suspended
  membership losing its reports, kasir locked out of the ranking/financial reports but not the rest, and
  the multi-store aggregate seeing only owned shops.
- **Domain unit tests** for the formulas themselves: tax is not the shop's money, a refund nets
  what it reversed, a losing period stays negative, an empty period is not a division by zero, the
  gap fill includes quiet days, and "today" follows the store's timezone.

## Not built yet

- **Customers (§9.6)**, four endpoints, schema already present. Not in phase 2's or 3's exit
  criteria, and checkout already accepts a `customerId` and snapshots its name, so the gap
  is only the CRUD screen's own data source.
- **Offline sync (§7)**, scoped down on purpose. The plan is an outbox push plus a full
  catalogue-and-settings snapshot on reconnect. The `server_seq` delta feed, the cursor-safety
  grace windows, invoice-block commit/reclaim, and the conflict-feed endpoint are NOT being
  built: they exist for two-way collaboration between devices, which a single-writer cashier
  terminal does not do.
- **§7.7 oversell on replay, reachable early.** A terminal draining its outbox posts
  `POST /transactions/checkout` with `offlineSync: true`. That sale is applied even when it
  oversells, refusing it would discard a real sale, since the money changed hands at the
  counter, and the row is written with `is_synced_offline` + `sync_warning = 'oversell'` so the
  owner can reconcile it. An online sale keeps the stock guard. The flag is the client's claim
  and cannot be verified server-side, so it is gated on `clientCreatedAt` being present and left
  auditable rather than treated as proof; `MovementOfflineSync` already existed in the stock
  writer and was unreachable, so this needed no new persistence.
- **Phase 4**: expenses (§9.8).