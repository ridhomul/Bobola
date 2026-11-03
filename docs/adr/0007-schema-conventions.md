# ADR-0007: Schema conventions

- **Status:** Accepted
- **Date:** 2026-11-03
- **Supersedes:** none

## Context

Each service owns a separate PostgreSQL database. The PRD lists domain
attributes but does not define units, enumeration values, currency, or the
shape of passing and defensive statistics. Freezing all tables before domain
modeling would force guesses and create fields the product has not approved.

## Decision

The following conventions apply to every service schema:

- Each service owns its migrations and schema. No service reads or writes
  another service's database.
- Primary keys are UUIDs. Tables carry `created_at` and `updated_at` as
  `timestamptz`.
- Records that support archive behavior carry a nullable `archived_at`
  `timestamptz`. Archiving is not deletion.
- Cross-domain references are stored as UUIDs and validated through the owning
  service's API. There are no cross-database foreign keys.
- Medical fields exist only in the Medical database. Contract fields, including
  salary and renewal information, exist only in the Contract database. The
  Player database never stores diagnosis, medical notes, salary, or renewal
  details.
- Money uses `numeric` with an explicit currency column. The currency is
  `[VERIFY]` because the PRD does not specify one.
- Status and enumeration values are `[VERIFY]`. Prefer text with a check
  constraint or a lookup table over native PostgreSQL enums, so adding a value
  does not require a type migration.
- Core performance values such as minutes played, goals, and assists use
  explicit integer columns. Passing statistics, defensive statistics, and other
  approved metrics are `[VERIFY]` and must not be modeled until their
  definitions are agreed.
- Audit records are append-only and owned by the service that emits them.
  Audit retention is `[VERIFY]`.
- Migrations are versioned, forward-only, and tested against a disposable
  database. Destructive migrations require explicit approval and a safe plan.

Actual tables are created in each service's Milestone 2 migration, reviewed
against PRD §3. This ADR fixes the conventions, not the final table list.

## Consequences

- Schema design happens with domain modeling rather than before it.
- Units, currency, enum values, and statistic shapes remain explicit open
  questions instead of hidden assumptions in migrations.
- UUID keys simplify cross-service references but are larger than integers.
- No cross-database joins are possible; reporting must use service APIs or a
  read model.
- Append-only audit tables grow continuously; retention and partitioning need a
  later decision.

## Alternatives considered

- **Draft all five schemas now:** produces a reviewable whole, but encodes
  unknown units, enums, and statistic shapes as premature decisions.
- **Defer all schema work to Milestone 2:** leaves conventions inconsistent
  across services and invites accidental coupling.
