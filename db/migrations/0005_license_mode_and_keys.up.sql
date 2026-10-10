-- Licence tier (`mode`) and single-use activation keys.
--
-- `mode` is orthogonal to `plan`: `plan` says trial-vs-paid, `mode` says whether the store's
-- terminals sync to the server at all. An offline store is a paid shop that never pushes; an
-- online store is the subscription, and when it lapses it falls to the offline floor.
ALTER TABLE licenses
  ADD COLUMN mode text NOT NULL DEFAULT 'online' CHECK (mode IN ('offline', 'online'));

-- A single-use activation key. The raw key is never stored, only its SHA-256 hash, so a database
-- leak does not hand out upgrades. A redeemed key is kept, not deleted, so a second attempt is a
-- clear refusal rather than a "not found" that reads like a typo.
CREATE TABLE license_keys (
  id            uuid PRIMARY KEY,
  key_hash      text NOT NULL,
  plan          text NOT NULL DEFAULT 'standard' CHECK (plan IN ('trial', 'standard')),
  mode          text NOT NULL DEFAULT 'online' CHECK (mode IN ('offline', 'online')),
  months        integer NOT NULL DEFAULT 1 CHECK (months > 0),
  device_seats  integer NOT NULL DEFAULT 2 CHECK (device_seats > 0),
  used_at       timestamptz,
  used_store_id uuid REFERENCES stores(id),
  created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX license_keys_hash_idx ON license_keys (key_hash);
