-- Dining tables & QR ordering (online mode only).

-- name: CreateDiningTable :one
INSERT INTO dining_tables (id, store_id, label, qr_token, is_active)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetDiningTable :one
SELECT * FROM dining_tables
WHERE store_id = $1 AND id = $2 AND deleted_at IS NULL;

-- name: GetDiningTableByToken :one
SELECT * FROM dining_tables
WHERE qr_token = $1 AND deleted_at IS NULL;

-- name: ListDiningTables :many
SELECT * FROM dining_tables
WHERE store_id = $1 AND deleted_at IS NULL
ORDER BY lower(label) ASC, created_at ASC;

-- name: UpdateDiningTable :one
UPDATE dining_tables
SET
  label      = COALESCE(sqlc.narg('label'), label),
  is_active  = COALESCE(sqlc.narg('is_active'), is_active),
  qr_token   = COALESCE(sqlc.narg('qr_token'), qr_token),
  updated_at = now()
WHERE store_id = $1 AND id = $2 AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeleteDiningTable :execrows
UPDATE dining_tables
SET deleted_at = now(), updated_at = now()
WHERE store_id = $1 AND id = $2 AND deleted_at IS NULL;

-- name: CreateTableOrder :one
INSERT INTO table_orders (
  id, store_id, table_id, order_no, status, customer_name, note, subtotal
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: CreateTableOrderItemsBatch :many
INSERT INTO table_order_items (
  id, store_id, order_id, product_id, product_code, product_name, price, qty, note
)
SELECT
  a_id.val, a_store.val, a_order.val, a_prod.val, a_code.val, a_name.val, a_price.val, a_qty.val, a_note.val
FROM unnest(sqlc.arg('ids')::uuid[])          WITH ORDINALITY AS a_id(val, ord)
JOIN unnest(sqlc.arg('store_ids')::uuid[])    WITH ORDINALITY AS a_store(val, ord) USING (ord)
JOIN unnest(sqlc.arg('order_ids')::uuid[])    WITH ORDINALITY AS a_order(val, ord) USING (ord)
JOIN unnest(sqlc.arg('product_ids')::uuid[])  WITH ORDINALITY AS a_prod(val, ord)  USING (ord)
JOIN unnest(sqlc.arg('product_codes')::text[]) WITH ORDINALITY AS a_code(val, ord) USING (ord)
JOIN unnest(sqlc.arg('product_names')::text[]) WITH ORDINALITY AS a_name(val, ord) USING (ord)
JOIN unnest(sqlc.arg('prices')::bigint[])     WITH ORDINALITY AS a_price(val, ord) USING (ord)
JOIN unnest(sqlc.arg('qtys')::integer[])      WITH ORDINALITY AS a_qty(val, ord)   USING (ord)
JOIN unnest(sqlc.arg('notes')::text[])        WITH ORDINALITY AS a_note(val, ord)  USING (ord)
RETURNING *;

-- name: GetTableOrder :one
SELECT o.*, t.label AS table_label
FROM table_orders o
JOIN dining_tables t ON t.store_id = o.store_id AND t.id = o.table_id
WHERE o.store_id = $1 AND o.id = $2;

-- name: GetPublicTableOrder :one
SELECT o.*, t.label AS table_label
FROM table_orders o
JOIN dining_tables t ON t.store_id = o.store_id AND t.id = o.table_id
WHERE o.id = $1;

-- name: ListTableOrders :many
SELECT o.*, t.label AS table_label
FROM table_orders o
JOIN dining_tables t ON t.store_id = o.store_id AND t.id = o.table_id
WHERE o.store_id = $1
  AND (COALESCE(array_length(sqlc.narg('statuses')::text[], 1), 0) = 0 OR o.status = ANY(sqlc.narg('statuses')::text[]))
ORDER BY o.created_at DESC
LIMIT $2;

-- name: ListTableOrderItems :many
SELECT * FROM table_order_items
WHERE store_id = $1 AND order_id = ANY($2::uuid[])
ORDER BY created_at ASC;

-- name: UpdateTableOrderStatus :one
UPDATE table_orders
SET
  status         = $3,
  transaction_id = COALESCE(sqlc.narg('transaction_id'), transaction_id),
  updated_at     = now()
WHERE store_id = $1 AND id = $2
  AND status = sqlc.arg('expected_status')
RETURNING *;

-- name: CountTableOrdersSince :one
SELECT COUNT(*)::bigint FROM table_orders
WHERE store_id = $1 AND created_at >= $2;
