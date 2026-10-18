-- Additive: nothing derives from either column, so dropping them is the whole rollback.
DROP INDEX IF EXISTS idx_stores_created;
ALTER TABLE licenses DROP COLUMN IF EXISTS admin_note;
ALTER TABLE stores DROP COLUMN IF EXISTS registration_source;