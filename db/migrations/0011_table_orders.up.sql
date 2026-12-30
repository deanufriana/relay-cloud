-- 0011_table_orders — QR table ordering (online mode only).
-- Kept separate from `transactions` until checkout settles payment so the
-- existing money pipeline, stock ledger, receipts, and reports stay untouched.

CREATE TABLE dining_tables (
  id         uuid PRIMARY KEY,
  store_id   uuid NOT NULL REFERENCES stores(id),
  label      text NOT NULL,
  qr_token   text NOT NULL,
  is_active  boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz,
  UNIQUE (store_id, id)
);
CREATE UNIQUE INDEX dining_tables_qr_token_key ON dining_tables (qr_token) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX dining_tables_store_label_key ON dining_tables (store_id, lower(label)) WHERE deleted_at IS NULL;
CREATE INDEX dining_tables_store_idx ON dining_tables (store_id) WHERE deleted_at IS NULL;

CREATE TABLE table_orders (
  id             uuid PRIMARY KEY,
  store_id       uuid NOT NULL REFERENCES stores(id),
  table_id       uuid NOT NULL,
  order_no       text NOT NULL,
  status         text NOT NULL DEFAULT 'pending'
                 CHECK (status IN ('pending','confirmed','ready','paid','cancelled')),
  customer_name  text NOT NULL DEFAULT '',
  note           text NOT NULL DEFAULT '',
  subtotal       bigint NOT NULL DEFAULT 0 CHECK (subtotal >= 0),
  transaction_id uuid,
  created_at     timestamptz NOT NULL DEFAULT now(),
  updated_at     timestamptz NOT NULL DEFAULT now(),
  UNIQUE (store_id, id),
  FOREIGN KEY (store_id, table_id) REFERENCES dining_tables(store_id, id),
  FOREIGN KEY (store_id, transaction_id) REFERENCES transactions(store_id, id) ON DELETE SET NULL (transaction_id)
);
CREATE INDEX table_orders_store_status_idx ON table_orders (store_id, status, created_at DESC);
CREATE INDEX table_orders_store_created_idx ON table_orders (store_id, created_at DESC);
CREATE INDEX table_orders_table_idx ON table_orders (store_id, table_id, created_at DESC);

CREATE TABLE table_order_items (
  id           uuid PRIMARY KEY,
  store_id     uuid NOT NULL REFERENCES stores(id),
  order_id     uuid NOT NULL,
  product_id   uuid,
  product_code text NOT NULL DEFAULT '',
  product_name text NOT NULL,
  price        bigint NOT NULL CHECK (price >= 0),
  qty          integer NOT NULL CHECK (qty > 0),
  note         text NOT NULL DEFAULT '',
  created_at   timestamptz NOT NULL DEFAULT now(),
  FOREIGN KEY (store_id, order_id) REFERENCES table_orders(store_id, id) ON DELETE CASCADE,
  FOREIGN KEY (store_id, product_id) REFERENCES products(store_id, id) ON DELETE SET NULL (product_id)
);
CREATE INDEX table_order_items_order_idx ON table_order_items (order_id);
