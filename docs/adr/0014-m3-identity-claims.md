# ADR-0014: Milestone 3 identity claims, JWKS validation, and service egress

- **Status:** Accepted
- **Date:** 2026-11-10
- **Supersedes:** none
- **Extends:** [ADR-0012](0012-m3-auth-audit-seam.md)

## Context

ADR-0012 defined the Milestone 3 authentication seam but left the token claims,
the backend verification mechanism, and the network path to the identity
provider open. Clerk has no official Angular SDK, and Clerk session tokens use
`azp` rather than a standard `aud` claim. The Go services run on an internal
Compose network that cannot reach the public internet.

## Decision

### Token claims

Clerk session tokens carry two custom claims:

- `role`: one of `admin`, `director`, `coach`, `scout`, `medical`, `player`.
- `player_id`: a UUID, required only when `role` is `player`.

The claims are configured in the Clerk Dashboard from user public metadata.
The frontend uses the default session token; it does not request a named JWT
template.

### Validation

Every Go service validates bearer tokens against the public Clerk JWKS:

- RS256 signature from the configured JWKS.
- Exact issuer match.
- Expiry required; not-before respected; 30-second clock skew.
- `sub` non-empty.
- `azp` present and in `CLERK_AUTHORIZED_PARTIES`.
- `aud` validated only when `CLERK_AUDIENCE` is configured.
- `role` non-empty; `player_id` valid and required for the Player role.

Services use `github.com/golang-jwt/jwt/v5` and
`github.com/MicahParks/keyfunc/v3`. They do **not** hold the Clerk secret key.
The Clerk secret key is not a runtime service dependency.

### Network

The `backend` network stays `internal: true`. The five services also join a
non-internal `egress` network so they can reach the Clerk JWKS endpoint over
HTTPS. Only the services join `egress`; PostgreSQL, Kong, and the frontend do
not.

### Temporary gap

`/internal/v1/...` endpoints remain protected by network isolation until the
`internal-auth` capability adds per-caller service tokens. They stay off Kong
and off the host. This gap is local-only and must close before any non-local
deployment.

## Consequences

- Services can validate Clerk tokens without a user-management credential.
- The identity provider becomes a runtime dependency for protected API calls;
  JWKS caching limits the impact of a Clerk outage.
- The egress network adds one outbound path to the service containers.
- Clerk metadata and session-token customization are operational
  prerequisites, not code-only configuration.
- A Player user without a valid `player_id` claim cannot use own-record
  permissions.

## References

- [ADR-0005](0005-permission-matrix.md)
- [ADR-0009](0009-error-schema.md)
- [ADR-0012](0012-m3-auth-audit-seam.md)
- `tasks/milestone-3/spec-identity.md`
