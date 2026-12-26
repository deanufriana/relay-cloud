-- Administrative licence writes (BR-005). Upsert avoids a gap between concurrent writes.
-- name: SetLicense :one
INSERT INTO licenses (id, store_id, plan, mode, device_seats, starts_at, expires_at, admin_note)
VALUES (
  sqlc.arg('id')::uuid, sqlc.arg('store_id')::uuid, sqlc.arg('plan')::text, sqlc.arg('mode')::text,
  sqlc.arg('device_seats')::integer, sqlc.arg('starts_at')::timestamptz,
  sqlc.narg('expires_at')::timestamptz, sqlc.arg('admin_note')::text
)
ON CONFLICT (store_id) WHERE deleted_at IS NULL AND revoked_at IS NULL DO UPDATE SET
  plan         = EXCLUDED.plan,
  mode         = EXCLUDED.mode,
  device_seats = EXCLUDED.device_seats,
  starts_at    = EXCLUDED.starts_at,
  expires_at   = EXCLUDED.expires_at,
  admin_note   = EXCLUDED.admin_note,
  updated_at   = now()
RETURNING *;

-- name: RevokeLicenseSeat :one
-- Releases the seat without deleting the device row (BR-006.3).
UPDATE license_seats SET revoked_at = now(), updated_at = now()
WHERE store_id = sqlc.arg('store_id')::uuid
  AND device_id = sqlc.arg('device_id')::uuid
  AND revoked_at IS NULL
RETURNING *;

-- name: ListLicenseKeys :many
-- Excludes key_hash (BR-005).
SELECT k.id, k.plan, k.mode, k.months, k.device_seats, k.used_at, k.used_store_id, k.created_at,
       s.name AS used_store_name
FROM license_keys k
LEFT JOIN stores s ON s.id = k.used_store_id
WHERE (sqlc.narg('used')::boolean IS NULL
       OR (sqlc.narg('used')::boolean AND k.used_at IS NOT NULL)
       OR (NOT sqlc.narg('used')::boolean AND k.used_at IS NULL))
ORDER BY k.created_at DESC, k.id DESC
LIMIT sqlc.arg('per_page') OFFSET sqlc.arg('offset');