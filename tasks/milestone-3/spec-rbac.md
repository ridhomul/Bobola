# Spec: `rbac` — backend permission checks and own-record scoping

- **Status:** Proposed — awaiting approval
- **Date:** 2026-11-10
- **Capability map:** [capability-map.md](capability-map.md)
- **Product source:** [PRD §2 and §3](../../docs/PRD.md)
- **Architecture inputs:** [ADR-0005](../../docs/adr/0005-permission-matrix.md),
  [ADR-0009](../../docs/adr/0009-error-schema.md),
  [ADR-0012](../../docs/adr/0012-m3-auth-audit-seam.md)
- **Module id:** `rbac`
- **Depends on:** `identity`

## 1. Objective

Enforce the action-level permission matrix from ADR-0005 in every protected
backend operation, scope own-record reads to the signed `player_id` claim, and
expose the current role and permissions to the Angular UI for usability.

RBAC is enforced server-side. Angular guards and hidden controls are never the
security boundary.

## 2. Scope

### In scope

- Permission constants and role-to-permission mapping from ADR-0005.
- Per-service authorization middleware and service-layer checks.
- Own-record scoping for Player, Performance, Medical, and Contract.
- Deny by default for missing/unknown roles and permissions.
- Medical and Contract summary response shapes for Director/Coach.
- `403 forbidden` responses in the ADR-0009 envelope.
- Angular permission-aware navigation and action visibility.
- Unit and API tests for every role and protected operation.

### Out of scope

- Audit tables and events (`audit`).
- Service-to-service authentication (`internal-auth`).
- Clerk user management, MFA policy, and role assignment UI.
- Changes to the permission matrix itself. Adding a permission needs an ADR
  change.

## 3. Backend design

### 3.1 Permission mapping

The mapping is copied from ADR-0005 into a small `internal/policy` package in
each service. It is duplicated because ADR-0001 forbids cross-service imports.

```go
type Permission string

const (
    PlayerRead   Permission = "player:read"
    PlayerOwn    Permission = "player:own"
    // ...
)

var rolePermissions = map[string]map[Permission]struct{}{
    "admin": {...},
    "director": {...},
    // ...
}
```

Unknown roles and unknown permissions are denied. The map is the single
source inside each service; handlers check permissions, not role names.

### 3.2 Authorization helpers

```go
type Authorizer struct {
    permissions map[string]map[Permission]struct{}
}

func (a Authorizer) Can(principal auth.Principal, permission Permission) bool
func (a Authorizer) Require(principal auth.Principal, permission Permission) error
func (a Authorizer) RequireOwn(principal auth.Principal, permission Permission, playerID uuid.UUID) error
```

`RequireOwn` checks the permission and requires
`principal.PlayerID != nil && *principal.PlayerID == playerID`. A Player ID
from the path, query, or body never establishes ownership.

### 3.3 Endpoint mapping

| Service | Operation | Permission |
| --- | --- | --- |
| Player | list players | `player:read` |
| Player | get player | `player:read` or own `player:own` |
| Player | create player | `player:create` |
| Player | update player | `player:update` |
| Player | archive player | `player:archive` |
| Player | get/put/delete photo | `player:read`/`player:update` |
| Performance | list/get/summary | `performance:read` or own |
| Performance | create | `performance:create` |
| Match | list/get | `match:read` |
| Match | create | `match:create` |
| Match | update | `match:update` |
| Medical | list/get | `medical:read`, `medical:summary`, or own |
| Medical | create/update | `medical:write` |
| Contract | list/get | `contract:read`, `contract:summary`, or own |
| Contract | create/update | `contract:write` |

The internal reference endpoints are not user-facing; they stay on network
isolation until `internal-auth`.

### 3.4 Response shapes

- `medical:read` returns the full record.
- `medical:summary` returns only `id`, `player_id`, `availability_status`,
  `recovery_status`, and `updated_at`. It never returns injury type, injury
  date, diagnosis, rehabilitation status, or medical notes.
- `medical:own` returns the full record for the authenticated player.
- `contract:read` returns the full record.
- `contract:summary` returns only `id`, `player_id`, `contract_status`,
  `start_date`, and `end_date`. It never returns salary or renewal data.
- `contract:own` returns only the summary shape for the authenticated player:
  `id`, `player_id`, `contract_status`, `start_date`, and `end_date`. Salary and
  renewal data stay hidden. This resolves the PRD's "Own summary" wording and is
  recorded in ADR-0015.

### 3.5 Errors

- Missing/invalid token: `401 unauthenticated` from `identity`.
- Authenticated but not permitted: `403 forbidden` with a generic message.
- Own-record mismatch: `403 forbidden`; do not reveal whether the record exists.
- Unknown role: `403 forbidden`.
- Error bodies use ADR-0009 and include the request ID.

## 4. Frontend design

- Decode the signed Clerk token payload (read-only) to expose `role` and
  `player_id` in `ClerkService`.
- Add a `PermissionsService` that mirrors ADR-0005 and exposes
  `can(permission)` and `isOwnPlayer(playerID)`.
- Hide create/edit/archive actions the role cannot perform.
- Hide salary/renewal columns and medical diagnosis/notes for roles that only
  have summary access.
- Show a permission-specific error state for `403` responses.
- Keep all feature routes behind `authGuard`.

The UI is usability only. A hidden action must still return `403` if called
directly.

## 5. Testing strategy

### Go

- Table-driven tests for every role and permission.
- API tests for:
  - anonymous -> 401;
  - authenticated but wrong role -> 403;
  - right role -> allowed;
  - Player own record -> allowed;
  - Player other record -> 403;
  - Player own-record request without `player_id` claim -> 403;
  - unknown role -> 403;
  - summary shape excludes sensitive fields;
  - full shape includes them for Admin/Medical/Director/Player as approved.
- Handler tests use a fake authorizer/principal so they do not need Clerk.

### Frontend

- `PermissionsService` tests for every role.
- Component tests that create/edit/archive controls are hidden for unauthorized
  roles.
- Medical/Contract summary rendering hides restricted fields.
- `403` maps to the shared forbidden state.

### Browser

- Sign in as Admin, Coach, Medical, Director, Scout, and Player test users.
- Verify allowed actions and hidden controls.
- Verify a direct API call with the wrong role returns 403.
- Verify a Player can read only their own records.

## 6. Boundaries

- **Always:** enforce permissions server-side; use the signed role and player
  ID; deny unknown roles/permissions; return the canonical error envelope;
  keep tests synthetic.
- **Ask first:** changing ADR-0005, exposing a new field in a summary shape, or
  allowing a role to read another player's records.
- **Never:** trust a client-supplied role/permission/player ID; rely on UI
  hiding; log medical/contract contents; add a role-name check scattered in a
  handler.

## 7. Success criteria

- Every protected operation checks the required permission.
- Unknown/missing roles and permissions are denied.
- Player own-record access uses only the signed `player_id`.
- Medical and Contract summaries never expose restricted fields.
- Angular hides actions the role cannot use and handles `403`.
- All existing identity and domain tests still pass.

## 8. Resolved decisions

1. **Contract own access:** Player gets an own summary only; salary and renewal
   are never exposed to the Player role. Recorded in ADR-0015.
2. **Medical summary fields:** `availability_status`, `recovery_status`, and
   `updated_at` only. `rehabilitation_status`, injury type, injury date,
   diagnosis, and medical notes are excluded.
3. **Own-record mismatch:** return `403 forbidden` with a generic message; do
   not confirm whether the record exists.
