# Web Frontend Rules (`web/`)

Conventions for working on the **RelayPOS Web** portal and landing page inside `web/` of `relay-cloud`.

---

## 1. Tech Stack & Toolchain

- **Framework:** Vue 3 (`^3.5`) + TypeScript (`~5.8`)
- **Bundler / Runner:** Vite+ (`vp`, not raw `npm`/`npx` for dev/check/test/build)
- **Styling & UI:** Tailwind CSS v4 + `shadcn-vue` (`reka-ui`, `class-variance-authority`, `clsx`, `tailwind-merge`, `@lucide/vue`)
- **State & Routing:** Pinia 3 + Vue Router 4
- **Rendering:** `vite-ssg` + `@unhead/vue`
  - **Public SEO-prerendered routes:** `/`, `/pricing`, `/download`, `/signup`, `/help`
  - **Authenticated SPA routes:** `/app/*` (Owner Web Console), `/internal/ops/*` (Super Admin Console)
- **Runtime:** Node `>=24.0.0`

Design system and visual tokens live in [`docs/DESIGN-WEB.md`](../../docs/DESIGN-WEB.md). Product scope lives in [`docs/PRD-WEB-PORTAL-AND-LANDING-PAGE.md`](../../docs/PRD-WEB-PORTAL-AND-LANDING-PAGE.md).

---

## 2. API Contract & Auth Rules

The authoritative HTTP contract is [`docs/openapi.yaml`](../../docs/openapi.yaml).

1. **Strict `lowerCamelCase` JSON request bodies.** The server does not rewrite `snake_case` keys. Sending `snake_case` produces zero values or `422 VALIDATION_FAILED`.
2. **Tenant header:** Send `X-Store-Id` on every store-scoped endpoint. Cross-tenant IDs return `404`/`409`.
3. **Single-flight token refresh:** `POST /auth/refresh` is IP rate-limited. Serialize concurrent `401` refresh attempts behind a single-flight mutex so multiple parallel requests trigger only one refresh call.
4. **RBAC gating:** Hide or gate `adminOnly` report pages/widgets (`/reports/profit`, `/reports/inventory-value`, `/reports/cashier-performance`, `/reports/device-performance`) for `kasir` users to avoid unnecessary `403 FORBIDDEN` calls.
5. **No fake/invented fields:** Do not invent response properties or fallback heuristics. If a backend field is missing or ambiguous, stop and check `docs/openapi.yaml` or ask.

---

## 3. Commands

Run from repo root via `Makefile` (preferred) or inside `web/` via `vp`:

```sh
make web-install   # cd web && vp install
make web-dev       # dev server proxying /api to localhost:8080
make web-mock      # dev server with VITE_USE_MOCK=true (no Go/Postgres needed)
make web-check     # vp check && vp run type-check && vp test --run
make web-build     # production SSG prerendered build
```

CI runs `web_check` in `.gitlab-ci.yml` on changes to `web/**`:
`vp install --frozen-lockfile && vp check && vp run type-check && vp test --run && vp run build`.

---

## 4. Verification Checklist

Before claiming any `web/` task complete:

- [ ] `make web-check` passes (lint/format, `vue-tsc --noEmit`, unit tests).
- [ ] `make web-build` succeeds if routes, SSG prerendering, or build config changed.
- [ ] API requests send canonical `lowerCamelCase` keys and `X-Store-Id` where required.
- [ ] Visual/token changes align with `docs/DESIGN-WEB.md`.
