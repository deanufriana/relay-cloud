-- name: GetDeviceByName :one
SELECT * FROM devices
WHERE store_id = $1 AND lower(name) = lower($2) AND deleted_at IS NULL;

-- name: GetDevice :one
SELECT * FROM devices
WHERE store_id = $1 AND id = $2 AND deleted_at IS NULL;

-- name: CreateDevice :one
INSERT INTO devices (id, store_id, name, platform, app_version)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: UpsertDevice :one
INSERT INTO devices (id, store_id, name, platform, app_version)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (store_id, lower(name)) WHERE deleted_at IS NULL
DO UPDATE SET
  platform    = EXCLUDED.platform,
  app_version = EXCLUDED.app_version,
  updated_at  = now()
RETURNING *;

-- name: UpdateDevice :one
UPDATE devices SET
  name           = COALESCE(sqlc.narg('name'), name),
  platform       = COALESCE(sqlc.narg('platform'), platform),
  app_version    = COALESCE(sqlc.narg('app_version'), app_version),
  sync_blocked   = COALESCE(sqlc.narg('sync_blocked'), sync_blocked),
  blocked_reason = COALESCE(sqlc.narg('blocked_reason'), blocked_reason),
  updated_at     = now()
WHERE store_id = sqlc.arg('store_id') AND id = sqlc.arg('device_id') AND deleted_at IS NULL
RETURNING *;

-- name: TouchDeviceSync :exec
UPDATE devices SET last_sync_at = now(), updated_at = now()
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListDevices :many
SELECT d.* FROM devices d
WHERE d.store_id = $1 AND d.deleted_at IS NULL
  AND NOT EXISTS (
    SELECT 1 FROM license_seats ls
    WHERE ls.store_id = d.store_id AND ls.device_id = d.id AND ls.revoked_at IS NOT NULL
  )
ORDER BY d.name;