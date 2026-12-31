ALTER TABLE billing_orders
  ADD COLUMN new_store_name     text,
  ADD COLUMN new_store_timezone text,
  ADD COLUMN created_store_id   uuid REFERENCES stores(id),
  ADD COLUMN is_seat_addon      boolean NOT NULL DEFAULT false;

CREATE TABLE billing_order_items (
  id           uuid        PRIMARY KEY,
  order_id     uuid        NOT NULL REFERENCES billing_orders(id) ON DELETE CASCADE,
  store_id     uuid        NOT NULL REFERENCES stores(id),
  device_seats integer     NOT NULL CHECK (device_seats > 0 AND device_seats <= 500),
  amount_idr   bigint      NOT NULL CHECK (amount_idr > 0),
  created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX billing_order_items_order_idx ON billing_order_items (order_id);
