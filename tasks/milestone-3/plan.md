# Implementation Plan: Milestone 3 — Identity

- **Status:** Approved for implementation (identity module)
- **Date:** 2026-11-10
- **Capability map:** [capability-map.md](capability-map.md)
- **Identity spec:** [spec-identity.md](spec-identity.md)
- **Product source:** [PRD §2 and §10](../../docs/PRD.md)
- **Architecture inputs:** [ADR-0005](../../docs/adr/0005-permission-matrix.md),
  [ADR-0009](../../docs/adr/0009-error-schema.md),
  [ADR-0012](../../docs/adr/0012-m3-auth-audit-seam.md)

## 1. Goal

Deliver the `identity` module first: Clerk sign-in in Angular, bearer tokens on
API calls, JWKS validation and principal extraction in all five Go services,
and `401 unauthenticated` responses. RBAC, audit, and internal service auth
remain separate modules.

## 2. Module order

```text
identity -> rbac -> audit -> internal-auth -> verification
```

Only `identity` is planned in detail here. Later modules get their own specs
and plans before implementation.

## 3. Identity slices

### ID-1 — Backend auth package in Player

- Add `golang-jwt/jwt/v5` and `MicahParks/keyfunc/v3`.
- Add `services/player/internal/auth` with:
  - `Principal`, `Validator`, and context helpers.
  - JWKS-backed Clerk validator.
  - Bearer extraction and authentication middleware.
- Add auth configuration to the Player service.
- Protect only `/api/v1/...`; keep `/healthz` and `/readyz` public.
- Leave `/internal/v1/...` on network isolation until `internal-auth`. This is a
  temporary, local-only gap recorded in the plan.
- Tests use a local RSA key and `httptest` JWKS server.
- Checkpoint: Player build, vet, unit tests, and API tests pass; no token is
  logged.

### ID-2 — Replicate to the other four services

- Add the same `internal/auth` package and configuration to Match,
  Performance, Medical, and Contract.
- Protect each service's `/api/v1/...` routes.
- Keep health/readiness public.
- Add the same validator and middleware tests.
- Checkpoint: all five modules pass gofmt, build, vet, and tests.

### ID-3 — Angular Clerk integration

- Add `@clerk/clerk-js` 6.x.
- Add runtime `/config.json` loading before bootstrap.
- Add `ClerkService`, `authGuard`, `authInterceptor`, and `/sign-in`.
- Add sign-in/sign-out UI in the shell.
- Guard all feature routes; keep `/sign-in` public.
- Add a configuration-error state when the publishable key is missing.
- Checkpoint: lint, unit tests, and production build pass.

### ID-4 — Authenticated profile photos

- Fetch `/api/v1/players/{id}/photo` with `HttpClient` so the interceptor adds
  the bearer token.
- Render the response as an object URL and revoke it on destroy.
- Keep upload/delete on the authenticated API client.
- Checkpoint: photo load, replace, and remove work with auth; no unauthenticated
  photo URL remains.

### ID-5 — Runtime configuration and deployment

- Add `deploy/frontend/entrypoint.sh` to write `/config.json` from
  `CLERK_PUBLISHABLE_KEY`.
- Add Clerk variables to `deploy/.env.example` with placeholders.
- Pass Clerk backend variables to all five services in Compose.
- Update `deploy/smoke.sh`:
  - protected request without a token returns 401;
  - optional `SMOKE_AUTH_TOKEN` enables seeded-data checks;
  - skipped checks are reported as skipped, never as passed.
- Update `.travis.yml` with placeholder Clerk values for `docker compose
  config`; unit tests do not call Clerk.
- Checkpoint: `docker compose config`, stack health, smoke, and CI pass.

### ID-6 — Contracts and documentation

- Add the bearer security scheme and `401 unauthenticated` response to every
  service OpenAPI document.
- Document Clerk setup, environment variables, local sign-in, token claims,
  and the temporary internal-auth gap.
- Update the M3 todo and handoff.
- Checkpoint: OpenAPI parses; docs link clean; no secrets.

## 4. Key decisions

- **JWKS, not the Clerk secret key, in services.** Services need only the
  public issuer and JWKS URL.
- **Validate `azp`, not `aud`, by default.** Clerk session tokens include
  `azp`; `aud` is optional and validated only when configured.
- **Duplicate `internal/auth` per service.** ADR-0001 forbids cross-service
  imports; a shared module needs a new ADR.
- **Runtime frontend config.** The Clerk publishable key is not baked into the
  image, so the same image can move to staging later.
- **No auth bypass.** Tests inject a fake validator; local browser testing uses
  a real Clerk development instance.

## 5. Risks

| Risk | Impact | Mitigation |
| --- | --- | --- |
| Clerk session claims are not configured | High | Verify a decoded token before browser testing; fail closed |
| Internal endpoints remain unprotected until `internal-auth` | Medium | Stack stays local; `/internal` stays off Kong and the host; module follows immediately |
| Five copies of auth code drift | Medium | Identical package and tests; review each copy |
| Profile photo `<img>` cannot send bearer tokens | Medium | Fetch as blob through `HttpClient`; revoke object URLs |
| Travis has no real Clerk keys | Low | Unit tests use fake JWKS; Compose config uses placeholders |
| Development instance user limits | Low | Keep test users minimal and synthetic |
| Token or key leakage in logs | High | Never log Authorization, tokens, or Clerk keys; smoke never prints the token |

## 6. Verification checkpoints

- **C1 Backend:** all five services reject missing/invalid tokens and accept a
  valid local test token.
- **C2 Frontend:** sign-in, guard, interceptor, and photo blob tests pass.
- **C3 Integration:** Compose stack healthy; unauthenticated API returns 401;
  authenticated seeded-data smoke passes with a real Clerk token.
- **C4 CI:** all five Go modules, frontend lint/tests/build, and Compose config
  pass.
- **C5 Browser:** real Clerk sign-in, protected screen load, sign-out redirect.

## 7. Out of scope for this plan

- RBAC permission checks, own-record scoping, audit, and service tokens.
- Staging/production deployment and Clerk production hardening.
- MFA policy and user-management UI.
