-- §8.5.1 request-level idempotency.
--
-- This table is deliberately SEPARATE from the sync op_id mechanism (§8.5.2). Sharing a
-- key space between them is a silent data-loss bug: /sync/push is one endpoint, so
-- reusing a per-op id as the Idempotency-Key header would match a stored row and return
-- the first batch's entire response.

-- Scoped by store_id on purpose. (key, endpoint) is globally unique, but the CALLER is
-- identified by the bearer token, so the lookup must not let one tenant present another
-- tenant's key and receive that tenant's stored response body.
--
-- IS NOT DISTINCT FROM rather than `=`: public signup has no tenant, so its rows carry a
-- NULL store_id and a zero-uuid lookup has to match them. `= NULL` never matches, which is
-- why this cannot be written as an equality.
-- name: GetIdempotencyKey :one
SELECT * FROM idempotency_keys
WHERE key = $1 AND endpoint = $2 AND store_id IS NOT DISTINCT FROM sqlc.narg('store_id')::uuid;

-- The insert is the concurrency guard: the loser of a race gets a unique violation and
-- then re-reads the winner's stored response.
-- name: CreateIdempotencyKey :one
INSERT INTO idempotency_keys (key, store_id, endpoint, request_hash, status_code, response_body)
VALUES (sqlc.arg('key')::text, sqlc.narg('store_id')::uuid, sqlc.arg('endpoint')::text,
        sqlc.arg('request_hash')::text, sqlc.arg('status_code')::integer,
        sqlc.arg('response_body')::jsonb)
ON CONFLICT (store_id, key, endpoint) DO NOTHING
RETURNING *;

-- §8.5.1: rows older than 7 days are swept by the background job.
-- name: DeleteIdempotencyKeysBefore :execrows
DELETE FROM idempotency_keys WHERE created_at < $1;

-- name: CountIdempotencyKeys :one
SELECT count(*) FROM idempotency_keys WHERE store_id = $1 AND endpoint = $2;
-- §7.7: an offline oversell is recorded for the owner console. Failures here are ignored
-- by the caller: the sale is real and the ledger is already correct.
-- name: CreateSyncConflict :one
INSERT INTO sync_conflicts (id, store_id, entity_type, entity_id, reason, local_payload, remote_payload)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;
