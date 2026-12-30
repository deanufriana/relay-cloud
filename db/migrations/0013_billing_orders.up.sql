-- 0013_billing_orders — prepaid subscription checkout orders for automated licence renewal.

CREATE TABLE billing_orders (
  id                 uuid        PRIMARY KEY,
  order_code         text        NOT NULL,
  store_id           uuid        NOT NULL REFERENCES stores(id),
  created_by_user_id uuid        NOT NULL REFERENCES users(id),
  plan_code          text        NOT NULL CHECK (plan_code IN ('starter', 'branch')),
  cycle              text        NOT NULL CHECK (cycle IN ('monthly', 'annual')),
  months             integer     NOT NULL CHECK (months > 0 AND months <= 120),
  device_seats       integer     NOT NULL CHECK (device_seats > 0 AND device_seats <= 500),
  amount_idr         bigint      NOT NULL CHECK (amount_idr > 0),
  status             text        NOT NULL CHECK (status IN ('pending', 'paid', 'expired', 'failed', 'refunded')),
  provider           text        NOT NULL DEFAULT 'midtrans',
  provider_ref       text        NOT NULL DEFAULT '',
  payment_type       text        NOT NULL DEFAULT '',
  snap_token         text        NOT NULL DEFAULT '',
  payment_url        text        NOT NULL DEFAULT '',
  paid_at            timestamptz,
  created_at         timestamptz NOT NULL DEFAULT now(),
  updated_at         timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX billing_orders_order_code_key ON billing_orders (order_code);
CREATE INDEX billing_orders_store_created_idx ON billing_orders (store_id, created_at DESC);
