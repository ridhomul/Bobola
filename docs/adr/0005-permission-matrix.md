# ADR-0005: Permission matrix

- **Status:** Accepted
- **Date:** 2026-11-03
- **Supersedes:** none
- **Partially superseded by:** [ADR-0015](0015-m3-rbac-summaries.md) for
  own-contract summary access and medical-summary fields

## Context

The PRD defines six roles and a high-level permission table, but several cells
say `Limited`, `Manage`, `Own`, or carry an asterisk requiring a club privacy
decision. Backend authorization must be deny-by-default and cannot rely on
frontend visibility. An action-level mapping is needed before authentication
and RBAC are implemented.

## Decision

Permissions are action-based. Roles map to permissions; application code checks
permissions, not role names. The role-to-permission mapping is seeded from this
ADR.

| Permission | Admin | Director | Coach | Scout | Medical | Player |
| --- | --- | --- | --- | --- | --- | --- |
| `player:read` | yes | yes | yes | yes | yes | — |
| `player:own` | — | — | — | — | — | yes |
| `player:create` | yes | — | yes | — | — | — |
| `player:update` | yes | — | yes | — | — | — |
| `player:archive` | yes | — | — | — | — | — |
| `performance:read` | yes | yes | yes | yes | yes | — |
| `performance:own` | — | — | — | — | — | yes |
| `performance:create` | yes | — | yes | — | — | — |
| `performance:update` | yes | — | yes | — | — | — |
| `match:read` | yes | yes | yes | yes | yes | yes |
| `match:create` | yes | — | yes | — | — | — |
| `match:update` | yes | — | yes | — | — | — |
| `medical:summary` | — | yes | yes | — | — | — |
| `medical:read` | yes | — | — | — | yes | — |
| `medical:own` | — | — | — | — | — | yes |
| `medical:write` | yes | — | — | — | yes | — |
| `contract:summary` | — | — | yes | — | — | — |
| `contract:read` | yes | yes | — | — | — | — |
| `contract:own` | — | — | — | — | — | yes |
| `contract:write` | yes | yes | — | — | — | — |
| `audit:read` | yes | — | — | — | — | — |

### Permission semantics

- `medical:summary` exposes availability status, recovery status, and fitness
  status only. It never exposes injury type, injury date, diagnosis, or medical
  notes.
- `contract:summary` exposes contract status, start date, and end date only. It
  never exposes salary or renewal information.
- `medical:own`, `contract:own`, `player:own`, and `performance:own` are
  read-only and scoped to the authenticated player. The player identifier comes
  from the validated identity, never from a path, query, or request body.
- `medical:read` and `contract:read` expose the full record to Admin, Medical,
  and Director as mapped above.
- Coach may create and update players but may not archive them. Archive is
  Admin-only.
- Admin has full access to medical and contract records because the PRD marks
  those modules `Full`, but every Admin access to those records is audited.
- Scout has no medical or contract permission.
- Player has no write permission on their own medical or contract record.

### Enforcement

- Every protected backend operation authenticates the caller and checks the
  required permission server-side.
- Unknown permission or unmapped role denies access.
- Role or permission values supplied by the client are ignored.
- Every read or write of medical or contract data emits an audit event,
  including Admin access.
- Sensitive fields never appear in general player endpoints, application logs,
  analytics, or error messages.
- Frontend route guards and hidden controls are usability aids only.

Role assignment storage and token claims are defined during Milestone 3. This
ADR defines the permission mapping that the backend must enforce.

## Consequences

- Authorization is explicit and auditable; adding a permission is a reviewed
  change to this ADR and the seeded role mapping.
- Admin is a powerful role for sensitive data. Audit coverage and least
  privilege are mandatory, and a future decision may separate system
  administration from medical/contract access.
- Coach and Director see operational summaries rather than full medical
  records, which limits clinical data exposure.
- Every sensitive read adds an audit write, increasing storage and write load;
  monitor it.
- Players can read their own full medical and contract records but cannot
  modify them.

## Alternatives considered

- **Check role names directly in handlers:** fewer tables, but permissions
  become scattered and hard to audit.
- **Admin without medical/contract access:** stronger separation of duties, but
  contradicts the PRD's `Full` marking and was not selected.
- **Full medical read for Director:** broader operational visibility, but not
  necessary for the Director's stated responsibilities and rejected for least
  privilege.
