# AGENTS.md — working guide for coding agents

Go 1.27 + PostgreSQL POS backend (`cmd/`, `internal/`, `db/`) plus the Tunaique web portal and landing page (`web/`, Vue 3 + Vite+ + Tailwind v4 + `shadcn-vue`). Backend is hexagonal: `http handler → usecase → repository interface → postgres`. Money is integer rupiah. Full backend spec in [`docs/PRD-BACKEND.md`](docs/PRD-BACKEND.md).

## Canonical naming glossary

- **Tunaique** is the product brand (Go module is `tunaique-cloud`; legacy DB name `senjapos` stays as-is unless explicitly asked; default `JWT_ISSUER` is `tunaique`).
- **`tunaique-cloud`** is this monorepo (formerly `server`).
- **`web/`** is the Vue 3 web portal & landing page (formerly `apps/web-portal`).
- **`tunaique-app`** is the separate Tauri + React 19 desktop cashier app (formerly `tunaique-pos` / `casier-app`).

## Read before you change anything

| Read                                             | For                                                                                |
| ------------------------------------------------ | ---------------------------------------------------------------------------------- |
| [`README.md`](README.md)                         | The rules the code enforces, and all 22 documented PRD deviations                  |
| [`docs/README.md`](docs/README.md)               | Index of every file in `docs/` with authority level and lifecycle status           |
| [`docs/PRD-BACKEND.md`](docs/PRD-BACKEND.md) §6  | Business rules — normative. Code comments cite `§N.M`, so match that when you edit |
| [`docs/PRD-BACKEND.md`](docs/PRD-BACKEND.md) §14 | Definition of Done, 15 items — the per-endpoint checklist                          |
| [`docs/PRD-BACKEND.md`](docs/PRD-BACKEND.md) §15 | Decision log                                                                       |
| [`docs/openapi.yaml`](docs/openapi.yaml)         | HTTP contract and schema specifications                                            |
| [`.agents/rules/`](.agents/rules)                | Agent rules: Go 1.27 idioms, code organization, clean architecture, `web/` & UI    |

**The PRD wins over your intuition, and the code wins over the PRD where a deviation is registered in the README table.** Don't "fix" a deviation without adding a row and a reason.

### Project rules in `.agents/rules/`

Coding agents must review and strictly follow the workspace rules:

- [`.agents/rules/code-organization.md`](.agents/rules/code-organization.md): Hexagonal architecture, layer boundaries ([`internal/architecture/layering_test.go`](internal/architecture/layering_test.go)), package layout, single composition root ([`internal/app/app.go`](internal/app/app.go)), and testing conventions.
- [`.agents/rules/go.md`](.agents/rules/go.md): Go 1.27 idioms (`encoding/json/v2`, stdlib `"uuid"`, `errors.AsType[T]`, `os.OpenRoot`, `new(v)`, `wg.Go`, `t.Context()`, `testing/synctest`), `log/slog`, and anti-over-engineering guardrails.
- [`.agents/rules/no-backward-compatibility.md`](.agents/rules/no-backward-compatibility.md): No compatibility shims or legacy aliases, strict RFC 7807 `problem+json` contracts, single writers for stock/money, and clean deprecation cleanup.
- [`.agents/rules/ask-before-assuming.md`](.agents/rules/ask-before-assuming.md): Guidance for when to stop and ask vs when to proceed, PRD deviations, financial invariant handling, and verification checklist.
- [`.agents/rules/web-frontend.md`](.agents/rules/web-frontend.md): Vue 3 + Vite+ (`vp`) + `shadcn-vue` conventions, API contract rules, and verification checklist for `web/`.
- [`.agents/rules/frontend-ui.md`](.agents/rules/frontend-ui.md): Component composition, required data view states (loading/error/empty/success), WCAG 2.2 AA accessibility, and `useId()` form patterns for `web/`.

---

## Commands

```sh
make setup              # one-time setup: tools, hooks, web-install, .env, go mod download
make test               # unit only, no DB — run this first, it's fast (<2s)
make test-integration   # real postgres via testcontainers, ~20m
make lint               # go vet + golangci-lint (fails if the linter is missing)
make verify             # verify-sqlc + lint + test-all (run make web-check separately for web/)
make cover              # combined coverage, generated sqlc code excluded
make tools              # install pinned golangci-lint and sqlc
make generate           # regenerate dbgen after editing db/queries/*.sql
make verify-sqlc        # CI's staleness check
make run                # start API server locally
make web-install        # install web/ dependencies via Vite+ (vp)
make web-dev            # start Tunaique web dev server (proxies /api to :8080)
make web-mock           # start Tunaique web dev server in mock mode (no DB needed)
make web-check          # web lint/format, vue-tsc type-check, and unit tests
make web-build          # production SSG prerendered web build
```

`make test` needs no database. `make test-integration` needs Docker, or a `TEST_DATABASE_URL`
pointing at a throwaway database. `make verify` is the one to run before a push.

### Targeted test execution

```sh
go test ./internal/pkg/money/...                            # test money arithmetic & rounding
go test ./internal/architecture/...                         # test layering imports + OpenAPI route parity
go test ./internal/repository/...                           # test repo tenant scope reflection & signatures
go test ./internal/usecase/... -short                       # test usecases without DB
```

---

## Traps

These fail CI or corrupt money. They are not style preferences.

1. **Editing `db/queries/*.sql` requires committing regenerated `dbgen/`.** Generated output is
   committed by design (DoD §14.12). CI runs `sqlc generate` then
   `git diff --exit-code`. Never hand-edit `internal/adapter/postgres/dbgen/` — it says
   `DO NOT EDIT` and golangci-lint skips it, so nothing will catch a manual edit locally.
   Guard: `make verify-sqlc`.

2. **Adding a repository method means editing [`internal/repository/tenant_test.go`](internal/repository/tenant_test.go).** It's a
   reflection-based suite that fails in _both_ directions: a store-scoped method with no
   declared scope, and a declaration that no longer matches the code. It also enforces
   `context.Context` first and `error` last on every repo method.

3. **Every store-scoped repository method takes `storeID` and uses it in the query.** There is
   no `FindByID(id)` without it. A missing `store_id` predicate is a cross-tenant read.

4. **Never let a float touch money.** [`internal/pkg/money`](internal/pkg/money) is the only arithmetic site. Tax
   rates are `int64` basis points (`RateScale = 10_000`). Half-up only — never
   `math.Round`, never banker's rounding. `101 × 50% = 51` and `1 × 50% = 1` are pinned
   because they break under half-even.

5. **The layering rule is enforced by [`internal/architecture/layering_test.go`](internal/architecture/layering_test.go).** No `*gin.Context`
   and no `net/http` or `pgx` type may reach a usecase; `domain`/`usecase`/`repository` may not
   import `internal/adapter` at all, and `internal/adapter/http` may not import `pgx` or
   `internal/adapter/postgres`. `make test` runs it. If you add a layer, add its rule there —
   a lint exclusion will not cover you, because there is deliberately no `depguard` in
   `.golangci.yml` (its rules were tried and never fired on the pinned golangci-lint, so this
   test is the real guard).

6. **An audit-log failure must not roll back an operation that already took money.** Callers
   deliberately discard it (`_ = audit(...)`) — see `usecase/auth.go`, `usecase/stock.go`.
   The one exception is inside the checkout transaction, where nothing has been returned yet,
   so an audit failure _should_ abort the sale.

7. **Only `StockRepo.ApplyStockChange` may write `products.stock`.** `ProductRepo` has no
   stock setter on purpose and `ProductPatch` omits `Stock`. A new stock mutation that writes
   the column directly breaks `products.stock == SUM(stock_movements.qty_delta)`.

8. **Business rules are 409, not 404 or 500.** A missing row that means "illegal state
   transition" must become `StateConflictError`. `adapter/postgres/transaction.go` has the
   re-translation; without it a business rule surfaces as a 500.

9. **`Idempotency-Key`'s `Endpoint` must be the route template** (`"POST /transactions/checkout"`),
   never a path with a concrete id, or one key serves different resources. Keys are scoped
   `(store_id, key, endpoint)` — see deviation #15. A _failed_ operation is not recorded, so
   the client may retry the same key with the same body.

10. **Route order is load-bearing.** In [`internal/adapter/http/router.go`](internal/adapter/http/router.go),
    always register static paths before parameterized ones (e.g., `/products/lookup`, `/low-stock`,
    `/export`, `/import-template`, `/import` before `/products/:id`; `/transactions/checkout` and
    `/export` before `/:id`; `/table-orders/stream` before `/:id/status`). Gin matches in
    registration order.

---

## Load-bearing invariants

Each has a test that fails when broken. Full list in [`README.md#rules-the-code-enforces`](README.md#rules-the-code-enforces).

- `total == subtotal - discount_amount + tax_amount - rounding_discount` — asserted over ~1,800
  combinations **and** enforced as a SQL `CHECK` (`transactions_money_identity`).
- Rounding is a **discount**, never a pipeline stage. Tax stays exact. It only ever rounds
  down, so it cannot overcharge.
- `tax_rate = 0` is the only way to charge no tax. There is deliberately no on/off flag.
- `business_date` is the **store's** calendar day, not the device's. A sale at 23:30 WIB
  belongs to that day. Use `ResolveBusinessDate`; never bucket on `created_at`.
- Checkout is **one transaction with the lock inside it**. `CheckoutInput` carries a
  `Price func([]LockedProduct) (CheckoutPlan, error)` callback, not a precomputed price.
  Pricing outside the lock means a concurrent edit gets silently overwritten.
- Product locks are taken `ORDER BY id ASC` **in SQL**. Sorting in Go still deadlocks.
- Transactions are append-only; a void/refund posts new movements and never rewrites the
  original row's `business_date`.

---

## Error Handling & HTTP Status Translation

Errors from usecases are translated into RFC 7807 `application/problem+json` by `internal/platform/httpx`:

| Domain Sentinel / Error     | HTTP Status                | RFC 7807 Problem Code            | Usage                                               |
| --------------------------- | -------------------------- | -------------------------------- | --------------------------------------------------- |
| `domain.ErrNotFound`        | `404 Not Found`            | `NOT_FOUND`                      | Missing entity for given tenant                     |
| `domain.StateConflictError` | `409 Conflict`             | `STATE_CONFLICT` / specific code | Illegal state transition or concurrent modification |
| `domain.ErrUnauthorized`    | `401 Unauthorized`         | `UNAUTHORIZED`                   | Invalid or expired token                            |
| `domain.ErrForbidden`       | `403 Forbidden`            | `FORBIDDEN`                      | RBAC role lacks permission                          |
| DTO validation error        | `422 Unprocessable Entity` | `VALIDATION_FAILED`              | Payload syntax valid, but field constraints failed  |
| Malformed JSON syntax       | `400 Bad Request`          | `BAD_REQUEST`                    | Unparseable body or invalid types                   |

---

## Adding an endpoint

PRD §14 is the contract; the mechanical path is:

1. **SQL query**: `db/queries/*.sql` $\rightarrow$ `make generate` $\rightarrow$ commit `internal/adapter/postgres/dbgen/`.
2. **Repository interface**: `internal/repository/` + Postgres impl in `internal/adapter/postgres/`, `store_id` scoped. **Update [`tenant_test.go`](internal/repository/tenant_test.go)**.
3. **Usecase method**: `internal/usecase/` — domain errors only, no HTTP types.
4. **Handler + DTO**: `internal/adapter/http/{handler,dto}/`. No `pgx`/`sqlc` import.
5. **Register contract & route**:
   - Register in [`docs/openapi.yaml`](docs/openapi.yaml) **and** `router.go`.
   - The spec half is enforced: `internal/architecture/openapi_test.go` verifies registered routes match the contract.
   - Respect route ordering in `router.go` (static routes before `:id`).
6. **Wire composition root**: Wire it in **[`internal/app/app.go`](internal/app/app.go)**, the single composition root. `cmd/api/main.go` and the integration harness both call `app.Build`, so there is nothing to update twice.
7. **Audit & Idempotency**:
   - Audit row for any mutation (`_ = audit(...)`).
   - `Idempotency-Key` for POST/PATCH/DELETE endpoints.
8. **Verification**: Run `make verify` before pushing — it is `verify-sqlc`, `lint` and the
   integration suite, in CI's order. `make test` alone is the unit half.

---

## Environment

Run `make setup` (or `make hooks`) once after cloning. `make hooks` sets `core.hooksPath` to
`.githooks`, whose `pre-commit` runs `make fmt` (re-staging formatted Go files that were already
staged), `go vet`, `go test -short`, an integration test compile check, `make verify-sqlc`
(when `db/` or `sqlc.yaml` is staged), `golangci-lint`, and `web/` checks (`vp check --fix`,
`type-check`, `vp test --run`) when `web/` files are staged. `core.hooksPath` is per-clone git
config and cannot be committed, which is why it needs one command rather than arriving with the
repo. Bypass with `git commit --no-verify`.

**A missing golangci-lint is now a hard failure, in the hook and in `make lint`.** Both used to
print a note and carry on, which is how the CI lint job stayed red through an entire feature
while every local commit reported "ok". Install the pinned version with `make tools` (it reads
the version in `Makefile`, so local and CI cannot drift). If you would rather not have
the linter locally, do not install the hook: `make hooks` is optional, and CI still enforces it.

Config resolution is **shell export > `.env` > the Makefile `?=` defaults**. The binary
parses `os.Environ()` only — there is no dotenv loader — so `cp .env.example .env` works
_because the Makefile `-include`s it and `export`s every key_. Precedence: `POSTGRES_USER`,
`POSTGRES_PASSWORD`, `POSTGRES_DB`, and `JWT_SECRET` default to `pos`, `pos`, `senjapos`,
and `dev-only-secret-change-me-please-32-chars`, which is why bare `make` works in a
fresh clone with no `.env`. All four are `envRequired` and validated (JWT ≥ 32 chars,
`BCRYPT_COST` 10–15, `ACCESS_TOKEN_TTL` ≥ 12h so an offline shift survives).

Toolchain: Go 1.27+, `sqlc`, and `golangci-lint` (installed in `$(go env GOPATH)/bin` via
`make tools`), plus Node `>=24` and Vite+ (`vp`) for `web/`. Configure local Postgres credentials
in `.env`.

---

## Known dead code

Verified 0 readers by grep as of the simplification pass. Do not wire these up or treat
them as the intended design — they are leftovers, not seams someone will finish:

- **`storage.Storage` has one implementation** (LocalDisk). `Validate` rejects `s3` at boot, so
  the interface is a seam with no second implementation yet. Keep it — the DB stores only a
  relative key, so a driver really would be zero-migration — but the doc comment used to
  claim "two implementations ship" and promise an `s3` driver that does not exist. Fixed;
  if you add one, add `S3_BUCKET`/`S3_REGION` with it.

Config fields that were env-tunable and read by nothing have been **deleted**, not wired:
`MAX_SYNC_OPS`, `MAX_BUSINESS_DATE_AGE_DAYS`, `REPORT_RATE_LIMIT`, `SYNC_RATE_LIMIT`,
`S3_BUCKET`, `S3_REGION`, `SYNC_FEED_GRACE`, `SYNC_CHANGE_LIMIT`, `SYNC_CHANGE_LIMIT_MAX`,
`INVOICE_BLOCK_SIZE`, `INVOICE_BLOCK_SIZE_MIN`, `INVOICE_BLOCK_SIZE_MAX`. If you need one,
add it with the code that consumes it. Note
the business-date window is the usecase constant `usecase.MaxBusinessDateAgeDays` (365),
not config — §6.5's 90 days silently capped offline duration.

QRIS is _not_ dead code and must not be deleted again: it is modelled as
`money.PaymentMethod`, and the static-QR behaviour lives in the checkout pipeline.

`expenses`, `customers`, `invoice_counters`, `number_blocks`, `billing`, and `table_orders` are
all active and queried (not unused stubs). `cash_sessions` was removed during the migration
squash and is out of scope.
