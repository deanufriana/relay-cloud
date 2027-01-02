-- Delta sync feed (§7.4, §9.11).
-- All change queries filter `server_seq > since` and withhold rows newer than the
-- grace cutoff (`updated_at <= cutoff`) so uncommitted lower-seq writes cannot be skipped.

-- name: GetLatestStoreSeq :one
SELECT GREATEST(
  COALESCE((SELECT max(p.server_seq) FROM products p WHERE p.store_id = sqlc.arg('store_id')::uuid AND (sqlc.narg('cutoff')::timestamptz IS NULL OR p.updated_at <= sqlc.narg('cutoff')::timestamptz)), 0),
  COALESCE((SELECT max(c.server_seq) FROM categories c WHERE c.store_id = sqlc.arg('store_id')::uuid AND (sqlc.narg('cutoff')::timestamptz IS NULL OR c.updated_at <= sqlc.narg('cutoff')::timestamptz)), 0),
  COALESCE((SELECT max(u.server_seq) FROM units u WHERE u.store_id = sqlc.arg('store_id')::uuid AND (sqlc.narg('cutoff')::timestamptz IS NULL OR u.updated_at <= sqlc.narg('cutoff')::timestamptz)), 0),
  COALESCE((SELECT max(ec.server_seq) FROM expense_categories ec WHERE ec.store_id = sqlc.arg('store_id')::uuid AND (sqlc.narg('cutoff')::timestamptz IS NULL OR ec.updated_at <= sqlc.narg('cutoff')::timestamptz)), 0),
  COALESCE((SELECT max(e.server_seq) FROM expenses e WHERE e.store_id = sqlc.arg('store_id')::uuid AND (sqlc.narg('cutoff')::timestamptz IS NULL OR e.updated_at <= sqlc.narg('cutoff')::timestamptz)), 0),
  COALESCE((SELECT max(t.server_seq) FROM transactions t WHERE t.store_id = sqlc.arg('store_id')::uuid AND (sqlc.narg('cutoff')::timestamptz IS NULL OR t.updated_at <= sqlc.narg('cutoff')::timestamptz)), 0)
)::bigint AS latest_seq;

-- name: SyncProducts :many
SELECT * FROM products
WHERE store_id = sqlc.arg('store_id')
  AND server_seq > sqlc.arg('since')
  AND (sqlc.narg('cutoff')::timestamptz IS NULL OR updated_at <= sqlc.narg('cutoff')::timestamptz)
ORDER BY server_seq ASC
LIMIT sqlc.arg('limit');

-- name: SyncCategories :many
SELECT * FROM categories
WHERE store_id = sqlc.arg('store_id')
  AND server_seq > sqlc.arg('since')
  AND (sqlc.narg('cutoff')::timestamptz IS NULL OR updated_at <= sqlc.narg('cutoff')::timestamptz)
ORDER BY server_seq ASC
LIMIT sqlc.arg('limit');

-- name: SyncUnits :many
SELECT * FROM units
WHERE store_id = sqlc.arg('store_id')
  AND server_seq > sqlc.arg('since')
  AND (sqlc.narg('cutoff')::timestamptz IS NULL OR updated_at <= sqlc.narg('cutoff')::timestamptz)
ORDER BY server_seq ASC
LIMIT sqlc.arg('limit');

-- name: SyncExpenseCategories :many
SELECT * FROM expense_categories
WHERE store_id = sqlc.arg('store_id')
  AND server_seq > sqlc.arg('since')
  AND (sqlc.narg('cutoff')::timestamptz IS NULL OR updated_at <= sqlc.narg('cutoff')::timestamptz)
ORDER BY server_seq ASC
LIMIT sqlc.arg('limit');

-- name: SyncExpenses :many
SELECT * FROM expenses
WHERE store_id = sqlc.arg('store_id')
  AND server_seq > sqlc.arg('since')
  AND (sqlc.narg('cutoff')::timestamptz IS NULL OR updated_at <= sqlc.narg('cutoff')::timestamptz)
ORDER BY server_seq ASC
LIMIT sqlc.arg('limit');

-- name: SyncTransactions :many
SELECT * FROM transactions
WHERE store_id = sqlc.arg('store_id')
  AND server_seq > sqlc.arg('since')
  AND (sqlc.narg('cutoff')::timestamptz IS NULL OR updated_at <= sqlc.narg('cutoff')::timestamptz)
ORDER BY server_seq ASC
LIMIT sqlc.arg('limit');
