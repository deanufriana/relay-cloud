-- Pre-tenant rows (public signup) have no store to point at, so they go first; the
-- constraint cannot be restored while a NULL remains.
DELETE FROM idempotency_keys WHERE store_id IS NULL;
ALTER TABLE idempotency_keys ALTER COLUMN store_id SET NOT NULL;