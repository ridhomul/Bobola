# Spec: `internal-auth` — service-to-service authentication

- **Status:** Approved for implementation
- **Date:** 2026-11-10
- **Capability map:** [capability-map.md](capability-map.md)
- **Architecture inputs:** [ADR-0012](../../docs/adr/0012-m3-auth-audit-seam.md)
- **Module id:** `internal-auth`
- **Depends on:** `identity`

## 1. Objective

Require per-caller bearer tokens on `/internal/v1/...` endpoints while keeping
those endpoints off Kong and off the host. User tokens are never forwarded to
internal endpoints.

## 2. Caller matrix

| Callee | Accepted callers |
| --- | --- |
| Player reference | Performance, Medical, Contract |
| Match reference | Performance |

## 3. Configuration

| Service | Variable | Purpose |
| --- | --- | --- |
| Player | `INTERNAL_PERFORMANCE_TOKEN` | Accept Performance |
| Player | `INTERNAL_MEDICAL_TOKEN` | Accept Medical |
| Player | `INTERNAL_CONTRACT_TOKEN` | Accept Contract |
| Match | `INTERNAL_PERFORMANCE_TOKEN` | Accept Performance |
| Performance | `INTERNAL_SERVICE_TOKEN` | Call Player and Match |
| Medical | `INTERNAL_SERVICE_TOKEN` | Call Player |
| Contract | `INTERNAL_SERVICE_TOKEN` | Call Player |

Compose maps each caller's token into the callee. Missing configuration fails
startup. Tokens are never logged.

## 4. Behavior

- Internal middleware accepts exactly one `Authorization: Bearer <token>`.
- Unknown or missing tokens return `401 unauthenticated` in ADR-0009 shape.
- The middleware stores the caller name in the request context for future
  audit use.
- Health and readiness remain public.
- Public `/api/v1/...` authentication is unchanged.
- Callers send `Authorization` in addition to `X-Request-ID`.

## 5. Testing

- Service-auth package tests: valid caller, missing header, wrong token,
  malformed header, unknown token, nil validator.
- Player/Match reference handler tests: unauthorized and authorized callers.
- Reference client tests: Authorization header is sent.
- Compose config validates with placeholder tokens.
- No token appears in logs.

## 6. Success criteria

- `/internal/v1/...` rejects unauthenticated calls.
- Only the allowed caller tokens are accepted per callee.
- Performance/Medical/Contract reference calls still succeed end-to-end.
- Public auth, RBAC, audit, and domain tests remain green.
