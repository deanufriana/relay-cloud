-- A perpetual licence: the offline tier is a one-time purchase, so it has no end date.
--
-- NULL expires_at means "never expires". Offline is the only tier that uses it; a trial and an
-- online subscription are both bounded terms. Expiry decisions handle NULL in
-- domain.License.Expired, which is the single place the ladder is decided.
ALTER TABLE licenses ALTER COLUMN expires_at DROP NOT NULL;
