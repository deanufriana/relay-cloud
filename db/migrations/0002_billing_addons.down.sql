DROP TABLE IF EXISTS billing_order_items;

ALTER TABLE billing_orders
  DROP COLUMN IF EXISTS is_seat_addon,
  DROP COLUMN IF EXISTS created_store_id,
  DROP COLUMN IF EXISTS new_store_timezone,
  DROP COLUMN IF EXISTS new_store_name;
