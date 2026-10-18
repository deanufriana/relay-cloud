-- Super Admin tenant directory inputs (PRD-BACKEND-PORTAL-ENABLEMENT BR-002) and the
-- administrative note on a licence (BR-005).
--
-- registration_source answers "did this shop find us, or did we create it for them?", which is
-- the first question an operator has about a tenant. It is set explicitly on every write path
-- (self_service from POST /auth/register, manual from POST /admin/stores) rather than inferred.
-- The default is self_service because every row that exists today arrived through the public
-- signup.
ALTER TABLE stores
  ADD COLUMN registration_source text NOT NULL DEFAULT 'self_service'
    CHECK (registration_source IN ('self_service', 'manual'));

-- admin_note is the vendor's own record: why this licence was granted, who promised what.
-- It is operational context for the next operator, never a price or contract document, and the
-- client cannot write it.
ALTER TABLE licenses ADD COLUMN admin_note text NOT NULL DEFAULT '';

-- The directory orders by (created_at DESC, id DESC) so a page boundary never repeats or skips
-- a tenant, and filters on is_active often enough to be worth the index.
CREATE INDEX idx_stores_created ON stores (created_at DESC, id DESC) WHERE deleted_at IS NULL;