# ADR-0012: Milestone 3 authorization and audit seam

- **Status:** Accepted
- **Date:** 2026-11-03
- **Supersedes:** none
- **Scope:** Design seam only. Milestone 2 does not implement authentication,
  authorization, or audit.

## Context

Milestone 2 deliberately ships without authentication or authorization
([ADR-0005](0005-permission-matrix.md)). That is safe only while the stack is
local and uses synthetic data. Milestone 3 adds Clerk, OIDC, RBAC, protected
endpoints, and audit logging.

If M2 handlers hard-code database access and response building with no seam,
M3 would have to rewrite every handler and risk leaving an endpoint unprotected.
This ADR records where identity, permission checks, own-record scoping, and
audit events attach so the M2 code can be extended rather than replaced.

## Decision

### Authentication

- Clerk is the identity provider. The Angular app signs users in and sends an
  access token as `Authorization: Bearer <token>`.
- Nginx and Kong forward the header unchanged. They do not make authorization
  decisions.
- Each Go service validates the token before any protected handler runs:
  issuer, audience, signature through Clerk JWKS, expiry, and required claims.
  JWKS is cached and refreshed on an unknown key.
- The validated identity is stored in the request context as a principal:
  subject, role, and the permission set derived from the role. Unknown or
  unmapped roles deny access.
- The service never trusts a role, permission, player ID, or subject supplied
  in a path, query, or body when the value is part of authorization.

### Authorization

- Middleware order in every service:
  request ID → authentication → permission check → handler.
- Permission checks use the action-level permissions in
  [ADR-0005](0005-permission-matrix.md), not role names scattered through
  handlers.
- Deny by default. An unknown permission, unmapped role, missing token, or
  invalid token denies access.
- Own-record permissions (`player:own`, `performance:own`, `medical:own`,
  `contract:own`) use the subject from the validated token. The player ID is
  never taken from the request to decide ownership.
- Authorization is enforced server-side even if the Angular route guard or UI
  already hides the action.
- Authentication failures return `401 unauthenticated`; authenticated but
  unauthorized actions return `403 forbidden`. Both use the
  [ADR-0009](0009-error-schema.md) envelope. Error details do not disclose
  sensitive record existence.

### Internal service calls

- `/internal/v1/...` endpoints stay off Kong and off the host.
- Network location is not authentication. Before any non-local deployment, M3
  adds service-to-service authentication for internal calls. The mechanism is
  a service token from the approved secret store, sent as a bearer credential;
  user tokens are not forwarded. The token is per caller, least-privilege, and
  rotated like other secrets.
- Internal reference responses remain minimal. They never include medical,
  contract, salary, or renewal fields.

### Audit

- Define an `AuditRecorder` interface in each service and inject it into the
  service layer, not the HTTP handler.
- Record at least:
  - important player changes (create, update, archive);
  - every medical record read and write, including Admin access;
  - every contract record read and write, including Admin access;
  - authorization denials for sensitive modules.
- An audit event contains the actor subject, role, action, resource type,
  resource ID, timestamp, request ID, and outcome. It must not contain
  diagnosis, medical notes, salary, renewal details, tokens, or request bodies.
- Audit rows are append-only and owned by the service that emits them. They
  follow [ADR-0006](0006-data-retention.md) and
  [ADR-0007](0007-schema-conventions.md).
- A failed audit write fails the sensitive operation closed. Do not return
  success after failing to record medical or contract access.
- `audit:read` is the only permission that can read audit records.

### M2 constraints

- No fake role header.
- No client-supplied permission.
- No no-op audit stub or middleware that pretends to record events.
- No endpoint is described as protected in M2.
- M2 handlers and service functions take a context and remain thin so M3 can
  add the principal and policy checks at the service boundary.

## M3 implementation order

1. Create the Clerk application and configure redirect URLs for the chosen
   domains.
2. Add Angular sign-in, sign-out, session handling, and the bearer header.
3. Add JWKS validation and principal extraction to each service.
4. Seed the role-to-permission mapping from ADR-0005.
5. Add permission checks and own-record scoping to every protected handler.
6. Add the audit recorder and the per-service append-only audit table.
7. Add service-to-service authentication for `/internal/v1/...`.
8. Test missing, expired, tampered, wrong-role, and own-record cases.
9. Only then deploy to staging.

## Consequences

- M2 handlers stay unprotected and local-only; this is a known, recorded gap.
- M3 can attach identity and policy at the service boundary without moving
  business logic into middleware.
- Sensitive reads add an audit write and can fail closed, which increases
  latency and storage.
- Clerk becomes a runtime dependency for authentication; JWKS caching reduces
  the impact of a Clerk outage but does not remove it.
- Internal service tokens add a secret to provision and rotate.

## Alternatives considered

- **Kong JWT plugin only:** validates tokens at the edge, but cannot enforce
  own-record scoping, per-action permissions, or audit. Rejected as the only
  control.
- **Frontend route guards only:** usability, not security. Rejected.
- **Role-name checks in handlers:** scatters authorization and makes the
  permission matrix hard to audit. Rejected in favor of permission checks.
- **Audit in HTTP middleware only:** cannot see domain outcomes or own-record
  decisions. Rejected; audit belongs in the service layer.
- **No internal service authentication:** acceptable only while the backend
  network is isolated and local. Rejected for any non-local deployment.

## References

- [ADR-0003](0003-api-versioning.md)
- [ADR-0005](0005-permission-matrix.md)
- [ADR-0006](0006-data-retention.md)
- [ADR-0007](0007-schema-conventions.md)
- [ADR-0009](0009-error-schema.md)
- `tasks/milestone-2/plan.md` G8
