-- Retention sweeps. The financial record (transactions + transaction_items) is NEVER
-- swept; only the operational tables that grow without bound.

-- §5.4: audit history is kept 24 months.
-- name: DeleteAuditLogsBefore :execrows
DELETE FROM audit_logs WHERE created_at < $1;

-- name: CountAuditLogs :one
SELECT count(*) FROM audit_logs WHERE created_at >= $1;
