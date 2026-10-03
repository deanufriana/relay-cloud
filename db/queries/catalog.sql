-- Seed-time catalogue inserts (§9.2). List/read/update queries live in catalogue_crud.sql.

-- name: CreateCategorySeed :one
INSERT INTO categories (id, store_id, name, slug)
VALUES ($1, $2, $3, $4)
ON CONFLICT DO NOTHING
RETURNING *;

-- name: CreateUnitSeed :one
INSERT INTO units (id, store_id, name)
VALUES ($1, $2, $3)
ON CONFLICT DO NOTHING
RETURNING *;

-- name: CreateExpenseCategorySeed :one
INSERT INTO expense_categories (id, store_id, name, slug)
VALUES ($1, $2, $3, $4)
ON CONFLICT DO NOTHING
RETURNING *;

-- §6.3: the auto-generated product code retries on a unique violation, so the usecase
-- needs a cheap count of existing codes in the store.
-- name: CountProducts :one
SELECT count(*) FROM products WHERE store_id = $1 AND deleted_at IS NULL;
