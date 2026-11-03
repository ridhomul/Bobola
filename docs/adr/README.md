# Architecture Decision Records

Approved architecture decisions for Football Club OS. An accepted ADR is not
reopened silently: change it with a new ADR that supersedes it.

| ADR | Status | Decision |
| --- | --- | --- |
| [0001](0001-monorepo-layout.md) | Accepted | Flat monorepo layout with one Go module per service |
| [0002](0002-database-ownership.md) | Accepted | One PostgreSQL instance with one database per service |
| [0003](0003-api-versioning.md) | Accepted | `/api/v1/<domain>` path versioning with OpenAPI contracts |
| [0004](0004-service-communication.md) | Accepted | Internal HTTP; NATS and Redis deferred |
