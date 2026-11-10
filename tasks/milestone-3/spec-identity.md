# Spec: `identity` — Clerk authentication and backend principal

- **Status:** Proposed — awaiting approval
- **Date:** 2026-11-10
- **Capability map:**
  [capability-map.md](capability-map.md)
- **Product source:** [PRD §2.3 and §10](../../docs/PRD.md)
- **Architecture inputs:** [ADR-0009](../../docs/adr/0009-error-schema.md),
  [ADR-0012](../../docs/adr/0012-m3-auth-audit-seam.md)
- **Module id:** `identity`
- **Depends on:** none

## 1. Objective

Add Clerk/OIDC authentication to the existing local application:

- Angular users sign in through Clerk and send a bearer token with API calls.
- Every Go service validates that token before a protected handler runs.
- The validated identity is available to later `rbac` middleware as a
  principal: subject, role, and optional player ID.
- Public health/readiness endpoints stay unauthenticated.
- No fake role header, dev bypass, or client-supplied identity is added.

This module does not enforce permissions or write audit events. Those are the
`rbac` and `audit` modules.

## 2. Scope boundaries

### In scope

- Clerk development-instance configuration for local Compose.
- Angular Clerk initialization, sign-in, sign-out, session, bearer header, and
  an auth route guard.
- Runtime frontend configuration for the Clerk publishable key.
- Go JWKS validation, principal extraction, and authentication middleware in
  all five services.
- `401 unauthenticated` responses in the ADR-0009 envelope.
- Unit, API, and browser-test seams for authentication.

### Out of scope

- Permission checks and own-record scoping (`rbac`).
- Audit tables and events (`audit`).
- Service-to-service tokens (`internal-auth`).
- Clerk production hardening, MFA policy, and deployment.
- A custom user-management UI.

## 3. Tech stack

| Layer | Choice |
| --- | --- |
| Frontend | Angular 22, `@clerk/clerk-js` 6.x |
| Backend | Go 1.27, `github.com/golang-jwt/jwt/v5`, `github.com/MicahParks/keyfunc/v3` |
| Identity provider | Clerk development instance |
| Token transport | `Authorization: Bearer <session token>` |
| Token algorithm | RS256 via Clerk JWKS |

Clerk has no official Angular SDK. `@clerk/clerk-js` is the official
framework-agnostic browser SDK. The backend uses the public Clerk JWKS
endpoint rather than the Clerk secret key, so services do not hold a
user-management credential.

## 4. Commands

```bash
# Frontend
cd frontend
npm run lint
npm run test -- --watch=false
npm run build

# Each Go service
cd services/<domain>
gofmt -l .
go build ./...
go vet ./...
go test ./...

# All Go modules
for module in services/*/go.mod; do
  dir="$(dirname "$module")"
  (cd "$dir" && go build ./... && go vet ./... && go test ./...)
done

# Deployment
cd deploy
docker compose config --quiet
./smoke.sh
```

## 5. Project structure

```text
frontend/src/app/core/auth/
  clerk.service.ts            Clerk initialization and session access
  auth.guard.ts               Route guard (usability, not security)
  auth.interceptor.ts         Bearer header for /api/v1 requests
  auth.models.ts              Signed-in user view model

frontend/src/app/core/config/
  runtime-config.service.ts   Loads /config.json before bootstrap

frontend/src/app/features/auth/
  sign-in-page.ts             Mounts the Clerk sign-in component

frontend/public/config.json   Local defaults; no real secret

services/<domain>/internal/auth/
  auth.go                     Principal, errors, validator interface
  clerk.go                    JWKS-backed Clerk token validator
  middleware.go               Bearer extraction and 401 response
  auth_test.go                Valid, missing, malformed, expired, wrong issuer
  middleware_test.go          Context principal and error envelope

deploy/frontend/entrypoint.sh Writes runtime /config.json from env
deploy/.env.example           Clerk placeholders, no real values
```

The `internal/auth` package is duplicated per service because ADR-0001 forbids
cross-service imports and requires a new ADR for shared Go code. The package
contract and tests stay identical across services.

## 6. Code style

```go
// Principal is the authenticated identity for one request.
type Principal struct {
    Subject  string
    Role     string
    PlayerID *uuid.UUID
}

// Validator verifies a bearer token and returns the authenticated principal.
type Validator interface {
    Validate(ctx context.Context, token string) (Principal, error)
}

// Middleware authenticates a request before calling next.
type Middleware struct {
    validator Validator
}

func (m *Middleware) Wrap(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        token, ok := bearerToken(r)
        if !ok {
            writeUnauthenticated(w, r)
            return
        }
        principal, err := m.validator.Validate(r.Context(), token)
        if err != nil {
            writeUnauthenticated(w, r)
            return
        }
        next.ServeHTTP(w, r.WithContext(WithPrincipal(r.Context(), principal)))
    })
}
```

Frontend style:

```ts
@Injectable({ providedIn: 'root' })
export class ClerkService {
  private clerk: Clerk | null = null;

  async initialize(): Promise<void> {
    const key = await this.config.load();
    if (!key) {
      throw new Error('Clerk publishable key is not configured');
    }
    this.clerk = new Clerk(key);
    await this.clerk.load();
  }

  async token(): Promise<string | null> {
    return this.clerk?.session?.getToken() ?? null;
  }
}
```

## 7. Authentication rules

### Frontend

- `/sign-in` is the only protected-route exception; it mounts Clerk’s sign-in
  component.
- All other routes use an auth guard. The guard is usability only.
- The HTTP interceptor adds `Authorization: Bearer <token>` to `/api/v1/...`
  requests. It does not add the header to `/config.json` or Clerk endpoints.
- If Clerk fails to initialize, the app shows a configuration error; it does
  not fall back to unauthenticated access.
- The shell shows the signed-in user and a sign-out action.

### Backend token validation

A token is accepted only when all checks pass:

1. `Authorization` is exactly one `Bearer` credential.
2. The JWT is signed with an RS256 key from the configured Clerk JWKS.
3. `iss` exactly equals `CLERK_ISSUER`.
4. `exp` is present and the token is not expired; `nbf` is respected when
   present. Clock skew is 30 seconds.
5. `sub` is non-empty.
6. `azp` is present and matches one of `CLERK_AUTHORIZED_PARTIES`. Clerk’s
   session token uses `azp` as the authorized party; it does not include a
   standard `aud` claim. If `CLERK_AUDIENCE` is configured, `aud` must also
   contain it.
7. `role` is a non-empty string. Known-role validation belongs to `rbac`.
8. If `role` is `player`, `player_id` is present and is a valid UUID.

Unknown headers and claims are ignored. The validator never logs the token or
the Authorization header.

### Configuration

| Variable | Required | Purpose |
| --- | --- | --- |
| `CLERK_ISSUER` | yes | Expected `iss` value |
| `CLERK_JWKS_URL` | yes | Clerk JWKS endpoint |
| `CLERK_AUTHORIZED_PARTIES` | yes | Comma-separated allowed `azp` origins |
| `CLERK_AUDIENCE` | no | Optional expected `aud` |
| `CLERK_PUBLISHABLE_KEY` | frontend | Clerk browser key |
| `CLERK_CONFIG_URL` | no | Runtime config path; default `/config.json` |

Services fail startup with a clear configuration error when auth settings are
missing. Tests inject a fake validator and do not require Clerk.

## 8. Testing strategy

### Go

- Validator tests use a locally generated RSA key and an `httptest` JWKS
  server. Cases: valid, wrong signature, expired, not-yet-valid, wrong issuer,
  missing/incorrect `azp`, missing `sub`, missing `role`, player role without
  `player_id`, malformed bearer header, and unknown key ID.
- Middleware tests cover the `401 unauthenticated` envelope, request ID,
  principal context, and that the token is not logged.
- Existing handler tests continue to pass with a fake validator.
- A protected route test proves that no token returns 401 and a valid token
  reaches the handler.

### Frontend

- Unit tests mock `@clerk/clerk-js` and `RuntimeConfigService`.
- Guard redirects unauthenticated users to `/sign-in`.
- Interceptor adds the bearer token only to `/api/v1/...`.
- Missing publishable key shows a configuration error and does not grant
  access.
- Sign-in page mounts the Clerk component and handles load failure.

### Browser

- With the real Clerk development instance: sign in, load a protected screen,
  verify the API request carries the bearer token, sign out, and verify the
  route guard redirects.
- This check is `[VERIFY]` until the Clerk keys and test users exist.

### Smoke

- Unauthenticated protected requests must return 401.
- Seeded-data list checks use an optional `SMOKE_AUTH_TOKEN`; without it, the
  script reports the data checks as skipped rather than claiming success.
- No token is committed or printed.

## 9. Clerk setup checklist

1. Create a Clerk development application.
2. Enable email/password sign-in for local testing.
3. Create at least one user per role: Admin, Director, Coach, Scout, Medical,
   Player.
4. Set `public_metadata.role` on each user to one of the six role names.
5. For Player users, set `public_metadata.player_id` to the synthetic player
   UUID.
6. Customize the session token claims:
   ```json
   {
     "role": "{{user.public_metadata.role}}",
     "player_id": "{{user.public_metadata.player_id}}"
   }
   ```
7. Add `http://127.0.0.1:8090` and `http://localhost:8090` as allowed origins.
8. Provide `CLERK_PUBLISHABLE_KEY`, `CLERK_ISSUER`, and `CLERK_JWKS_URL` in
   `deploy/.env`; never commit them.

## 10. Boundaries

- **Always:** validate tokens server-side; use the signed subject/role/player
  claims; return the ADR-0009 envelope; keep tokens out of logs; run the full
  local check set before commits.
- **Ask first:** adding a Clerk SDK, changing the claim names, adding a shared
  Go module, or adding an auth bypass.
- **Never:** trust a client-supplied role or player ID; add a fake role
  header; commit Clerk keys; log Authorization headers or tokens; describe a
  route as protected before the backend enforces it.

## 11. Success criteria

- All five services reject missing, malformed, expired, wrong-issuer, and
  wrong-`azp` tokens with `401 unauthenticated`.
- A valid token reaches protected handlers and produces a principal with
  subject, role, and optional player ID.
- The Angular app signs in through Clerk, attaches the bearer token, and
  redirects unauthenticated navigation to `/sign-in`.
- Health and readiness remain reachable without a token.
- No token, Clerk key, or real user data is committed or logged.
- Existing Milestone 2 tests still pass.

## 12. Open questions

1. Exact Clerk development instance values: publishable key, issuer, JWKS URL,
   and allowed origins. These are needed before browser verification.
2. Sign-in method: email/password only, or also Google? Email/password is
   enough for local synthetic users.
3. Should the session token use Clerk’s default customization (no JWT
   template) as proposed? This is the simplest path because the frontend can
   call `session.getToken()` without a template name.
4. Confirm the interim audit retention rule in the `audit` spec later; it does
   not block identity.
