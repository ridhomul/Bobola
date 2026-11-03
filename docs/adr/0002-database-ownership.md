# ADR-0002: Database ownership

- **Status:** Accepted
- **Date:** 2026-11-03
- **Supersedes:** none

## Context

The PRD leaves open whether PostgreSQL is one database per service or a shared
database with schema ownership. Medical and contract records are restricted
data, so the boundary must be enforceable rather than conventional. The initial
deployment is a single Ubuntu Server host, which makes five separate PostgreSQL
instances expensive in memory and operational effort.

## Decision

Run one PostgreSQL instance and give each service its own database:

| Service | Database |
| --- | --- |
| Player Service | `fcos_player` |
| Performance Service | `fcos_performance` |
| Match Service | `fcos_match` |
| Medical Service | `fcos_medical` |
| Contract Service | `fcos_contract` |

Each service has its own PostgreSQL role and receives only the DSN for its
database. A service must not connect to, query, or migrate another service's
database. Database initialization grants each role ownership of its database
and no access to the others.

Migrations belong to the owning service and run through that service's
migration command or job. Cross-database foreign keys are not possible.
References between domains are validated through APIs and stored as identifiers
in the owning database; referential integrity across domains is an application
responsibility, not a database constraint.

Backups must cover all five databases and their roles. A restore test is
required before production use. The schema inside each database remains open
and is defined by that service's migrations.

## Consequences

- Domain isolation is stronger than a shared schema and simpler than five
  PostgreSQL instances.
- One PostgreSQL instance is a single point of failure and a shared resource
  limit; its version upgrade affects every service.
- Cross-domain reporting cannot use SQL joins. It needs service APIs or a
  read model introduced through a later decision.
- Role and credential provisioning must happen during database initialization;
  secrets come from the deployment environment and are never committed.
- Backup and restore procedures must enumerate every database, not just one.

## Alternatives considered

- **One database, one schema per service:** lower overhead, but isolation
  depends on grants and discipline rather than a database boundary.
- **One PostgreSQL instance per service:** strongest isolation, but roughly
  five times the memory, tuning, backup, and upgrade work on one host.
- **One shared database and schema:** rejected; it violates the service
  ownership boundary and weakens protection for medical and contract data.
