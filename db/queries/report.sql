-- Reporting aggregates (§9.10, BR-007). Always bucket on business_date, exclude voided sales, and use line-item buy_price snapshots.

-- name: ReportSalesTotals :one
SELECT
  coalesce(sum(t.subtotal), 0)::bigint        AS subtotal,
  coalesce(sum(t.discount_amount), 0)::bigint AS discount_total,
  coalesce(sum(t.tax_amount), 0)::bigint     AS tax_total,
  coalesce(sum(t.total), 0)::bigint          AS revenue,
  count(*)::bigint                           AS transaction_count,
  coalesce(sum(t.items_sold), 0)::bigint     AS items_sold,
  coalesce(sum(t.total_cogs), 0)::bigint     AS cogs
FROM transactions t
WHERE t.store_id = sqlc.arg('store_id')
  AND t.status <> 'voided'
  AND t.business_date BETWEEN sqlc.arg('from_date')::date AND sqlc.arg('to_date')::date;

-- name: ReportRefundTotals :one
-- Refunds post to their own business_date so closed days are never restated.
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
-- Sparse per-day rows; gap-filled in the usecase. Refunds net against their own business_date.
SELECT
  business_date,
  coalesce(sum(revenue), 0)::bigint       AS revenue,
  coalesce(sum(tax_total), 0)::bigint     AS tax_total,
  coalesce(sum(transaction_count), 0)::bigint AS transaction_count,
  coalesce(sum(items_sold), 0)::bigint    AS items_sold
FROM (
  SELECT t.business_date::date AS business_date, t.total AS revenue,
    t.tax_amount AS tax_total, 1::bigint AS transaction_count, t.items_sold::bigint AS items_sold
  FROM transactions t
  WHERE t.store_id = sqlc.arg('store_id')
    AND t.status <> 'voided'
    AND t.business_date BETWEEN sqlc.arg('from_date')::date AND sqlc.arg('to_date')::date
  UNION ALL
  SELECT r.business_date::date, -r.amount, -r.tax_amount, 0::bigint, (-r.qty)::bigint
  FROM transaction_refunds r
  WHERE r.store_id = sqlc.arg('store_id')
    AND r.business_date BETWEEN sqlc.arg('from_date')::date AND sqlc.arg('to_date')::date
) x
GROUP BY business_date
ORDER BY business_date;

-- name: ReportExpenseTrend :many
SELECT e.spent_on::date AS business_date, coalesce(sum(e.amount), 0)::bigint AS expense
FROM expenses e
WHERE e.store_id = sqlc.arg('store_id')
  AND e.deleted_at IS NULL
  AND e.spent_on BETWEEN sqlc.arg('from_date')::date AND sqlc.arg('to_date')::date
GROUP BY e.spent_on
ORDER BY e.spent_on;

-- name: ReportPaymentBreakdown :many
-- Refunds inherit the original sale's payment method and net against their own date.
SELECT
  payment_method,
  coalesce(sum(amount), 0)::bigint           AS amount,
  coalesce(sum(transaction_count), 0)::bigint AS transaction_count,
  coalesce(sum(discount_total), 0)::bigint   AS discount_total,
  coalesce(sum(tax_total), 0)::bigint        AS tax_total
FROM (
  SELECT t.payment_method AS payment_method, t.total AS amount,
    1::bigint AS transaction_count, t.discount_amount AS discount_total, t.tax_amount AS tax_total
  FROM transactions t
  WHERE t.store_id = sqlc.arg('store_id')
    AND t.status <> 'voided'
    AND t.business_date BETWEEN sqlc.arg('from_date')::date AND sqlc.arg('to_date')::date
  UNION ALL
  SELECT t.payment_method, -r.amount, 0::bigint, 0::bigint, -r.tax_amount
  FROM transaction_refunds r
  JOIN transactions t ON t.id = r.transaction_id AND t.store_id = r.store_id
  WHERE r.store_id = sqlc.arg('store_id')
    AND r.business_date BETWEEN sqlc.arg('from_date')::date AND sqlc.arg('to_date')::date
) x
GROUP BY payment_method
ORDER BY amount DESC;

-- name: ReportExpenseBreakdown :many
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
-- Grouped by line-item snapshot so soft-deleted products remain in history.
-- Refunds net against their own business_date to match the other reports.
SELECT
  product_code,
  product_name,
  coalesce(sum(qty_sold), 0)::bigint     AS qty_sold,
  coalesce(sum(revenue), 0)::bigint      AS revenue,
  coalesce(sum(cogs), 0)::bigint         AS cogs,
  coalesce(sum(qty_refunded), 0)::bigint AS qty_refunded
FROM (
  SELECT
    i.product_code                  AS product_code,
    i.product_name                  AS product_name,
    i.qty::bigint                   AS qty_sold,
    i.line_total::bigint            AS revenue,
    (i.buy_price * i.qty)::bigint   AS cogs,
    0::bigint                       AS qty_refunded
  FROM transaction_items i
  JOIN transactions t ON t.id = i.transaction_id AND t.store_id = i.store_id
  WHERE i.store_id = sqlc.arg('store_id')
    AND t.status <> 'voided'
    AND t.business_date BETWEEN sqlc.arg('from_date')::date AND sqlc.arg('to_date')::date
  UNION ALL
  SELECT
    i.product_code,
    i.product_name,
    0::bigint,
    (-r.amount)::bigint,
    (-r.cogs_amount)::bigint,
    r.qty::bigint
  FROM transaction_refunds r
  JOIN transaction_items i ON i.id = r.item_id AND i.store_id = r.store_id
  WHERE r.store_id = sqlc.arg('store_id')
    AND r.business_date BETWEEN sqlc.arg('from_date')::date AND sqlc.arg('to_date')::date
) x
GROUP BY product_code, product_name
ORDER BY qty_sold DESC, revenue DESC
LIMIT sqlc.arg('limit');

-- name: ReportCashierPerformance :many
-- Refunds attribute to the original sale's cashier and net on their own business_date.
SELECT
  cashier_id,
  cashier_name,
  coalesce(sum(transaction_count), 0)::bigint AS transaction_count,
  coalesce(sum(revenue), 0)::bigint           AS revenue,
  coalesce(sum(discount_total), 0)::bigint    AS discount_total,
  coalesce(sum(tax_total), 0)::bigint         AS tax_total,
  coalesce(sum(items_sold), 0)::bigint        AS items_sold
FROM (
  SELECT t.cashier_id AS cashier_id, t.cashier_name AS cashier_name,
    1::bigint AS transaction_count, t.total AS revenue,
    t.discount_amount AS discount_total, t.tax_amount AS tax_total, t.items_sold::bigint AS items_sold
  FROM transactions t
  WHERE t.store_id = sqlc.arg('store_id')
    AND t.status <> 'voided'
    AND t.business_date BETWEEN sqlc.arg('from_date')::date AND sqlc.arg('to_date')::date
  UNION ALL
  SELECT t.cashier_id, t.cashier_name, 0::bigint, -r.amount,
    0::bigint, -r.tax_amount, (-r.qty)::bigint
  FROM transaction_refunds r
  JOIN transactions t ON t.id = r.transaction_id AND t.store_id = r.store_id
  WHERE r.store_id = sqlc.arg('store_id')
    AND r.business_date BETWEEN sqlc.arg('from_date')::date AND sqlc.arg('to_date')::date
) x
GROUP BY cashier_id, cashier_name
ORDER BY revenue DESC;

-- name: ReportInventoryValueByCategory :many
-- Negative stock is kept as-is to surface offline oversells (§7.7).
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
-- Usecase must supply only store_ids the caller owns (BR-007). Refunds net per store/date.
SELECT
  store_id,
  store_name,
  coalesce(sum(revenue), 0)::bigint       AS revenue,
  coalesce(sum(tax_total), 0)::bigint     AS tax_total,
  coalesce(sum(transaction_count), 0)::bigint AS transaction_count,
  coalesce(sum(items_sold), 0)::bigint    AS items_sold,
  coalesce(sum(cogs), 0)::bigint          AS cogs
FROM (
  SELECT t.store_id AS store_id, s.name AS store_name, t.total AS revenue,
    t.tax_amount AS tax_total, 1::bigint AS transaction_count,
    t.items_sold::bigint AS items_sold, t.total_cogs AS cogs
  FROM transactions t
  JOIN stores s ON s.id = t.store_id
  WHERE t.store_id = ANY(sqlc.arg('store_ids')::uuid[])
    AND t.status <> 'voided'
    AND t.business_date BETWEEN sqlc.arg('from_date')::date AND sqlc.arg('to_date')::date
  UNION ALL
  SELECT r.store_id, s.name, -r.amount, -r.tax_amount, 0::bigint,
    (-r.qty)::bigint, -r.cogs_amount
  FROM transaction_refunds r
  JOIN stores s ON s.id = r.store_id
  WHERE r.store_id = ANY(sqlc.arg('store_ids')::uuid[])
    AND r.business_date BETWEEN sqlc.arg('from_date')::date AND sqlc.arg('to_date')::date
) x
GROUP BY store_id, store_name
ORDER BY revenue DESC;

-- name: ReportMultiStoreTrend :many
SELECT
  store_id,
  store_name,
  business_date,
  coalesce(sum(revenue), 0)::bigint       AS revenue,
  coalesce(sum(transaction_count), 0)::bigint AS transaction_count
FROM (
  SELECT t.store_id AS store_id, s.name AS store_name, t.business_date::date AS business_date,
    t.total AS revenue, 1::bigint AS transaction_count
  FROM transactions t
  JOIN stores s ON s.id = t.store_id
  WHERE t.store_id = ANY(sqlc.arg('store_ids')::uuid[])
    AND t.status <> 'voided'
    AND t.business_date BETWEEN sqlc.arg('from_date')::date AND sqlc.arg('to_date')::date
  UNION ALL
  SELECT r.store_id, s.name, r.business_date::date, -r.amount, 0::bigint
  FROM transaction_refunds r
  JOIN stores s ON s.id = r.store_id
  WHERE r.store_id = ANY(sqlc.arg('store_ids')::uuid[])
    AND r.business_date BETWEEN sqlc.arg('from_date')::date AND sqlc.arg('to_date')::date
) x
GROUP BY store_id, store_name, business_date
ORDER BY business_date, store_id;

-- name: ReportDevicePerformance :many
-- Refunds attribute to the original sale's terminal and net on their own business_date.
SELECT
  x.device_id                AS device_id,
  coalesce(d.name, 'Tanpa Terminal') AS device_name,
  coalesce(d.platform, '')   AS platform,
  coalesce(sum(x.transaction_count), 0)::bigint AS transaction_count,
  coalesce(sum(x.revenue), 0)::bigint AS revenue,
  max(x.business_date)::date AS last_business_date
FROM (
  SELECT t.device_id AS device_id, t.business_date AS business_date, t.total AS revenue,
    1::bigint AS transaction_count
  FROM transactions t
  WHERE t.store_id = sqlc.arg('store_id')
    AND t.status <> 'voided'
    AND t.business_date BETWEEN sqlc.arg('from_date')::date AND sqlc.arg('to_date')::date
  UNION ALL
  SELECT t.device_id, r.business_date, -r.amount, 0::bigint
  FROM transaction_refunds r
  JOIN transactions t ON t.id = r.transaction_id AND t.store_id = r.store_id
  WHERE r.store_id = sqlc.arg('store_id')
    AND r.business_date BETWEEN sqlc.arg('from_date')::date AND sqlc.arg('to_date')::date
) x
LEFT JOIN devices d ON d.id = x.device_id
GROUP BY x.device_id, d.name, d.platform
ORDER BY revenue DESC;

-- name: ReportDailySalesTotal :one
SELECT
  coalesce(sum(revenue), 0)::bigint AS revenue,
  coalesce(sum(transaction_count), 0)::bigint AS transaction_count,
  coalesce(sum(items_sold), 0)::bigint AS items_sold
FROM (
  SELECT t.total AS revenue, 1::bigint AS transaction_count, t.items_sold::bigint AS items_sold
  FROM transactions t
  WHERE t.store_id = sqlc.arg('store_id')
    AND t.status <> 'voided'
    AND t.business_date = sqlc.arg('business_date')::date
  UNION ALL
  SELECT -r.amount, 0::bigint, (-r.qty)::bigint
  FROM transaction_refunds r
  WHERE r.store_id = sqlc.arg('store_id')
    AND r.business_date = sqlc.arg('business_date')::date
) x;