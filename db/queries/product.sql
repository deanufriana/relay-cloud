-- Products (§9.5) and the stock ledger (§5.5).

-- name: CreateProduct :one
INSERT INTO products (
  id, store_id, code, barcode, name, category_id, unit_id,
  buy_price, sell_price, stock, min_stock, is_active, image_url, description
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14
)
RETURNING *;

-- name: GetProduct :one
SELECT * FROM products
WHERE store_id = $1 AND id = $2 AND deleted_at IS NULL;

-- name: GetProductByCode :one
SELECT * FROM products
WHERE store_id = $1 AND lower(code) = lower($2) AND deleted_at IS NULL;

-- name: GetProductByBarcode :one
SELECT * FROM products
WHERE store_id = $1 AND barcode = $2 AND barcode <> '' AND deleted_at IS NULL;

-- §6.3: when the client omits the code the server generates BRG-%03d from this count and
-- retries on a unique violation.
-- name: CountProductCodes :one
SELECT count(*) FROM products WHERE store_id = $1 AND deleted_at IS NULL;

-- is_low_stock is computed here rather than in Go, so the list response needs no second
-- pass and the index on (store_id) WHERE deleted_at IS NULL AND is_active can serve it.
-- name: ListProducts :many
SELECT p.*, (p.stock < p.min_stock) AS is_low_stock,
  c.name AS category_name, c.slug AS category_slug,
  u.name AS unit_name
FROM products p
LEFT JOIN categories c ON c.id = p.category_id
LEFT JOIN units u ON u.id = p.unit_id
WHERE p.store_id = sqlc.arg('store_id') AND p.deleted_at IS NULL
  AND (sqlc.narg('category_id')::uuid IS NULL OR p.category_id = sqlc.narg('category_id')::uuid)
  AND (sqlc.narg('is_active')::boolean IS NULL OR p.is_active = sqlc.narg('is_active')::boolean)
  AND (sqlc.narg('low_stock')::boolean IS NULL
       OR (p.stock < p.min_stock) = sqlc.narg('low_stock')::boolean)
  AND (
    sqlc.narg('search')::text IS NULL
    OR p.barcode = sqlc.narg('search')::text
    OR p.code ILIKE '%' || sqlc.narg('search')::text || '%'
    OR p.name ILIKE '%' || sqlc.narg('search')::text || '%'
  )
ORDER BY
  -- Allow-listed sort (§8.4); anything unknown falls back to name.
  CASE WHEN sqlc.arg('sort')::text = '-createdAt' THEN p.created_at END DESC,
  CASE WHEN sqlc.arg('sort')::text = 'createdAt'  THEN p.created_at END ASC,
  CASE WHEN sqlc.arg('sort')::text = 'stock'      THEN p.stock      END ASC,
  CASE WHEN sqlc.arg('sort')::text = '-stock'     THEN p.stock      END DESC,
  CASE WHEN sqlc.arg('sort')::text = 'sellPrice'  THEN p.sell_price END ASC,
  CASE WHEN sqlc.arg('sort')::text = '-sellPrice' THEN p.sell_price END DESC,
  CASE WHEN sqlc.arg('sort')::text = 'code'       THEN p.code       END ASC,
  p.name ASC, p.id ASC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: CountProductsFiltered :one
SELECT count(*)
FROM products p
WHERE p.store_id = sqlc.arg('store_id') AND p.deleted_at IS NULL
  AND (sqlc.narg('category_id')::uuid IS NULL OR p.category_id = sqlc.narg('category_id')::uuid)
  AND (sqlc.narg('is_active')::boolean IS NULL OR p.is_active = sqlc.narg('is_active')::boolean)
  AND (sqlc.narg('low_stock')::boolean IS NULL
       OR (p.stock < p.min_stock) = sqlc.narg('low_stock')::boolean)
  AND (
    sqlc.narg('search')::text IS NULL
    OR p.barcode = sqlc.narg('search')::text
    OR p.code ILIKE '%' || sqlc.narg('search')::text || '%'
    OR p.name ILIKE '%' || sqlc.narg('search')::text || '%'
  );

-- name: ListLowStockProducts :many
SELECT p.*, (p.stock < p.min_stock) AS is_low_stock,
  c.name AS category_name, u.name AS unit_name
FROM products p
LEFT JOIN categories c ON c.id = p.category_id
LEFT JOIN units u ON u.id = p.unit_id
WHERE p.store_id = sqlc.arg('store_id') AND p.deleted_at IS NULL AND p.is_active
  AND p.stock < p.min_stock
ORDER BY (p.min_stock - p.stock) DESC, p.name
LIMIT sqlc.arg('limit');

-- name: UpdateProduct :one
-- NOTE: there is deliberately no `stock` parameter. Stock moves only through the
-- ledger (§5.5), so this query physically cannot write it (§9.5).
UPDATE products SET
  code        = COALESCE(sqlc.narg('code'), code),
  barcode     = COALESCE(sqlc.narg('barcode'), barcode),
  name        = COALESCE(sqlc.narg('name'), name),
  category_id = CASE WHEN sqlc.narg('set_category')::boolean THEN sqlc.narg('category_id')::uuid ELSE category_id END,
  unit_id     = CASE WHEN sqlc.narg('set_unit')::boolean     THEN sqlc.narg('unit_id')::uuid     ELSE unit_id     END,
  buy_price   = COALESCE(sqlc.narg('buy_price'), buy_price),
  sell_price  = COALESCE(sqlc.narg('sell_price'), sell_price),
  min_stock   = COALESCE(sqlc.narg('min_stock'), min_stock),
  is_active   = COALESCE(sqlc.narg('is_active'), is_active),
  image_url   = COALESCE(sqlc.narg('image_url'), image_url),
  description = COALESCE(sqlc.narg('description'), description),
  updated_at  = now()
WHERE store_id = sqlc.arg('store_id') AND id = sqlc.arg('product_id') AND deleted_at IS NULL
RETURNING *;

-- Soft delete only: line items carry their own snapshots, so historical receipts and
-- profit stay correct even if the product disappears (§6.3, §12.3).
-- name: SoftDeleteProduct :one
UPDATE products SET deleted_at = now(), is_active = false,
  server_seq = nextval('global_seq'), updated_at = now()
WHERE store_id = $1 AND id = $2 AND deleted_at IS NULL
RETURNING *;

-- name: CountProductTransactions :one
SELECT count(*) FROM transactions t
WHERE t.store_id = sqlc.arg('store_id') AND t.deleted_at IS NULL
  AND EXISTS (
    SELECT 1 FROM transaction_items ti
    WHERE ti.transaction_id = t.id AND ti.product_id = sqlc.arg('product_id')::uuid
  );

-- ------------------------------------------------------------ stock ledger --

-- §5.5.3: ascending id order is mandatory, not cosmetic. Without ORDER BY, Postgres
-- returns rows in plan order and two concurrent baskets can deadlock.
-- name: LockProductsForUpdate :many
SELECT id, name, code, stock, buy_price, sell_price, is_active, deleted_at
FROM products
WHERE store_id = $1 AND id = ANY($2::uuid[])
ORDER BY id
FOR UPDATE;

-- name: GetStockForUpdate :one
SELECT id, name, code, stock, buy_price, sell_price, is_active, deleted_at
FROM products
WHERE id = $1
FOR UPDATE;

-- name: InsertStockMovement :one
INSERT INTO stock_movements (
  id, store_id, product_id, type, qty_delta, stock_after,
  ref_type, ref_id, note, created_by, device_id, client_created_at
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
RETURNING *;

-- §5.5: this UPDATE is the ONLY place products.stock changes, and it is always called
-- with the same projected value that was written to stock_movements.stock_after.
-- name: SetProductStock :one
UPDATE products SET stock = $2, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: ListStockMovements :many
SELECT * FROM stock_movements
WHERE store_id = sqlc.arg('store_id') AND product_id = sqlc.arg('product_id')
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg('limit');

-- name: SumMovementDelta :one
-- The invariant test in §11.5 compares this against products.stock for every product.
SELECT COALESCE(sum(qty_delta), 0)::bigint AS total
FROM stock_movements
WHERE store_id = sqlc.arg('store_id') AND product_id = sqlc.arg('product_id')::uuid;

-- name: ListOversoldProducts :many
-- §7.7: stock can legitimately be negative after an offline oversell, and this is how the
-- owner reviews it.
SELECT p.*, (p.stock < p.min_stock) AS is_low_stock, c.name AS category_name, u.name AS unit_name
FROM products p
LEFT JOIN categories c ON c.id = p.category_id
LEFT JOIN units u ON u.id = p.unit_id
WHERE p.store_id = sqlc.arg('store_id') AND p.deleted_at IS NULL AND p.stock < 0
ORDER BY p.stock ASC, p.name
LIMIT sqlc.arg('limit');

-- name: CountProductFavourites :one
SELECT count(*) AS items, COALESCE(sum(p.stock), 0)::bigint AS units,
  COALESCE(sum(p.stock * p.buy_price), 0)::bigint AS at_cost,
  COALESCE(sum(p.stock * p.sell_price), 0)::bigint AS at_retail
FROM products p
WHERE p.store_id = sqlc.arg('store_id') AND p.deleted_at IS NULL;
-- §11.5 invariant: products.stock must equal SUM(stock_movements.qty_delta) for EVERY
-- product. Doing it in one statement matters: streaming rows into Go to compare would be
-- both slower and exactly what §11.1 forbids.
-- name: FindStockInvariantBreaches :many
SELECT p.id, p.code, p.name,
  p.stock AS counter,
  COALESCE(mv.total, 0)::bigint AS ledger
FROM products p
LEFT JOIN (
  SELECT product_id, sum(qty_delta)::bigint AS total
  FROM stock_movements
  GROUP BY product_id
) mv ON mv.product_id = p.id
WHERE p.store_id = sqlc.arg('store_id') AND p.deleted_at IS NULL
  AND p.stock <> COALESCE(mv.total, 0)::integer
ORDER BY p.code;

-- Global catalog (§shared product lookup by barcode)
-- name: UpsertGlobalProduct :exec
INSERT INTO global_products (barcode, name, code, created_at, updated_at)
VALUES ($1, $2, $3, now(), now())
ON CONFLICT (barcode) DO UPDATE
SET name = CASE WHEN EXCLUDED.name <> '' THEN EXCLUDED.name ELSE global_products.name END,
    code = CASE WHEN global_products.code = '' THEN EXCLUDED.code ELSE global_products.code END,
    updated_at = now();

-- name: GetGlobalProductByBarcode :one
SELECT barcode, name, code, created_at, updated_at
FROM global_products
WHERE barcode = $1;

