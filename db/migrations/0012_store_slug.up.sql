-- 0012_store_slug — optional custom subdomain slug per store (Feature 2).
-- Unique across active stores when set; NULL means no custom subdomain configured.

ALTER TABLE stores ADD COLUMN slug text;

CREATE UNIQUE INDEX stores_slug_key
  ON stores (lower(slug))
  WHERE slug IS NOT NULL AND deleted_at IS NULL;
