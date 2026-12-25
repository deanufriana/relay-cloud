-- Licensing: one licence per store, counted in POS terminals.
--
-- The seat key is the device id the terminal already presents at login, NOT the `devices`
-- table: that table is a server-side terminal registry with no registration endpoint today,
-- so keying seats on it would count terminals nobody has ever told the server about.
--
-- A licence is never enforced by refusing a sale. It gates management features, because a
-- till that stops taking money costs the shop a customer and earns nothing.

CREATE TABLE licenses (
  id           uuid PRIMARY KEY,
  store_id     uuid NOT NULL REFERENCES stores(id),
  -- trial is what a store gets before it pays; standard is the paid plan. Both are the same
  -- machinery, so "upgrade" is a row update rather than a migration.
  plan         text NOT NULL DEFAULT 'trial' CHECK (plan IN ('trial','standard')),
  -- How many terminals this licence covers. One store has many users (§1.2), and users are
  -- not seats: a till with three cashiers is still one till.
  device_seats integer NOT NULL DEFAULT 1 CHECK (device_seats > 0),
  starts_at    timestamptz NOT NULL DEFAULT now(),
  expires_at   timestamptz NOT NULL,
  -- Set by an owner to kill a licence. NULL is the only live value, which is what makes the
  -- partial unique index below possible.
  revoked_at   timestamptz,
  created_at   timestamptz NOT NULL DEFAULT now(),
  updated_at   timestamptz NOT NULL DEFAULT now(),
  deleted_at   timestamptz,
  UNIQUE (store_id, id)
);
-- At most one live licence per store. Two live rows would make "which one am I reading?"
-- a question, and the answer would change with the query plan.
CREATE UNIQUE INDEX licenses_store_live_idx ON licenses (store_id)
  WHERE deleted_at IS NULL AND revoked_at IS NULL;
CREATE INDEX licenses_store_idx ON licenses (store_id) WHERE deleted_at IS NULL;

-- One row per terminal holding a seat. UNIQUE(license_id, device_id) is what makes a seat
-- idempotent: a terminal that checks its licence a thousand times still holds one seat.
CREATE TABLE license_seats (
  id           uuid PRIMARY KEY,
  license_id   uuid NOT NULL,
  store_id     uuid NOT NULL REFERENCES stores(id),
  device_id    uuid NOT NULL,
  first_seen_at timestamptz NOT NULL DEFAULT now(),
  last_seen_at  timestamptz NOT NULL DEFAULT now(),
  -- Releasing a seat frees it without deleting the history of what this terminal sold.
  revoked_at   timestamptz,
  created_at   timestamptz NOT NULL DEFAULT now(),
  updated_at   timestamptz NOT NULL DEFAULT now(),
  FOREIGN KEY (store_id, license_id) REFERENCES licenses(store_id, id) ON DELETE CASCADE
);
CREATE UNIQUE INDEX license_seats_unique_idx ON license_seats (license_id, device_id);
CREATE INDEX license_seats_store_idx ON license_seats (store_id) WHERE revoked_at IS NULL;
