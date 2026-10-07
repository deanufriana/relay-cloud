CREATE TABLE global_products (
  barcode    text PRIMARY KEY,
  name       text NOT NULL,
  code       text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX global_products_name_trgm ON global_products USING gin (name gin_trgm_ops);

-- Backfill from existing non-deleted products that have a barcode
INSERT INTO global_products (barcode, name, code, created_at, updated_at)
SELECT DISTINCT ON (barcode)
  barcode,
  name,
  code,
  created_at,
  updated_at
FROM products
WHERE deleted_at IS NULL AND barcode <> ''
ORDER BY barcode, created_at DESC
ON CONFLICT (barcode) DO NOTHING;
