# ADR-0010: Database migrations with goose

- **Status:** Accepted
- **Date:** 2026-11-03
- **Supersedes:** none

## Context

Each service owns one PostgreSQL database and its schema
([ADR-0002](0002-database-ownership.md)). The schema conventions are defined in
[ADR-0007](0007-schema-conventions.md), but the migration tool and execution
model were left open.

The services are independent Go modules and must not share Go code without a
new decision ([ADR-0001](0001-monorepo-layout.md)). Migrations must be:

- versioned and repeatable;
- applied from an empty database in a disposable test environment;
- run explicitly, not as a race at service startup;
- owned by the service that owns the database;
- safe to run on a single host with one PostgreSQL instance.

## Decision

Use **goose v3** as a library with embedded SQL migrations, plus a small
`cmd/migrate` command in each service.

### Layout

```text
services/<domain>/
  migrations/
    0001_create_<table>.sql
    0002_add_<column>.sql
  cmd/migrate/main.go
```

Each SQL file uses goose annotations:

```sql
-- +goose Up
-- +goose StatementBegin
CREATE TABLE ...;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE ...;
-- +goose StatementEnd
```

The `Down` section exists for local and disposable databases. Production is
forward-only.

### Execution model

- `cmd/migrate` reads `DATABASE_URL` and supports `up`, `status`, and `version`.
  A `down` command is not exposed by default. If it is added for local testing,
  it must require an explicit guard and must never run in staging or
  production.
- Migrations are **not** run automatically when the service starts.
- Compose uses a one-shot migrate container per service, built from the same
  service image. The service starts only after its migration exits
  successfully.
- In CI, each service applies its migrations to a disposable PostgreSQL
  database, asserts `goose_db_version`, and then runs integration tests.
- In production, the deploy procedure takes a backup, runs the migration
  one-shot, verifies it, then starts the new service image.
- A PostgreSQL advisory lock, or goose's session locker when the pinned
  version supports it, prevents two migration runs from overlapping.
- Each migration runs as the service's own database role. No superuser is used
  at runtime.

### Rules

- One logical change per migration. Do not combine unrelated tables or
  backfills.
- Use sequential numbers per service: `0001_`, `0002_`, and so on. Services do
  not share numbering.
- Migrations are transactional by default. Use goose's `NO TRANSACTION`
  annotation only when PostgreSQL requires it, such as `CREATE INDEX
  CONCURRENTLY`.
- Prefer additive changes. A destructive change needs a backup and an explicit
  product-owner decision.
- Never edit an applied migration. Add a corrective migration instead.
- No cross-service migrations and no foreign keys across databases.

## Why goose

- SQL migrations are embedded with `//go:embed`, so the binary carries its own
  schema history.
- The library API is small and works with `database/sql`; the PostgreSQL driver
  is available through `github.com/jackc/pgx/v5/stdlib`.
- It supports transactions, annotations, status, and version tracking without a
  separate runtime service.
- It keeps the migration command inside each service, consistent with the
  independent-module rule.
- A CLI remains available for operators without becoming a runtime dependency.

## Consequences

- Each service carries a small `cmd/migrate` command and a goose dependency.
  This is intentional duplication because shared Go code needs a separate ADR.
- The service image contains both `server` and `migrate` binaries. The image
  grows by a small amount.
- Migrations are explicit. A deployment that forgets the migrate step fails a
  readiness check rather than silently running an old schema.
- Forward-only production means rollback is a corrective migration or a
  restore, not `goose down`.
- A migration failure blocks the new service version; the previous version
  remains running until the migration succeeds.

## Alternatives considered

- **golang-migrate:** mature, widely used, and available as a CLI and library.
  It has more drivers and a larger operational surface than this project needs.
  Using its CLI would add a separate tool and version to the pipeline; using it
  as a library is viable but provides no clear advantage over goose here.
- **Minimal embedded runner:** avoids a dependency but reimplements version
  tracking, ordering, annotations, and locking. That is custom infrastructure
  with no product value.
- **Auto-migrate on service startup:** removes a deployment step but creates
  races, makes rollback harder, and couples schema changes to process start.
  Rejected.
- **Atlas:** strong schema diffing and policy features, but heavier than the
  project needs and introduces a new workflow.
- **Manual SQL:** not reproducible and not reviewable. Rejected.

## References

- [ADR-0001](0001-monorepo-layout.md)
- [ADR-0002](0002-database-ownership.md)
- [ADR-0007](0007-schema-conventions.md)
- `tasks/milestone-2/plan.md` G2
