-- Catalogue CRUD (§9.4). Lists use offset pagination; the lists are small and slow
-- changing, so page numbers are genuinely useful to a human (§8.4).

-- name: CreateCategory :one
INSERT INTO categories (id, store_id, name, slug)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetCategory :one
SELECT * FROM categories
WHERE store_id = $1 AND id = $2 AND deleted_at IS NULL;

-- name: GetCategoryBySlug :one
SELECT * FROM categories
WHERE store_id = $1 AND slug = $2 AND deleted_at IS NULL;

-- name: GetCategoryByName :one
SELECT * FROM categories
WHERE store_id = $1 AND lower(name) = lower($2) AND deleted_at IS NULL;

-- name: ListCategories :many
SELECT * FROM categories
WHERE store_id = sqlc.arg('store_id') AND deleted_at IS NULL
  AND (sqlc.narg('search')::text IS NULL OR name ILIKE '%' || sqlc.narg('search')::text || '%')
ORDER BY name, id
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: CountCategories :one
SELECT count(*) FROM categories
WHERE store_id = sqlc.arg('store_id') AND deleted_at IS NULL
  AND (sqlc.narg('search')::text IS NULL OR name ILIKE '%' || sqlc.narg('search')::text || '%');

-- name: UpdateCategory :one
UPDATE categories SET name = $3, updated_at = now()
WHERE store_id = $1 AND id = $2 AND deleted_at IS NULL
RETURNING *;

-- A soft delete must publish a tombstone to offline devices: the row survives with a FRESH
-- server_seq so the change feed can propagate the deletion (§7.4).
-- name: SoftDeleteCategory :one
UPDATE categories SET deleted_at = now(), is_active = false,
  server_seq = nextval('global_seq'), updated_at = now()
WHERE store_id = $1 AND id = $2 AND deleted_at IS NULL
RETURNING *;

-- §9.4: deleting a category that still has products is 409 STATE_CONFLICT.
-- name: CountProductsInCategory :one
SELECT count(*) FROM products
WHERE store_id = sqlc.arg('store_id') AND category_id = sqlc.arg('category_id')
  AND deleted_at IS NULL;

-- name: CreateUnit :one
INSERT INTO units (id, store_id, name)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetUnit :one
SELECT * FROM units
WHERE store_id = $1 AND id = $2 AND deleted_at IS NULL;

-- name: GetUnitByName :one
SELECT * FROM units
WHERE store_id = $1 AND lower(name) = lower($2) AND deleted_at IS NULL;

-- name: ListUnits :many
SELECT * FROM units
WHERE store_id = sqlc.arg('store_id') AND deleted_at IS NULL
  AND (sqlc.narg('search')::text IS NULL OR name ILIKE '%' || sqlc.narg('search')::text || '%')
ORDER BY name, id
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: CountUnits :one
SELECT count(*) FROM units
WHERE store_id = sqlc.arg('store_id') AND deleted_at IS NULL
  AND (sqlc.narg('search')::text IS NULL OR name ILIKE '%' || sqlc.narg('search')::text || '%');

-- name: UpdateUnit :one
UPDATE units SET name = $3, updated_at = now()
WHERE store_id = $1 AND id = $2 AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeleteUnit :one
UPDATE units SET deleted_at = now(), server_seq = nextval('global_seq'), updated_at = now()
WHERE store_id = $1 AND id = $2 AND deleted_at IS NULL
RETURNING *;

-- name: CountProductsInUnit :one
SELECT count(*) FROM products
WHERE store_id = sqlc.arg('store_id') AND unit_id = sqlc.arg('unit_id') AND deleted_at IS NULL;

-- name: CreateExpenseCategory :one
INSERT INTO expense_categories (id, store_id, name, slug)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: ListExpenseCategories :many
SELECT * FROM expense_categories
WHERE store_id = $1 AND deleted_at IS NULL
ORDER BY name, id;

-- name: GetExpenseCategoryBySlug :one
SELECT * FROM expense_categories
WHERE store_id = $1 AND slug = $2 AND deleted_at IS NULL;