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
- [ ] C4 CI: all Go modules, frontend lint/tests/build, and Compose config pass.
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
