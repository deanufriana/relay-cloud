-- Offline invoice number block allocation (§7.3).

-- name: CreateNumberBlock :one
INSERT INTO number_blocks (
  id, store_id, device_id, period_key, prefix, start_no, end_no, block_size, used_count
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9
)
RETURNING *;

-- name: GetNumberBlock :one
SELECT * FROM number_blocks
WHERE store_id = $1 AND id = $2;

-- name: GetNumberBlockForUpdate :one
SELECT * FROM number_blocks
WHERE store_id = $1 AND id = $2
FOR UPDATE;

-- name: CommitNumberBlock :one
UPDATE number_blocks
SET used_count = $3, committed_at = now()
WHERE store_id = $1 AND id = $2 AND committed_at IS NULL
RETURNING *;

-- name: ReclaimInvoiceCounterTail :exec
-- Reclaim unused numbers only when no later block has been allocated on top of this one.
UPDATE invoice_counters
SET last_number = sqlc.arg('new_last')::bigint, updated_at = now()
WHERE store_id = $1
  AND period_key = $2
  AND prefix = $3
  AND last_number = sqlc.arg('expected_last')::bigint;
