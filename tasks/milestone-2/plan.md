# Implementation Plan: Milestone 2 — Core Application Development

- **Status:** Draft for owner approval. The pull-request workflow below is
  approved; the ownership split and decision gates remain proposals.
- **Date:** 2026-11-03
- **Product source:** [PRD §3 and §10](../../docs/PRD.md)
- **Architecture inputs:** [ADR-0001](../../docs/adr/0001-monorepo-layout.md),
  [ADR-0002](../../docs/adr/0002-database-ownership.md),
  [ADR-0003](../../docs/adr/0003-api-versioning.md),
  [ADR-0004](../../docs/adr/0004-service-communication.md),
  [ADR-0005](../../docs/adr/0005-permission-matrix.md),
  [ADR-0007](../../docs/adr/0007-schema-conventions.md)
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

- Player Management: schema, CRUD, archive, search/filter, status.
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

## 3. Proposed ownership split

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

- A is the required reviewer on every B pull request, including schema
  migrations and every Medical/Contract response shape against ADR-0005 and
  ADR-0007.
- B is the required reviewer on every A pull request, including internal
  reference contracts and Player/Match API shapes.
- Shared files (`.travis.yml`, `deploy/compose.yaml`, `deploy/kong/kong.yml`,
  `frontend/src/app/app.routes.ts`) follow the same rule: the other owner
  reviews them. A remains the final editor.
- A merges every pull request. B never merges to `main`.
- A owns CI configuration and overall pipeline health. The author fixes
  failing checks on their own branch; A also fixes pipeline and
  infrastructure failures.

## 4. Collaboration workflow

Chosen model: short-lived branches with pull requests into `main`. `main` is
protected: no direct pushes and one approving review. Required CI status
checks and a strict up-to-date branch are enabled after the first Travis run,
when the check names are known; until then, the local checks are the gate. A
is the required reviewer on every B pull request; B is the required reviewer
on every A pull request, because GitHub does not allow self-approval. A merges
every pull request. Pull requests stay small so review does not become the
bottleneck.

### 4.1 Prerequisites

- [x] Push `main` to the GitHub remote.
- [x] Add B as a collaborator with write access.
- [x] Protect `main`: require a pull request, one approving review, dismiss
      stale approvals when new commits are pushed, block force pushes and
      branch deletion, require conversation resolution, and enforce the rule
      for administrators. A reviews B's pull requests; B reviews A's pull
      requests.
- [ ] Add required Travis status checks and a strict up-to-date branch after
      the first pipeline run. The check contexts are not known before then.
- [x] Do not add a CODEOWNERS rule. A owns most paths, so a CODEOWNERS
      requirement would demand A's approval on A's own pull requests and
      deadlock the repository.
- [x] Record that A-only merging is a team rule. GitHub branch protection
      prevents direct pushes and requires one approval, but a personally
      owned repository cannot restrict which write collaborator clicks merge.
      B must not merge. If strict enforcement is required, move the repository
      to an organization or make B read-only and use forks.
- [ ] Enable Travis for pull requests and pushes to `main`.
- [x] Add `.github/pull_request_template.md` with scope, test evidence,
      security/data notes, and the pre-merge checklist.
- [x] Agree the review SLA: one business day for the required reviewer.
- [ ] Share secrets through an approved password manager, never through Git,
      chat, or `.env.example`.
- [ ] B reads `AGENTS.md`, `CONSTRAINTS.md`, the PRD, ADR-0001–0008, and the
      Milestone 1 plan.

### 4.2 Branch rules

- Branch from current `main`: `feat/<area>-<slice>`,
  `fix/<area>-<problem>`, `docs/<topic>`, `ci/<topic>`.
- Keep a branch under roughly two days of work and under roughly 400 changed
  lines where practical. Split a large slice by layer or endpoint group.
- Do not force-push `main`. Rebase the feature branch on `main` before merging.
- Open a pull request as soon as the branch is reviewable. Use a draft pull
  request for work in progress so the other owner can see the direction early.
- PR title: Conventional Commits with a domain scope, for example
  `feat(player): add archive endpoint` or `ci: test performance module`.
- PR description: what changed, how it was tested, and any security or data
  impact. Use the repository pull-request template.
- Require one approving review from the other owner. B's pull requests need A's
  approval; A's pull requests need B's approval. The author never
  self-approves.
- A merges every pull request with a squash merge after CI passes and the
  branch is up to date. B does not merge. GitHub enforces the approval gate and
  blocks direct pushes, not who clicks merge; B merging after A's approval is a
  process violation, not a bypass of review. Delete the branch after merge.
- The required reviewer responds within one business day. If A is unavailable,
  B's pull request waits. If B is unavailable, A may take over B's branch with
  a note in the pull request; A remains the reviewer for that PR and records
  the takeover. A branch-protection bypass is a separate documented emergency.
- The author fixes failing checks on their own branch: B on B's branch, A on
  A's branch. A also fixes pipeline and infrastructure failures. Do not merge a
  red pull request; do not disable checks or tests to make it green.
- If `main` moved, rebase and re-run the checks before merging.
- Run `git diff --check` and the relevant checks before requesting review.

### 4.3 Shared-file rules

- A service owner edits only their `services/<domain>/` tree, plus their
  frontend feature folder.
- Shared files are edited by A. B may add one lazy route line in
  `frontend/src/app/app.routes.ts`; keep that change isolated and reviewed by
  A.
- A and B agree on `.travis.yml` changes before either merges. A applies the
  final edit.
- Any change to an ADR or `CONSTRAINTS.md` needs the other owner's approval.
- Sensitive changes (Medical/Contract schema, response shapes, logging, CI
  credentials) need an explicit sensitive-data review by the non-author:
  A reviews B's changes; B reviews A's changes.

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

Run these before opening or updating a pull request. The author fixes failures
on their own branch; A owns pipeline and infrastructure failures. CI repeats
the checks on the PR; a red PR cannot merge. A red `main` is fixed before new
feature work starts. The required reviewer responds within one business day.

## 5. Decision gates

These decisions block schema or endpoint work. Do not guess a value and do not
mark a module complete while a gate it depends on is open. `[VERIFY]` items
stay `[VERIFY]` until the product owner decides.

| ID | Decision | Blocks | Owner | Output |
| --- | --- | --- | --- | --- |
| G1 | Canonical error response schema and status mapping | Every endpoint | A | ADR-0009 |
| G2 | Migration tool and execution model | Every schema task | A | ADR-0010 |
| G3 | Domain value lists: player status, position, dominant foot, match status, contract status, medical rehabilitation/recovery/availability statuses | Player, Match, Medical, Contract schemas | A for Player/Match; B for Medical/Contract; product-owner approval | PRD addendum or ADR-0011 |
| G4 | Units and validation: height/weight units, date-of-birth bounds, jersey-number uniqueness, final-score shape, archive semantics for dependent records | Player and Match schemas | A with product owner | Same addendum as G3 |
| G5 | Performance metric definitions: passing statistics, defensive statistics, other approved metrics, and what "period" means | Performance schema and summary | B with product owner; A review | PRD addendum |
| G6 | Contract money: currency and salary representation; renewal-information shape; profile-photo representation | Contract and Player schemas | B for Contract; A for Profile Photo; product-owner approval | PRD addendum |
| G7 | Pagination, filtering, sorting, and OpenAPI conventions | List endpoints and frontend | A | `docs/api-conventions.md` |
| G8 | Milestone 3 readiness: where authorization and audit hooks will attach; no M2 audit implementation | Medical/Contract write paths | A | ADR-0012 |

### 5.1 Proposed defaults for G1 and G7

These are proposals for approval, not decisions.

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

Proposed codes: `validation_error` (400), `not_found` (404), `conflict`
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

Proposed defaults: `limit` 50, maximum 200, `offset` 0, allowlisted `sort`
per endpoint. Confirm the numbers before the first list endpoint lands.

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
| Player | A | Create, read, update, archive, search/filter, status, reference endpoint |
| Match | A | Create, update, history, results, status transitions, reference endpoint |
| Performance | B | Create, read, filters by player/match/period, summary, reference validation |
| Medical | B | Create, update, injury history, rehabilitation, recovery, availability, restricted shapes |
| Contract | B | Create, update, duration, expiration, status, history, restricted shapes |

### Phase 3 — Frontend modules

| Module | Owner | Notes |
| --- | --- | --- |
| Core shell and API client | A | Routing, error mapping, loading/empty/error states |
| Player | A | List, detail, create, edit, archive, search/filter |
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
| A is the only reviewer for B's work and the only merger | High | One-business-day review SLA; small PRs; B self-checks the slice checklist; documented emergency only |
| A's pull requests depend on B's review | Medium | B reviews within one business day; A keeps PRs small and scoped |
| Admin bypass used routinely | High | Branch protection blocks it; any emergency bypass is recorded in the PR and reviewed afterwards |
| B merges after A's approval | Low | Team rule; GitHub still requires A's approval. Strict enforcement needs an organization or a read-only B with fork-based PRs |
| Shared-file merge conflicts | Medium | A owns shared files; short branches; isolate route additions |
| Review queue stalls delivery | Medium | One-business-day SLA; open draft PRs early; A prioritizes blocking PRs |
| CI is red after a merge | Medium | Required checks on the PR; rebase on `main` before merge; fix forward immediately |
| Service patterns drift | Medium | A reviews B's first slice in each service; shared slice checklist |
| Sensitive data leaks through logs or responses | High | Response-shape review, synthetic data, no body logging, M3 audit |
| Migration tool chosen late | Medium | Close G2 before any schema task |
| Scope creep into M3/M4 | Medium | Explicit out-of-scope list; no auth or scanning work in M2 |

## 12. Approval requested

1. Approve or change the ownership split.
2. Approve or change the frontend module split.
3. Approve the decision gates and their owners.
4. Confirm repository access, the asymmetric review rule (A reviews every B
   pull request, B reviews every A pull request), the single-merger rule, and
   branch protection.
5. Confirm that M2 stays local-only until Milestone 3 adds auth and audit.
