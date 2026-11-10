# Implementation Plan: Milestone 3 — RBAC

- **Status:** Approved for implementation
- **Date:** 2026-11-10
- **Capability map:** [capability-map.md](capability-map.md)
- **Spec:** [spec-rbac.md](spec-rbac.md)
- **Decisions:** [ADR-0005](../../docs/adr/0005-permission-matrix.md),
  [ADR-0015](../../docs/adr/0015-m3-rbac-summaries.md)

## 1. Goal

Enforce ADR-0005 server-side, add own-record scoping, and return restricted
summary shapes for Medical and Contract. The frontend hides actions the role
cannot use, but the backend remains authoritative.

## 2. Slices

### RBAC-1 — Player policy and enforcement

- Add `services/player/internal/policy` with the Player permissions and role
  map.
- Add `Can`, `Require`, and `RequireOwn`.
- Require `player:read` for list.
- Allow detail/photo reads through `player:read` or own `player:own`.
- Require `player:create`, `player:update`, `player:archive` for writes.
- Return `403 forbidden` for unknown roles, missing permissions, and own-record
  mismatches.
- Add table-driven policy tests and handler tests for every role.

### RBAC-2 — Replicate to the other services

- Match: `match:read`, `match:create`, `match:update`.
- Performance: `performance:read`, `performance:own`,
  `performance:create`.
- Medical: `medical:read`, `medical:summary`, `medical:own`,
  `medical:write`; add the summary response shape.
- Contract: `contract:read`, `contract:summary`, `contract:own`,
  `contract:write`; add the summary response shape and keep salary/renewal out
  of Player and summary responses.
- Add policy and handler tests to each service.

### RBAC-3 — Frontend permissions

- Decode the Clerk token payload to expose `role` and `player_id`.
- Add `PermissionsService` mirroring ADR-0005.
- Hide create/edit/archive/record actions the role cannot use.
- Hide salary/renewal and clinical fields for summary roles.
- Add a "My profile" path for the Player role.
- Handle `403 forbidden` through the shared error state.
- Add unit tests for the permission map and affected components.

### RBAC-4 — Contracts and validation

- Add `403 forbidden` responses to protected OpenAPI operations.
- Update development docs with the role matrix behavior.
- Run all Go, integration, frontend, Compose, smoke, and browser checks.
- Verify one allowed and one forbidden request per role.

## 3. Risks

| Risk | Mitigation |
| --- | --- |
| Summary fields leak through a full response path | Separate response builders; tests assert omitted fields |
| Own-record check trusts a request player ID | Tests call the API with a different ID and expect 403 |
| Frontend hides an action but backend allows it | Backend tests cover every operation; UI is usability only |
| Role claim missing | Identity rejects Player without `player_id`; RBAC denies unknown roles |
| Duplicated policy maps drift | Identical map shape and table tests per service |

## 4. Verification

- Go: gofmt, build, vet, unit tests, policy/handler tests.
- Integration: all five migration/repository suites still pass.
- Frontend: lint, tests, production build.
- Compose/smoke: stack healthy, anonymous API 401.
- Browser: sign in as each role, verify allowed/forbidden actions.
