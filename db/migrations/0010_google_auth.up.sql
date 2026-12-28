-- 0010_google_auth — optional Google OIDC subject binding on users.
-- Partial unique index permits multiple NULLs (password-only users) and re-use after soft delete.

ALTER TABLE users
  ADD COLUMN google_sub text;

CREATE UNIQUE INDEX users_google_sub_key
  ON users (google_sub)
  WHERE google_sub IS NOT NULL AND deleted_at IS NULL;
