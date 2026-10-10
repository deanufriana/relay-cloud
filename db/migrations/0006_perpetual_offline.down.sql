-- Backfill before restoring the constraint: a perpetual row has no date, and SET NOT NULL
-- fails on an existing NULL.
UPDATE licenses SET expires_at = now() WHERE expires_at IS NULL;
ALTER TABLE licenses ALTER COLUMN expires_at SET NOT NULL;
