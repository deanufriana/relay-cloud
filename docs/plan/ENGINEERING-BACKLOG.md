# Engineering backlog and testing strategy

Written after the portal-enablement phases (A–D) and a coverage pass over the backend. Everything
here is an idea with evidence behind it, not a wish list: each item names the file or measurement
that motivates it, and what it costs. Nothing in this document is implemented unless it says so.

Status of the coverage work at the time of writing: **82.1% combined**, **83.4% excluding the
generated `dbgen` package**, up from 67.8%. Ten defects were found on the way and fixed; they are
listed in §2 so they are not re-introduced.

---

## 1. Coverage: the decision that has to be made

The remaining gap is not "more endpoint tests". The measurement:

| | statements |
| --- | --- |
| Covered (excluding `dbgen`) | 6,380 / 7,651 |
| Short of 90% | 505 |
| Uncovered that is `return err` plumbing after a repo call | 515 |
| Uncovered that is reachable through the API | 756 |

So 90% is reachable in principle (the ceiling is 93.3%), but **515 statements can only be reached
by injecting failures** into repository calls. No HTTP request produces "the database returned
`ErrDuplicate` from `Member.Create`".

Three options, in the order I would pick them:

### 1a. Gate at the current level, no regression — recommended

Add a coverage job to `.github/workflows/ci.yml` that computes the combined profile and fails only when the
number *drops*. A ratchet, not a target.

```yaml
coverage:
  stage: test
  services: [{ name: ${POSTGRES_IMAGE}, alias: postgres }]
  variables:
    TEST_DATABASE_URL: "postgres://pos:pos@postgres:5432/senjapos_test?sslmode=disable"
  script:
    - go test ./... -tags=integration -count=1 -timeout=20m \
        -coverpkg=./internal/... -coverprofile=cover.out
    # Generated code is not ours to cover; excluding it is the difference between
    # 82.1% and 83.4% and stops sqlc's output from moving the gate.
    - |
      awk 'NR==1 || $0 !~ /\/dbgen\//' cover.out > cover.real.out
      total=$(go tool cover -func=cover.real.out | tail -1 | awk '{print $3}' | tr -d '%')
      echo "coverage: $total% (floor: 83.0)"
      awk -v t="$total" 'BEGIN { exit (t+0 < 83.0) }'
```

Why a ratchet: it stops the number sliding without pretending that 83% is the finish line, and it
costs one job. It also keeps the integration-first design, which is the reason the suite has caught
the bugs it has.

### 1b. Fault injection for the error paths — deliberate, separate

Reaches ~93% but changes the test architecture.

- A `repository.Repository` double whose methods can be told to fail. The usecases already take a
  `repository.Repository` value, so no production change is needed — only a test package.
- The value is not the percentage: it is that "the DB failed mid-operation" becomes testable. Right
  now a failed `Member.Create` in `Register` is assumed to roll back, and nothing proves it.
- The cost is real: every method of the interface has to be stubbed, and a mock that drifts from
  the adapter tests nothing. Keep it to the handful of paths where a partial write would be a data
  loss (register, provision, checkout, seat release), not all of them.

### 1c. Grind more HTTP tests toward 86–87%

Still worth doing for the security-relevant files (admin, licence, auth, users), and it is where
the next 2–3 points are cheapest. It cannot reach 90% because of the plumbing floor.

**What I would actually do:** 1a now, then the admin/licence/auth slice of 1c, and treat 1b as a
task of its own with the three money paths named above.

---

## 2. Bugs found and fixed — do not re-introduce

All fixed and covered. Listed because each was invisible to the suite before the tests existed.

| Defect | Where | Consequence if reintroduced |
| --- | --- | --- |
| `sign(view)` took the struct by value | `usecase/license.go` | The claim was never returned; every offline terminal closes its management features |
| Admin could create an `owner` | `usecase/user.go` `Create` | Privilege escalation (BR-004.2) |
| Admin could promote to `owner` | `usecase/user.go` `UpdateMembership` | Same gap, different route |
| `DELETE /users/{id}` soft-deleted the global identity | `usecase/user.go` `Delete` | Removes the person from **every** store (BR-004.4) |
| Re-adding a removed member always 409 | `db/queries/store_member.sql` | A shop can never re-hire a cashier |
| `POST /users` dropped `status` | `handler/user.go` | No way to create an inactive member |
| `PATCH /stores` dropped `priceRounding` | `usecase/store.go` | The rounding control silently does nothing |
| CSV import turned `-5` into `5` and `abc` into `0` | `usecase/importexport.go` | Silent corruption on a money column |
| Tenant detail looked up by name (LIKE) | `usecase/admin.go` | Two similarly named shops shadow each other; detail reports no owner/licence |
| Top products summed refunds from all time | `db/queries/report.sql` | A refund last month appears against this month's sales |

---

## 3. Known correctness caveats (not bugs, decisions to make)

1. **Per-product revenue ignores transaction-level discounts.**
   `reports/top-products` uses `line_total`, which is pre-discount; `reports/profit` uses
   `total`, which is post-discount. Measured: a 10% discount on a 30,000 sale gives report revenue
   29,970 and top-products revenue 30,000. Allocating a whole-sale discount across lines needs a
   rule (by value? evenly?) before it can be fixed. Until then, the two numbers will not reconcile.

2. **`itemsSold` does not net refunds.** Revenue and COGS are netted; units are not. Defensible
   ("units that left the shop"), but it reads oddly next to a refund total. Either rename it or net
   it, and document the choice in the contract.

3. **Two "stale" vocabularies.** The directory badge says `never` for a terminal that has never
   synced; the device list marks the same terminal `stale: true`. One vocabulary, one place.

4. **Multi-store "today" comes from `storeIDs[0]`**, ordered by store name. Fine for one timezone;
   a chain across zones gets the alphabetically-first shop's day boundary. Make the owner's own
   timezone the reference or accept a `timezone` parameter.

5. **A grant names any store and is audited with no actor id.** Correct for a CLI, but it means the
   audit trail cannot say which vendor did it. If more than one person runs the back office, the
   CLI should write an actor.

---

## 4. Product gaps — the backend exists, the console does not

Phases C and D built the endpoints; nothing in `web/` uses them yet.
(Historically referenced as `apps/web-portal`; some console pages still wait to be wired.) In value order:

1. **Reports** — `/reports/dashboard` plus sales trend, profit, payment/expense breakdown, top
   products, inventory value/alerts. The dashboard already exists in a basic form; the rest is one
   screen with tabs. This is the largest amount of already-built backend with no UI.
2. **Licence** — `GET /stores/{id}/license` for an owner (no device id), with the state ladder and
   the trial countdown. The owner currently cannot see their own licence anywhere.
3. **Super Admin console** — the tenant directory, licence assign/revoke, seat release, audit tail,
   key history. All ten endpoints exist and are tested; the UI is the only missing part.
4. **Devices** — `/sync/devices` plus the admin equivalents.
5. **`/reports/export`** — still serves the pre-existing sales/inventory implementation; profit and
   expenses do not route through the new reporting code. Either wire it or remove the types it
   claims to support.

---

## 5. Security and operations

Ordered by what I would fix first.

1. **Refresh token cookie (done).** Browser sessions now use an `HttpOnly`, `SameSite=Lax`
   `relay_refresh` cookie (`Secure` in production) with double-submit `relay_csrf` / `X-CSRF-Token`
   CSRF protection; `refreshToken` is no longer stored in `localStorage`. Desktop `relay-pos` keeps
   the JSON body contract for compatibility.
2. **CORS for the Pages origin.** `CORS_ALLOWED_ORIGINS` must include
   `https://pos-system3031735.gitlab.io`, or the deployed site loads and every request fails. The
   dev box has 5173/5174; production needs the Pages host.
3. **The updater routes are public and unauthenticated by design** (`/updates/*`). They serve tens
   of megabytes per request with no rate limit. Bandwidth is the abuse surface, not data. Consider
   a per-IP limit on `/updates/files/*` that is generous enough for a real download.
4. **`/media/*` is public**, authorised by a signed URL rather than a bearer token (an `<img src>`
   cannot send a header). Worth an explicit decision recorded in the contract; today it is only in
   a code comment.
5. **No release has been published for the updater.** Per `docs/plan/TASK-UPDATER-SERVER.md` there is no
   signed artifact and no `latest.json`; the routes work and the app's "Periksa Pembaruan" still
   installs nothing.
6. **Password recovery is still `501`.** Honest, and it stays honest until there is a mail
   transport. Do not add a "sent" message before then.
7. **Rollout feature flags (deferred from Phase E).** Disable public registration and admin surfaces
   without taking down POS sales/sync when needed.

---

## 6. Test-suite improvements beyond raw coverage

1. **Concurrency tests the suite lacks.** Two terminals booting at once both see no licence and both
   insert a trial (`liveOrTrial` handles `ErrDuplicate`, but nothing races it in a test). Same for
   two key redemptions of the same key: the SQL is the guard, and the guard is untested under
   contention. A `t.Parallel` pair against one database is enough to prove it.
2. **Golden files for exports.** CSV/XLSX column order is a contract with spreadsheets already on
   operators' desktops. The current test asserts a few headers; a golden file would catch a
   reordered column, which breaks an operator's formula silently.
3. **The integration suite mutates its own database.** It creates stores, users and sales in the
   database named by `TEST_DATABASE_URL`. That is correct for a throwaway CI service, and it is how
   the dev database was polluted earlier in this project. `make test-integration` should refuse a
   URL whose database name is not the expected test one, or print it loudly.

   A concrete instance: `TestAdminDirectoryFiltersByLocation` asserted "exactly one Medan tenant",
   which is true only on a fresh database — it passed in CI and failed the second time `make cover`
   ran locally. It now scopes the query by the unique store name and asserts the location filter's
   *behaviour* (every row matches, the elsewhere tenant is absent) rather than a row count. Any new
   test that counts rows across the whole deployment has the same trap.
4. **No test for `middleware.RateLimit`.** Login limiting is a security control and has no test.
5. **`vp lint`'s oxlint plugin is disabled on this machine** (`vite.config.ts`). CI does run it;
   worth confirming it passes there, because a locally-disabled rule is a rule nobody sees until a
   red pipeline.
6. **Web CI job (done).** `.github/workflows/ci.yml` now includes a `web` job running
   `vp install --frozen-lockfile && vp check && vp run type-check && vp test --run && vp run build`
   on changes to `web/**`.

7. **Local gates and CI disagreed, and the local one won.** `make lint` and the pre-commit hook
   both printed a note and skipped golangci-lint when the binary was absent. The CI lint job had
   therefore been red since the updater commit while every local commit reported "ok", and three
   more findings from the coverage work landed on top. Both are strict now, the version is read
   from `Makefile` so local and CI cannot drift, and `make tools` installs it. The lesson is
   general: a gate that can quietly do nothing is a gate that will.

---

## 7. Code-shape notes (from the readability pass)

- `usecase/admin.go` (1,208 lines) is the main large file where a reader loses their place. Split
  along the existing section headers (types / queries / helpers) when next editing it; not worth
  churn on its own. (`usecase/reports.go` has already been split with `usecase/reports_multi.go`.)
- `db/queries/admin_store.sql` duplicates a ~40-line `WHERE` between the list and count queries
  because sqlc cannot share one. Both are exercised by tests; the comment says they must stay in
  step. A DB view would collapse it but adds a schema object for one file.
- The house style carries a lot of rationale comments. They encode real decisions; if onboarding
  speed matters more than archaeology, move the long ones to a `docs/` page and leave a one-line
  pointer. That is a taste decision, not a defect.

---

## 8. Small things worth doing when nearby

- `platform/db` now has unit tests passing under `make test` (expand edge cases if needed).
- `platform/logger`: `parseLevel`, `With`, `From` (40–67%).
- `handler/transaction.go` (85%) and `usecase/importexport.go` (86%) are close; a handful of branch
  cases each.
- `cmd/*` has no tests at all; `superadmin` and `grantlicense` are small and worth one smoke test
  each, since they are the only way to grant a licence or a role without direct SQL.
