DROP INDEX IF EXISTS users_email_key;
CREATE UNIQUE INDEX users_email_key
  ON users (lower(email))
  WHERE deleted_at IS NULL;

ALTER TABLE users
  DROP COLUMN IF EXISTS email_verified_at;
