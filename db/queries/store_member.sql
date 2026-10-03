-- name: CreateStoreMember :one
INSERT INTO store_members (id, store_id, user_id, role, status)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetStoreMember :one
SELECT * FROM store_members
WHERE store_id = $1 AND user_id = $2 AND deleted_at IS NULL;

-- The tenant-isolation boundary check used by RequireStore middleware (§11.2).
-- name: GetActiveMembership :one
SELECT * FROM store_members
WHERE store_id = $1 AND user_id = $2 AND deleted_at IS NULL AND status = 'active';

-- name: ListMembershipsByUser :many
SELECT m.id, m.store_id, m.role, m.status, m.created_at,
  s.name AS store_name, s.timezone, s.currency,
  s.tax_rate, s.price_rounding, s.invoice_format,
  s.invoice_seq_width, s.logo_url, s.address, s.phone
FROM store_members m
JOIN stores s ON s.id = m.store_id AND s.deleted_at IS NULL
WHERE m.user_id = $1 AND m.deleted_at IS NULL
ORDER BY s.name;

-- name: ListMembersByStore :many
SELECT u.id AS user_id, u.username, u.email, u.full_name, u.phone, u.avatar_url,
  u.status AS user_status, u.last_login_at, u.created_at,
  m.id AS membership_id, m.role, m.status AS member_status
FROM store_members m
JOIN users u ON u.id = m.user_id AND u.deleted_at IS NULL
WHERE m.store_id = sqlc.arg('store_id') AND m.deleted_at IS NULL
  AND (sqlc.narg('role')::text IS NULL OR m.role = sqlc.narg('role')::text)
  AND (sqlc.narg('status')::text IS NULL OR m.status = sqlc.narg('status')::text)
  AND (
    sqlc.narg('search')::text IS NULL
    OR u.username ILIKE '%' || sqlc.narg('search')::text || '%'
    OR u.full_name ILIKE '%' || sqlc.narg('search')::text || '%'
    OR u.email ILIKE '%' || sqlc.narg('search')::text || '%'
  )
ORDER BY u.full_name, u.id
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: CountMembersByStore :one
SELECT count(*)
FROM store_members m
JOIN users u ON u.id = m.user_id AND u.deleted_at IS NULL
WHERE m.store_id = sqlc.arg('store_id') AND m.deleted_at IS NULL
  AND (sqlc.narg('role')::text IS NULL OR m.role = sqlc.narg('role')::text)
  AND (sqlc.narg('status')::text IS NULL OR m.status = sqlc.narg('status')::text)
  AND (
    sqlc.narg('search')::text IS NULL
    OR u.username ILIKE '%' || sqlc.narg('search')::text || '%'
    OR u.full_name ILIKE '%' || sqlc.narg('search')::text || '%'
    OR u.email ILIKE '%' || sqlc.narg('search')::text || '%'
  );

-- name: UpdateStoreMember :one
UPDATE store_members SET
  role       = COALESCE(sqlc.narg('role'), role),
  status     = COALESCE(sqlc.narg('status'), status),
  updated_at = now()
WHERE store_id = sqlc.arg('store_id') AND user_id = sqlc.arg('user_id') AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeleteStoreMember :exec
UPDATE store_members SET deleted_at = now(), status = 'inactive', updated_at = now()
WHERE store_id = $1 AND user_id = $2 AND deleted_at IS NULL;