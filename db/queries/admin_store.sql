-- Super Admin tenant directory (PRD-BACKEND-PORTAL-ENABLEMENT BR-002).
--
-- One query, because a directory row is only useful if it carries the whole operational
-- picture: who the owner is, what the licence says, and whether the terminals are talking to us.
-- Six correlated subqueries would read cleanly and cost a full scan per row, so the aggregates
-- are lateral joins: Postgres runs each one once per output row, against an index, instead of
-- per candidate row before the filters are applied.
--
-- count(*) OVER () rides along so the page metadata needs no second round trip and cannot
-- disagree with the rows.
--
-- Filters are all optional and combine with AND. `search` covers the store name and the owner's
-- username/email/phone/full name, because an operator remembers whichever one the customer read
-- off the invoice.
--
-- The licence join is the LIVE licence only (not revoked, not deleted), so a revoked tenant shows
-- no licence rather than the licence it used to have. `state` is computed here with the same
-- ladder the domain uses, and `graceUntil` is a real post-expiry window: the existing
-- `state=grace` wire value means not-yet-started (BR-005), which is why both are returned.
--
-- Staleness is 7 days: a terminal that synced this week is healthy, one that has not is not,
-- and a terminal that never synced has no last_sync_at at all.
-- name: ListAdminStores :many
SELECT
  s.id, s.name, s.city, s.province, s.phone, s.whatsapp, s.is_active, s.created_at,
  s.registration_source,
  count(*) OVER () AS total_count,
  -- COALESCE on the lateral columns that are plain text or int: a tenant with no owner
  -- membership and a tenant with no licence are both normal states the directory has to show,
  -- and "empty" is how the adapter recognises them. Timestamps stay nullable on purpose, because
  -- graceUntil and lastSyncAt are genuinely absent rather than zero.
  o.user_id AS owner_id,
  coalesce(o.username, '') AS owner_username,
  coalesce(o.email, '') AS owner_email,
  coalesce(o.full_name, '') AS owner_full_name,
  coalesce(o.phone, '') AS owner_phone,
  coalesce(o.status, 'none') AS owner_status,
  coalesce(lic.plan, '') AS plan,
  coalesce(lic.mode, '') AS mode,
  lic.starts_at, lic.expires_at,
  coalesce(lic.admin_note, '') AS admin_note,
  coalesce(lic.device_seats, 0) AS device_seats,
  coalesce(seats.active_seats, 0) AS active_seats,
  (lic.expires_at + interval '7 days')::timestamptz AS grace_until,
  coalesce(dev.device_count, 0) AS device_count,
  coalesce(dev.blocked_count, 0) AS blocked_count,
  coalesce(dev.stale_count, 0) AS stale_count,
  dev.last_sync_at
FROM stores s
LEFT JOIN LATERAL (
  SELECT u.id AS user_id, u.username, u.email, u.full_name, u.phone,
         COALESCE(m.status, 'none') AS status
  FROM store_members m
  JOIN users u ON u.id = m.user_id AND u.deleted_at IS NULL
  WHERE m.store_id = s.id AND m.deleted_at IS NULL AND m.role = 'owner'
  ORDER BY m.created_at
  LIMIT 1
) o ON true
LEFT JOIN LATERAL (
  SELECT l.plan, l.mode, l.starts_at, l.expires_at, l.admin_note, l.device_seats, l.id
  FROM licenses l
  WHERE l.store_id = s.id AND l.revoked_at IS NULL AND l.deleted_at IS NULL
  LIMIT 1
) lic ON true
LEFT JOIN LATERAL (
  SELECT count(*) AS active_seats FROM license_seats ls WHERE ls.license_id = lic.id
    AND ls.revoked_at IS NULL
) seats ON true
LEFT JOIN LATERAL (
  SELECT count(*) AS device_count,
         count(*) FILTER (WHERE d.sync_blocked) AS blocked_count,
         count(*) FILTER (
           WHERE d.last_sync_at IS NOT NULL AND d.last_sync_at < now() - interval '7 days'
         ) AS stale_count,
         max(d.last_sync_at)::timestamptz AS last_sync_at
  FROM devices d
  WHERE d.store_id = s.id AND d.deleted_at IS NULL
) dev ON true
WHERE s.deleted_at IS NULL
  -- Exact tenant lookup, for the detail endpoint and for provisioning. The directory's
  -- `search` is a LIKE over names, so it cannot be reused to find one store: two shops called
  -- "Toko Budi" and "Toko Budi Cabang" would match each other's query.
  AND (sqlc.narg('store_id')::uuid IS NULL OR s.id = sqlc.narg('store_id')::uuid)
  AND (sqlc.narg('search')::text IS NULL
       OR s.name ILIKE '%' || sqlc.narg('search')::text || '%'
       OR o.username ILIKE '%' || sqlc.narg('search')::text || '%'
       OR o.email ILIKE '%' || sqlc.narg('search')::text || '%'
       OR o.full_name ILIKE '%' || sqlc.narg('search')::text || '%'
       OR s.phone ILIKE '%' || sqlc.narg('search')::text || '%'
       OR s.whatsapp ILIKE '%' || sqlc.narg('search')::text || '%')
  AND (sqlc.narg('is_active')::boolean IS NULL OR s.is_active = sqlc.narg('is_active')::boolean)
  AND (sqlc.narg('mode')::text IS NULL OR lic.mode = sqlc.narg('mode')::text)
  AND (sqlc.narg('city')::text IS NULL OR s.city = sqlc.narg('city')::text)
  AND (sqlc.narg('province')::text IS NULL OR s.province = sqlc.narg('province')::text)
  AND (sqlc.narg('created_from')::timestamptz IS NULL OR s.created_at >= sqlc.narg('created_from')::timestamptz)
  AND (sqlc.narg('created_to')::timestamptz IS NULL OR s.created_at <= sqlc.narg('created_to')::timestamptz)
  -- Licence state, spelled out rather than delegated to the API: the directory has to filter on
  -- it in SQL, and a filter that disagrees with the badge next to it is worse than no filter.
  AND (sqlc.narg('license_state')::text IS NULL
       OR (sqlc.narg('license_state')::text = 'none' AND lic.id IS NULL)
       OR (sqlc.narg('license_state')::text = 'scheduled' AND lic.id IS NOT NULL AND now() < lic.starts_at)
       OR (sqlc.narg('license_state')::text = 'active'
           AND lic.id IS NOT NULL AND now() >= lic.starts_at
           AND (lic.expires_at IS NULL OR now() < lic.expires_at))
       OR (sqlc.narg('license_state')::text = 'grace'
           AND lic.id IS NOT NULL AND lic.expires_at IS NOT NULL
           AND now() >= lic.expires_at
           AND now() < lic.expires_at + interval '7 days')
       OR (sqlc.narg('license_state')::text = 'expired'
           AND lic.id IS NOT NULL AND lic.expires_at IS NOT NULL
           AND now() >= lic.expires_at + interval '7 days'))
  AND (sqlc.narg('sync_status')::text IS NULL
       OR (sqlc.narg('sync_status')::text = 'none' AND coalesce(dev.device_count, 0) = 0)
       OR (sqlc.narg('sync_status')::text = 'blocked' AND coalesce(dev.blocked_count, 0) > 0)
       OR (sqlc.narg('sync_status')::text = 'never' AND coalesce(dev.device_count, 0) > 0
           AND dev.last_sync_at IS NULL)
       OR (sqlc.narg('sync_status')::text = 'stale' AND coalesce(dev.stale_count, 0) > 0)
       OR (sqlc.narg('sync_status')::text = 'healthy' AND coalesce(dev.device_count, 0) > 0
           AND dev.last_sync_at IS NOT NULL AND coalesce(dev.stale_count, 0) = 0
           AND coalesce(dev.blocked_count, 0) = 0))
ORDER BY s.created_at DESC, s.id DESC
LIMIT sqlc.arg('per_page') OFFSET sqlc.arg('offset');
-- The count for the page metadata when the page itself is empty.
--
-- count(*) OVER () in ListAdminStores rides along with the rows, which costs nothing on the
-- normal path. It cannot answer an empty page though: no rows means no window value, and an empty
-- page is the common case for a search that matches nothing. So the fallback is this query.
--
-- The filter here MUST stay identical to the one above. Postgres has no way to share a WHERE
-- between two statements, so "keep them in step" is the whole contract; the test asserts the two
-- agree on an empty result.
-- name: CountAdminStores :one
SELECT count(*) FROM stores s
LEFT JOIN LATERAL (
  SELECT u.id AS user_id, u.username, u.email, u.full_name
  FROM store_members m
  JOIN users u ON u.id = m.user_id AND u.deleted_at IS NULL
  WHERE m.store_id = s.id AND m.deleted_at IS NULL AND m.role = 'owner'
  ORDER BY m.created_at LIMIT 1
) o ON true
LEFT JOIN LATERAL (
  SELECT l.mode, l.id, l.starts_at, l.expires_at
  FROM licenses l
  WHERE l.store_id = s.id AND l.revoked_at IS NULL AND l.deleted_at IS NULL
  LIMIT 1
) lic ON true
LEFT JOIN LATERAL (
  SELECT count(*) AS device_count,
         count(*) FILTER (WHERE d.sync_blocked) AS blocked_count,
         count(*) FILTER (
           WHERE d.last_sync_at IS NOT NULL AND d.last_sync_at < now() - interval '7 days'
         ) AS stale_count,
         max(d.last_sync_at)::timestamptz AS last_sync_at
  FROM devices d WHERE d.store_id = s.id AND d.deleted_at IS NULL
) dev ON true
WHERE s.deleted_at IS NULL
  -- Exact tenant lookup, for the detail endpoint and for provisioning. The directory's
  -- `search` is a LIKE over names, so it cannot be reused to find one store: two shops called
  -- "Toko Budi" and "Toko Budi Cabang" would match each other's query.
  AND (sqlc.narg('store_id')::uuid IS NULL OR s.id = sqlc.narg('store_id')::uuid)
  AND (sqlc.narg('search')::text IS NULL
       OR s.name ILIKE '%' || sqlc.narg('search')::text || '%'
       OR o.username ILIKE '%' || sqlc.narg('search')::text || '%'
       OR o.email ILIKE '%' || sqlc.narg('search')::text || '%'
       OR o.full_name ILIKE '%' || sqlc.narg('search')::text || '%'
       OR s.phone ILIKE '%' || sqlc.narg('search')::text || '%'
       OR s.whatsapp ILIKE '%' || sqlc.narg('search')::text || '%')
  AND (sqlc.narg('is_active')::boolean IS NULL OR s.is_active = sqlc.narg('is_active')::boolean)
  AND (sqlc.narg('mode')::text IS NULL OR lic.mode = sqlc.narg('mode')::text)
  AND (sqlc.narg('city')::text IS NULL OR s.city = sqlc.narg('city')::text)
  AND (sqlc.narg('province')::text IS NULL OR s.province = sqlc.narg('province')::text)
  AND (sqlc.narg('created_from')::timestamptz IS NULL OR s.created_at >= sqlc.narg('created_from')::timestamptz)
  AND (sqlc.narg('created_to')::timestamptz IS NULL OR s.created_at <= sqlc.narg('created_to')::timestamptz)
  AND (sqlc.narg('license_state')::text IS NULL
       OR (sqlc.narg('license_state')::text = 'none' AND lic.id IS NULL)
       OR (sqlc.narg('license_state')::text = 'scheduled' AND lic.id IS NOT NULL AND now() < lic.starts_at)
       OR (sqlc.narg('license_state')::text = 'active'
           AND lic.id IS NOT NULL AND now() >= lic.starts_at
           AND (lic.expires_at IS NULL OR now() < lic.expires_at))
       OR (sqlc.narg('license_state')::text = 'grace'
           AND lic.id IS NOT NULL AND lic.expires_at IS NOT NULL
           AND now() >= lic.expires_at
           AND now() < lic.expires_at + interval '7 days')
       OR (sqlc.narg('license_state')::text = 'expired'
           AND lic.id IS NOT NULL AND lic.expires_at IS NOT NULL
           AND now() >= lic.expires_at + interval '7 days'))
  AND (sqlc.narg('sync_status')::text IS NULL
       OR (sqlc.narg('sync_status')::text = 'none' AND coalesce(dev.device_count, 0) = 0)
       OR (sqlc.narg('sync_status')::text = 'blocked' AND coalesce(dev.blocked_count, 0) > 0)
       OR (sqlc.narg('sync_status')::text = 'never' AND coalesce(dev.device_count, 0) > 0
           AND dev.last_sync_at IS NULL)
       OR (sqlc.narg('sync_status')::text = 'stale' AND coalesce(dev.stale_count, 0) > 0)
       OR (sqlc.narg('sync_status')::text = 'healthy' AND coalesce(dev.device_count, 0) > 0
           AND dev.last_sync_at IS NOT NULL AND coalesce(dev.stale_count, 0) = 0
           AND coalesce(dev.blocked_count, 0) = 0));
