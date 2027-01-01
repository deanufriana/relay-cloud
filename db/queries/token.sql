-- name: CreateRefreshToken :one
INSERT INTO refresh_tokens (id, user_id, store_id, device_id, token_hash, expires_at)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetRefreshTokenByHash :one
SELECT * FROM refresh_tokens
WHERE token_hash = $1;

-- name: RevokeRefreshToken :execrows
UPDATE refresh_tokens SET revoked_at = now()
WHERE id = $1 AND revoked_at IS NULL;

-- name: RevokeRefreshTokensForDevice :exec
UPDATE refresh_tokens SET revoked_at = now()
WHERE device_id = $1 AND revoked_at IS NULL;

-- §9.1 change-password: revoke every other session of the user.
-- name: RevokeOtherRefreshTokens :exec
UPDATE refresh_tokens SET revoked_at = now()
WHERE user_id = $1 AND revoked_at IS NULL
  AND (sqlc.narg('keep_id')::uuid IS NULL OR id <> sqlc.narg('keep_id')::uuid);

-- :execrows so the sweep can report what it removed.
-- name: DeleteExpiredRefreshTokens :execrows
DELETE FROM refresh_tokens
WHERE expires_at < now() OR (revoked_at IS NOT NULL AND revoked_at < now() - INTERVAL '7 days');

-- §5.4 offline_sync_credentials: 365d, device-bound, /sync/* only.
-- name: CreateOfflineCredential :one
INSERT INTO offline_sync_credentials (id, store_id, device_id, token_hash, expires_at)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetOfflineCredentialByHash :one
SELECT * FROM offline_sync_credentials
WHERE token_hash = $1 AND revoked_at IS NULL;

-- name: TouchOfflineCredential :exec
UPDATE offline_sync_credentials SET last_used_at = now() WHERE id = $1;

-- Revocation is per device only, deliberately. There is no "revoke by user" query
-- because §7.8 requires that a password change or deactivation must NOT be able to
-- revoke an already-issued offline token inside its 365-day TTL.
-- name: RevokeOfflineCredentialsForDevice :exec
UPDATE offline_sync_credentials SET revoked_at = now()
WHERE device_id = $1 AND revoked_at IS NULL;