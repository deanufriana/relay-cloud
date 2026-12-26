# Documentation Index (`docs/`)

Use this index to know which documents are **normative** (must be followed), **active** (current
backlog/runbooks), or **external** (belong to `relay-pos`).

> Where [`PRD-BACKEND.md`](PRD-BACKEND.md) conflicts with [`../README.md`](../README.md)'s
> 21-row deviation table, **the README / code wins**.

| Document | Category | Status | Scope | Notes |
| --- | --- | --- | --- | --- |
| [`openapi.yaml`](openapi.yaml) | API Contract | **Normative** | Backend / Web / Desktop | Single source of truth for HTTP routes and schemas (verified by `internal/architecture/openapi_test.go`) |
| [`PRD-BACKEND.md`](PRD-BACKEND.md) | Spec | **Normative** | Backend | Core backend business rules (§6), DoD (§14), decision log (§15). Subject to README deviations |
| [`PRD-OFFLINE-VS-ONLINE-LICENSING.md`](PRD-OFFLINE-VS-ONLINE-LICENSING.md) | Spec | **Normative** | Cross-Repo | Offline (perpetual) vs online (subscription) licensing model |
| [`PRD-WEB-PORTAL-AND-LANDING-PAGE.md`](PRD-WEB-PORTAL-AND-LANDING-PAGE.md) | Spec | **Normative** | Web (`web/`) | Marketing landing page, Owner Console, and hidden Super Admin Console |
| [`web/DESIGN.md`](../web/DESIGN.md) | Design System | **Normative** | Web (`web/`) | Visual tokens, layouts, and component standards for `web/` |
| [`plan/ENGINEERING-BACKLOG.md`](plan/ENGINEERING-BACKLOG.md) | Backlog | **Active** | Backend / Web | Testing/coverage strategy, known caveats, security follow-ups, console gaps |
| [`plan/TASK-UPDATER-SERVER.md`](plan/TASK-UPDATER-SERVER.md) | Runbook / Task | **Active** | Backend / Release | Server routes implemented; no signed release published yet |
| [`../relay-pos/docs/PRD-FRONTEND.md`](../../relay-pos/docs/PRD-FRONTEND.md) | External Spec | **External Reference** | Desktop (`relay-pos`) | React 19 + Tauri desktop cashier app spec — lives in the `relay-pos` repo, not duplicated here |
