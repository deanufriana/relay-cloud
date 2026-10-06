-- name: GetLiveLicense :one
-- The one live licence for a store: not revoked, not deleted. NULL means "never had one",
-- which is what makes the 30-day trial an insert rather than a special case.
SELECT * FROM licenses
WHERE store_id = $1 AND revoked_at IS NULL AND deleted_at IS NULL
LIMIT 1;

-- name: CreateLicense :one
INSERT INTO licenses (id, store_id, plan, device_seats, starts_at, expires_at)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: RenewLicense :one
-- An upgrade or a renewal is an update of the same row, so the seats a store already holds
-- are never orphaned and `expires_at` only ever moves forward.
UPDATE licenses SET
  plan         = sqlc.arg('plan'),
  device_seats = sqlc.arg('device_seats'),
  expires_at   = sqlc.arg('expires_at'),
  updated_at   = now()
WHERE store_id = sqlc.arg('store_id') AND revoked_at IS NULL AND deleted_at IS NULL
RETURNING *;

-- name: RevokeLicense :exec
UPDATE licenses SET revoked_at = now(), updated_at = now()
WHERE store_id = $1 AND revoked_at IS NULL AND deleted_at IS NULL;

-- name: CountActiveSeats :one
SELECT COUNT(*) FROM license_seats
WHERE license_id = $1 AND revoked_at IS NULL;

-- name: GetSeat :one
SELECT * FROM license_seats
WHERE license_id = $1 AND device_id = $2 AND revoked_at IS NULL;

-- name: UpsertSeat :one
-- A terminal holding a seat already is not a new seat: this is what makes checking the
-- licence idempotent, so a till that boots fifty times a day still counts once.
INSERT INTO license_seats (id, license_id, store_id, device_id)
VALUES ($1, $2, $3, $4)
ON CONFLICT (license_id, device_id) DO UPDATE SET last_seen_at = now(), updated_at = now()
RETURNING *;
