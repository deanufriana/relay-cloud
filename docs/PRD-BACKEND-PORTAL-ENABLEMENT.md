# SenjaPOS Backend Enhancement PRD

**Document version:** 1.0.0  
**Status:** Proposed — implementation-ready  
**Product:** SenjaPOS  
**Scope:** Extend the existing Go + PostgreSQL API so the new landing page and web portal can use supported, secure APIs.  
**API baseline:** The attached SenjaPOS OpenAPI 3.1 contract (`Pasted text (2).txt`, API prefix `/api/v1`).

## 1. Executive summary

SenjaPOS already has a POS-focused backend API for authentication, stores, memberships, products, transactions, licenses, reports, synchronization, devices, and audit logs. The new public landing page and browser-based Owner/Super Admin portal require a small number of additional capabilities and clearer contracts around existing capabilities.

This is an **enhancement to the existing backend**, not a backend rewrite. Preserve the current Go + PostgreSQL architecture, existing endpoint behavior, the offline-first POS contract, and current TypeScript DTO naming. Extend the OpenAPI specification before or alongside implementation. Do not make the frontend infer permissions, manufacture report data, or depend on undocumented middleware behavior.

The backend must enable these outcomes:

1. A prospect can register a new owner and first store on a live deployment and receive a genuine 30-day trial.
2. Vendor staff can search and manage tenants, create a tenant with an owner, manage licenses/seats, and inspect terminal synchronization health without direct database or CLI access.
3. Owners can manage memberships across their stores, switch the active store safely, view reports, manage catalog and inventory, and see device/license status from a browser.
4. API access remains tenant-scoped, auditable, idempotent where appropriate, and compatible with the existing POS client.

## 2. Sources of truth and conflict handling

Use these artifacts in order of authority:

1. **Actual repository code and database migrations** for what is implemented today. Inspect them before changing behavior.
2. **The current OpenAPI contract** for the intended public API contract. Its `x-implementation` values identify incomplete work but do not prove runtime behavior.
3. **This PRD** for the additional portal/registration requirements and gaps.
4. **The earlier Web Portal/Landing Page PRD** for product intent and role expectations.

Important observations from the current OpenAPI contract:

- `GET /stores?scope=all` is described as Super Admin-only; `POST /stores` creates a store.
- `POST /auth/register` creates an owner and first store, but live registration is disabled by default after the database contains stores unless `ALLOW_REGISTRATION` changes that behavior.
- `GET /license/status` requires `X-Device-Id` and evaluates a terminal's seat. It is **not a safe substitute for a store-level license endpoint in a browser portal**.
- `POST /license/keys` issues a single-use activation key to a Super Admin; the raw key is returned only once. There is no key-list/history endpoint in the contract.
- License, report, sync/device, cash-session, and audit-log endpoint groups have `phase-*` implementation annotations. Confirm actual runtime availability before enabling dependent UI.
- Reports currently describe store-scoped data; there is no contract for cross-store aggregation or revenue grouped by terminal.
- The contract documents camelCase responses and accepts camelCase or snake_case request bodies. Do not break this rule.
- Auth result contains access and refresh tokens; access tokens last 24 hours and refresh tokens last 30 days. Refresh tokens rotate and are stored hashed.
- API errors use `application/problem+json`; clients must rely on the stable `code`, not only the HTTP status.
- Mutation idempotency (`Idempotency-Key`) and offline-operation idempotency (`opId`) are separate key spaces.

If a point differs from the running implementation, document the discrepancy and update the contract/tests intentionally instead of silently guessing.

## 3. Goals

- Expose a reliable public self-service registration flow for live multi-tenant installations.
- Provide Super Admin tenant overview and lifecycle administration through supported endpoints.
- Provide store-level license information and administrative license assignment/renewal/revocation without impersonating a terminal.
- Allow owners to receive reports aggregated across stores they are authorized to manage.
- Provide per-terminal report aggregation and operational health data required by the owner console.
- Make store scope explicit and enforce it server-side on every tenant-scoped operation.
- Keep all important administrative and commercial state changes auditable.
- Maintain backward compatibility for existing POS flows and payloads where feasible.

## 4. Non-goals

- Rewriting the existing POS transaction, sync, inventory-ledger, or cash-session architecture.
- Building the frontend, page layouts, visual components, or a separate billing/payment gateway.
- Processing online payments or automatic recurring charges. License activation and renewal are administrative operations in v1.
- Adding real-time websockets or live dashboards. Polling/refetch on page focus is sufficient for v1.
- Replacing PostgreSQL, the Go framework, or the current API prefix.
- Allowing Super Admins to inspect tenant transaction contents by default. Tenant administration should expose only the operational/aggregate data required for support, unless an explicitly audited support workflow is approved.

## 5. System and domain assumptions

### 5.1 Existing backend

- Language/runtime: Go, using the framework already adopted by the repository.
- Database: PostgreSQL with migrations managed by the existing project.
- Contract: OpenAPI 3.1 served at `/openapi.yaml` when available.
- API prefix: `/api/v1`.
- Money: whole IDR rupiah integers in JSON. Never use floating-point values in money calculations. `taxRate` remains an exact decimal string.
- IDs: UUIDs as defined by the contract.
- Time: store-local business dates; each store has a timezone, defaulting to `Asia/Jakarta`.
- Authentication: bearer access token plus rotating refresh token under the existing contract. Add a browser-safe session option only through an explicit, documented API change.
- Existing data semantics: product stock is backed by the stock movement ledger; sales can be recorded offline and synced later; a license seat is a terminal, not a user.

### 5.2 Tenant identity and request scope

A **store is the tenant boundary**. Users are global identities and have store-specific memberships. A user can be an owner in one store and have another role in a different store if the existing membership model allows it.

The OpenAPI document must specify one unambiguous tenant-selection mechanism for store-scoped resources. The earlier POS flow uses `X-Store-Id`, but the provided OpenAPI does not consistently declare it. Resolve this gap before frontend integration:

- Preferred for compatibility: document and enforce `X-Store-Id` on all store-scoped routes that do not already include `{storeId}` in the path.
- Routes containing `{storeId}` must authorize that exact store and must not trust a conflicting header.
- Super Admin cross-tenant endpoints must use an explicit `/admin/...` path and explicit target store ID, not an arbitrary header.
- Reject missing, malformed, inactive, or unauthorized tenant scope with a stable problem code. Never default a multi-store user to an arbitrary store.
- Every query and mutation must be tenant-scoped in the service/data layer, not merely hidden by the UI.

### 5.3 Roles

Keep the current separation between the global `isSuperAdmin` attribute and store membership roles `owner`, `admin`, and `kasir`.

| Capability                                    |                                                   Super Admin |                    Owner |                                    Admin |                     Kasir |
| --------------------------------------------- | ------------------------------------------------------------: | -----------------------: | ---------------------------------------: | ------------------------: |
| Manage all tenants and issue license keys     |                                                           Yes |                       No |                                       No |                        No |
| Create a tenant manually and assign its owner |                                                           Yes |                       No |                                       No |                        No |
| Manage license for a tenant                   |                                         Yes, via admin routes |           Own store only |                            No by default |                        No |
| Read owner web console                        | Support/read-only only, if explicitly implemented and audited |                      Yes |       Assigned store(s), restricted data |                        No |
| Manage staff memberships                      |                            Support only if explicitly audited |                      Yes | May create/manage kasir memberships only |                        No |
| Promote user to owner                         |                                  Yes, for tenant provisioning | Yes, within their stores |                                       No |                        No |
| Read profit/COGS and financial reports        |                                                 No by default |                      Yes |        Yes if allowed for assigned store |                        No |
| Manage catalog and inventory                  |        Support only through explicit audited support workflow |                      Yes |                                      Yes | Not through web portal v1 |
| Block/unblock terminal sync                   |               Cross-tenant admin support endpoint if required |                Own store |                            No by default |                        No |

Every permission must be enforced on the server. UI role checks are only a usability layer.

## 6. Functional requirements

### BR-001 — Public self-service registration and trial provisioning

**Problem:** The current registration behavior is primarily a first-database bootstrap. Public registration on a live system must not require an operator to reconfigure the database every time a new customer signs up.

Requirements:

1. Allow public registration when the deployment explicitly enables it (e.g. `ALLOW_PUBLIC_REGISTRATION=true`). Preserve a separate safe bootstrap mode for fresh installations. Do not expose unrestricted registration accidentally by changing defaults.
2. Add/confirm request fields for owner name, username, email, password, WhatsApp, store name, address, city, province, and timezone. City and province must be persisted if the landing page collects them.
3. Create the owner identity, first store, owner membership, store defaults (catalog categories, units, expense categories/settings as currently seeded), and 30-day trial entitlement in one database transaction.
4. The first successful registration must not leave a user without a store, a store without an owner, or a store without the expected trial entitlement.
5. The registration response must follow the existing `AuthResult` response shape or a documented backward-compatible extension. If auto-login is returned, return the authorized store list and a stable next-step response.
6. Normalize email for uniqueness checks and preserve the contract's global username uniqueness. Return non-sensitive duplicate errors; do not reveal whether a separate account exists beyond what is required for usable signup.
7. Add IP and identifier-based rate limiting, request-size limits, password policy enforcement (current minimum 8/max 72 characters), and replay protection using `Idempotency-Key` for create operations.
8. Repeated submission with the same idempotency key and same request body must not create duplicate stores or trials. Same key with a different body returns `409 IDEMPOTENCY_KEY_REUSED`.
9. Trial startsAt, expiresAt, graceUntil, plan, mode, and status must be persisted and returned consistently. The trial duration is exactly 30 calendar days or a precisely defined 30×24-hour period; choose one definition and test it. Recommended default: UTC instant `createdAt + 30 days`, rendered in the store timezone.
10. Public registration must not depend on a terminal-specific `X-Device-Id`. A browser identity is not a POS terminal and must not consume a device seat.
11. If email verification or CAPTCHA is not available in the existing deployment, do not claim it happened. Protect production registration with rate limiting and configurable anti-abuse controls. Add email verification before production if SMTP/provider configuration becomes available.

**Acceptance criteria**

- New signup on a populated production-like database succeeds only when public signup is enabled.
- Registration persists owner, store, membership, defaults, and trial atomically.
- Duplicate requests do not produce duplicate tenants.
- Public registration never assigns a terminal seat or requires `X-Device-Id`.
- Disabled public signup rejects the request with a documented response and leaves no partial rows.

### BR-002 — Tenant directory for Super Admin

Expose a paginated tenant directory and detail view. Existing `GET /stores?scope=all` may remain for lightweight store listing; add a dedicated admin summary endpoint instead of turning every store response into a large dashboard response.

Required data per tenant summary:

- Store ID, store name, active/inactive status, createdAt, city/province if collected.
- Primary owner identity and owner membership status, where available.
- License plan, mode (`offline`/`online`), lifecycle status, startsAt, expiresAt/perpetual, graceUntil, `deviceSeats`, active seats, and remaining seats.
- Most recent terminal sync timestamp (`lastSyncAt`) and count of active/blocked/stale terminals.
- Registration source (self-service/manual) if useful for operations.

Required filters: search by store/owner name/email/phone, license status, mode, active status, sync health, and creation date. Use offset pagination for the directory with a maximum page size of 100. Return `{ data, meta }` and stable sort order.

Proposed endpoints:

- `GET /admin/stores?search=&licenseState=&mode=&isActive=&syncStatus=&page=&perPage=`
- `GET /admin/stores/{storeId}`
- `POST /admin/stores` for manual tenant provisioning and owner assignment in one transaction (existing `POST /stores` can remain as a lower-level operation if backward compatibility requires it).
- `PATCH /admin/stores/{storeId}` for administrative active/status metadata changes if existing `PATCH /stores/{id}` is not appropriate for cross-tenant scope.

The summary endpoint must not return transaction line items, customer data, passwords, refresh tokens, activation-key hashes, or private fields not needed for administration.

### BR-003 — Administrative tenant creation

Super Admins need to create a tenant for assisted/offline sales or support cases.

`POST /admin/stores` must support either:

- an existing owner user ID, or
- a new owner object with the minimum required identity fields.

It must create the store, attach an owner membership, initialize the store defaults, and optionally attach a selected entitlement in one transaction. If an owner identity is already used by another tenant, attach that existing global user rather than duplicating the identity. Enforce that at least one active owner remains assigned to every active tenant.

The operation must be auditable and idempotent. The raw password must never be logged. Do not email credentials unless a configured delivery system is implemented; otherwise show the operator a one-time secure provisioning flow or require the owner to set a password through a documented mechanism.

### BR-004 — Store membership and staff management

Reuse the existing `/users` and `/users/{id}/memberships...` endpoints where they satisfy the requirement. Extend only where necessary.

1. Owners can create staff, update staff profile/status, assign them to stores, and deactivate them.
2. Owners can promote a member to `owner` for a store they own. Admins may create/manage `kasir` memberships only; they cannot assign `admin` or `owner`.
3. One global identity may belong to multiple stores. Adding a membership must not create a duplicate user.
4. Removing a user from one store must not automatically delete their other memberships.
5. Deactivating a user globally and deactivating a membership in one store are distinct actions; document and test both behaviors.
6. Do not allow demotion/deactivation/removal of the last active owner of a store.
7. The contract currently mentions a supervisor PIN in product requirements but no supervisor-PIN API exists. Do not place a PIN in a plaintext user field. Either exclude PIN management from v1 or add a dedicated set/reset flow with a salted password-grade hash, rate limits, and audit trail.
8. Usernames remain globally unique. The backend should return a clear `409 DUPLICATE` code to help the UI explain a collision and suggest a store-qualified username.

### BR-005 — Store-level license contract

The current `GET /license/status` requires `X-Device-Id` and returns a terminal's seat state. Keep that endpoint for the POS client, but provide a separate store-level license representation for browser owners and Super Admins.

Proposed endpoints:

- `GET /stores/{storeId}/license` — Owner can read license data for a store they own. If current-store scoping is preferred, `GET /license/summary` may be used instead, but the response must not require a terminal ID.
- `GET /admin/stores/{storeId}/license` — Super Admin can read a tenant's license.
- `PUT /admin/stores/{storeId}/license` — Super Admin assigns/changes mode, plan, duration/perpetual status, start time, seat count, and administrative note.
- `POST /admin/stores/{storeId}/license/revoke` — Super Admin revokes a tenant license with a required reason.
- `GET /admin/license-keys` — optional key history with redacted key values only, creator, tier/mode, duration, created/redeemed status, createdAt, and redemption metadata if persisted. Never return the raw key after creation.
- Keep `POST /license/keys` as the create-key action and return the raw key exactly once.

License fields and semantics:

- `plan`: `trial` or `standard` per current contract unless a migration expands it.
- `mode`: `offline` (perpetual/offline mode when no expiry) or `online` (subscription/sync mode), using current domain rules.
- `deviceSeats` counts POS terminals, not staff users or browser sessions.
- `expiresAt: null` means perpetual only where the chosen mode/license policy allows it.
- Define exact status semantics. The current contract describes `state=grace` as a license that has not started yet, which conflicts with ordinary “grace period” wording. Preserve the current wire value for compatibility until consumers are migrated, but document its real meaning (scheduled/not-yet-started) and add a distinct `gracePeriod`/`accessStatus` field or an additive status value for an actual post-expiry grace interval. Do not mislabel future licenses as “Grace Period” in the UI.
- License activation/revocation affects management features and terminal rules exactly as specified by the POS/license engine. Never silently block the ability to record sales solely because a license is expired; retain the existing contract's offline-first safety behavior.
- Every administrative license operation must create an audit event with actor, target store, old/new values, reason, and timestamp.

### BR-006 — Terminal inventory and seat management

The current sync group provides store-level `GET /sync/devices`, block, and unblock operations. Keep their meaning unchanged.

Requirements:

1. Expose device ID, name, platform, app version, `lastSyncAt`, stale status, pending count, remaining invoice supply, sync-block state, and blocked reason to authorized store owners.
2. Super Admin needs a cross-tenant device list or tenant-detail aggregation so vendor staff can diagnose synchronization without impersonating the owner.
3. Distinguish three operations in the domain and audit log: block/unblock sync, release/deactivate a lost terminal's license seat, and delete/forget a device record. They are not synonyms.
4. Add a safe owner/admin (as policy allows) and Super Admin endpoint for releasing a terminal seat or revoking its device-bound credential. Require confirmation, actor, and reason. A blocked terminal endpoint is not a replacement for license-seat deactivation.
5. A released/lost device must not continue using a revoked device-bound sync credential. Existing pending offline data and its recovery implications must be stated in the response and operational docs before the operation is allowed.
6. Never return raw offline credentials or stored hashes from listing endpoints.

Proposed admin endpoints:

- `GET /admin/stores/{storeId}/devices`
- `POST /admin/stores/{storeId}/devices/{deviceId}/release-seat` (or a documented equivalent)
- Retain `/sync/devices/{id}/block` and `/unblock` for sync-block behavior.

### BR-007 — Single-store and multi-store reporting

Store-scoped reporting endpoints already exist in the OpenAPI contract, but most are marked `phase-5`; validate and finish them before exposing related UI. Prioritize:

- `GET /reports/dashboard`
- `GET /reports/sales-trend?days=7|30|90`
- `GET /reports/profit?from=&to=`
- `GET /reports/payment-breakdown?from=&to=`
- `GET /reports/expense-breakdown?from=&to=`
- `GET /reports/top-products?from=&to=&limit=`
- `GET /reports/cashier-performance?from=&to=`
- `GET /reports/inventory-value`
- `GET /reports/inventory-alerts`
- `GET /reports/export?type=&format=`

Rules:

1. Every report must use the store's timezone/business date and the existing business rules. A date range is inclusive; reject `from > to`.
2. Exclude voided sales from sales/profit calculations. Use the API's documented COGS formula: `grossProfit = (revenue - taxTotal) - cogs`; `cogs = sum(buyPrice × quantity)` for non-voided items. Expenses and net profit must follow the existing backend specification.
3. Return whole rupiah integers, not formatted money strings. Never recompute accounting math from rounded UI values.
4. Charts must receive a complete timeline where specified (zero-value days included), not an array with missing days.
5. Keep payment-method amounts and counts separate.
6. Low-stock, out-of-stock, and oversold alerts must remain separate. Negative stock can be a legitimate result of offline oversell reconciliation and must not be silently clamped.
7. Avoid N+1 queries. Use indexed and bounded aggregations and test representative store sizes.

Add multi-store and device-specific report endpoints:

- `GET /reports/multi-store/dashboard?from=&to=` — Owner-only aggregate across stores in which the caller has an active owner membership. Optionally accept `storeIds`; validate every ID against the caller's authorized stores. Never treat a supplied store ID as authorization.
- `GET /reports/multi-store/sales-trend?from=&to=&days=` — return aggregate timeline plus per-store breakdown if required by the UI.
- `GET /reports/device-performance?from=&to=` — totals grouped by POS terminal/device, with stable device identity and transaction counts. Ensure transactions retain a trustworthy `deviceId` through online and offline sync.

If a user only has one authorized store, the frontend may use store-scoped endpoints rather than multi-store endpoints. Do not aggregate stores the caller is not authorized to see.

### BR-008 — Audit log access and support transparency

Existing `/audit-logs` and `/audit-logs/{id}` are keyset-paginated, and currently annotated `phase-4b`. Finish and document them.

- Owner/admin may read only logs allowed by the established role policy for their own store. Super Admin support should use explicit `/admin/audit-logs` filtering by target store, actor, action, entity, and date range.
- Use keyset pagination with opaque `meta.nextCursor`, `meta.hasMore`; do not claim a total when the contract says it does not exist.
- Keep field-level diffs. Never include password values, refresh tokens, raw activation keys, raw offline credentials, or supervisor PINs in before/after data.
- Log login/security actions and every tenant/owner/license/seat change that affects access or commercial state.
- Administrative audit records must identify the operator and target tenant.

### BR-009 — Tenant-safe endpoint contract

The OpenAPI contract currently has store-scoped resource routes without a consistently visible store selector. Before frontend development relies on this, document all route scoping explicitly.

- Add/reuse a common `X-Store-Id` header parameter for current-store endpoints that do not have `{storeId}` in the path.
- Validate membership role and store active status for every request.
- Cross-tenant admin routes should use explicit `/admin/.../{storeId}` paths and Super Admin authorization.
- Use `404` for missing or inaccessible tenant resources where the contract intentionally prevents tenant enumeration.
- Never trust role or store identity sent in request bodies.
- A browser store switch must not mutate or widen a user's server-side permission. It selects a permitted context only.

### BR-010 — Authentication, session, and recovery

1. Preserve current login, refresh rotation, logout, `/auth/me`, change-password, and reset-password behavior.
2. Implement password-reset request only when a real delivery mechanism is configured. The current contract explicitly says `/auth/forgot-password` is not implemented because there is no mail transport. Do not return a fake “email sent” success.
3. Add a browser-safe refresh-token strategy before production. Preferred option: HttpOnly, Secure, SameSite cookie with CSRF protection for browser flows while preserving the existing token-body contract for existing clients. If this is too large for v1, document the approved threat model and do not store long-lived refresh tokens in `localStorage`.
4. Configure production CORS with an exact allowlist for the landing page and portal origins. Never use wildcard credentialed CORS.
5. Rate-limit login, refresh where appropriate, registration, password reset, and activation-key redemption. Keep unknown-account and wrong-password responses indistinguishable.
6. Revoke affected sessions when password changes/resets or account status/security changes require it.

### BR-011 — Error, pagination, and mutation behavior

- Failures use `application/problem+json` and a stable `code`.
- Request validation errors include field-level messages compatible with frontend forms.
- Use offset pagination for slow-changing catalog/directory collections and keyset pagination for append-only audit, transaction, cash-session, and sync-conflict resources.
- Maximum page size is 100 unless the existing contract explicitly defines a different `limit` maximum.
- Every externally retryable create/update that risks duplicates must implement `Idempotency-Key` per the current standard.
- Never reuse `opId` as `Idempotency-Key` for sync batches.
- Exports must return the correct MIME type and content-disposition filename, and must be tenant-scoped.

## 7. Required API delta summary

This table distinguishes current contract capabilities from the changes needed by the portal. Endpoint naming is proposed and may be adjusted to match repository conventions, but the capability and contract must remain explicit.

| Capability                             | Current contract                                                                                     | Required change                                                                                              |
| -------------------------------------- | ---------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------ |
| Public registration on live deployment | `POST /auth/register`, disabled by default after first store                                         | Controlled public signup flag, rate limit, idempotency, city/province fields, atomic 30-day trial assignment |
| Tenant directory                       | `GET /stores?scope=all` for Super Admin                                                              | `GET /admin/stores` with owner, license, seat, and latest-sync summary plus filters                          |
| Manual tenant + owner provisioning     | `POST /stores` creates store only; membership endpoints exist                                        | Atomic `POST /admin/stores` supporting existing/new owner                                                    |
| Store license for browser              | `GET /license/status` requires `X-Device-Id`                                                         | Add owner and admin **store-level** license summary endpoints independent of terminal IDs                    |
| Direct vendor license assignment       | Activation/key redemption actions are mostly current-store oriented; `POST /license/keys` mints keys | Explicit Super Admin assign/extend/revoke endpoint for a target store, audited                               |
| License key history                    | Key create only                                                                                      | Optional redacted key-list/history endpoint; raw key never returned again                                    |
| Owner multi-store dashboard            | Store-scoped reports are listed                                                                      | Add authorized multi-store aggregate endpoint(s)                                                             |
| Revenue by terminal                    | Cashier performance exists; device aggregation is absent                                             | Add device-performance report and preserve `deviceId` on transactions                                        |
| Super Admin device health              | `GET /sync/devices` is store-scoped                                                                  | Add cross-tenant device listing/tenant detail summary                                                        |
| Release a lost device seat             | Block/unblock exists; these are sync controls                                                        | Add separate seat-release/credential-revocation operation                                                    |
| Store context on resource APIs         | `X-Store-Id` used by earlier POS flow but not consistently declared in OpenAPI                       | Formalize tenant header and authorize it consistently                                                        |
| Audit UI support                       | `/audit-logs` and detail are marked `phase-4b`                                                       | Finish owner/store audit and add cross-tenant admin audit query if needed                                    |
| Password recovery                      | `forgot-password` returns 501 until mail transport exists                                            | Implement with a real delivery provider or explicitly defer UI flow                                          |
| Supervisor PIN                         | Mentioned in product requirements but absent from schema                                             | Defer, or add separate hashed PIN setup/reset API with abuse controls                                        |

## 8. Data model and migration requirements

Inspect the real schema before writing migrations. Use additive migrations where possible and preserve existing POS records.

Potential additions/changes:

- Store contact/location: `city`, `province`, and `registrationSource` if these are to be shown in the portal.
- Tenant/license summary: efficient access to the current entitlement and seat counts; avoid denormalized copies that can drift from authoritative license/device rows.
- Device lifecycle: an explicit seat/device status and credential-revocation state distinct from `syncBlocked`.
- Transaction origin: a trustworthy `deviceId` on each transaction/transaction event if device-level reporting cannot otherwise be derived.
- License lifecycle semantics: an explicit distinction between future/scheduled activation and an actual post-expiry grace period, while keeping old consumers compatible.
- Audit metadata for actor, target tenant, reason, action, and field-level diff.
- Registration idempotency and rate-limit records using existing infrastructure if available.

Migration rules:

1. No destructive or data-loss migration without a reviewed migration plan.
2. Backfill new nullable location fields without fabricating values. Legacy rows may remain null.
3. Keep money values as integer rupiah or exact database numeric fields as the current contract specifies.
4. Add indexes for tenant scoping, license state/expiry, membership lookup, device last-sync, and report filters after checking existing indexes and query plans.
5. Each migration needs up/down or the project's documented rollback approach, idempotent deployment behavior, and tests.
6. Avoid duplicating authoritative license state into store rows unless it is a deliberate cached read model with a reconciliation strategy.

## 9. API implementation guidance

### 9.1 Contract-first workflow

1. Inspect handlers, middleware, service boundaries, migrations, and tests first.
2. Update `openapi.yaml` for new fields/routes/errors before implementation.
3. Implement domain/service logic and authorization checks.
4. Add migration(s) if needed.
5. Add unit, repository/integration, handler/contract, and authorization tests.
6. Generate or validate client types from the final contract.
7. Add implementation annotations only when behavior is actually complete and tested; do not mark it `done` because a handler stub exists.

### 9.2 Response envelope conventions

Continue the existing conventions. Collections use `{ data, meta }`. Keep camelCase response fields. For newly added tenant directory, license history, and report responses, define all nullable fields, enum values, sort behavior, and pagination semantics in OpenAPI.

### 9.3 Security requirements

- Enforce authentication, Super Admin checks, membership/role checks, active status, and tenant scope in server middleware/service code.
- Use parameterized queries and validate every identifier.
- Keep passwords hashed using the algorithm already in the backend; never return/log password hashes.
- Keep refresh tokens and activation/offline credentials hashed at rest according to the current contract.
- Do not expose raw activation keys a second time.
- Limit file uploads by size, MIME/magic bytes, and safe storage rules as already specified by the API contract.
- Avoid putting secrets or sensitive tenant data in application logs.
- Record security- and license-related admin actions in immutable/append-only audit history.
- Apply rate limiting and generic error responses to auth/registration flows.

### 9.4 Performance and reliability

- Tenant directory and dashboard endpoints should have bounded responses, filters, and explicit pagination.
- Do not return all transactions or all devices just to render a summary card.
- Make multi-store reporting use only store IDs authorized for the caller and run bounded aggregation queries.
- Target p95 under 500 ms for common portal list/detail queries at the agreed test dataset, excluding export generation. Report endpoints should target p95 under 1.5 s at the agreed dataset; measure before tuning.
- Exports may be slower but must have limits, safe filenames, and stable data scope.
- Repeated idempotent requests must return a deterministic original result.

## 10. Testing requirements

### Unit tests

- Trial duration and lifecycle state transitions (future, active, grace-period, expired, revoked, perpetual).
- Role policy matrix and membership edge cases, especially last-owner protection.
- Multi-store report aggregation and exclusion of inaccessible stores.
- Device seat counts, seat release, credential revocation, and sync-block separation.
- Monetary/report calculations, tax, COGS, refunds, voided transactions, and business-date boundaries.

### Integration/contract tests

- Registration creates all required rows in one transaction; forced errors roll back all rows.
- Registration idempotency and duplicate identity handling.
- All store-scoped routes reject cross-tenant reads/writes, including UUIDs belonging to another store.
- Super Admin endpoints accept valid cross-tenant access only for `isSuperAdmin=true` identities.
- Owner multi-store reports include exactly authorized owner stores.
- License endpoints do not consume a device seat for a browser request.
- Admin device release invalidates the expected credentials and does not silently erase pending data.
- API error responses remain `application/problem+json` with stable codes.
- Pagination does not skip/repeat rows across keyset pages.
- Existing POS regression suites pass, especially login, checkout, offline sync, license verification, invoice blocks, cash sessions, and stock movement ledger.

### Security tests

- Registration abuse/rate-limit scenarios.
- Role escalation through request-body manipulation.
- Tenant ID tampering in headers, query parameters, paths, and nested payloads.
- Refresh replay and session invalidation.
- Secrets do not leak in API responses, logs, exports, or audit diffs.

## 11. Rollout plan

### Phase A — Contract and tenant-scope correctness

- Inspect current implementation and settle `X-Store-Id` behavior.
- Make OpenAPI role/scope annotations complete.
- Add contract and cross-tenant authorization tests.
- Fix any existing discrepancies without changing POS behavior.

### Phase B — Live signup and trial

- Add controlled public registration, missing fields, atomic trial provisioning, idempotency, and anti-abuse controls.
- Validate on a populated staging database before enabling production signup.

### Phase C — Super Admin tenant and license management

- Tenant directory/detail, manual creation, direct license assignment/revocation, audit trail, seat/device administration, and key history if approved.

### Phase D — Reports and owner console support

- Complete current `phase-5` reporting routes.
- Add multi-store and per-device reports.
- Complete device/audit endpoints and performance tests.

### Phase E — Production hardening

- Browser-safe session approach, CORS, password recovery, observability, rate limits, and rollout flags.

Feature flags must permit disabling public registration and any new admin surface without taking down POS sales/sync operations.

## 12. Definition of done

The backend work is done when:

- The updated OpenAPI contract documents every route, request, response, permission, tenant scope, status, pagination mode, error code, and idempotency rule required by this PRD.
- Public signup and trial are atomic, protected, and tested.
- Super Admin tenant/license/device workflows work without direct DB access.
- Owner store-level license data does not require a terminal ID.
- Multi-store and device-level reporting are authorized and tested.
- All tenant boundaries are checked server-side.
- Existing POS and offline-first regression tests pass.
- New migrations and rollback notes are reviewed.
- Operational configuration and deployment instructions are documented.
- Any remaining endpoint marked planned/phase is explicitly listed as not yet available; no feature is falsely marked complete.

## 13. Open implementation decisions (defaults are specified)

These are decisions for the engineer to verify against the repository; do not block initial work by asking the product owner again unless the repository makes a choice impossible.

| Decision                                   | Default                                                                                                               |
| ------------------------------------------ | --------------------------------------------------------------------------------------------------------------------- |
| Public registration availability           | Disabled unless `ALLOW_PUBLIC_REGISTRATION=true`                                                                      |
| Trial duration                             | 30 days from signup completion, stored as an absolute UTC expiry                                                      |
| Tenant context for current-store APIs      | Explicit `X-Store-Id`, documented and enforced; path store ID wins when present                                       |
| Tenant directory pagination                | Offset, default 20, max 100                                                                                           |
| Audit/transaction history pagination       | Existing opaque keyset cursor                                                                                         |
| License seats                              | POS terminals only; browser sessions do not consume seats                                                             |
| Device blocking vs license-seat release    | Separate operations and separate audit actions                                                                        |
| Super Admin visibility into financial data | Aggregate operational summary only by default; no transaction-detail access unless separately approved                |
| Email verification/password recovery       | Do not pretend to send email; add a real provider before enabling those flows in production                           |
| Supervisor PIN                             | Exclude from v1 unless actual POS code proves it is required; if required, implement as a separate hashed secret flow |

## 14. Related references

- Existing backend API contract: `Pasted text (2).txt` (OpenAPI 3.1, `/api/v1`).
- Product direction: `Pasted markdown(8).md` (Web Portal, Super Admin/Owner Console, Landing Page).
- OpenAPI Specification: https://spec.openapis.org/oas/v3.1.0
