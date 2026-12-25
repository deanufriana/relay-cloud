-- 0001_init — full v1 schema (PRD §5.4 + §15.1 corrections).
--
-- Deviations from the PRD DDL, each deliberate:
--   1. `products.stock` has NO `CHECK (stock >= 0)`. §5.5, §7.7 and §15.1 all require
--      negative stock after an offline oversell so that
--      `products.stock == SUM(stock_movements.qty_delta)` holds exactly (§5.5 MUST).
--      §5.5.1's clamp-to-zero snippet was the outlier and is not implemented.
--   2. `transactions.device_id` ADDED. §6.7 computes `expected_cash` per terminal,
--      but the PRD DDL had no such column, making the Z-report uncomputable.
--   3. `transaction_refunds` ADDED (23rd table). §6.2 requires a per-refund record
--      (adjustments[], partial refunds, refunds posted to the CURRENT business_date)
--      with nowhere to live in the original 22-table schema.
--   4. `cash_sessions.device_id` is NOT NULL. A nullable device_id would make
--      `UNIQUE (store_id, device_id) WHERE status='open'` a no-op (NULLs are distinct
--      in Postgres) and re-introduce the multi-open bug §15.1 fixed.
--   5. No `DEFAULT uuidv7()` on any PK: `uuidv7()` only exists in PostgreSQL 18, and
--      §5.0 prefers Go-side generation so offline clients can mint IDs (§7.2).
--   6. `transaction_items.refunded_qty` is in the initial DDL (§6.2 says "add", the
--      PRD DDL omits it).
--   7. Keyset index on transactions is (store_id, business_date DESC, id DESC) to match
--      the cursor predicate in §8.4.

CREATE EXTENSION IF NOT EXISTS "pgcrypto";
CREATE EXTENSION IF NOT EXISTS "pg_trgm";
CREATE EXTENSION IF NOT EXISTS "btree_gin";

-- §7.4: single global ordering sequence for the change feed and shift watermarks.
-- Created first: every replicated table defaults to it.
CREATE SEQUENCE global_seq;

-- ---------------------------------------------------------------- 1. tenancy --

CREATE TABLE stores (
  id                 uuid PRIMARY KEY,
  name               text NOT NULL,
  address            text NOT NULL DEFAULT '',
  phone              text NOT NULL DEFAULT '',
  whatsapp           text NOT NULL DEFAULT '',
  npwp               text NOT NULL DEFAULT '',
  logo_url           text NOT NULL DEFAULT '',
  timezone           text NOT NULL DEFAULT 'Asia/Jakarta',
  currency           char(3) NOT NULL DEFAULT 'IDR',
  tax_enabled        boolean NOT NULL DEFAULT true,
  tax_rate           numeric(5,4) NOT NULL DEFAULT 0.1100 CHECK (tax_rate >= 0 AND tax_rate <= 1),
  price_rounding     integer NOT NULL DEFAULT 0 CHECK (price_rounding IN (0,10,50,100,1000)),
  invoice_format     text NOT NULL DEFAULT 'INV-{YYYYMMDD}-{seq:4}',
  invoice_seq_width  integer NOT NULL DEFAULT 4 CHECK (invoice_seq_width BETWEEN 1 AND 10),
  is_active          boolean NOT NULL DEFAULT true,
  created_at         timestamptz NOT NULL DEFAULT now(),
  updated_at         timestamptz NOT NULL DEFAULT now(),
  deleted_at         timestamptz
);
CREATE INDEX stores_deleted_idx ON stores (deleted_at) WHERE deleted_at IS NOT NULL;

-- `users` is the only business-adjacent table without store_id (§11.2 boundary).
-- password_hash is bcrypt cost 12 and is never returned by any endpoint.
CREATE TABLE users (
  id              uuid PRIMARY KEY,
  username        text NOT NULL,
  email           text NOT NULL,
  full_name       text NOT NULL,
  password_hash   text NOT NULL,
  phone           text NOT NULL DEFAULT '',
  avatar_url      text NOT NULL DEFAULT '',
  is_super_admin  boolean NOT NULL DEFAULT false,
  status          text NOT NULL DEFAULT 'active' CHECK (status IN ('active','inactive')),
  last_login_at   timestamptz,
  created_at      timestamptz NOT NULL DEFAULT now(),
  updated_at      timestamptz NOT NULL DEFAULT now(),
  deleted_at      timestamptz
);
CREATE UNIQUE INDEX users_username_key ON users (lower(username)) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX users_email_key    ON users (lower(email))    WHERE deleted_at IS NULL;

-- The role lives on the join, not on the user (§1.2).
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
CREATE INDEX store_members_user_idx ON store_members (user_id) WHERE deleted_at IS NULL;

-- One row per POS terminal. §5.4 kill switch for pathological outages (§7.12).
CREATE TABLE devices (
  id              uuid PRIMARY KEY,
  store_id        uuid NOT NULL REFERENCES stores(id),
  name            text NOT NULL,
  platform        text NOT NULL DEFAULT 'web' CHECK (platform IN ('web','android','ios','desktop')),
  app_version     text NOT NULL DEFAULT '',
  last_sync_at    timestamptz,
  sync_blocked    boolean NOT NULL DEFAULT false,
  blocked_reason  text NOT NULL DEFAULT '',
  created_at      timestamptz NOT NULL DEFAULT now(),
  updated_at      timestamptz NOT NULL DEFAULT now(),
  deleted_at      timestamptz,
  UNIQUE (store_id, id)
);
CREATE UNIQUE INDEX devices_store_name_key ON devices (store_id, lower(name)) WHERE deleted_at IS NULL;
CREATE INDEX devices_store_idx ON devices (store_id) WHERE deleted_at IS NULL;

-- Opaque token, SHA-256 hashed at rest, rotated on every use (§7.8).
CREATE TABLE refresh_tokens (
  id          uuid PRIMARY KEY,
  user_id     uuid NOT NULL REFERENCES users(id),
  store_id    uuid REFERENCES stores(id),
  device_id   uuid REFERENCES devices(id),
  token_hash  text NOT NULL,
  expires_at  timestamptz NOT NULL,
  revoked_at  timestamptz,
  created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX refresh_tokens_user_idx ON refresh_tokens (user_id) WHERE revoked_at IS NULL;
CREATE INDEX refresh_tokens_device_idx ON refresh_tokens (device_id) WHERE revoked_at IS NULL;
CREATE UNIQUE INDEX refresh_tokens_token_hash_key ON refresh_tokens (token_hash);

-- 365 days, device-bound, /sync/* only (§7.8). Without this a terminal offline >30d
-- is bricked.
CREATE TABLE offline_sync_credentials (
  id            uuid PRIMARY KEY,
  store_id      uuid NOT NULL REFERENCES stores(id),
  device_id     uuid NOT NULL REFERENCES devices(id),
  token_hash    text NOT NULL,
  expires_at    timestamptz NOT NULL,
  revoked_at    timestamptz,
  last_used_at  timestamptz,
  created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX offline_sync_cred_device_key
  ON offline_sync_credentials (device_id) WHERE revoked_at IS NULL;
CREATE UNIQUE INDEX offline_sync_cred_hash_key
  ON offline_sync_credentials (token_hash) WHERE revoked_at IS NULL;

-- ------------------------------------------------------------- 2. catalogue --

CREATE TABLE categories (
  id         uuid PRIMARY KEY,
  store_id   uuid NOT NULL REFERENCES stores(id),
  name       text NOT NULL,
  slug       text NOT NULL,
  is_active  boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz,
  server_seq bigint NOT NULL DEFAULT nextval('global_seq'),
  UNIQUE (store_id, id)
);
CREATE UNIQUE INDEX categories_store_slug_key ON categories (store_id, slug) WHERE deleted_at IS NULL;
CREATE INDEX categories_store_seq_idx ON categories (store_id, server_seq);

CREATE TABLE units (
  id         uuid PRIMARY KEY,
  store_id   uuid NOT NULL REFERENCES stores(id),
  name       text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz,
  server_seq bigint NOT NULL DEFAULT nextval('global_seq'),
  UNIQUE (store_id, id)
);
CREATE UNIQUE INDEX units_store_name_key ON units (store_id, lower(name)) WHERE deleted_at IS NULL;
CREATE INDEX units_store_seq_idx ON units (store_id, server_seq);

CREATE TABLE products (
  id          uuid PRIMARY KEY,
  store_id    uuid NOT NULL REFERENCES stores(id),
  code        text NOT NULL,
  barcode     text NOT NULL DEFAULT '',
  name        text NOT NULL,
  category_id uuid,
  unit_id     uuid,
  buy_price   bigint NOT NULL DEFAULT 0 CHECK (buy_price >= 0),
  sell_price  bigint NOT NULL DEFAULT 0 CHECK (sell_price >= 0),
  -- Cached projection of SUM(stock_movements.qty_delta). Deliberately unconstrained:
  -- negative is legitimate after an offline oversell (§5.5, §7.7).
  stock       integer NOT NULL DEFAULT 0,
  min_stock   integer NOT NULL DEFAULT 0 CHECK (min_stock >= 0),
  is_active   boolean NOT NULL DEFAULT true,
  image_url   text NOT NULL DEFAULT '',
  description text NOT NULL DEFAULT '',
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now(),
  deleted_at  timestamptz,
  server_seq  bigint NOT NULL DEFAULT nextval('global_seq'),
  UNIQUE (store_id, id),
  FOREIGN KEY (store_id, category_id) REFERENCES categories(store_id, id),
  FOREIGN KEY (store_id, unit_id) REFERENCES units(store_id, id)
);
CREATE UNIQUE INDEX products_store_code_key ON products (store_id, lower(code)) WHERE deleted_at IS NULL;
CREATE INDEX products_store_barcode_idx ON products (store_id, barcode) WHERE deleted_at IS NULL AND barcode <> '';
CREATE INDEX products_store_search_trgm ON products USING gin (store_id, name gin_trgm_ops, code gin_trgm_ops) WHERE deleted_at IS NULL;
CREATE INDEX products_store_seq_idx    ON products (store_id, server_seq);
CREATE INDEX products_store_idx        ON products (store_id) WHERE deleted_at IS NULL AND is_active;
CREATE INDEX products_low_stock_idx    ON products (store_id, stock) WHERE deleted_at IS NULL AND is_active AND stock < min_stock;

-- Append-only, commutative ledger. This is what makes out-of-order offline sync safe.
CREATE TABLE stock_movements (
  id                uuid PRIMARY KEY,
  store_id          uuid NOT NULL REFERENCES stores(id),
  product_id        uuid NOT NULL,
  type              text NOT NULL CHECK (type IN
                      ('sale','sale_return','purchase','adjustment','opname','initial','void_restore')),
  qty_delta         integer NOT NULL,
  stock_after       integer NOT NULL,
  ref_type          text NOT NULL DEFAULT '',
  ref_id            uuid,
  note              text NOT NULL DEFAULT '',
  created_by        uuid REFERENCES users(id),
  device_id         uuid,
  client_created_at timestamptz,
  created_at        timestamptz NOT NULL DEFAULT now(),
  server_seq        bigint NOT NULL DEFAULT nextval('global_seq'),
  FOREIGN KEY (store_id, product_id) REFERENCES products(store_id, id),
  FOREIGN KEY (store_id, device_id) REFERENCES devices(store_id, id)
);
CREATE INDEX stock_movements_product_idx ON stock_movements (product_id, created_at DESC);
CREATE INDEX stock_movements_seq_idx      ON stock_movements (store_id, server_seq);
CREATE INDEX stock_movements_ref_idx      ON stock_movements (ref_type, ref_id);

-- ----------------------------------------------------------------- 3. sales --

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
  server_seq bigint NOT NULL DEFAULT nextval('global_seq'),
  UNIQUE (store_id, id)
);
CREATE INDEX customers_store_idx       ON customers (store_id, name);
CREATE INDEX customers_store_seq_idx  ON customers (store_id, server_seq);

CREATE TABLE transactions (
  id               uuid PRIMARY KEY,
  store_id         uuid NOT NULL REFERENCES stores(id),
  invoice_no       text NOT NULL,
  customer_id      uuid,
  customer_name    text NOT NULL DEFAULT 'Pelanggan Umum',
  cashier_id       uuid NOT NULL REFERENCES users(id),
  cashier_name     text NOT NULL,
  -- §6.7: the Z-report brackets expected cash per terminal. Added by this migration.
  device_id        uuid,

  subtotal         bigint NOT NULL CHECK (subtotal >= 0),
  discount_type    text NOT NULL DEFAULT 'percent' CHECK (discount_type IN ('percent','fixed')),
  discount_value   bigint NOT NULL DEFAULT 0 CHECK (discount_value >= 0),
  discount_amount  bigint NOT NULL DEFAULT 0 CHECK (discount_amount >= 0),

  tax_enabled  boolean NOT NULL,
  tax_rate     numeric(5,4) NOT NULL,
  tax_amount   bigint NOT NULL DEFAULT 0 CHECK (tax_amount >= 0),

  total         bigint NOT NULL CHECK (total >= 0),
  paid_amount   bigint NOT NULL CHECK (paid_amount >= 0),
  change_amount bigint NOT NULL DEFAULT 0 CHECK (change_amount >= 0),
  items_sold    integer NOT NULL DEFAULT 0 CHECK (items_sold >= 0),
  total_cogs    bigint NOT NULL DEFAULT 0 CHECK (total_cogs >= 0),

  payment_method text NOT NULL CHECK (payment_method IN ('cash','qris')),
  status         text NOT NULL DEFAULT 'paid'
                 CHECK (status IN ('paid','voided','refunded','partial_refund')),
  note           text NOT NULL DEFAULT '',

  business_date     date NOT NULL,
  client_created_at timestamptz,
  created_at        timestamptz NOT NULL DEFAULT now(),
  updated_at        timestamptz NOT NULL DEFAULT now(),
  server_seq        bigint NOT NULL DEFAULT nextval('global_seq'),

  is_synced_offline boolean NOT NULL DEFAULT false,
  sync_warning      text NOT NULL DEFAULT '',
  UNIQUE (store_id, id),
  FOREIGN KEY (store_id, customer_id) REFERENCES customers(store_id, id),
  FOREIGN KEY (store_id, device_id) REFERENCES devices(store_id, id)
);
CREATE UNIQUE INDEX transactions_store_invoice_key ON transactions (store_id, invoice_no);
CREATE INDEX transactions_store_created_idx ON transactions (store_id, created_at DESC);
-- Keyset cursor predicate from §8.4: (business_date, id) < ($cursor_date, $cursor_id).
CREATE INDEX transactions_keyset_idx ON transactions (store_id, business_date DESC, id DESC);
CREATE INDEX transactions_store_seq_idx    ON transactions (store_id, server_seq);
CREATE INDEX transactions_cashier_idx      ON transactions (store_id, cashier_id, business_date DESC);
-- §6.7 expected_cash lookup: terminal + seq bracket.
CREATE INDEX transactions_device_seq_idx  ON transactions (store_id, device_id, server_seq);

-- Snapshot columns keep a reprinted receipt and last month's profit correct even after
-- the product is edited or hard-deleted (§5.4, §12.3).
CREATE TABLE transaction_items (
  id             uuid PRIMARY KEY,
  store_id       uuid NOT NULL REFERENCES stores(id),
  transaction_id uuid NOT NULL,
  product_id     uuid,
  product_code   text NOT NULL,
  product_name   text NOT NULL,
  price          bigint NOT NULL CHECK (price >= 0),
  buy_price      bigint NOT NULL DEFAULT 0,
  qty            integer NOT NULL CHECK (qty > 0),
  line_total     bigint NOT NULL CHECK (line_total >= 0),
  refunded_qty   integer NOT NULL DEFAULT 0 CHECK (refunded_qty >= 0 AND refunded_qty <= qty),
  created_at     timestamptz NOT NULL DEFAULT now(),
  UNIQUE (store_id, id),
  FOREIGN KEY (store_id, transaction_id) REFERENCES transactions(store_id, id) ON DELETE CASCADE,
  FOREIGN KEY (store_id, product_id) REFERENCES products(store_id, id) ON DELETE SET NULL (product_id)
);
CREATE INDEX transaction_items_tx_covering_idx ON transaction_items (transaction_id) INCLUDE (qty, buy_price);
CREATE INDEX transaction_items_product_idx ON transaction_items (product_id);

-- §6.2: the adjustment posts to the CURRENT business_date and never rewrites the
-- original row, so historical reports stay immutable and the Z-report still sees the
-- cash effect. Added by this migration.
CREATE TABLE transaction_refunds (
  id               uuid PRIMARY KEY,
  store_id         uuid NOT NULL REFERENCES stores(id),
  transaction_id   uuid NOT NULL,
  item_id          uuid,
  product_code     text NOT NULL DEFAULT '',
  qty              integer NOT NULL DEFAULT 0 CHECK (qty >= 0),
  amount           bigint NOT NULL CHECK (amount >= 0),
  tax_amount       bigint NOT NULL DEFAULT 0 CHECK (tax_amount >= 0),
  cogs_amount      bigint NOT NULL DEFAULT 0 CHECK (cogs_amount >= 0),
  is_full          boolean NOT NULL DEFAULT false,
  reason           text NOT NULL DEFAULT '',
  refunded_by      uuid REFERENCES users(id),
  refunded_by_name text NOT NULL DEFAULT '',
  business_date    date NOT NULL,
  created_at       timestamptz NOT NULL DEFAULT now(),
  server_seq       bigint NOT NULL DEFAULT nextval('global_seq'),
  FOREIGN KEY (store_id, transaction_id) REFERENCES transactions(store_id, id) ON DELETE CASCADE,
  FOREIGN KEY (store_id, item_id) REFERENCES transaction_items(store_id, id) ON DELETE SET NULL (item_id)
);
CREATE INDEX transaction_refunds_tx_idx        ON transaction_refunds (transaction_id);
CREATE INDEX transaction_refunds_date_idx      ON transaction_refunds (store_id, business_date DESC);
CREATE INDEX transaction_refunds_item_date_idx ON transaction_refunds (item_id, business_date);

-- -------------------------------------------------------------- 4. expenses --

CREATE TABLE expense_categories (
  id         uuid PRIMARY KEY,
  store_id   uuid NOT NULL REFERENCES stores(id),
  name       text NOT NULL,
  slug       text NOT NULL,
  is_active  boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz,
  server_seq bigint NOT NULL DEFAULT nextval('global_seq'),
  UNIQUE (store_id, id)
);
CREATE UNIQUE INDEX expense_categories_store_slug_key
  ON expense_categories (store_id, slug) WHERE deleted_at IS NULL;
CREATE INDEX expense_categories_store_seq_idx ON expense_categories (store_id, server_seq);

CREATE TABLE expenses (
  id                 uuid PRIMARY KEY,
  store_id           uuid NOT NULL REFERENCES stores(id),
  category_id        uuid,
  category_name      text NOT NULL,
  description        text NOT NULL,
  amount             bigint NOT NULL CHECK (amount > 0),
  spent_on           date NOT NULL,
  -- Whether this leaves the physical drawer. Without it the Z-report is meaningless
  -- by lunchtime (§6.7).
  paid_from          text NOT NULL DEFAULT 'external'
                     CHECK (paid_from IN ('cash','qris','transfer','external')),
  receipt_image_url  text NOT NULL DEFAULT '',
  created_by         uuid REFERENCES users(id),
  created_by_name    text NOT NULL DEFAULT '',
  client_created_at  timestamptz,
  created_at         timestamptz NOT NULL DEFAULT now(),
  updated_at         timestamptz NOT NULL DEFAULT now(),
  deleted_at         timestamptz,
  server_seq         bigint NOT NULL DEFAULT nextval('global_seq'),
  FOREIGN KEY (store_id, category_id) REFERENCES expense_categories(store_id, id)
);
CREATE INDEX expenses_store_date_idx ON expenses (store_id, spent_on DESC);
CREATE INDEX expenses_store_seq_idx  ON expenses (store_id, server_seq);
CREATE INDEX expenses_cash_idx       ON expenses (store_id, paid_from, spent_on)
  WHERE paid_from = 'cash';

-- ------------------------------------------------------------- 5. platform --

-- Stores columns are the single source of truth for tax_*, price_rounding,
-- invoice_format, invoice_seq_width and store identity (§5.4). Nothing here may
-- duplicate them.
CREATE TABLE settings (
  id         uuid PRIMARY KEY,
  store_id   uuid NOT NULL REFERENCES stores(id),
  group_name text NOT NULL CHECK (group_name IN ('tax','receipt','printer','offline')),
  key        text NOT NULL,
  value      jsonb NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (store_id, group_name, key)
);

-- Reset period is DERIVED from invoice_format (§6.6); storing it separately is how
-- duplicate invoice numbers get created.
CREATE TABLE invoice_counters (
  store_id    uuid NOT NULL REFERENCES stores(id),
  period_key  text NOT NULL,
  prefix      text NOT NULL,
  last_number bigint NOT NULL DEFAULT 0,
  updated_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (store_id, period_key, prefix)
);

-- §7.3: the only hard bound on offline operation is how many numbers a device holds.
CREATE TABLE number_blocks (
  id          uuid PRIMARY KEY,
  store_id    uuid NOT NULL REFERENCES stores(id),
  device_id   uuid NOT NULL REFERENCES devices(id),
  period_key  text NOT NULL,
  prefix      text NOT NULL,
  start_no    bigint NOT NULL,
  end_no      bigint NOT NULL,
  block_size  integer NOT NULL DEFAULT 1000 CHECK (block_size BETWEEN 100 AND 5000),
  used_count  bigint NOT NULL DEFAULT 0,
  created_at  timestamptz NOT NULL DEFAULT now(),
  committed_at timestamptz
);
CREATE UNIQUE INDEX number_blocks_no_overlap
  ON number_blocks (store_id, period_key, prefix, start_no);
CREATE INDEX number_blocks_device_idx ON number_blocks (device_id) WHERE committed_at IS NULL;

-- §6.7 shift control. One open session per terminal allows Kasir 1 and Kasir 2 to run
-- concurrent shifts.
CREATE TABLE cash_sessions (
  id            uuid PRIMARY KEY,
  store_id      uuid NOT NULL REFERENCES stores(id),
  device_id     uuid NOT NULL REFERENCES devices(id),
  opened_by     uuid NOT NULL REFERENCES users(id),
  opened_at     timestamptz NOT NULL,
  opening_float bigint NOT NULL DEFAULT 0 CHECK (opening_float >= 0),
  closed_by     uuid REFERENCES users(id),
  closed_at     timestamptz,
  counted_cash  bigint CHECK (counted_cash >= 0),
  counted_qris  bigint CHECK (counted_qris >= 0),
  expected_cash bigint,
  expected_qris bigint,
  variance      bigint,
  status        text NOT NULL DEFAULT 'open' CHECK (status IN ('open','closed')),
  note          text NOT NULL DEFAULT '',
  open_seq      bigint NOT NULL DEFAULT nextval('global_seq'),
  close_seq     bigint,
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX cash_sessions_one_open
  ON cash_sessions (store_id, device_id) WHERE status = 'open';
CREATE INDEX cash_sessions_store_date_idx ON cash_sessions (store_id, opened_at DESC);

-- §8.5.1 request-level idempotency. Deliberately does NOT share a key space with
-- sync op_id (§8.5.2).
CREATE TABLE idempotency_keys (
  key           text NOT NULL,
  store_id      uuid NOT NULL REFERENCES stores(id),
  endpoint      text NOT NULL,
  request_hash  text NOT NULL,
  status_code   integer NOT NULL,
  response_body jsonb NOT NULL,
  created_at    timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT idempotency_keys_scope_key UNIQUE NULLS NOT DISTINCT (store_id, key, endpoint)
);
CREATE INDEX idempotency_keys_created_idx ON idempotency_keys (created_at);
CREATE INDEX idempotency_keys_store_idx   ON idempotency_keys (store_id, created_at DESC);

CREATE TABLE sync_conflicts (
  id             uuid PRIMARY KEY,
  store_id       uuid NOT NULL REFERENCES stores(id),
  entity_type    text NOT NULL,
  entity_id      uuid NOT NULL,
  reason         text NOT NULL CHECK (reason IN
                   ('stale_update','deleted_remotely','oversell','validation')),
  local_payload  jsonb NOT NULL,
  remote_payload jsonb NOT NULL,
  resolved_at    timestamptz,
  resolved_by    uuid REFERENCES users(id),
  created_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX sync_conflicts_open_idx ON sync_conflicts (store_id) WHERE resolved_at IS NULL;

-- 24-month retention, field DIFFS not row snapshots (§5.4).
CREATE TABLE audit_logs (
  id          uuid PRIMARY KEY,
  store_id    uuid REFERENCES stores(id),
  actor_id    uuid REFERENCES users(id),
  action      text NOT NULL,
  entity_type text NOT NULL,
  entity_id   uuid,
  before_data jsonb,
  after_data  jsonb,
  ip_address  inet,
  user_agent  text NOT NULL DEFAULT '',
  created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX audit_logs_store_idx ON audit_logs (store_id, created_at DESC, id DESC);
CREATE INDEX audit_logs_entity_idx ON audit_logs (entity_type, entity_id, created_at DESC);
CREATE INDEX audit_logs_created_idx ON audit_logs (created_at);