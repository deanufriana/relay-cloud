-- Reverts 0002_tax_simplification.up.sql.
--
-- The rounding_discount column and the money-identity constraint are dropped rather than
-- recreated in the old shape: the original `total = subtotal - discount + tax` no longer holds
-- once rounding is a discount, and re-deriving a rounding amount that was never stored would
-- be guesswork. Going back to 0001 restores the exact previous schema.

ALTER TABLE transactions DROP CONSTRAINT transactions_total_non_negative;
ALTER TABLE transactions DROP CONSTRAINT transactions_money_identity;
ALTER TABLE transactions DROP COLUMN rounding_discount;

-- The snapshot flags return with the values the application wrote before the migration.
-- A row can only have had one of the two, so the branch is exact rather than a guess.
ALTER TABLE transactions ADD COLUMN tax_enabled boolean;
UPDATE transactions SET tax_enabled = (tax_rate > 0);
ALTER TABLE transactions ALTER COLUMN tax_enabled SET NOT NULL;
ALTER TABLE transactions ALTER COLUMN tax_enabled SET DEFAULT true;

ALTER TABLE stores ADD COLUMN tax_enabled boolean;
UPDATE stores SET tax_enabled = (tax_rate > 0);
ALTER TABLE stores ALTER COLUMN tax_enabled SET NOT NULL;
ALTER TABLE stores ALTER COLUMN tax_enabled SET DEFAULT true;