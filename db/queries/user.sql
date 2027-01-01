-- name: CreateUser :one
INSERT INTO users (
  id, username, email, full_name, password_hash, phone, avatar_url, is_super_admin, status, email_verified_at
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users
WHERE id = $1 AND deleted_at IS NULL;

-- Login accepts either handle (§5.4). Always returns the hash so the caller can run a
-- dummy compare when the row is absent and avoid a timing leak (§9.1).
-- name: GetUserByLogin :one
SELECT * FROM users
WHERE (lower(username) = lower($1) OR (email <> '' AND lower(email) = lower($1))) AND deleted_at IS NULL;

-- name: GetUserByGoogleSub :one
SELECT * FROM users
WHERE google_sub = $1 AND deleted_at IS NULL;

-- Link a Google subject only if unbound or already bound to the same subject.
-- name: LinkUserGoogleSub :execrows
UPDATE users
SET google_sub = $2, updated_at = now()
WHERE id = $1 AND deleted_at IS NULL AND (google_sub IS NULL OR google_sub = $2);

-- name: UpdateUser :one
UPDATE users SET
  username      = COALESCE(sqlc.narg('username'), username),
  email         = COALESCE(sqlc.narg('email'), email),
  full_name     = COALESCE(sqlc.narg('full_name'), full_name),
  phone         = COALESCE(sqlc.narg('phone'), phone),
  avatar_url    = COALESCE(sqlc.narg('avatar_url'), avatar_url),
  status        = COALESCE(sqlc.narg('status'), status),
  password_hash = COALESCE(sqlc.narg('password_hash'), password_hash),
  updated_at    = now()
WHERE id = sqlc.arg('user_id') AND deleted_at IS NULL
RETURNING *;

-- name: MarkUserEmailVerified :exec
UPDATE users
SET email_verified_at = COALESCE(email_verified_at, now()), updated_at = now()
WHERE id = $1 AND deleted_at IS NULL;

-- name: TouchLastLogin :exec
UPDATE users SET last_login_at = now() WHERE id = $1;

-- name: SoftDeleteUser :exec
UPDATE users SET deleted_at = now(), status = 'inactive', updated_at = now()
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListUsersByStore :many
SELECT u.id, u.username, u.email, u.full_name, u.phone, u.avatar_url, u.is_super_admin,
  u.status, u.last_login_at, u.created_at, m.role, m.status AS member_status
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

-- name: CountUsersByStore :one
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

-- §9.3: refuse to remove the last active owner of a store.
-- name: CountActiveOwners :one
SELECT count(*)
FROM store_members m
JOIN users u ON u.id = m.user_id AND u.deleted_at IS NULL AND u.status = 'active'
WHERE m.store_id = $1 AND m.role = 'owner' AND m.status = 'active'
  AND m.deleted_at IS NULL;
-- Super Admin is a vendor-wide flag on the identity, not a store role, so it gets its own
-- statement rather than a UserPatch field: nothing in the tenant-facing user surface may set it.
-- name: SetUserSuperAdmin :exec
UPDATE users SET is_super_admin = sqlc.arg('is_super_admin')::boolean, updated_at = now()
WHERE id = sqlc.arg('user_id')::uuid AND deleted_at IS NULL;
