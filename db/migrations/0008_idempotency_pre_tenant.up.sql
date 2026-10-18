-- Public signup has no tenant yet.
--
-- POST /auth/register runs before any store exists, so there is no store_id to scope its
-- Idempotency-Key with. The column was NOT NULL REFERENCES stores(id), which meant a keyed
-- signup failed on the foreign key (and surfaced as 404, because the adapter maps FK
-- violations to NotFound). NULL is the honest value for a pre-tenant operation.
--
-- Scoping is unaffected for every tenant-scoped endpoint: those rows still carry a real
-- store_id, and (key, endpoint) stays the primary key.
ALTER TABLE idempotency_keys ALTER COLUMN store_id DROP NOT NULL;