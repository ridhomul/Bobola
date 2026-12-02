# Architecture Decision Records

Approved architecture decisions for Football Club OS. An accepted ADR is not
reopened silently: change it with a new ADR that supersedes it.

| ADR | Status | Decision |
| --- | --- | --- |
| [0001](0001-monorepo-layout.md) | Accepted | Flat monorepo layout with one Go module per service |
| [0002](0002-database-ownership.md) | Accepted | One PostgreSQL instance with one database per service |
| [0003](0003-api-versioning.md) | Accepted | `/api/v1/<domain>` path versioning with OpenAPI contracts |
| [0004](0004-service-communication.md) | Accepted | Internal HTTP; NATS and Redis deferred |
| [0005](0005-permission-matrix.md) | Accepted | Action-level RBAC matrix and own-record scoping |
| [0006](0006-data-retention.md) | Accepted (interim) | Retain and archive medical/contract records; no automated purge |
| [0007](0007-schema-conventions.md) | Accepted | Schema ownership and conventions; tables defined in Milestone 2 |
| [0008](0008-kong-dbless.md) | Accepted | Kong runs DB-less with a declarative, versioned configuration |
| [0009](0009-error-schema.md) | Accepted | One JSON error envelope, stable codes, and HTTP status mapping |
| [0010](0010-migrations.md) | Accepted | goose with embedded SQL migrations and a per-service `cmd/migrate` |
| [0011](0011-player-match-domain-values.md) | Accepted | Player and Match values, units, score shape, and validation |
| [0012](0012-m3-auth-audit-seam.md) | Accepted | M3 authentication, authorization, own-record, and audit attachment points |
| [0013](0013-profile-photo-storage.md) | Accepted | Player-owned profile photo upload with local JPEG storage |
| [0014](0014-m3-identity-claims.md) | Accepted | Clerk `role`/`player_id` claims, JWKS validation, and service egress |
| [0015](0015-m3-rbac-summaries.md) | Accepted | Own-contract summary, medical-summary fields, and own-record 403 behavior |
| [0016](0016-m5-production-isolation.md) | Accepted | Staging and production as separate Compose projects on one host |
| [0017](0017-falco-runtime-security.md) | Accepted | Falco runtime security container with modern eBPF driver |
| [0018](0018-real-player-data-import-and-demo.md) | Accepted | Real player data in staging and production via a reviewed squad import |
| [0020](0020-provider-sourced-medical-records.md) | Accepted | Provider-sourced medical rows carry only the facts the provider asserts |
