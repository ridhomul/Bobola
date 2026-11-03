# ADR-0008: Kong runs DB-less with declarative configuration

- **Status:** Accepted
- **Date:** 2026-11-03
- **Supersedes:** none

## Context

Kong is the API gateway in front of the five domain services. The local
baseline runs on one Docker Compose host, routes are defined in
[ADR-0003](0003-api-versioning.md), and the PRD does not require dynamic
gateway administration, multiple gateway tenants, or gateway-managed
credentials.

Kong can run in two modes: with a PostgreSQL database for its own entities, or
DB-less with a declarative configuration file loaded at startup. The project
already operates one PostgreSQL instance with one database per service
([ADR-0002](0002-database-ownership.md)); a Kong database would add another
database, another migration path, and another stateful component without a
stated requirement.

## Decision

Run Kong in DB-less mode.

- `KONG_DATABASE=off` in Compose.
- `KONG_DECLARATIVE_CONFIG=/kong/kong.yml` points at the repository file.
- `deploy/kong/kong.yml` is the single source of truth for services and
  routes. It is reviewed and versioned like code.
- The Admin API listens on loopback inside the Kong container only. It is not
  published and is not used to change configuration.
- Route changes are validated with `kong config parse` and applied by
  restarting the Kong container.
- Authentication and rate-limiting plugins added in later milestones are
  declared in the same file. DB-less mode does not prevent them.

## Consequences

- Gateway configuration is auditable in Git and tested before deployment.
- There is no Kong database to provision, migrate, back up, or restore.
- Route changes require a config edit and a Kong restart; there is no live
  Admin API write path.
- The file must be reloaded for every change. A malformed file prevents Kong
  from starting, which is visible in Compose health checks.
- If the project later needs dynamic routes, multiple gateway instances with
  shared state, or Admin API automation, this decision must be revisited with
  a new ADR.

## Alternatives considered

- **DB-backed Kong:** enables Admin API writes and dynamic configuration, at
  the cost of a sixth PostgreSQL database, a migration path, and backup and
  restore work. No current requirement justifies that cost.
- **No gateway:** Nginx could proxy directly to the services, but the PRD
  requires an API gateway and Kong provides the documented routing boundary.
- **Separate Kong database in the existing PostgreSQL instance:** still adds a
  database and owner that no service owns, and breaks the one-database-per-
  service ownership model.

## References

- [ADR-0002](0002-database-ownership.md)
- [ADR-0003](0003-api-versioning.md)
- `deploy/kong/kong.yml`
- `deploy/kong/README.md`
