# Database Refactoring Plan

> **Status:** Implemented (Phases 1–3; optional `audit_logs` partitioning deferred)  
> **Strategy:** In-place updates to baseline migrations (`0001_init`–`0008_idempotency_pre_tenant`) instead of adding a new `0010_*.sql` migration.

---

## 1. Overview & Strategy

This plan covers targeted PostgreSQL schema, index, relational-integrity, and query-layer refactors to improve read/write performance, tighten multi-tenant isolation, and reduce checkout latency.

- **No new migration file:** Because the project has not shipped these baseline changes to a locked production database yet, edits will be applied directly in-place to the existing migration files (`db/migrations/0001_init.{up,down}.sql`, `0002_tax_simplification.up.sql`, `0008_idempotency_pre_tenant.up.sql`) and matching SQL queries in `db/queries/`.
- **Regenerate sqlc:** Any change to `db/migrations/*.up.sql` or `db/queries/*.sql` requires running `make generate` and committing the regenerated `internal/adapter/postgres/dbgen/` files (`make verify-sqlc` enforces this in CI).
- **Repository tests:** If any repository method signature changes (for example adding `storeID` to a method that lacked it), update `internal/repository/tenant_test.go` in the same change.
- **No layer violations:** Keep all batching and SQL logic inside `internal/adapter/postgres/`; `stockRepo` remains the sole writer of `products.stock`.

---

## 2. Frontend & API Impact Matrix

**Summary: No frontend or OpenAPI (`docs/openapi.yaml`) changes are required.** Every item below is internal to PostgreSQL and the Go Postgres adapter layer, and preserves the existing HTTP request/response contracts.

| # | Database / Query Change | API / OpenAPI Impact | Frontend Impact | Notes & Edge Cases |
|---|-------------------------|----------------------|-----------------|--------------------|
| 1 | Add missing indexes (`refresh_tokens.token_hash`, `offline_sync_credentials.token_hash`, `products(store_id, barcode)`, `transaction_refunds(item_id, business_date)`, covering `transaction_items(transaction_id) INCLUDE (qty, buy_price)`) | None | None | Pure read-path speedup. |
| 2 | Fix/remove redundant indexes (`products_low_stock_idx`, drop `transactions_business_date_idx`, scope `products` trigram search by `store_id` + `code`, align `audit_logs` index with keyset cursor & retention sweep) | None | None | Pure write-overhead reduction and query-plan alignment. |
| 3 | Replace `idempotency_keys` PK with `UNIQUE NULLS NOT DISTINCT (store_id, key, endpoint)` | None | None | Eliminates cross-tenant `Idempotency-Key` collisions; pre-tenant `/auth/register` (`store_id IS NULL`) remains properly deduplicated. |
| 4 | Add composite foreign keys `(store_id, id)` on tenant-owned relations | None | None | Valid requests behave identically. Cross-tenant IDs are now rejected at the DB level (`404`/`409`). |
| 5 | Add `store_id` predicates to `GetStockForUpdate`, `SetProductStock`, `IncrementRefundedQty`, and `FindStockInvariantBreaches` subquery | None | None | Defense-in-depth tenant scoping and prevents full-table scans across other stores. |
| 6 | Batch checkout writes (`transaction_items`, `stock_movements`, `products.stock`) inside `stockRepo` / `txnRepo` | None | None | Identical response payload; noticeably lower checkout latency and shorter lock hold times. |
| 7 | Denormalize `items_sold` and `total_cogs` onto `transactions` | None | None | `itemsSold` is already returned in the response DTO; this removes correlated subqueries and `LATERAL` joins in SQL. |
| 8 | Drop unused `transactions.deleted_at`, remove duplicate `transactions_total_non_negative` check, delete dead query `InsertAuditForTransaction` | None | None | Transactions are append-only and never soft-deleted; removes ambiguity and dead generated code. |
| 9 | *(Optional / future)* Monthly range partitioning on `audit_logs(created_at)` | None | None | Requires composite PK `(id, created_at)`. Only needed once table volume grows into millions of rows. |

### Offline / Desktop Client Note

These are **server-side PostgreSQL changes only**. Offline/desktop clients do not need to change their sync payload format, `Idempotency-Key` headers, or local store schema.

---

## 3. Detailed Refactor Plan

### Phase 1 — Indexes, Multi-Tenant Keys & Query Scoping

#### 1.1 Missing Hot-Path Indexes
**Target:** `db/migrations/0001_init.up.sql`

```sql
-- Token refresh & offline sync lookups (currently full table scans)
CREATE UNIQUE INDEX refresh_tokens_token_hash_key
  ON refresh_tokens (token_hash);

CREATE UNIQUE INDEX offline_sync_cred_hash_key
  ON offline_sync_credentials (token_hash) WHERE revoked_at IS NULL;

-- POS barcode scan lookup
CREATE INDEX products_store_barcode_idx
  ON products (store_id, barcode) WHERE deleted_at IS NULL AND barcode <> '';

-- Refund lateral join in reporting queries
CREATE INDEX transaction_refunds_item_date_idx
  ON transaction_refunds (item_id, business_date);

-- Covering index for index-only scans on ListTransactions and sales reports
-- Replaces transaction_items_tx_idx (transaction_id)
CREATE INDEX transaction_items_tx_covering_idx
  ON transaction_items (transaction_id) INCLUDE (qty, buy_price);
```

#### 1.2 Fix Redundant & Misconfigured Indexes
**Target:** `db/migrations/0001_init.up.sql`

- **`products_low_stock_idx`**: Currently identical to `products_store_idx`. Add the low-stock predicate:
  ```sql
  CREATE INDEX products_low_stock_idx
    ON products (store_id, stock)
    WHERE deleted_at IS NULL AND is_active AND stock < min_stock;
  ```
- **`transactions_business_date_idx`**: Drop it — it is a strict prefix of `transactions_keyset_idx (store_id, business_date DESC, id DESC)`.
- **`products_store_name_trgm`**: Enable `btree_gin` and scope trigram search by `store_id` while also covering `code`:
  ```sql
  CREATE EXTENSION IF NOT EXISTS "btree_gin";

  CREATE INDEX products_store_search_trgm
    ON products USING gin (store_id, name gin_trgm_ops, code gin_trgm_ops)
    WHERE deleted_at IS NULL;
  ```
- **`audit_logs` indexes**: Align with keyset pagination `(created_at DESC, id DESC)` and retention sweep (`created_at < $1`):
  ```sql
  CREATE INDEX audit_logs_store_idx
    ON audit_logs (store_id, created_at DESC, id DESC);

  CREATE INDEX audit_logs_created_idx
    ON audit_logs (created_at);
  ```

#### 1.3 Fix `idempotency_keys` Uniqueness for Multi-Tenancy
**Targets:** `db/migrations/0001_init.up.sql`, `db/migrations/0008_idempotency_pre_tenant.up.sql`, `db/queries/idempotency.sql`

PostgreSQL 16+ supports `UNIQUE NULLS NOT DISTINCT`, allowing `store_id` to participate in uniqueness while still deduplicating pre-tenant `/auth/register` calls where `store_id IS NULL`:

```sql
CREATE TABLE idempotency_keys (
  key           text NOT NULL,
  store_id      uuid REFERENCES stores(id),
  endpoint      text NOT NULL,
  request_hash  text NOT NULL,
  status_code   integer NOT NULL,
  response_body jsonb NOT NULL,
  created_at    timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT idempotency_keys_scope_key UNIQUE NULLS NOT DISTINCT (store_id, key, endpoint)
);
```

Update `CreateIdempotencyKey` in `db/queries/idempotency.sql`:
```sql
ON CONFLICT (store_id, key, endpoint) DO NOTHING
```

#### 1.4 Add Missing `store_id` Predicates in Queries
**Targets:** `db/queries/product.sql`, `db/queries/transaction.sql`

- **`GetStockForUpdate`** (`db/queries/product.sql`): add `WHERE store_id = $1 AND id = $2 FOR UPDATE`.
- **`SetProductStock`** (`db/queries/product.sql`): add `WHERE store_id = $1 AND id = $2`.
- **`IncrementRefundedQty`** (`db/queries/transaction.sql`): add `AND store_id = sqlc.arg('store_id')::uuid`.
- **`FindStockInvariantBreaches`** (`db/queries/product.sql`): scope the inner subquery so it does not aggregate every store's movements:
  ```sql
  LEFT JOIN (
    SELECT product_id, sum(qty_delta)::bigint AS total
    FROM stock_movements
    WHERE store_id = sqlc.arg('store_id')
    GROUP BY product_id
  ) mv ON mv.product_id = p.id
  ```

---

### Phase 2 — Checkout Write-Path Batching

**Targets:** `db/queries/transaction.sql`, `db/queries/product.sql`, `internal/adapter/postgres/transaction.go`, `internal/adapter/postgres/stock.go`

A 10-item checkout currently performs ~40+ round-trips inside a single transaction (1 lock query + 10 item inserts + 10× redundant `GetStockForUpdate` + 10 movement inserts + 10 stock updates).

Refactor to ~5 round-trips inside the same atomic transaction:
1. `LockProductsForUpdate` (keeps `ORDER BY id FOR UPDATE` to prevent deadlocks).
2. Run the pure pricing callback `in.Price(locked)` against the locked rows.
3. `NextInvoiceNo` + `CreateTransaction`.
4. Batch-insert `transaction_items` using `UNNEST` (or sqlc `:copyfrom`).
5. Batch-insert `stock_movements` and perform a single bulk `UPDATE products ... FROM unnest(...)` inside `stockRepo` (preserving the single-writer invariant for `products.stock`).
6. Insert the audit log entry.

---

### Phase 3 — Composite Foreign Keys, Rollups & Hygiene

#### 3.1 Composite Foreign Keys `(store_id, id)`
**Target:** `db/migrations/0001_init.up.sql` (and `0003_license.up.sql` if `licenses`/`license_seats` are included)

Add `UNIQUE (store_id, id)` on parent tables and switch child foreign keys to composite FKs so cross-tenant references are impossible at the schema level:

- **Parent tables:** `categories`, `units`, `products`, `customers`, `transactions`, `transaction_items`, `expense_categories`, `devices`, `licenses`.
- **Child references:**
  - `products` → `(store_id, category_id) REFERENCES categories(store_id, id)`, `(store_id, unit_id) REFERENCES units(store_id, id)`
  - `stock_movements` → `(store_id, product_id) REFERENCES products(store_id, id)`, `(store_id, device_id) REFERENCES devices(store_id, id)`
  - `transactions` → `(store_id, customer_id) REFERENCES customers(store_id, id)`, `(store_id, device_id) REFERENCES devices(store_id, id)`
  - `transaction_items` → `(store_id, transaction_id) REFERENCES transactions(store_id, id) ON DELETE CASCADE`, `(store_id, product_id) REFERENCES products(store_id, id) ON DELETE SET NULL` (use `ON DELETE SET NULL (product_id)` in PostgreSQL 15+ so `store_id` is never nulled)
  - `transaction_refunds` → `(store_id, transaction_id) REFERENCES transactions(store_id, id) ON DELETE CASCADE`, `(store_id, item_id) REFERENCES transaction_items(store_id, id) ON DELETE SET NULL (item_id)`
  - `expenses` → `(store_id, category_id) REFERENCES expense_categories(store_id, id)`
  - `license_seats` → `(store_id, license_id) REFERENCES licenses(store_id, id) ON DELETE CASCADE`

#### 3.2 Denormalize Immutable Rollups on `transactions`
**Targets:** `db/migrations/0001_init.up.sql`, `db/queries/transaction.sql`, `db/queries/report.sql`, `internal/adapter/postgres/transaction.go`

Add two immutable columns populated at checkout:
```sql
items_sold integer NOT NULL DEFAULT 0 CHECK (items_sold >= 0),
total_cogs bigint  NOT NULL DEFAULT 0 CHECK (total_cogs >= 0),
```
Because transactions are append-only (voids and refunds never modify line items), this removes the `LEFT JOIN LATERAL` / correlated subquery on `transaction_items` from:
- `ListTransactions` (`db/queries/transaction.sql`)
- `ReportSalesTotals`, `ReportSalesTrend`, `ReportCashierPerformance`, `ReportMultiStoreTotals`, and `ReportDailySalesTotal` (`db/queries/report.sql`)

#### 3.3 Schema & Query Cleanup
**Targets:** `db/migrations/0001_init.up.sql`, `db/migrations/0002_tax_simplification.up.sql`, `db/queries/transaction.sql`, `db/queries/report.sql`

- Drop unused `transactions.deleted_at` (transactions are append-only; reporting queries already ignore it).
- Remove duplicate `transactions_total_non_negative` constraint from `0002_tax_simplification.up.sql` (`0001_init.up.sql` already defines `CHECK (total >= 0)`).
- Delete dead query `InsertAuditForTransaction` (`SELECT 1`) from `db/queries/transaction.sql`.
- Ensure `db/migrations/0001_init.down.sql` drops any newly added extensions/indexes/tables cleanly.

#### 3.4 Optional Future: Partitioning `audit_logs`
When `audit_logs` grows large enough that `DELETE FROM audit_logs WHERE created_at < $1` causes autovacuum/WAL pressure, convert it to monthly range partitioning on `created_at` (PK becomes `(id, created_at)`), turning the 24-month retention sweep into a `DROP TABLE`.

---

## 4. Verification Checklist

Run these steps after implementing the refactor:

1. **Migrations round-trip** (on a fresh/throwaway local DB):
   ```sh
   make migrate-up
   make migrate-down
   make migrate-up
   ```
2. **sqlc code generation & staleness check:**
   ```sh
   make generate
   make verify-sqlc
   ```
3. **Unit & architecture tests** (includes `TestLayeringImports`, `TestTenantRepositoryScope`, and `openapi_test.go`):
   ```sh
   make test
   ```
4. **Lint & full integration verification** (real PostgreSQL via testcontainers or `TEST_DATABASE_URL`):
   ```sh
   make lint
   make test-integration
   # or run everything together:
   make verify
   ```
