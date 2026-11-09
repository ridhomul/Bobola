# Milestone 2 Task Checklist

Companion to [plan.md](plan.md). Owner `A` is ridhomul; owner `B` is hafidz
(`hafidz03-abd`). Check an item only after the command or manual check has
actually been run. Open decision gates stay unchecked.

## Prerequisite — close Milestone 1

- [x] **A** Complete Tasks 9–17 in the [Milestone 1 checklist](../todo.md):
      PostgreSQL, Kong, Nginx, Compose, smoke script, resource baseline,
      Travis, documentation, and final validation. Local validation is
      complete; the owner-review items in the Milestone 1 checklist remain.
- [ ] **A/B** Co-own Task 15 (Travis verification) as the first joint CI/CD
      task.
- [x] **A** Push `main` to GitHub and add B as a collaborator with write
      access.
- [x] **A/B** Protect `main`: require a pull request and one approving review,
      dismiss stale approvals when new commits are pushed, block force pushes
      and branch deletion, and require conversation resolution. Admin bypass
      is enabled so A can push directly; B remains subject to every rule.
- [x] **A** Add required Travis status checks and a strict up-to-date branch.
      The required pull-request context is `Travis CI - Pull Request`.
- [x] **A/B** Agree the one-business-day review SLA and the escalation rule:
      B's PR waits if A is unavailable; A may take over B's branch with a
      note and records the takeover. A branch-protection bypass for this is a
      documented emergency.
- [x] **A/B** Confirm check ownership: B fixes B's branch; A runs the full
      local checks before a direct push and fixes pipeline or infrastructure
      failures; no one disables checks or tests to make anything green.
- [x] **A** Do not add a CODEOWNERS rule; it would demand A's approval on A's
      own PRs and deadlock the repository.
- [x] **A/B** Record the merge rule: B never pushes to `main` and never
      merges. A merges B's PRs or pushes directly.
- [x] **A/B** Confirm that A may push directly as repository administrator.
      A records the reason when bypassing review for a non-trivial change.
- [x] **A** Add `.github/pull_request_template.md` with scope, test evidence,
      security/data notes, and the pre-merge checklist.
- [ ] **B** Clone the repository, install the pinned toolchain, run the
      Milestone 1 checks, and report the results.
- [ ] **A/B** Confirm the repository is not deployed anywhere until
      Milestone 3.

**Done when:** Milestone 1 is complete and both owners can run the baseline
locally.

---

## Phase 0 — Decisions and contracts

### G1: Canonical error schema

- [x] **A** Draft ADR-0009 with the error envelope, codes, and HTTP status
      mapping.
- [ ] **A/B** Review the schema against every planned endpoint and the Angular
      error handler.
- [x] **A** Approve and commit ADR-0009 before the first endpoint is written.

**Done when:** ADR-0009 is accepted; no endpoint invents a different error
shape.

**Observed:** [ADR-0009](../../docs/adr/0009-error-schema.md) is accepted.
B's review is still pending; it must happen before B's first endpoint.

### G2: Migration strategy

- [x] **A** Compare golang-migrate, goose, and a minimal embedded runner.
- [x] **A** Record the choice, execution model, and rollback limits in
      ADR-0010.
- [ ] **A/B** Confirm a disposable-database test path for each service.

**Done when:** both owners can create, apply, and verify a migration in a
throwaway database.

**Observed:** [ADR-0010](../../docs/adr/0010-migrations.md) is accepted with
goose. The disposable-database path is documented but not yet exercised; it
stays open until the migration tooling exists in Phase 1.

### G3: Domain value lists

- [x] **A** Collect proposed values for player status, position, dominant foot,
      and match status.
- [ ] **B** Collect proposed values for contract status and the medical
      rehabilitation/recovery/availability statuses.
- [ ] **A/B** Review each other's lists.
- [x] **A** Obtain product-owner approval and record the Player/Match lists.
- [x] **A** Update the schema plan; leave unapproved values `[VERIFY]`.

**Done when:** every check constraint or lookup table maps to an approved list.

**Observed:** [ADR-0011](../../docs/adr/0011-player-match-domain-values.md) is
accepted for Player and Match on 2026-11-03. B's Medical/Contract lists remain
open, so G3 is only partially closed.

### G4: Units and validation

- [x] **A** Decide height/weight units, date-of-birth bounds, jersey-number
      uniqueness, final-score shape, and archive semantics.
- [x] **A** Record the decisions with the G3 output.
- [x] **A** Add the corresponding validation tests to the Player and Match
      slices.

**Done when:** no Player or Match field is modeled on a guess.

**Observed:** ADR-0011 records the accepted units and validation rules.
Player and Match domain tests cover required fields, dates, ranges, status
values, score rules, and transitions. Database constraints were also exercised
against the Compose database. Repository integration tests cover both services.

### G5: Performance metrics

- [ ] **B** Define passing statistics, defensive statistics, and any additional
      approved metrics.
- [ ] **B** Define what "period" means for filtering and summaries.
- [ ] **A** Review the definitions against the PRD and ADR-0007.
- [ ] **A** Obtain product-owner approval before the Performance migration.

**Done when:** the Performance schema can be written without `[VERIFY]`
statistic fields.

### G6: Contract and profile representations

- [ ] **B** Propose the salary currency, numeric representation, and
      renewal-information shape.
- [x] **A** Propose how Profile Photo is represented; the upload service is
      approved and recorded.
- [x] **A** Obtain product-owner approval for the Profile Photo decision.
- [ ] **A/B** Review the Contract decisions.

**Done when:** Contract and Player migrations have no unresolved field shape.

**Observed:** [ADR-0013](../../docs/adr/0013-profile-photo-storage.md) accepts a
Player-owned upload, local JPEG volume, normalization, and delete behavior.
Contract money and renewal remain open, so G6 is partially closed.

### G7: API conventions

- [x] **A** Write `docs/api-conventions.md` covering pagination, filtering,
      sorting, date formats, UUIDs, timestamps, and OpenAPI layout.
- [ ] **A/B** Review the conventions before the first list endpoint.

**Done when:** both owners can implement a list endpoint without asking.

**Observed:** [docs/api-conventions.md](../../docs/api-conventions.md) is
accepted. B's review is still pending; it must happen before B's first list
endpoint.

### G8: Milestone 3 readiness

- [x] **A** Record where authentication, permission checks, and audit events
      will attach.
- [ ] **A/B** Confirm that no fake role header, client permission, or no-op
      audit stub is added in M2.

**Done when:** the M3 seam is documented and no security stub exists.

**Observed:** [ADR-0012](../../docs/adr/0012-m3-auth-audit-seam.md) records the
middleware order, permission enforcement, own-record scoping, internal service
authentication, and audit attachment points. No M2 auth or audit stub exists.
B confirmation is still pending.

---

## Phase 1 — Shared foundations

### FND-1: Service slice checklist

- [x] **A** Write the standard order for migration, domain, repository,
      handler, tests, OpenAPI, and README.
- [ ] **B** Use it for the first Performance slice and report friction.

**Done when:** both owners follow the same structure.

**Observed:** [service-slice-checklist.md](service-slice-checklist.md) is
written. B has not used it yet.

### FND-2: Player reference endpoint

- [x] **A** After G3/G4, add the full Player migration, including the approved
      Player attributes, UUID key, timestamps, and `archived_at`.
- [x] **A** Add the `Player` domain model.
- [x] **A** Implement `GET /internal/v1/players/{id}/reference`.
- [x] **A** Return 200 with `id` and `archived`, or 404.
- [x] **A** Add handler tests for found, missing, and malformed IDs.
- [x] **A** Confirm Kong has no `/internal` route.

**Done when:** Performance, Medical, and Contract can validate a player.

**Observed (2026-11-03):**
- Migration `0001_create_players.sql` applied through `player-migrate`; goose
  version is 1.
- Active and archived references returned the expected `id`/`archived` bodies.
- Missing player returned 404 `not_found`; malformed UUID returned 400
  `validation_error`; the runtime envelope matched ADR-0009.
- Duplicate active jersey, invalid status, nationality, date of birth, and
  height were rejected by the database constraints. An active player could
  reuse a jersey held by an archived player.
- Player unit and handler tests pass. `/internal` remains absent from Kong and
  is denied by Nginx.

### FND-3: Match reference endpoint

- [x] **A** After G3/G4, add the full Match migration.
- [x] **A** Add the `Match` domain model.
- [x] **A** Implement `GET /internal/v1/matches/{id}/reference`.
- [x] **A** Return 200 with `id`, or 404.
- [x] **A** Add handler tests for found, missing, and malformed IDs.
- [ ] **A** Add the match date only if G5 requires it.

**Done when:** Performance can validate a match.

**Observed (2026-11-03):**
- Migration `0001_create_matches.sql` applied through `match-migrate`; goose
  version is 1.
- Found match returned `{"id":"..."}`; missing match returned 404 `not_found`;
  malformed UUID returned 400 `validation_error`.
- Database constraints reject invalid home/away, status, score/status
  combinations, negative goals, and blank opponent/competition/venue values.
- Match status transition and score unit tests pass.
- The match reference currently returns only `id`. G5 decides whether date or
  status must be added for Performance.

### FND-4: Frontend core

- [x] **A** Add typed API client with base URL, request ID, timeout, and error
      mapping.
- [x] **A** Add shared loading, empty, validation-error, and general-error
      states.
- [x] **A** Add lazy feature-route structure for all five modules.
- [x] **A** Keep authorization-error handling as a documented M3 extension.

**Done when:** a feature module can call an API and render all required states.

**Observed (2026-11-03):**
- `ApiClient` uses `/api/v1`, sends a generated `X-Request-ID`, applies a
  10-second timeout, and maps server, network, and timeout failures to
  `ApiError`.
- Shared `LoadingState`, `EmptyState`, and `ErrorState` components render the
  required states; `ErrorState` handles validation details and request IDs.
- All five feature routes are lazy-loaded shells: Players, Matches,
  Performance, Medical, and Contracts.
- `unauthenticated` and `forbidden` are mapped, but no sign-in or permission UI
  exists until M3.
- Frontend lint, 6 test files / 14 tests, and the production build pass.
- Browser check: all five routes render, the active nav link is correct,
  768px has no horizontal overflow, and the console is clean.

### FND-5: OpenAPI skeleton

- [x] **A** Add `services/<domain>/api/openapi.yaml` for all five services.
- [x] **A** Add the canonical error schema and one health endpoint example.
- [ ] **B** Draft Performance, Medical, and Contract paths from the PRD.

**Done when:** the public and internal paths are documented before handlers
proliferate.

**Observed (2026-11-03):**
- Five OpenAPI 3.0.3 files exist with health and readiness operations and the
  canonical ADR-0009 error schema.
- Player and Match also document their `/internal/v1/.../reference` paths;
  those operations are marked `x-internal: true`.
- Operation IDs are unique per file and every internal `$ref` resolves.
- Performance, Medical, and Contract contain only health/readiness paths;
  B's domain paths remain open.

---

## Phase 2 — Backend service slices

### Player (A)

- [x] **PL-1** Verify the Phase 1 Player migration covers every approved
      attribute and constraint.
- [x] **PL-2** Create, read, update, and archive behavior; archive is not
      deletion.
- [x] **PL-3** Search and filter using only approved fields; bounded pagination.
- [x] **PL-4** Status changes validated against G3.
- [x] **PL-5** Validation tests for required fields, malformed dates, invalid
      status, and duplicate/invalid jersey numbers as decided in G4.
- [x] **PL-6** Integration test against a disposable PostgreSQL database.
- [x] **PL-7** OpenAPI and service README updated.
- [x] **PL-8** Profile photo upload, normalization, serve, delete, local volume,
      and tests.

**Done when:** `gofmt`, build, vet, and tests pass; every PRD Player feature is
covered; no medical or contract field appears in the Player database.

**Observed (2026-11-03):**
- Public CRUD works through Kong: create, list/search/filter, detail, full
  update, and archive.
- Create returned 201 with `Location`; archive returned 204; a duplicate
  active jersey returned 409; invalid fields returned 400 with ADR-0009
  details.
- Default and archived filters return the expected records.
- Domain validation tests cover required fields, future and pre-1900 dates,
  nationality, position, foot, height, weight, jersey, and status.
- Player OpenAPI now documents all public paths and the internal reference.
- Repository integration tests run with `-tags=integration` against the
  migrated Compose database, insert synthetic rows, and clean up afterwards.
- Profile photo upload, normalization, serving, replacement, and deletion are
  wired through the Player service and the `player-photos` volume. Invalid
  files return 400; the browser rendered the normalized JPEG.

### Match (A)

- [x] **MT-1** Verify the Phase 1 Match migration covers every approved
      attribute and constraint.
- [x] **MT-2** Create, read, update, and history behavior.
- [x] **MT-3** Status transitions validated against G3; invalid transitions
      rejected.
- [x] **MT-4** Result validation against G4.
- [x] **MT-5** Reference endpoint covered by tests.
- [x] **MT-6** Integration test against a disposable PostgreSQL database.
- [x] **MT-7** OpenAPI and service README updated.

**Done when:** `gofmt`, build, vet, and tests pass; Performance can validate a
match ID.

**Observed (2026-11-03):**
- Public CRUD works through Kong: create, list/search/filter, detail, and full
  update with result/status.
- Create returned 201 with `Location`; completed-without-score returned 400;
  an invalid completed-to-scheduled transition returned 409 with
  `invalid_transition`; score corrections within completed returned 200.
- History filters support status, home/away, date range, search, bounded
  pagination, and allowlisted sorting.
- Domain tests cover status transitions, score/status consistency, and match
  field validation.
- Match OpenAPI now documents all public paths and the internal reference.
- Repository integration tests run with `-tags=integration` against the
  migrated Compose database, insert synthetic rows, and clean up afterwards.

### Performance (B)

- [ ] **PF-1** Migration after G5, with player and match IDs stored as UUIDs and
      no cross-database foreign keys.
- [ ] **PF-2** Create and read a performance record.
- [ ] **PF-3** Filter by player, match, and the approved period definition.
- [ ] **PF-4** Summary endpoint using only approved metrics.
- [ ] **PF-5** Validate player and match through internal HTTP; reject missing
      references with 404/503 as appropriate.
- [ ] **PF-6** Unit tests for metric validation and summary calculations.
- [ ] **PF-7** API tests for invalid input, missing player, missing match, and
      dependency failure.
- [ ] **PF-8** Integration test against a disposable PostgreSQL database.
- [ ] **PF-9** OpenAPI and service README updated.

**Done when:** no performance record can reference a nonexistent player or
match; no statistic definition is invented.

### Medical (B)

- [ ] **MD-1** Migration after G3, with the approved medical attributes and no
      fields outside the Medical database.
- [ ] **MD-2** Create and update a medical record; view injury history.
- [ ] **MD-3** Rehabilitation, recovery, and availability status transitions.
- [ ] **MD-4** Validate the player reference through internal HTTP.
- [ ] **MD-5** Separate full-record and summary response shapes; no sensitive
      field leaks into Player or general responses.
- [ ] **MD-6** Tests use synthetic records only; no diagnosis or notes in logs.
- [ ] **MD-7** Integration test against a disposable PostgreSQL database.
- [ ] **MD-8** OpenAPI and service README updated.

**Done when:** the module works locally and the M3 authorization/audit gap is
recorded, not hidden.

### Contract (B)

- [ ] **CT-1** Migration after G3/G6, with the approved attributes and explicit
      currency.
- [ ] **CT-2** Create and update a contract; view contract details.
- [ ] **CT-3** Duration, expiration, and status handling validated.
- [ ] **CT-4** Contract history.
- [ ] **CT-5** Validate the player reference through internal HTTP.
- [ ] **CT-6** Separate full-record and summary response shapes; salary and
      renewal data never appear in Player endpoints or logs.
- [ ] **CT-7** Tests use synthetic records only.
- [ ] **CT-8** Integration test against a disposable PostgreSQL database.
- [ ] **CT-9** OpenAPI and service README updated.

**Done when:** the module works locally and the M3 authorization/audit gap is
recorded, not hidden.

---

## Phase 3 — Frontend modules

### Core (A)

- [ ] **FE-1** Shared layout, navigation entry points, and feature routes.
- [ ] **FE-2** API client consumes the canonical error shape.
- [ ] **FE-3** Shared table, form-field, status-badge, and empty-state
      components.
- [ ] **FE-4** Accessibility checks: landmarks, labels, focus order, keyboard
      operation.

### Player (A)

- [x] **FE-PL-1** List with search/filter and pagination.
- [x] **FE-PL-2** Detail view.
- [x] **FE-PL-3** Create and edit forms with server-side validation errors.
- [x] **FE-PL-4** Archive confirmation and archived-state display.
- [x] **FE-PL-5** Component tests for success, empty, validation-error, and
      general-error states.
- [x] **FE-PL-6** Profile photo upload, replace, and remove on the detail page.

**Observed (2026-11-03):**
- `/players` lists players with name search, position, status, and archive
  filters plus bounded pagination.
- `/players/:id` shows the profile, status, archive badge, and archive
  confirmation.
- `/players/new` and `/players/:id/edit` share the form, map ADR-0009 details
  to fields, and show the shared error state for non-validation failures.
- Component tests cover loading, empty, populated, general-error, and
  validation-error states. Browser console is clean at 768px.
- The detail page uploads, replaces, and removes the profile photo; a cleared
  photo returns to the placeholder.

### Match (A)

- [x] **FE-MT-1** List/history with pagination.
- [x] **FE-MT-2** Detail view.
- [x] **FE-MT-3** Create/edit form and status controls.
- [x] **FE-MT-4** Result entry and display.
- [x] **FE-MT-5** Component tests for the required states.

**Observed (2026-11-03):**
- `/matches` lists match history with search, status, home/away, and date-range
  filters plus bounded pagination.
- `/matches/:id` shows the result, status, venue, and timestamps.
- `/matches/new` and `/matches/:id/edit` provide status controls and show score
  fields only for completed matches.
- Component tests cover loading, empty, populated, general-error, and
  validation-error states. Browser console is clean at 768px.
- The detail page uploads, replaces, and removes the profile photo; a cleared
  photo returns to the placeholder.

### Performance (B)

- [ ] **FE-PF-1** List filtered by player and match.
- [ ] **FE-PF-2** Detail view.
- [ ] **FE-PF-3** Create/edit form with server-side validation errors.
- [ ] **FE-PF-4** Summary view using approved metrics only.
- [ ] **FE-PF-5** Component tests for the required states.

### Medical (B)

- [ ] **FE-MD-1** List and injury history.
- [ ] **FE-MD-2** Detail view with restricted fields.
- [ ] **FE-MD-3** Create/edit form and availability/recovery status controls.
- [ ] **FE-MD-4** Component tests with synthetic data only.

### Contract (B)

- [ ] **FE-CT-1** List and contract history.
- [ ] **FE-CT-2** Detail view with restricted fields.
- [ ] **FE-CT-3** Create/edit form, duration, expiration, and status controls.
- [ ] **FE-CT-4** Component tests with synthetic data only.

---

## Phase 4 — Integration and CI/CD

- [x] **INT-1** Compose stack runs all five services with their databases.
- [ ] **INT-2** Synthetic seed data loads in dependency order.
- [ ] **INT-3** Smoke script checks each public module through Nginx/Kong.
- [x] **INT-4** Smoke script proves `/internal/v1/...` is not exposed.
- [x] **INT-5** Travis runs Go build/vet/test per module, migration tests,
      frontend lint/test/build, and `docker compose config`.
- [x] **INT-6** CI does not add security gates or deployment yet; those remain
      M4–M5.
- [x] **INT-7** OpenAPI index and `docs/development.md` updated.

**Observed (2026-11-03):**
- Player and Match seed jobs run after their migrations and load synthetic
  records; the smoke script checks both list endpoints.
- INT-2/INT-3 remain partially open because Performance, Medical, and Contract
  do not have seeds or working list endpoints yet.
- `.travis.yml` runs the pinned Go and Node toolchains in containers. Build
  279153455 passed Go services, migrations/integration, and frontend.
- `main` requires `Travis CI - Pull Request` with a strict up-to-date branch;
  A can still bypass as administrator.
- Player/Match OpenAPI, the API index, and development docs are current; B's
  domain paths are still pending.

**Done when:** `docker compose up -d --build` yields a healthy stack, the smoke
script exits 0, and CI is green.

---

## Checkpoints

### C0 — Decisions

- [ ] G1–G8 closed or explicitly deferred with a named owner.
- [ ] No schema field or endpoint depends on a guessed value.

### C1 — Contracts

- [x] Error schema approved.
- [x] Internal reference endpoints implemented and tested.
- [ ] OpenAPI skeletons reviewed by both owners.

### C2 — Backend

- [ ] A's services pass gofmt, build, vet, unit, integration, and API tests.
- [ ] B's services pass the same checks.
- [ ] Cross-service validation failure paths are tested.

### C3 — Frontend

- [ ] All five modules render with loading, empty, success, validation-error,
      and general-error states.
- [ ] Keyboard and responsive checks pass for each module.

### C4 — Integration

- [ ] Compose stack healthy with seed data. (Player and Match are seeded;
      dependent domains are pending B.)
- [x] Smoke passes; `/internal` is unreachable through the gateway.
- [x] CI green on `main`.

### C5 — Exit

- [ ] Both owners review the M2 definition of done.
- [ ] The handoff states that auth, RBAC, audit, scanning, and deployment are
      not complete.
