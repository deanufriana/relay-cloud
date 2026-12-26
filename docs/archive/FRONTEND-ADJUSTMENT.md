# Frontend Adjustment Guide

> **Applies to:** Web Portal, POS Client, and Desktop App  
> **Companion doc:** [`docs/DB-REFACTOR-PLAN.md`](DB-REFACTOR-PLAN.md)

This guide lists every **required frontend adjustment** and **newly available endpoint** resulting from the API refactor.

---

## 1. Breaking / Required Changes

### 1.1 Strict `lowerCamelCase` JSON Request Bodies

The server no longer runs `NormaliseRequestBody` to rewrite `snake_case` request keys to `camelCase`. All `POST`, `PATCH`, and `PUT` JSON bodies must send **canonical `lowerCamelCase`**.

Common fields to audit in your API client / payload builders:

| Old (`snake_case`) | New (`camelCase`) | Used In |
|--------------------|-------------------|---------|
| `invoice_seq_width` | `invoiceSeqWidth` | `PATCH /stores/:id` |
| `price_rounding` | `priceRounding` | `PATCH /stores/:id` |
| `invoice_format` | `invoiceFormat` | `PATCH /stores/:id` |
| `tax_rate` | `taxRate` | `PATCH /stores/:id`, `PATCH /settings` |
| `payment_method` | `paymentMethod` | `POST /transactions/checkout` |
| `discount_type` | `discountType` | `POST /transactions/checkout` |
| `discount_value` | `discountValue` | `POST /transactions/checkout` |
| `paid_amount` | `paidAmount` | `POST /transactions/checkout` |
| `business_date` | `businessDate` | `POST /transactions/checkout` |
| `customer_id` | `customerId` | `POST /transactions/checkout` |
| `device_id` | `deviceId` | `POST /transactions/checkout`, license status |
| `buy_price` | `buyPrice` | `POST /products`, `PATCH /products/:id` |
| `sell_price` | `sellPrice` | `POST /products`, `PATCH /products/:id` |
| `min_stock` | `minStock` | `POST /products`, `PATCH /products/:id` |
| `is_active` | `isActive` | `POST`/`PATCH` products, categories, stores |
| `category_id` | `categoryId` | `POST /products`, `PATCH /products/:id` |
| `unit_id` | `unitId` | `POST /products`, `PATCH /products/:id` |
| `app_version` | `appVersion` | `POST /sync/devices/register` |

> **Tip:** Responses were already `lowerCamelCase`; only outgoing request bodies need auditing. Sending `snake_case` keys will now be silently ignored during JSON binding (producing zero values or `422 VALIDATION_FAILED`).

---

### 1.2 Tightened RBAC Enforcement

Role checks are now enforced directly at the router layer:

| Endpoint | Required Role | Behavior for Unauthorized Role |
|----------|---------------|--------------------------------|
| `GET /reports/profit` | `admin` or `owner` | `403 FORBIDDEN` for `kasir` |
| `GET /reports/inventory-value` | `admin` or `owner` | `403 FORBIDDEN` for `kasir` |
| `POST /products/:id/image` | `kasir`, `admin`, or `owner` | `403 FORBIDDEN` otherwise |
| `POST /stores` | `superAdmin` | `403 FORBIDDEN` for non-super-admins |
| `POST /license/keys` | `superAdmin` | `403 FORBIDDEN` for non-super-admins |

**Frontend action:**
- Hide or gate the **Profit** and **Inventory Value** report pages/widgets for `kasir` users so they do not trigger `403` errors on dashboard load.
- Handle `403 FORBIDDEN` gracefully on admin/super-admin actions.

---

### 1.3 Auth Rate Limiting (`429 Too Many Requests`)

The following auth endpoints now share the IP-based login rate limiter:

- `POST /auth/login` *(existing)*
- `POST /auth/register` *(existing)*
- `POST /auth/refresh` *(newly rate-limited)*
- `POST /auth/reset-password` *(newly rate-limited)*

**Frontend action:**
- Use a **single-flight refresh mutex** in your HTTP interceptor so multiple concurrent `401` responses trigger only **one** `POST /auth/refresh` request instead of a burst that could hit `429`.
- Surface a friendly retry message when receiving `429`.

---

## 2. New Endpoints to Adopt

### 2.1 `POST /sync/devices/register`

Idempotently registers a POS terminal by `(store, name)` and issues a fresh 365-day, device-bound `offlineCredential` (previous active credentials for that device are revoked).

- **Auth:** Bearer token + `X-Store-Id`, role `kasir` or above.
- **Request (`201 Created`):**
  ```json
  {
    "name": "Kasir 1",
    "platform": "desktop",
    "appVersion": "1.2.0"
  }
  ```
  - `name` *(required, 1–100 chars)*
  - `platform` *(optional, default `"web"`)*: `"web"` | `"android"` | `"ios"` | `"desktop"`
  - `appVersion` *(optional)*
- **Response (`201 Created`):**
  ```json
  {
    "deviceId": "01941234-5678-7abc-8def-0123456789ab",
    "offlineCredential": "opaque-base64url-token",
    "offlineExpiresAt": "2027-12-26T00:00:00Z"
  }
  ```

**Frontend action:**
- Call `POST /sync/devices/register` during initial terminal setup / first login.
- Persist `deviceId` (send on checkout / license checks) and store `offlineCredential` securely (it is returned only once).

### 2.2 `GET /sync/devices`

Lists all registered terminals for the active store.

- **Auth:** Bearer token + `X-Store-Id`, role `admin` or `owner`.
- **Response (`200 OK`):** `{ "data": [ { "id", "storeId", "name", "platform", "appVersion", "lastSyncAt", "syncBlocked", "blockedReason", "createdAt", "updatedAt" } ] }`.

---

## 3. Pagination Contract Reference

Use the matching pagination hook for each endpoint type:

| Style | Query Parameters | Response Fields | Endpoints |
|-------|-----------------|-----------------|-----------|
| **Cursor (keyset)** | `cursor`, `limit` | `hasMore`, `nextCursor` | `GET /transactions`, `GET /admin/stores/:storeId/audit` |
| **Offset** | `page`, `perPage` | `total`, `page`, `perPage`, `totalPages` | `GET /products`, `GET /admin/stores` |

---

## 4. Database Refactor Impact

The PostgreSQL changes in [`docs/DB-REFACTOR-PLAN.md`](DB-REFACTOR-PLAN.md) (indexes, composite `(store_id, id)` FKs, `idempotency_keys` scoping, checkout batching, and `items_sold`/`total_cogs` rollups) are **100% transparent** to the frontend and require no additional client changes.
