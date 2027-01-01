ALTER TABLE users
  ADD COLUMN IF NOT EXISTS email_verified_at timestamptz,
  ALTER COLUMN email SET DEFAULT '';

-- Existing accounts stay accessible without forcing a retroactive email check.
UPDATE users
SET email_verified_at = now()
WHERE email_verified_at IS NULL;

-- Allow multiple staff/kasir accounts without an email address.
DROP INDEX IF EXISTS users_email_key;
CREATE UNIQUE INDEX users_email_key
  ON users (lower(email))
  WHERE deleted_at IS NULL AND email <> '';
