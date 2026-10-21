-- Reporting aggregates (§9.10, PRD-BACKEND-PORTAL-ENABLEMENT BR-007).
--
-- Three rules every query in this file obeys, because breaking any of them silently produces a
-- number an owner will act on:
--
--  1. `business_date` is a DATE column already computed in the store's timezone at checkout, so
--     an inclusive date range here is a range of BUSINESS days. No `created_at`, no timezone
--     arithmetic in the query: a report that re-derives the store's day boundary will disagree
--     with the till that produced the sale.
--  2. Voided sales are excluded everywhere. A voided transaction is money that was handed back,
--     and counting it as revenue overstates the day.
--  3. COGS is `sum(buy_price * qty)` from the line items, not from the current product row. The
--     line item snapshots the buy price at the moment of sale; a product repriced today must not
--     rewrite last month's profit.
--
-- Every query is a single bounded aggregation. There is no N+1 here and there must not be one:
-- a report that runs a query per row is a report that times out on a real shop.

-- name: ReportSalesTotals :one
-- One pass for every money column the period reports need. The item aggregate is a lateral join
-- so a transaction with no items (there should not be one, but a void does leave the row) cannot
-- drop the whole period out of the result.
SELECT
  coalesce(sum(t.subtotal), 0)::bigint        AS subtotal,
  coalesce(sum(t.discount_amount), 0)::bigint AS discount_total,
  coalesce(sum(t.tax_amount), 0)::bigint     AS tax_total,
  coalesce(sum(t.total), 0)::bigint          AS revenue,
  count(*)::bigint                           AS transaction_count,
  coalesce(sum(it.qty), 0)::bigint           AS items_sold,
  coalesce(sum(it.cogs), 0)::bigint          AS cogs
FROM transactions t
LEFT JOIN LATERAL (
  SELECT sum(i.qty) AS qty, sum(i.buy_price * i.qty) AS cogs
  FROM transaction_items i WHERE i.transaction_id = t.id
) it ON true
WHERE t.store_id = sqlc.arg('store_id')
  AND t.status <> 'voided'
  AND t.business_date BETWEEN sqlc.arg('from_date')::date AND sqlc.arg('to_date')::date;

-- name: ReportRefundTotals :one
-- Refunds post to their own business_date, so they net in the period where the money came back,
-- not in the period of the original sale. Netting them into the sale would restate a closed day.
SELECT
  coalesce(sum(r.amount), 0)::bigint      AS refund_amount,
  coalesce(sum(r.tax_amount), 0)::bigint AS refund_tax,
  coalesce(sum(r.cogs_amount), 0)::bigint AS refund_cogs,
  coalesce(sum(r.qty), 0)::bigint        AS refund_qty,
  count(*)::bigint                       AS refund_count
FROM transaction_refunds r
WHERE r.store_id = sqlc.arg('store_id')
  AND r.business_date BETWEEN sqlc.arg('from_date')::date AND sqlc.arg('to_date')::date;

-- name: ReportExpenseTotals :one
SELECT coalesce(sum(e.amount), 0)::bigint AS opex, count(*)::bigint AS expense_count
FROM expenses e
WHERE e.store_id = sqlc.arg('store_id')
  AND e.deleted_at IS NULL
  AND e.spent_on BETWEEN sqlc.arg('from_date')::date AND sqlc.arg('to_date')::date;

-- name: ReportSalesTrend :many
-- Per-day rows for days that HAVE data. The usecase gap-fills, because a timeline that omits a
-- quiet Tuesday makes a chart draw a straight line through it.
SELECT
  t.business_date::date       AS business_date,
  coalesce(sum(t.total), 0)::bigint AS revenue,
  coalesce(sum(t.tax_amount), 0)::bigint AS tax_total,
  count(*)::bigint            AS transaction_count,
  coalesce(sum(it.qty), 0)::bigint    AS items_sold
FROM transactions t
LEFT JOIN LATERAL (
  SELECT sum(i.qty) AS qty FROM transaction_items i WHERE i.transaction_id = t.id
) it ON true
WHERE t.store_id = sqlc.arg('store_id')
  AND t.status <> 'voided'
  AND t.business_date BETWEEN sqlc.arg('from_date')::date AND sqlc.arg('to_date')::date
GROUP BY t.business_date
ORDER BY t.business_date;

-- name: ReportExpenseTrend :many
SELECT e.spent_on::date AS business_date, coalesce(sum(e.amount), 0)::bigint AS expense
FROM expenses e
WHERE e.store_id = sqlc.arg('store_id')
  AND e.deleted_at IS NULL
  AND e.spent_on BETWEEN sqlc.arg('from_date')::date AND sqlc.arg('to_date')::date
GROUP BY e.spent_on
ORDER BY e.spent_on;

-- name: ReportPaymentBreakdown :many
-- Amount and count are separate columns and never combined into one number: "Rp 2.400.000" is
-- what the shop took, "1.200.000 in 4 sales" is what it means, and a reader needs both.
SELECT
  t.payment_method           AS payment_method,
  coalesce(sum(t.total), 0)::bigint AS amount,
  count(*)::bigint            AS transaction_count,
  coalesce(sum(t.discount_amount), 0)::bigint AS discount_total,
  coalesce(sum(t.tax_amount), 0)::bigint     AS tax_total
FROM transactions t
WHERE t.store_id = sqlc.arg('store_id')
  AND t.status <> 'voided'
  AND t.business_date BETWEEN sqlc.arg('from_date')::date AND sqlc.arg('to_date')::date
GROUP BY t.payment_method
ORDER BY amount DESC;

-- name: ReportExpenseBreakdown :many
-- Percentage is of the period total, computed in the usecase from the rows rather than in SQL:
-- one division in one place is easier to keep correct than a window function nobody re-reads.
SELECT
  coalesce(e.category_name, '')  AS category_name,
  coalesce(sum(e.amount), 0)::bigint AS amount,
  count(*)::bigint                AS expense_count
FROM expenses e
WHERE e.store_id = sqlc.arg('store_id')
  AND e.deleted_at IS NULL
  AND e.spent_on BETWEEN sqlc.arg('from_date')::date AND sqlc.arg('to_date')::date
GROUP BY e.category_name
ORDER BY amount DESC;

-- name: ReportTopProducts :many
-- Grouped by the snapshot, not by product_id: a product row can be soft-deleted and the sale
-- still happened, and grouping on the id would drop it out of history.
SELECT
  i.product_code             AS product_code,
  i.product_name             AS product_name,
  coalesce(sum(i.qty), 0)::bigint       AS qty_sold,
  coalesce(sum(i.line_total), 0)::bigint AS revenue,
  coalesce(sum(i.buy_price * i.qty), 0)::bigint AS cogs,
  coalesce(sum(rf.qty), 0)::bigint      AS qty_refunded
FROM transaction_items i
JOIN transactions t ON t.id = i.transaction_id
-- The refund is restricted to the SAME window as the sale. Summing every refund the item ever
-- had would let a refund from last month appear against this month's units sold, and could
-- report more refunded than sold for the period.
LEFT JOIN LATERAL (
  SELECT sum(r.qty) AS qty FROM transaction_refunds r
  WHERE r.item_id = i.id
    AND r.business_date BETWEEN sqlc.arg('from_date')::date AND sqlc.arg('to_date')::date
) rf ON true
WHERE i.store_id = sqlc.arg('store_id')
  AND t.status <> 'voided'
  AND t.business_date BETWEEN sqlc.arg('from_date')::date AND sqlc.arg('to_date')::date
GROUP BY i.product_code, i.product_name
ORDER BY qty_sold DESC, revenue DESC
LIMIT sqlc.arg('limit');

-- name: ReportCashierPerformance :many
-- The transaction snapshot carries cashier_name, so a renamed or deleted user does not rewrite
-- who sold what.
SELECT
  t.cashier_id   AS cashier_id,
  t.cashier_name AS cashier_name,
  count(*)::bigint AS transaction_count,
  coalesce(sum(t.total), 0)::bigint AS revenue,
  coalesce(sum(t.discount_amount), 0)::bigint AS discount_total,
  coalesce(sum(t.tax_amount), 0)::bigint AS tax_total,
  coalesce(sum(it.qty), 0)::bigint AS items_sold
FROM transactions t
LEFT JOIN LATERAL (
  SELECT sum(i.qty) AS qty FROM transaction_items i WHERE i.transaction_id = t.id
) it ON true
WHERE t.store_id = sqlc.arg('store_id')
  AND t.status <> 'voided'
  AND t.business_date BETWEEN sqlc.arg('from_date')::date AND sqlc.arg('to_date')::date
GROUP BY t.cashier_id, t.cashier_name
ORDER BY revenue DESC;

-- name: ReportInventoryValueByCategory :many
-- stock * buy_price is the value of what is on the shelf at cost. Negative stock is reported as
-- it is: an offline oversell is a real gap (§7.7) and clamping it here would hide a debt.
SELECT
  coalesce(c.name, 'Tanpa Kategori')      AS category_name,
  count(*)::bigint                        AS item_count,
  coalesce(sum(p.stock), 0)::bigint       AS units,
  coalesce(sum(p.stock * p.buy_price), 0)::bigint  AS value_at_cost,
  coalesce(sum(p.stock * p.sell_price), 0)::bigint AS value_at_retail,
  count(*) FILTER (WHERE p.stock < 0)::bigint      AS oversold_count
FROM products p
LEFT JOIN categories c ON c.id = p.category_id
WHERE p.store_id = sqlc.arg('store_id') AND p.deleted_at IS NULL
GROUP BY c.name
ORDER BY value_at_cost DESC;

-- name: ReportInventoryAlerts :many
-- The three alert families in one pass and three disjoint buckets, ordered by severity here so
-- the caller cannot present them in the wrong order by accident.
SELECT
  p.*,
  (p.stock < p.min_stock) AS is_low_stock,
  c.name AS category_name, u.name AS unit_name,
  CASE
    WHEN p.stock < 0 THEN 'oversold'
    WHEN p.stock = 0 THEN 'out_of_stock'
    ELSE 'low_stock'
  END AS alert_kind
FROM products p
LEFT JOIN categories c ON c.id = p.category_id
LEFT JOIN units u ON u.id = p.unit_id
WHERE p.store_id = sqlc.arg('store_id')
  AND p.deleted_at IS NULL
  AND p.is_active
  AND p.stock < p.min_stock
ORDER BY p.stock ASC, p.name;

-- ------------------------------------------------------ multi-store (BR-007) --

-- name: ReportMultiStoreTotals :many
-- Aggregated only across store ids the CALLER is an active owner of; the usecase resolves that
-- list first. A supplied store id is a filter, never an authorization, so a request that names a
-- shop the owner does not own gets a report over the shops they do.
SELECT
  t.store_id        AS store_id,
  s.name            AS store_name,
  coalesce(sum(t.total), 0)::bigint AS revenue,
  coalesce(sum(t.tax_amount), 0)::bigint AS tax_total,
  count(*)::bigint  AS transaction_count,
  coalesce(sum(it.qty), 0)::bigint AS items_sold,
  coalesce(sum(it.cogs), 0)::bigint AS cogs
FROM transactions t
JOIN stores s ON s.id = t.store_id
LEFT JOIN LATERAL (
  SELECT sum(i.qty) AS qty, sum(i.buy_price * i.qty) AS cogs
  FROM transaction_items i WHERE i.transaction_id = t.id
) it ON true
WHERE t.store_id = ANY(sqlc.arg('store_ids')::uuid[])
  AND t.status <> 'voided'
  AND t.business_date BETWEEN sqlc.arg('from_date')::date AND sqlc.arg('to_date')::date
GROUP BY t.store_id, s.name
ORDER BY revenue DESC;

-- name: ReportMultiStoreTrend :many
SELECT
  t.store_id                AS store_id,
  s.name                    AS store_name,
  t.business_date::date     AS business_date,
  coalesce(sum(t.total), 0)::bigint AS revenue,
  count(*)::bigint          AS transaction_count
FROM transactions t
JOIN stores s ON s.id = t.store_id
WHERE t.store_id = ANY(sqlc.arg('store_ids')::uuid[])
  AND t.status <> 'voided'
  AND t.business_date BETWEEN sqlc.arg('from_date')::date AND sqlc.arg('to_date')::date
GROUP BY t.store_id, s.name, t.business_date
ORDER BY t.business_date, t.store_id;

-- name: ReportDevicePerformance :many
-- Per terminal. device_id is nullable on transactions posted by a terminal that was deleted
-- afterwards, and those are reported under their own key rather than dropped: a sale with no
-- attributable terminal is exactly what an owner investigating a till wants to see.
SELECT
  t.device_id                AS device_id,
  coalesce(d.name, 'Tanpa Terminal') AS device_name,
  coalesce(d.platform, '')   AS platform,
  count(*)::bigint           AS transaction_count,
  coalesce(sum(t.total), 0)::bigint AS revenue,
  max(t.business_date)::date AS last_business_date
FROM transactions t
LEFT JOIN devices d ON d.id = t.device_id
WHERE t.store_id = sqlc.arg('store_id')
  AND t.status <> 'voided'
  AND t.business_date BETWEEN sqlc.arg('from_date')::date AND sqlc.arg('to_date')::date
GROUP BY t.device_id, d.name, d.platform
ORDER BY revenue DESC;

-- name: ReportDailySalesTotal :one
-- One day, for the dashboard's "today" card. Same void rule as everything else.
SELECT
  coalesce(sum(t.total), 0)::bigint AS revenue,
  count(*)::bigint AS transaction_count,
  coalesce(sum(it.qty), 0)::bigint AS items_sold
FROM transactions t
LEFT JOIN LATERAL (
  SELECT sum(i.qty) AS qty FROM transaction_items i WHERE i.transaction_id = t.id
) it ON true
WHERE t.store_id = sqlc.arg('store_id')
  AND t.status <> 'voided'
  AND t.business_date = sqlc.arg('business_date')::date;