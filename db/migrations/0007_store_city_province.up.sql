-- Store city and province, collected at public registration (PRD-BACKEND-PORTAL-ENABLEMENT
-- BR-001.2) and shown in the Super Admin tenant directory (BR-002).
--
-- Both are nullable with no default and no backfill: a legacy row stays NULL because inventing
-- a city for a store nobody told us about is worse than an empty field in an admin table. They
-- are free text on purpose - a province list would need a reference table and a code the tax
-- authority maintains, and the portal only ever displays them.
ALTER TABLE stores ADD COLUMN city text;
ALTER TABLE stores ADD COLUMN province text;

-- The tenant directory filters on province, so it gets an index with the rest of the store
-- indexes. Partial: NULL provinces are the un-backfilled majority and never match a filter.
CREATE INDEX idx_stores_province ON stores (province) WHERE province IS NOT NULL;