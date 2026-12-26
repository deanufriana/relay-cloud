-- Transactions (§6.1, §7.7) and the invoice counter that makes numbers unique even when
-- two terminals are offline.

-- name: NextInvoiceNumber :one
-- The counter row is the lock point for §7.3. ON CONFLICT DO UPDATE ... RETURNING takes a
-- row lock, so two concurrent checkouts cannot be handed the same number.
INSERT INTO invoice_counters (store_id, period_key, prefix, last_number)
VALUES ($1, $2, $3, 1)
ON CONFLICT (store_id, period_key, prefix)
DO UPDATE SET last_number = invoice_counters.last_number + 1, updated_at = now()
RETURNING last_number;

-- name: AllocateInvoiceBlock :one
-- §7.3 step 2: allocate [last+1 … last+count] in ONE transaction.
INSERT INTO invoice_counters (store_id, period_key, prefix, last_number)
VALUES ($1, $2, $3, $4)
ON CONFLICT (store_id, period_key, prefix)
DO UPDATE SET last_number = invoice_counters.last_number + $4, updated_at = now()
RETURNING last_number;

-- name: CreateTransaction :one
INSERT INTO transactions (
  id, store_id, invoice_no, customer_id, customer_name, cashier_id, cashier_name, device_id,
  subtotal, discount_type, discount_value, discount_amount,
  tax_rate, tax_amount, rounding_discount, total, paid_amount, change_amount,
  items_sold, total_cogs,
  payment_method, status, note, business_date, client_created_at,
  is_synced_offline, sync_warning
) VALUES (
  sqlc.arg('id')::uuid, sqlc.arg('store_id')::uuid, sqlc.arg('invoice_no')::text,
  sqlc.narg('customer_id')::uuid, sqlc.arg('customer_name')::text,
  sqlc.arg('cashier_id')::uuid, sqlc.arg('cashier_name')::text,
  sqlc.narg('device_id')::uuid,
  sqlc.arg('subtotal')::bigint, sqlc.arg('discount_type')::text,
  sqlc.arg('discount_value')::bigint, sqlc.arg('discount_amount')::bigint,
  sqlc.arg('tax_rate')::numeric,
  sqlc.arg('tax_amount')::bigint, sqlc.arg('rounding_discount')::bigint,
  sqlc.arg('total')::bigint,
  sqlc.arg('paid_amount')::bigint, sqlc.arg('change_amount')::bigint,
  sqlc.arg('items_sold')::integer, sqlc.arg('total_cogs')::bigint,
  sqlc.arg('payment_method')::text, sqlc.arg('status')::text, sqlc.arg('note')::text,
  sqlc.arg('business_date')::date, sqlc.narg('client_created_at')::timestamptz,
  sqlc.arg('is_synced_offline')::boolean, sqlc.arg('sync_warning')::text
)
RETURNING *;

-- name: GetTransaction :one
SELECT * FROM transactions
WHERE store_id = sqlc.arg('store_id')::uuid AND id = sqlc.arg('txn_id')::uuid;

-- name: GetTransactionForUpdate :one
SELECT * FROM transactions
WHERE store_id = sqlc.arg('store_id')::uuid AND id = sqlc.arg('txn_id')::uuid
FOR UPDATE;

-- name: GetTransactionByInvoice :one
SELECT * FROM transactions
WHERE store_id = $1 AND invoice_no = $2;

-- name: CreateTransactionItemsBatch :many
INSERT INTO transaction_items (
  id, store_id, transaction_id, product_id, product_code, product_name,
  price, buy_price, qty, line_total
)
SELECT
  a_id.val, a_store.val, a_txn.val, a_prod.val, a_code.val,
  a_name.val, a_price.val, a_buy.val, a_qty.val, a_total.val
FROM unnest(sqlc.arg('ids')::uuid[])              WITH ORDINALITY AS a_id(val, ord)
JOIN unnest(sqlc.arg('store_ids')::uuid[])        WITH ORDINALITY AS a_store(val, ord) USING (ord)
JOIN unnest(sqlc.arg('transaction_ids')::uuid[])  WITH ORDINALITY AS a_txn(val, ord)   USING (ord)
JOIN unnest(sqlc.arg('product_ids')::uuid[])      WITH ORDINALITY AS a_prod(val, ord)  USING (ord)
JOIN unnest(sqlc.arg('product_codes')::text[])    WITH ORDINALITY AS a_code(val, ord)  USING (ord)
JOIN unnest(sqlc.arg('product_names')::text[])    WITH ORDINALITY AS a_name(val, ord)  USING (ord)
JOIN unnest(sqlc.arg('prices')::bigint[])         WITH ORDINALITY AS a_price(val, ord) USING (ord)
JOIN unnest(sqlc.arg('buy_prices')::bigint[])     WITH ORDINALITY AS a_buy(val, ord)   USING (ord)
JOIN unnest(sqlc.arg('qtys')::integer[])          WITH ORDINALITY AS a_qty(val, ord)   USING (ord)
JOIN unnest(sqlc.arg('line_totals')::bigint[])    WITH ORDINALITY AS a_total(val, ord) USING (ord)
ORDER BY a_id.ord
RETURNING *;

-- name: ListTransactionItems :many
SELECT * FROM transaction_items
WHERE store_id = $1 AND transaction_id = $2
ORDER BY created_at, id;

-- §6.2: a void lands on TODAY's business date and never rewrites the original row.
-- name: VoidTransaction :one
UPDATE transactions SET status = 'voided', updated_at = now()
WHERE store_id = sqlc.arg('store_id')::uuid AND id = sqlc.arg('txn_id')::uuid
  AND status = 'paid'
RETURNING *;

-- name: MarkTransactionRefunded :one
UPDATE transactions SET status = sqlc.arg('status')::text, updated_at = now()
WHERE store_id = sqlc.arg('store_id')::uuid AND id = sqlc.arg('txn_id')::uuid
RETURNING *;

-- name: IncrementRefundedQty :one
-- The WHERE clause is the real guard: a refund beyond the quantity actually sold matches
-- no row, so the usecase gets ErrNotFound instead of a negative refunded_qty.
UPDATE transaction_items SET refunded_qty = refunded_qty + sqlc.arg('qty')::integer
WHERE store_id = sqlc.arg('store_id')::uuid
  AND id = sqlc.arg('item_id')::uuid
  AND refunded_qty + sqlc.arg('qty')::integer <= qty
RETURNING *;

-- name: CreateTransactionRefund :one
INSERT INTO transaction_refunds (
  id, store_id, transaction_id, item_id, product_code, qty,
  amount, tax_amount, cogs_amount, is_full, reason,
  refunded_by, refunded_by_name, business_date
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
RETURNING *;

-- name: ListTransactionRefunds :many
SELECT * FROM transaction_refunds
WHERE store_id = $1 AND transaction_id = $2
ORDER BY created_at, id;

-- §8.4 keyset pagination. The predicate matches the cursor predicate in the Go layer and the
-- supporting index (store_id, business_date DESC, id DESC).
-- name: ListTransactions :many
SELECT t.*
FROM transactions t
WHERE t.store_id = sqlc.arg('store_id')
  AND (sqlc.narg('from')::date IS NULL OR t.business_date >= sqlc.narg('from')::date)
  AND (sqlc.narg('to')::date IS NULL OR t.business_date <= sqlc.narg('to')::date)
  AND (sqlc.narg('status')::text IS NULL OR t.status = sqlc.narg('status')::text)
  AND (sqlc.narg('payment_method')::text IS NULL OR t.payment_method = sqlc.narg('payment_method')::text)
  AND (sqlc.narg('invoice')::text IS NULL OR t.invoice_no ILIKE '%' || sqlc.narg('invoice')::text || '%')
  AND (sqlc.narg('customer_id')::uuid IS NULL OR t.customer_id = sqlc.narg('customer_id')::uuid)
  AND (sqlc.narg('cashier_id')::uuid IS NULL OR t.cashier_id = sqlc.narg('cashier_id')::uuid)
  AND (
    sqlc.narg('after_date')::date IS NULL
    OR (t.business_date, t.id) < (sqlc.narg('after_date')::date, sqlc.narg('after_id')::uuid)
  )
ORDER BY t.business_date DESC, t.id DESC
LIMIT sqlc.arg('limit');

-- name: ListRecentTransactions :many
SELECT t.*
FROM transactions t
WHERE t.store_id = sqlc.arg('store_id')
ORDER BY t.created_at DESC
LIMIT sqlc.arg('limit');

-- name: CountTransactionsInDay :one
SELECT count(*)::bigint AS total,
  COALESCE(sum(t.total), 0)::bigint AS revenue
FROM transactions t
WHERE t.store_id = sqlc.arg('store_id')
  AND t.status = 'paid'
  AND t.business_date = sqlc.arg('day')::date;

-- name: SumPaidCashInSeqBracket :one
-- §6.7: the Z-report brackets cash by server_seq, not by wall clock, so a sale that arrives
-- late cannot silently skew the variance.
SELECT COALESCE(sum(t.paid_amount - t.change_amount), 0)::bigint AS net_cash
FROM transactions t
WHERE t.store_id = sqlc.arg('store_id')
  AND t.status = 'paid'
  AND t.payment_method = 'cash'
  AND t.device_id = sqlc.arg('device_id')::uuid
  AND t.server_seq > sqlc.arg('open_seq')::bigint
  AND t.server_seq <= sqlc.arg('close_seq')::bigint;

-- name: SumPaidQRISInSeqBracket :one
SELECT COALESCE(sum(t.total), 0)::bigint AS net_qris
FROM transactions t
WHERE t.store_id = sqlc.arg('store_id')
  AND t.status = 'paid'
  AND t.payment_method = 'qris'
  AND t.device_id = sqlc.arg('device_id')::uuid
  AND t.server_seq > sqlc.arg('open_seq')::bigint
  AND t.server_seq <= sqlc.arg('close_seq')::bigint;

-- name: SumRefundedCashInSeqBracket :one
SELECT COALESCE(sum(r.amount), 0)::bigint AS refunded
FROM transaction_refunds r
WHERE r.store_id = sqlc.arg('store_id')
  AND r.refunded_by = sqlc.arg('actor_id')::uuid
  AND r.business_date = sqlc.arg('day')::date;

-- Refund completion is decided by refunded_qty on every line, not by the shape of the
-- request. Two calls of "1 of 2" fully return the sale, and only the ledger knows that.
--
-- name: RefundCompletionStatus :one
SELECT CASE
         WHEN count(*) = 0 THEN 'refunded'
         WHEN bool_and(refunded_qty >= qty) THEN 'refunded'
         ELSE 'partial_refund'
       END::text AS status
FROM transaction_items
WHERE store_id = sqlc.arg('store_id')::uuid AND transaction_id = sqlc.arg('txn_id')::uuid;
