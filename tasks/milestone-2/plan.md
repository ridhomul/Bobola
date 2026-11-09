# Implementation Plan: Milestone 2 — Core Application Development

- **Status:** Approved for execution. The ownership split, pull-request
  workflow, and G1/G2/G7 are approved. G3–G6 and G8 remain open.
- **Owners:** A = ridhomul; B = hafidz (hafidz03-abd)
- **Date:** 2026-11-03
- **Product source:** [PRD §3 and §10](../../docs/PRD.md)
- **Architecture inputs:** [ADR-0001](../../docs/adr/0001-monorepo-layout.md),
  [ADR-0002](../../docs/adr/0002-database-ownership.md),
  [ADR-0003](../../docs/adr/0003-api-versioning.md),
  [ADR-0004](../../docs/adr/0004-service-communication.md),
  [ADR-0005](../../docs/adr/0005-permission-matrix.md),
  [ADR-0007](../../docs/adr/0007-schema-conventions.md),
  [ADR-0008](../../docs/adr/0008-kong-dbless.md),
  [ADR-0009](../../docs/adr/0009-error-schema.md),
  [ADR-0010](../../docs/adr/0010-migrations.md),
  [ADR-0011](../../docs/adr/0011-player-match-domain-values.md),
  [ADR-0012](../../docs/adr/0012-m3-auth-audit-seam.md),
  [ADR-0013](../../docs/adr/0013-profile-photo-storage.md)
- **Predecessor:** [Milestone 1 plan](../plan.md)

## 1. Purpose

Milestone 2 turns the five service skeletons into functional domain modules
with schemas, APIs, and frontend screens. It also proves the cross-service
reference model: Performance validates players and matches, and Medical and
Contract validate players, without any service reading another service's
database.

This plan defines who owns what, which decisions must be made before coding,
and the order in which the work lands. It does not change Milestone 1 scope.

## 2. Scope

### In scope

- Player Management: schema, CRUD, archive, search/filter, status, profile
  photo upload and storage.
- Match Management: schema, CRUD, history, results, status transitions.
- Player Performance: schema, CRUD, filters, summary, reference validation.
- Medical & Fitness: schema, CRUD, injury history, rehabilitation, recovery,
  availability.
- Contract Management: schema, CRUD, duration, expiration, status, history.
- Per-service versioned migrations and integration tests.
- OpenAPI 3 contracts under `services/<domain>/api/`.
- Angular feature modules for all five domains.
- Internal HTTP reference validation between services.
- Kong routing for the new public endpoints (no new gateway features).
- Synthetic seed data for the local Compose stack.
- CI/CD coverage for migrations, services, and frontend.

### Out of scope

- Clerk, OIDC, RBAC, authorization enforcement, and audit logging
  (Milestone 3).
- Gitleaks, Semgrep, Trivy, Syft, Cosign, GHCR publishing, staging, and
  production deployment (Milestones 4–5).
- OWASP ZAP, New Relic, and Falco (Milestones 5–6).
- Redis, NATS, cross-domain SQL joins, and a reporting read model.
- Load testing, numeric performance targets, and host allocation.
- Real club, medical, or contract data.

## 3. Ownership split (approved)

### 3.1 Primary owners

| Area | You (A) | Collaborator (B) |
| --- | --- | --- |
| Architecture, ADRs, API conventions | Owner | Review |
| Player Service | Owner | Review |
| Match Service | Owner | Review |
| Performance Service | Review | Owner |
| Medical Service | Review (sensitive data) | Owner |
| Contract Service | Review (sensitive data) | Owner |
| Frontend shell, routing, API client, shared UI | Owner | Review |
| Player and Match frontend modules | Owner | — |
| Performance, Medical, Contract frontend modules | Review | Owner |
| Infrastructure (Postgres, Kong, Nginx, Compose) | Owner | Review |
| CI/CD pipeline | Joint; A is the final editor | Joint |
| Integration, seed data, smoke tests | Owner | Co-owner |

### 3.2 Why this split

- **Reference domains stay with the architect.** Player and Match define the
  identifiers every other domain validates. Keeping those contracts with A
  gives B a stable internal API to build against.
- **B owns the dependent domains.** Performance, Medical, and Contract all
  consume a player reference, and Medical and Contract share the
  restricted-field pattern. One person can keep those patterns consistent.
- **The dependency is deliberate.** Performance depends on Match. Making that
  a documented internal HTTP contract is the main integration lesson of
  Milestone 2, not something to hide.
- **Frontend ownership is architectural, not exclusive.** A owns the shell,
  routing, API client, error handling, and shared components. B builds the
  three dependent feature screens using those patterns. If A keeps every
  frontend screen, the split becomes heavily unbalanced; that is the main
  alternative to reject or accept explicitly.

### 3.3 Shared responsibilities

- A reviews every B pull request, including schema migrations and every
  Medical/Contract response shape against ADR-0005 and ADR-0007.
- A may commit directly to `main` as the repository administrator. Pull
  requests are optional for A's own work and are used when A wants review or
  the change is large or sensitive.
- B uses a pull request for every change. B never pushes directly to `main`
  and never merges.
- Shared files (`.travis.yml`, `deploy/compose.yaml`, `deploy/kong/kong.yml`,
  `frontend/src/app/app.routes.ts`) are edited by A. B proposes changes in a
  pull request and A reviews them.
- A owns CI configuration and overall pipeline health. B fixes failing checks
  on B's branch; A fixes failing checks on A's direct work and pipeline or
  infrastructure failures.

## 4. Collaboration workflow

Chosen model: A may push directly to `main` as repository administrator; B
uses short-lived branches and pull requests. `main` is protected for
non-administrators: B needs a pull request and one approving review from A,
and cannot push directly. A can bypass the review requirement, so A's own work
relies on local checks and post-push CI. Force pushes and deletion are blocked
for B; A can bypass them as administrator and must not do so without a
documented reason. The `Travis CI - Pull Request` check is required for pull
requests, with a strict up-to-date branch.

### 4.1 Prerequisites

- [x] Push `main` to the GitHub remote.
- [x] Add B as a collaborator with write access.
- [x] Protect `main`: require a pull request and one approving review, dismiss
      stale approvals when new commits are pushed, block force pushes and
      branch deletion, and require conversation resolution. Admin bypass is
      enabled so A can push directly; B remains subject to every rule.
- [x] Add required Travis status checks and a strict up-to-date branch. The
      required pull-request context is `Travis CI - Pull Request`.
- [x] Do not add a CODEOWNERS rule. A owns most paths, so a CODEOWNERS
      requirement would demand A's approval on A's own pull requests and
      deadlock the repository.
- [x] Record the merge rule: B never merges. A merges B's pull requests or
      pushes directly. GitHub cannot prevent a write collaborator from
      clicking merge after A's approval, so this remains a team rule.
- [x] Enable Travis for pull requests and pushes to `main`.
- [x] Add `.github/pull_request_template.md` with scope, test evidence,
      security/data notes, and the pre-merge checklist.
- [x] Agree the review SLA: one business day for A on B's pull requests.
- [ ] Share secrets through an approved password manager, never through Git,
      chat, or `.env.example`.
- [ ] B reads `AGENTS.md`, `CONSTRAINTS.md`, the PRD, ADR-0001–0008, and the
      Milestone 1 plan.

### 4.2 Branch rules

- A may commit directly to `main` for small, low-risk changes. Use a branch
  and pull request when the change is large, spans shared files, or is
  sensitive.
- B branches from current `main`: `feat/<area>-<slice>`,
  `fix/<area>-<problem>`, `docs/<topic>`, `ci/<topic>`.
- Keep a branch under roughly two days of work and under roughly 400 changed
  lines where practical. Split a large slice by layer or endpoint group.
- Do not force-push `main`. A must not use the admin bypass to rewrite or
  delete `main` without a documented reason.
- B opens a pull request as soon as the branch is reviewable. Use a draft pull
  request for work in progress so A can see the direction early.
- PR title: Conventional Commits with a domain scope, for example
  `feat(player): add archive endpoint` or `ci: test performance module`.
- PR description: what changed, how it was tested, and any security or data
  impact. Use the repository pull-request template.
- B's pull request requires A's approval. The author never self-approves.
- A merges B's pull request with a squash merge after CI passes and the branch
  is up to date. B never merges. Delete the branch after merge.
- A responds to B's pull requests within one business day. If A is unavailable,
  B's pull request waits. If B is unavailable, A may take over B's branch with
  a note in the pull request and records the takeover. A branch-protection
  bypass for this is a documented emergency.
- A runs the full relevant check set before pushing directly. CI on `main` is
  the backstop; a red `main` is fixed before new work starts. B fixes failing
  checks on B's branch. Do not disable checks or tests to make anything green.
- If `main` moved, rebase the branch and re-run the checks before merging.
- Run `git diff --check` before pushing or requesting review.

### 4.3 Shared-file rules

- A service owner edits only their `services/<domain>/` tree, plus their
  frontend feature folder.
- Shared files are edited by A. B may add one lazy route line in
  `frontend/src/app/app.routes.ts`; keep that change isolated and reviewed by
  A.
- A and B agree on `.travis.yml` changes before either lands. A applies the
  final edit.
- Any change to an ADR or `CONSTRAINTS.md` needs a recorded review. A reviews
  B's changes; when A changes one directly, A records the reason and informs
  B.
- Sensitive changes (Medical/Contract schema, response shapes, logging, CI
  credentials) need an explicit sensitive-data review. A reviews B's changes.
  A's own sensitive changes should use a pull request for B's review unless
  there is a documented reason to push directly.

### 4.4 Pre-PR and pre-merge checks

```bash
# Go, from each affected service directory
gofmt -l .
go build ./...
go vet ./...
go test ./...

# Frontend, when touched
cd frontend
npm run lint
npm run test -- --watch=false
npm run build

# Deployment, when touched
cd deploy
docker compose config
./smoke.sh
```

Run these before pushing directly or opening or updating a pull request. A's
direct pushes must run the full relevant set; CI on `main` is the backstop. B
fixes failures on B's branch. A red `main` is fixed before new feature work
starts. The reviewer responds within one business day.

## 5. Decision gates

These decisions block schema or endpoint work. Do not guess a value and do not
mark a module complete while a gate it depends on is open. `[VERIFY]` items
stay `[VERIFY]` until the product owner decides.

| ID | Decision | Blocks | Owner | Output | Status |
| --- | --- | --- | --- | --- | --- |
| G1 | Canonical error response schema and status mapping | Every endpoint | A | ADR-0009 | Accepted; B review pending |
| G2 | Migration tool and execution model | Every schema task | A | ADR-0010 | Accepted; B review pending |
| G3 | Domain value lists: player status, position, dominant foot, match status, contract status, medical rehabilitation/recovery/availability statuses | Player, Match, Medical, Contract schemas | A for Player/Match; B for Medical/Contract; product-owner approval | ADR-0011 | Player/Match accepted; B Medical/Contract lists open |
| G4 | Units and validation: height/weight units, date-of-birth bounds, jersey-number uniqueness, final-score shape, archive semantics for dependent records | Player and Match schemas | A with product owner | ADR-0011 | Accepted |
| G5 | Performance metric definitions: passing statistics, defensive statistics, other approved metrics, and what "period" means | Performance schema and summary | B with product owner; A review | PRD addendum | Open |
| G6 | Contract money: currency and salary representation; renewal-information shape; profile-photo representation | Contract and Player schemas | B for Contract; A for Profile Photo; product-owner approval | PRD addendum; ADR-0013 | Profile Photo accepted; Contract money open |
| G7 | Pagination, filtering, sorting, and OpenAPI conventions | List endpoints and frontend | A | `docs/api-conventions.md` | Accepted; B review pending |
| G8 | Milestone 3 readiness: where authorization and audit hooks will attach; no M2 audit implementation | Medical/Contract write paths | A | ADR-0012 | Accepted; B confirmation pending |

### 5.1 Approved defaults for G1 and G7

These defaults are approved. [ADR-0009](../../docs/adr/0009-error-schema.md) and
[docs/api-conventions.md](../../docs/api-conventions.md) are the authoritative
contracts; the summaries below are for quick reference.

**Error shape (G1):**

```json
{
  "error": {
    "code": "validation_error",
    "message": "Request validation failed",
    "request_id": "…",
    "details": [{ "field": "full_name", "reason": "required" }]
  }
}
```

Approved codes: `validation_error` (400), `not_found` (404), `conflict`
(409), `dependency_unavailable` (503), `internal_error` (500). Internal
details, SQL errors, and stack traces never appear in the response.

**List shape (G7):**

```json
{
  "items": [],
  "total": 0,
  "limit": 50,
  "offset": 0
}
```

Approved defaults: `limit` 50, maximum 200, `offset` 0, allowlisted `sort`
per endpoint. These values are fixed for v1; changing them requires a
convention change.

## 6. Cross-service contracts

### 6.1 Internal reference endpoints

Per ADR-0003, internal endpoints live under `/internal/v1/<domain>/...` and are
never routed through Kong. Proposed contract, pending G3/G4:

| Endpoint | Response | Used by |
| --- | --- | --- |
| `GET /internal/v1/players/{id}/reference` | 200 `{"id":"…","archived":false}` or 404 | Performance, Medical, Contract |
| `GET /internal/v1/matches/{id}/reference` | 200 `{"id":"…"}` or 404 | Performance |

Both endpoints are read-only and return only what callers need. They do not
return names, medical fields, salary, or renewal data. If G5 requires a match
date for period filtering, add only that field to the match reference and
document why.

### 6.2 Call rules

- Forward `X-Request-ID`; generate one only if absent.
- Use a bounded timeout. A slow reference service must not hang a write.
- Retry only idempotent GETs, with a bounded retry. Do not retry writes.
- If the reference service is unavailable, reject the write with 503
  `dependency_unavailable`. Never persist an unvalidated reference.
- Do not cache references in M2; Redis has no approved use case.
- Network location is not authentication. These endpoints are unprotected in
  M2 and must be protected in M3 before any non-local deployment.

### 6.3 Gateway isolation

- Kong routes only `/api/v1/...`. It must not expose `/internal/...`.
- Add a smoke check that a request to `/internal/v1/...` through Nginx/Kong
  returns 404.
- Service ports remain unpublished; only the frontend is host-published.

## 7. Work breakdown

### Phase 0 — Decisions and contracts

Owner: A for the shared contracts; B leads G5 and the Medical/Contract inputs.
No schema code starts before the blocking gate is closed.

- G1 error schema.
- G2 migration strategy.
- G3/G4 domain values and validation.
- G5 performance metrics (B leads).
- G6 money, renewal, and profile photo.
- G7 API conventions.
- G8 M3 readiness note.

### Phase 1 — Shared foundations

Owner: A. B reviews contracts.

- Service checklist: migration, config, domain layer, repository, handlers,
  error mapping, tests, OpenAPI, README.
- Player migration and internal reference endpoint. The migration covers the
  full approved Player schema, so Phase 2 adds behavior rather than a second
  migration.
- Match migration and internal reference endpoint. The same rule applies.
- Frontend core: routing, API client, error handling, loading/empty/error
  states, shared layout.
- OpenAPI skeleton and error-schema example.

After G1 is closed, B can draft Performance/Medical/Contract OpenAPI documents
against the agreed error schema and PRD attributes while Phase 1 runs.

### Phase 2 — Service slices

Each service follows the same slice definition:

1. Forward-only migration with constraints and indexes.
2. Domain validation and status rules in the service layer.
3. Repository with explicit transactions where needed.
4. HTTP handlers with the canonical error mapping.
5. Unit, integration, and API-validation tests.
6. OpenAPI update.
7. Service README update.
8. No sensitive fields in logs or general endpoints.

For Player and Match, the migration is delivered in Phase 1 so the reference
endpoints can exist early. Their Phase 2 slices start at domain behavior and
tests rather than a second migration.

| Service | Owner | Main slices |
| --- | --- | --- |
| Player | A | Create, read, update, archive, search/filter, status, profile photo upload, reference endpoint |
| Match | A | Create, update, history, results, status transitions, reference endpoint |
| Performance | B | Create, read, filters by player/match/period, summary, reference validation |
| Medical | B | Create, update, injury history, rehabilitation, recovery, availability, restricted shapes |
| Contract | B | Create, update, duration, expiration, status, history, restricted shapes |

### Phase 3 — Frontend modules

| Module | Owner | Notes |
| --- | --- | --- |
| Core shell and API client | A | Routing, error mapping, loading/empty/error states |
| Player | A | List, detail, create, edit, archive, search/filter, profile photo |
| Match | A | List, detail, create, edit, result, status |
| Performance | B | List, detail, create, filters, summary |
| Medical | B | List, detail, create, edit, availability; restricted fields |
| Contract | B | List, detail, create, edit, history; restricted fields |

Every module handles loading, empty, success, validation-error, and
general-error states. Authorization-error states are added in M3; do not fake
a role in M2.

### Phase 4 — Integration and CI/CD

Joint work, with A as final editor for shared files.

- Kong verification for `/api/v1/...` routes; no `/internal/...` exposure.
- Synthetic seed data in dependency order: Player, Match, then the dependent
  domains.
- End-to-end smoke checks per module.
- Travis jobs: per-module Go build/vet/test, migration tests, frontend
  lint/test/build, `docker compose config`.
- OpenAPI index and documentation updates.
- Milestone 2 exit review.

### Phase 5 — Exit

Milestone 2 is complete when every module is functional locally, the stack is
healthy, the smoke suite passes, and CI is green. Authentication, RBAC, audit,
security scanning, and deployment remain explicitly unfinished.

## 8. Checkpoints

| Checkpoint | Exit condition |
| --- | --- |
| C0 — Decisions | G1–G8 closed or explicitly deferred with a named owner |
| C1 — Contracts | Error schema, internal reference endpoints, and OpenAPI skeleton agreed |
| C2 — Backend | Both owners' services pass build, vet, unit, integration, and API-validation tests |
| C3 — Frontend | All five modules render and handle the required states |
| C4 — Integration | Compose stack healthy, seed data loads, smoke passes, CI green |
| C5 — Exit | M2 definition of done reviewed by both owners |

## 9. Security and data handling for M2

Milestone 2 has no authentication or authorization. This is a deliberate
consequence of the PRD milestone order, not a safe end state.

- Use the local Compose stack only. Do not deploy M2 to staging or production.
- Do not put real club, medical, or contract data in the stack, tests, seeds,
  logs, or screenshots. Use synthetic records only.
- Medical and Contract endpoints return full records locally because there is
  no caller identity to evaluate. M3 adds the permission check and the
  summary/full split.
- Design the service layer so M3 can add authorization and audit without
  rewriting handlers. Do not add a fake role header or a client-supplied
  permission.
- Never log request bodies, medical notes, salary, renewal information, or
  tokens.
- Keep `/internal/...` out of Kong and off the host.
- Profile photos are personal data. Use synthetic images, keep the photo volume
  local, and treat upload/delete as unauthenticated until M3.
- Treat M2 as feature-complete but not production-ready. Do not claim
  otherwise in documentation or the handoff.

## 10. Definition of done

- All five services own a versioned schema and pass migrations on a disposable
  database.
- Every PRD feature for the five modules exists in the backend and frontend,
  or is explicitly deferred by the product owner with a recorded scope change.
  No decision gate that affects a shipped field remains open.
- Every endpoint validates input and returns the canonical error shape.
- Performance validates player and match references over internal HTTP.
- Medical and Contract never expose sensitive fields through Player endpoints.
- Profile photo upload, replacement, serving, deletion, and backup coverage
  work locally.
- OpenAPI is current for each service.
- Unit, integration, API-validation, and frontend tests pass.
- Compose is healthy with synthetic seed data; smoke passes.
- CI is green on `main`.
- No secret, real data, or build artifact is committed.
- Known gap is recorded: auth, RBAC, audit, scanning, and deployment are M3+.

## 11. Risks

| Risk | Impact | Mitigation |
| --- | --- | --- |
| M2 endpoints are unauthenticated | High | Local-only, synthetic data, no deployment, M3 gate before exposure |
| Decision gates stall schema work | High | Timebox G1–G8; start non-blocked slices; keep `[VERIFY]` visible |
| B blocked on A's reference endpoints | Medium | A delivers Player/Match reference endpoints in Phase 1 |
| A is the only reviewer for B's work | High | One-business-day review SLA; small PRs; B self-checks the slice checklist |
| A's direct changes bypass pre-merge review | High | Run the full local check set; keep direct changes small; use PRs for large or sensitive work; fix a red `main` immediately |
| Admin bypass used for large or sensitive changes | High | Default to a PR for large or sensitive work; record the reason when bypassing; B reviews when practical |
| B merges after A's approval | Low | Team rule; GitHub still requires A's approval. Strict enforcement needs an organization or a read-only B with fork-based PRs |
| Shared-file merge conflicts | Medium | A owns shared files; short branches; isolate route additions |
| Review queue stalls delivery | Medium | One-business-day SLA; open draft PRs early; A prioritizes blocking PRs |
| CI is red after a direct push | Medium | Run local checks first; fix `main` immediately; required checks gate B's PRs |
| Service patterns drift | Medium | A reviews B's first slice in each service; shared slice checklist |
| Sensitive data leaks through logs or responses | High | Response-shape review, synthetic data, no body logging, M3 audit |
| Profile photo upload is unauthenticated in M2 | High | Local-only stack, synthetic images, strict image validation, M3 permission checks |
| Migration tool chosen late | Medium | Close G2 before any schema task |
| Scope creep into M3/M4 | Medium | Explicit out-of-scope list; no auth or scanning work in M2 |

## 12. Approval status

Approved 2026-11-03:

1. Ownership split and frontend module split.
2. Pull-request workflow, admin direct pushes, and single-merger rule.
3. G1 error schema (ADR-0009), G2 migration strategy (ADR-0010), and G7 API
   conventions.
4. Repository access and branch protection.
5. M2 stays local-only until Milestone 3 adds auth and audit.

Still open: G3 for Medical/Contract, G5, G6 contract money, B's review of
G1/G2/G7, and B's confirmation of the G8 seam. These do not block A's
completed Player/Match work.
