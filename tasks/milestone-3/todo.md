# Milestone 3 Task Checklist — Identity

Companion to [plan.md](plan.md) and [spec-identity.md](spec-identity.md).
Check an item only after the command or manual check has actually run.

## ID-1 — Backend auth package in Player

- [x] Add `golang-jwt/jwt/v5` and `MicahParks/keyfunc/v3` to the Player module.
- [x] Add `internal/auth` with `Principal`, `Validator`, context helpers, and
      `401 unauthenticated` responses.
- [x] Add JWKS-backed Clerk validation with issuer, `azp`, expiry, `sub`,
      `role`, and player-ID checks.
- [x] Add auth configuration to the Player service; fail startup when required
      Clerk settings are missing.
- [x] Protect `/api/v1/...` only; keep `/healthz` and `/readyz` public.
- [x] Add validator tests with a local RSA key and `httptest` JWKS server:
      valid, missing, malformed, expired, wrong issuer, wrong `azp`, missing
      `sub`, missing `role`, and player role without `player_id`.
- [x] Add middleware tests for the error envelope, request ID, principal
      context, and no token logging.

**Verify:**

```bash
cd services/player
gofmt -l .
go build ./...
go vet ./...
go test ./...
```

## ID-2 — Replicate auth to the other services

- [x] Add the same `internal/auth` package and config to Match.
- [x] Add the same package and config to Performance.
- [x] Add the same package and config to Medical.
- [x] Add the same package and config to Contract.
- [x] Protect each service's `/api/v1/...` routes; keep health/readiness public.
- [x] Add the same validator and middleware tests to each service.

**Verify:**

```bash
for module in services/*/go.mod; do
  dir="$(dirname "$module")"
  (cd "$dir" && gofmt -l . && go build ./... && go vet ./... && go test ./...)
done
```

## ID-3 — Angular Clerk integration

- [x] Add `@clerk/clerk-js` 6.x to `frontend/package.json`.
- [x] Add runtime `/config.json` loading before bootstrap.
- [x] Add `ClerkService` with initialization, sign-in state, token, and
      sign-out.
- [x] Add `authInterceptor` for `/api/v1/...` bearer headers.
- [x] Add `authGuard` and protect all feature routes; keep `/sign-in` public.
- [x] Add the `/sign-in` page and shell sign-in/sign-out UI.
- [x] Add a configuration-error state when the publishable key is missing.
- [x] Add unit tests for the service, guard, interceptor, and sign-in page.

**Verify:**

```bash
cd frontend
npm run lint
npm run test -- --watch=false
npm run build
```

## ID-4 — Authenticated profile photos

- [x] Fetch the player photo as a blob through `HttpClient`.
- [x] Render the blob as an object URL and revoke it on destroy.
- [x] Keep upload/replace/delete authenticated.
- [x] Add tests for photo loading and cleanup.

**Verify:**

```bash
cd frontend
npm run test -- --watch=false
npm run build
```

## ID-5 — Runtime configuration and deployment

- [x] Add `deploy/frontend/entrypoint.sh` to write `/config.json` from
      `CLERK_PUBLISHABLE_KEY`.
- [x] Add Clerk placeholders to `deploy/.env.example`.
- [x] Pass Clerk backend variables to all five services in Compose.
- [x] Update `deploy/smoke.sh` for 401 and optional authenticated data checks.
- [x] Add placeholder Clerk values to Travis so `docker compose config` passes.
- [x] Confirm no Clerk key or token is committed or printed.

**Verify:**

```bash
cd deploy
docker compose config --quiet
./smoke.sh
```

## ID-6 — Contracts and documentation

- [x] Add the bearer security scheme and `401 unauthenticated` responses to all
      five OpenAPI documents.
- [x] Document Clerk setup, environment variables, local sign-in, token claims,
      and the temporary internal-auth gap.
- [x] Update this checklist and the M3 handoff.
- [x] Run the full local check set and record the results.

## Checkpoints

- [x] C1 Backend: all five services reject missing/invalid tokens and accept a
      valid local test token.
- [x] C2 Frontend: sign-in, guard, interceptor, and photo blob tests pass.
- [x] C3 Integration: Compose healthy; unauthenticated API returns 401;
      authenticated smoke passes with a real Clerk token.
- [x] C4 CI: all Go modules, frontend lint/tests/build, and Compose config pass.
- [x] C5 Browser: real Clerk sign-in, protected screen load, sign-out redirect.

## Observed (2026-11-10)

- All five Go modules pass gofmt, build, vet, and unit tests; auth packages are
  duplicated per ADR-0001.
- Anonymous `/api/v1/...` requests return `401 unauthenticated`; health and
  readiness remain public.
- A real Clerk development session signed in, loaded all five seeded modules,
  loaded an authenticated profile-photo blob, and signed out back to `/sign-in`.
- `compose.yaml` keeps `backend` internal and adds `egress` for Clerk JWKS.
- Clerk secret key is not used by services and was removed from `deploy/.env`.
- Frontend lint, 18 test files / 53 tests, and production build pass.
- OpenAPI documents include the bearer scheme, global security, public
  health/internal overrides, and `401` responses on protected operations.

---

# RBAC

Spec: [spec-rbac.md](spec-rbac.md) · Plan: [plan-rbac.md](plan-rbac.md)

## RBAC-1 — Player policy and enforcement

- [x] Add `internal/policy` with Player permissions and the ADR-0005 role map.
- [x] Add `Can`, `Require`, and `RequireOwn`.
- [x] Require `player:read` for list.
- [x] Allow detail/photo reads through `player:read` or own `player:own`.
- [x] Require create/update/archive permissions for writes.
- [x] Return `403 forbidden` for unknown roles, missing permissions, and
      own-record mismatches.
- [x] Add table-driven policy tests and handler tests for every role.

**Verify:** `cd services/player && gofmt -l . && go build ./... && go vet ./... && go test ./...`

## RBAC-2 — Other services

- [x] Match: `match:read`, `match:create`, `match:update`.
- [x] Performance: `performance:read`, `performance:own`,
      `performance:create`.
- [x] Medical: `medical:read`, `medical:summary`, `medical:own`,
      `medical:write`, plus the minimal summary shape.
- [x] Contract: `contract:read`, `contract:summary`, `contract:own`,
      `contract:write`, plus the summary shape excluding salary/renewal.
- [x] Add policy and handler tests to each service.

**Verify:** all five Go modules build, vet, and test.

## RBAC-3 — Frontend permissions

- [x] Expose `role` and `player_id` from the signed Clerk token.
- [x] Add `PermissionsService` mirroring ADR-0005.
- [x] Hide create/edit/archive/record actions the role cannot use.
- [x] Hide salary/renewal and clinical fields for summary roles.
- [x] Add a Player "My profile" route/link.
- [x] Handle `403 forbidden` through the shared error state.
- [x] Add permission-map and component tests.

**Verify:** `cd frontend && npm run lint && npm run test -- --watch=false && npm run build`

## RBAC-4 — Contracts and validation

- [x] Add `403 forbidden` to protected OpenAPI operations.
- [x] Document the role/summary behavior.
- [x] Run all Go, integration, frontend, Compose, smoke, and browser checks.
- [x] Verify allowed and forbidden requests per role.

## RBAC checkpoints

- [x] C1 Backend: every protected operation denies the wrong role.
- [x] C2 Own records: Player reads own data and gets 403 for another player.
- [x] C3 Summaries: Medical/Contract never leak restricted fields.
- [x] C4 Frontend: actions and fields follow the role map.
- [ ] C5 Browser: role matrix verified with synthetic users.

## RBAC observed (2026-11-10)

- All five services have a `policy` package with the ADR-0005 role map and
  handler tests for allowed and forbidden roles.
- Player own-record checks use the signed `player_id`; another player returns
  `403 forbidden`.
- Medical summary responses contain only availability, recovery, and updated
  time. Contract summary and Player own-contract responses contain only status
  and dates; salary and renewal are absent.
- OpenAPI includes the bearer scheme, `401`, and `403` responses.
- Frontend exposes the role/player claim, mirrors the permission map, hides
  unauthorized actions and summary fields, and passes 19 test files / 56 tests.
- Browser verification is complete for Admin. The remaining role matrix needs
  synthetic Coach, Director, Medical, Scout, and Player users with Clerk public
  metadata.

---

# Audit

Spec: [spec-audit.md](spec-audit.md) · Plan: [plan-audit.md](plan-audit.md)

## AUD-1 — Package and migrations

- [x] Add `internal/audit` to Player, Medical, and Contract.
- [x] Add append-only `audit_events` migrations with indexes and a trigger.
- [x] Add integration tests for insert and rejected update/delete.

## AUD-2 — Player events

- [x] Pass the recorder into the Player server.
- [x] Record create, update, and archive events.
- [x] Fail the response with `500` when the audit write fails.
- [x] Add handler tests for success and audit failure.

## AUD-3 — Medical and Contract events

- [x] Record list/get/create/update events, including Admin.
- [x] Record sensitive-module denials.
- [x] Fail closed on audit errors.
- [x] Add handler tests for success, denial, and failure.

## AUD-4 — Wiring and validation

- [x] Create the Postgres recorder in each service's `main`.
- [x] Document audit behavior and the transaction limitation.
- [x] Run all Go, integration, frontend, Compose, smoke, and CI checks.

## Audit observed (2026-11-10)

- Player migration version 4 and Medical/Contract version 2 apply cleanly.
- Append-only integration tests reject `UPDATE` and `DELETE`.
- A real Admin browser session wrote `medical.list`, `medical.read`,
  `contract.list`, and `contract.read` success events.
- No sensitive fields are in the event shape.
- The frontend detail-fetch change that produces per-record read events is
  being handled in the parallel frontend work.

---

# Internal authentication

Spec: [spec-internal-auth.md](spec-internal-auth.md) · Plan: [plan-internal-auth.md](plan-internal-auth.md)

## IA-1 — Service-auth package

- [x] Add `internal/serviceauth` to Player and Match.
- [x] Validate per-caller bearer tokens and store the caller context.
- [x] Add unit tests for allowed, missing, wrong, malformed, and empty maps.

## IA-2 — Protect internal endpoints

- [x] Protect the Player internal reference.
- [x] Protect the Match internal reference.
- [x] Keep health/readiness and `/api/v1/...` unchanged.
- [x] Add handler tests for missing, wrong, and valid callers.

## IA-3 — Caller tokens

- [x] Add `INTERNAL_SERVICE_TOKEN` to Performance, Medical, and Contract.
- [x] Send the token from every reference client.
- [x] Add client tests for the Authorization header.

## IA-4 — Compose, docs, validation

- [x] Add caller tokens to `.env.example` and Compose.
- [x] Document the caller matrix and token handling.
- [x] Run all Go, integration, frontend, Compose, smoke, and CI checks.

## Internal-auth observed (2026-11-10)

- Player accepts Performance, Medical, and Contract tokens.
- Match accepts only the Performance token.
- Missing tokens return `401`; a Medical token calling Match returns `401`.
- Performance, Medical, and Contract reference clients send `Authorization`.
- Tokens are generated locally in `deploy/.env` and are not committed.

---

# Milestone 3 status (2026-11-10)

## Complete and merged

- `identity` — PR #23, merge `a58631e`.
- `rbac` — PR #24, merge `e1d246a`.
- `audit` and `internal-auth` — PR #25, merge `2a6509f`.

## Validated

- All five Go modules: gofmt, build, vet, unit tests.
- All audit migrations and append-only integration tests.
- Frontend at the RBAC merge: lint, 19 files / 56 tests, production build.
- Compose config and smoke.
- Browser roles: Admin, Coach, Player, Scout, Medical.
- Audit success events for medical/contract list and read.
- Internal-auth allow and deny matrix.

## Paused

- Frontend redesign/development is paused. The user's uncommitted frontend
  changes are preserved in the working tree and must not be overwritten.
- Director browser verification is deferred with the frontend pause.
- The paused dev server on `8090` does not serve the runtime `/config.json`;
  the Compose frontend on `8091` does.

## Known gaps

- Audit and domain writes are not one transaction; a failed audit insert returns
  `500` but the domain row may remain.
- No audit read API/UI yet; `audit:read` is reserved.
- MFA policy, staging deployment, security scanning, image signing, New Relic,
  and Falco remain M4–M6 work.
