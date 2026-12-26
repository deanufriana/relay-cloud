-- Super Admin tenant directory (BR-002). Lateral joins avoid per-row scans; staleness is 7 days.
-- name: ListAdminStores :many
SELECT
  s.id, s.name, s.city, s.province, s.phone, s.whatsapp, s.is_active, s.created_at,
  s.registration_source,
  count(*) OVER () AS total_count,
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
           AND coalesce(dev.blocked_count, 0) = 0))
ORDER BY s.created_at DESC, s.id DESC
LIMIT sqlc.arg('per_page') OFFSET sqlc.arg('offset');
-- Fallback count for empty pages; WHERE clause must match ListAdminStores.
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
