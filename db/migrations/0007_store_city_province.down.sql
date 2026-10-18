-- Additive migration: dropping the columns is enough to reverse it. Nothing is derived from
-- them, so there is no data to preserve and no backfill to undo.
DROP INDEX IF EXISTS idx_stores_province;
ALTER TABLE stores DROP COLUMN IF EXISTS city;
ALTER TABLE stores DROP COLUMN IF EXISTS province;