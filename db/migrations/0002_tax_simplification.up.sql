-- Phase 3 follow-up: simplify tax and make rounding a discount.
--
-- Two changes, both about removing a second way to say the same thing:
--
-- 1. DROP tax_enabled. A tax rate of 0 already means "no tax", and the column's own CHECK
--    constraint permits 0. Two knobs for one decision means the store can end up
--    tax_enabled = false with tax_rate = 0.11 (a sale the owner believes is untaxed but is
--    not) or the reverse. This matters more than usual here: a client could previously ask
--    for no tax on its own sale, and the flag existed mainly to give it something to ask for.
--
-- 2. price_rounding becomes a DISCOUNT, not a money-pipeline stage. Rounding the total
--    forward forces tax_amount to be re-derived backwards as `total - after_discount`
--    (PRD §6.1 step 8), which is why the implementation needed two guards against
--    overcharging a customer. Treating the round-down as an explicit discount line instead
--    leaves tax_amount exact and makes the receipt identity trivially true.
--
-- The rounding column itself is unchanged: 0 disables it, and 10/50/100/1000 remain the
-- permitted steps. What changes is what it DOES.

-- ---------------------------------------------------------------- stores --
ALTER TABLE stores DROP COLUMN tax_enabled;
COMMENT ON COLUMN stores.tax_rate IS
  'VAT rate as a fraction, e.g. 0.1100. 0 means the store charges no tax; there is no separate on/off flag.';

-- ---------------------------------------------------------- transactions --
ALTER TABLE transactions DROP COLUMN tax_enabled;
ALTER TABLE transactions ADD COLUMN rounding_discount bigint NOT NULL DEFAULT 0
  CHECK (rounding_discount >= 0);

COMMENT ON COLUMN transactions.rounding_discount IS
  'Amount removed to round the TOTAL down to the nearest stores.price_rounding step. '
  'A discount, not tax: tax_amount stays exact and total = subtotal - discount_amount '
  '+ tax_amount - rounding_discount.';

-- The report identity must now account for the new term, so the constraint is written out
-- rather than left implicit. Every figure is non-negative except the two subtracted ones.
ALTER TABLE transactions ADD CONSTRAINT transactions_money_identity CHECK (
  discount_amount <= subtotal
  AND rounding_discount >= 0
  AND tax_amount >= 0
  AND total = subtotal - discount_amount + tax_amount - rounding_discount
);

-- A 100% discount leaves nothing to round. Guard the interaction at the database level so a
-- bug in the application cannot produce a negative total that satisfies the arithmetic.
ALTER TABLE transactions ADD CONSTRAINT transactions_total_non_negative CHECK (total >= 0);