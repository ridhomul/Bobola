# Capability Map: Milestone 3 — Authentication, Authorization, and Audit

- **Status:** Proposed — awaiting product-owner approval
- **Date:** 2026-11-10
- **Product source:** [PRD §2 and §10](../../docs/PRD.md)
- **Architecture inputs:** [ADR-0005](../../docs/adr/0005-permission-matrix.md),
  [ADR-0009](../../docs/adr/0009-error-schema.md),
  [ADR-0012](../../docs/adr/0012-m3-auth-audit-seam.md)
- **Predecessor:** [Milestone 2](../milestone-2/todo.md)

## 1. Objective

Secure the Milestone 2 application with Clerk/OIDC authentication,
backend-enforced RBAC, own-record isolation, service-to-service authentication,
and append-only audit logging. Milestone 3 stays local-only; it does not add
staging or production deployment.

## 2. Scope traceability

| Requirement | Source |
| --- | --- |
| Clerk integration | PRD §10 Milestone 3 |
| OIDC token validation | PRD §2.3, §10; ADR-0012 |
| Six roles and action-level permissions | PRD §2.1–2.2; ADR-0005 |
| Protected public endpoints and deny-by-default | PRD §2.3; ADR-0012 |
| Own-record scoping for Player role | PRD §2.2; ADR-0005 |
| Internal service authentication | ADR-0012 |
| Append-only audit events | PRD §3.1, §3.4, §3.5; ADR-0012 |
| Fail-closed medical/contract audit | ADR-0012 |
| Local-only, synthetic data | AGENTS.md §6.4, §8; Milestone 2 plan §9 |

## 3. Capability map

| Module id | Responsibility | Depends on |
| --- | --- | --- |
| `identity` | Clerk application integration; Angular sign-in, sign-out, session, and bearer header; Go JWKS validation and principal extraction; request context principal | — |
| `rbac` | Role-to-permission mapping from ADR-0005; permission checks; own-record scoping; `401 unauthenticated` and `403 forbidden`; deny unknown roles/permissions | `identity` |
| `audit` | Per-service append-only audit tables; `AuditRecorder` in the service layer; player-change, medical, contract, and sensitive-denial events; fail-closed sensitive reads/writes | `identity`, `rbac` |
| `internal-auth` | Per-caller service tokens for `/internal/v1/...`; caller allowlists per callee; no user-token forwarding | `identity` |
| `verification` | Unit, API, integration, and browser tests; OpenAPI; Compose; smoke; documentation; M3 handoff | all modules |

Build order: `identity` → `rbac` → `audit` → `internal-auth` → `verification`.

Each module gets its own spec under `tasks/milestone-3/` before implementation.
No module starts until its spec is approved.

## 4. Proposed technical direction

These are proposals for approval, not established decisions.

### 4.1 Identity

- Frontend: official `@clerk/clerk-js` 6.x, because Clerk has no official
  Angular SDK. A small Angular service initializes Clerk, exposes sign-in and
  sign-out, and an HTTP interceptor adds `Authorization: Bearer <token>`.
- Backend: official `clerk-sdk-go/v2` with a cached JWKS, or an equivalent
  local validator if the SDK cannot enforce the required claims.
- Validate signature, expiry, issuer, authorized party, and required claims.
- The public health/readiness endpoints stay unauthenticated.
- Clerk keys and issuer come from environment/runtime configuration, never
  source.

### 4.2 RBAC and own records

- The signed token carries `role` and, for the Player role, `player_id`.
- The backend derives the permission set from `role`; unknown or missing roles
  are denied.
- Own-record permissions use only the signed `player_id` claim. A path, query,
  or body player ID never establishes ownership.
- Admin, Director, Coach, Scout, and Medical follow ADR-0005 exactly.
- A Player without a valid `player_id` claim is denied own-record access.

### 4.3 Audit

- One `audit_events` table in each service that emits audit rows: Player,
  Medical, and Contract.
- Columns: event ID, timestamp, actor subject, actor role, action, resource
  type, resource ID, request ID, and outcome.
- No diagnosis, medical notes, salary, renewal terms, tokens, or request
  bodies.
- A database trigger rejects `UPDATE` and `DELETE`.
- Medical and Contract reads/writes fail closed when the audit write fails.
- Player create, update, and archive audit writes are part of the same
  transaction as the change.

### 4.4 Internal service authentication

- `/internal/v1/...` remains off Kong and off the host.
- Each callee accepts per-caller bearer tokens from environment configuration:
  - Player accepts Performance, Medical, and Contract.
  - Match accepts Performance.
- User tokens are never forwarded to internal endpoints.
- Missing, wrong, or unknown service tokens return `401 unauthenticated`.

## 5. Explicitly out of scope

- Staging or production deployment, TLS termination, and DNS.
- Clerk production hardening beyond the local development instance.
- MFA policy enforcement. Clerk can enforce MFA, but the PRD does not define
  which roles require it beyond the SRS statement; this stays `[VERIFY]`.
- Security scanning, image signing, GHCR publishing, New Relic, and Falco.
- Redis, NATS, or a new service.
- A user-management admin UI beyond what Clerk provides.
- Real club, medical, or contract data.

## 6. Open questions for approval

1. **Clerk instance:** Do you already have a Clerk application, or should the
   plan assume we create a development instance and fill local environment
   values? Which Clerk issuer/Frontend API domain should be used?
2. **Token claims:** Approve `role` plus optional `player_id` as the signed
   claims, configured through a Clerk JWT template or public metadata.
3. **Own-record linkage:** Approve using the signed `player_id` claim. The
   alternative is adding a `clerk_user_id` column to the Player service and
   resolving it per request.
4. **Internal auth:** Approve per-caller static bearer tokens in local
   environment configuration for M3. The alternative is one shared service
   token, which is simpler but not least privilege.
5. **Audit retention:** ADR-0006 says retain and archive with no automated
   purge. Confirm audit rows follow the same interim policy.

## 7. Approval gate

Milestone 3 implementation starts only after:

- this capability map and build order are approved;
- the five open questions are answered or explicitly deferred;
- the module specs are written and approved.
