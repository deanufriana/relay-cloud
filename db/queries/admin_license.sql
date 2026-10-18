-- Administrative licence writes (BR-005).
--
-- One statement for "assign or change": the partial unique index on the live licence is the
-- arbiter, so a concurrent PUT and a redemption of an activation key cannot both end up owning
-- the tenant's licence. Upsert rather than update-then-insert-then-retry, which would leave a
-- window where the tenant has no licence at all.
--
-- starts_at is settable because a licence can be scheduled for a future start; the API refuses
-- anything that would make a licence unreadable (a null expiry is the perpetual tier, and only
-- offline mode may be perpetual).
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
-- Freeing a seat is not the same as blocking a terminal (BR-006.3): the device row survives, the
-- seat it held does not, so the history of what it sold is still attributable to it. The
-- RETURNING row is how the caller learns the seat was actually held.
UPDATE license_seats SET revoked_at = now(), updated_at = now()
WHERE store_id = sqlc.arg('store_id')::uuid
  AND device_id = sqlc.arg('device_id')::uuid
  AND revoked_at IS NULL
RETURNING *;

-- name: ListLicenseKeys :many
-- Key history for the back office (BR-005). key_hash is NOT selected and cannot be: the table
-- stores only the hash, so a leaked response cannot be replayed as a key. The id is the handle.
SELECT k.id, k.plan, k.mode, k.months, k.device_seats, k.used_at, k.used_store_id, k.created_at,
       s.name AS used_store_name
FROM license_keys k
LEFT JOIN stores s ON s.id = k.used_store_id
WHERE (sqlc.narg('used')::boolean IS NULL
       OR (sqlc.narg('used')::boolean AND k.used_at IS NOT NULL)
       OR (NOT sqlc.narg('used')::boolean AND k.used_at IS NULL))
ORDER BY k.created_at DESC, k.id DESC
LIMIT sqlc.arg('per_page') OFFSET sqlc.arg('offset');