-- Reverse of 0001_init. Extensions are intentionally left in place: they may be
-- shared with other databases on the same cluster.
DROP TABLE IF EXISTS audit_logs;
DROP TABLE IF EXISTS sync_conflicts;
DROP TABLE IF EXISTS idempotency_keys;
DROP TABLE IF EXISTS cash_sessions;
DROP TABLE IF EXISTS number_blocks;
DROP TABLE IF EXISTS invoice_counters;
DROP TABLE IF EXISTS settings;
DROP TABLE IF EXISTS expenses;
DROP TABLE IF EXISTS expense_categories;
DROP TABLE IF EXISTS transaction_refunds;
DROP TABLE IF EXISTS transaction_items;
DROP TABLE IF EXISTS transactions;
DROP TABLE IF EXISTS customers;
DROP TABLE IF EXISTS stock_movements;
DROP TABLE IF EXISTS products;
DROP TABLE IF EXISTS units;
DROP TABLE IF EXISTS categories;
DROP TABLE IF EXISTS offline_sync_credentials;
DROP TABLE IF EXISTS refresh_tokens;
DROP TABLE IF EXISTS devices;
DROP TABLE IF EXISTS store_members;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS stores;
DROP SEQUENCE IF EXISTS global_seq;