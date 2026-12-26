# Documentation Index (`docs/`)

Use this index to know which documents are **normative** (must be followed), **active** (current
backlog/runbooks), **archived** (already implemented), or **external** (belong to `relay-pos`).

> Where [`PRD-BACKEND.md`](PRD-BACKEND.md) conflicts with [`../README.md`](../README.md)'s
> 21-row deviation table, **the README / code wins**.

| Document | Category | Status | Scope | Notes |
| --- | --- | --- | --- | --- |
| [`openapi.yaml`](openapi.yaml) | API Contract | **Normative** | Backend / Web / Desktop | Single source of truth for HTTP routes and schemas (verified by `internal/architecture/openapi_test.go`) |
| [`PRD-BACKEND.md`](PRD-BACKEND.md) | Spec | **Normative** | Backend | Core backend business rules (§6), DoD (§14), decision log (§15). Subject to README deviations |
| [`PRD-OFFLINE-VS-ONLINE-LICENSING.md`](PRD-OFFLINE-VS-ONLINE-LICENSING.md) | Spec | **Normative** | Cross-Repo | Offline (perpetual) vs online (subscription) licensing model |
| [`PRD-WEB-PORTAL-AND-LANDING-PAGE.md`](PRD-WEB-PORTAL-AND-LANDING-PAGE.md) | Spec | **Normative** | Web (`web/`) | Marketing landing page, Owner Console, and hidden Super Admin Console |
| [`DESIGN-WEB.md`](DESIGN-WEB.md) | Design System | **Normative** | Web (`web/`) | Visual tokens, layouts, and component standards for `web/` |
| [`PRD-BACKEND-PORTAL-ENABLEMENT.md`](PRD-BACKEND-PORTAL-ENABLEMENT.md) | Enhancement PRD | **Active (Phase E pending)** | Backend | Phases A–D implemented (see `README.md`); Phase E (production hardening) not started |
| [`ENGINEERING-BACKLOG.md`](ENGINEERING-BACKLOG.md) | Backlog | **Active** | Backend / Web | Testing/coverage strategy, known caveats, security follow-ups, console gaps |
| [`TASK-UPDATER-SERVER.md`](TASK-UPDATER-SERVER.md) | Runbook / Task | **Active** | Backend / Release | Server routes implemented; no signed release published yet |
| [`../relay-pos/docs/PRD-FRONTEND.md`](../../relay-pos/docs/PRD-FRONTEND.md) | External Spec | **External Reference** | Desktop (`relay-pos`) | React 19 + Tauri desktop cashier app spec — lives in the `relay-pos` repo, not duplicated here |
| [`archive/BACKEND-TASK-ITEMS-SOLD.md`](archive/BACKEND-TASK-ITEMS-SOLD.md) | Task | **Implemented / Archive** | Backend | `itemsSold` is exposed on `GET /transactions` and denormalized on `transactions` |
| [`archive/DB-REFACTOR-PLAN.md`](archive/DB-REFACTOR-PLAN.md) | Plan | **Implemented / Archive** | Backend / DB | Phases 1–3 implemented in-place in migrations `0001`–`0008` |
| [`archive/FRONTEND-ADJUSTMENT.md`](archive/FRONTEND-ADJUSTMENT.md) | Migration Guide | **Implemented / Archive** | Web / Desktop | Client adjustments from the strict `lowerCamelCase` and RBAC refactor |
