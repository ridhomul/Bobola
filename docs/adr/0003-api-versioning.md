# ADR-0003: API versioning

- **Status:** Accepted
- **Date:** 2026-11-03
- **Supersedes:** none

## Context

The PRD does not define an API versioning convention. The frontend and Kong
gateway need stable, visible routes, and the domain services need a rule for
handling breaking changes without silently breaking existing clients.

## Decision

Public APIs are versioned in the URL path and routed by Kong:

```text
/api/v1/players/...
/api/v1/performances/...
/api/v1/matches/...
/api/v1/medical/...
/api/v1/contracts/...
```

Each service publishes an OpenAPI 3 contract under `services/<domain>/api/`.
Additive changes, such as new optional fields or new endpoints, stay in `v1`.
Breaking changes, such as removing or renaming a field, changing a type or
semantic meaning, or changing authentication in a way that breaks clients,
require a new `/api/v2` prefix for the affected domain. `v1` remains available
until its consumers have migrated; the deprecation window is `[VERIFY]` and
must be documented when a `v2` is introduced.

Internal service-to-service endpoints are not exposed through Kong. When they
become a contract between services, they follow the same rule under
`/internal/v1/<domain>/...`.

The canonical error response schema is still open. It must be agreed before the
first endpoint is implemented; this ADR does not choose one.

## Consequences

- Versions are visible in logs, gateway routes, and browser requests.
- A breaking change duplicates routes and gateway configuration for the
  affected domain.
- Kong must be updated whenever a new version is introduced.
- Clients pin to a version and migrate deliberately.
- Additive changes remain cheap and do not require a version bump.

## Alternatives considered

- **Header-based versioning:** cleaner URLs, but easier to omit and harder to
  see in logs and gateway configuration.
- **Unversioned APIs:** fewer moving parts initially, but the first breaking
  change forces an unplanned migration across the frontend and gateway.
