# ADR-0015: M3 RBAC enforcement and restricted summaries

- **Status:** Accepted
- **Date:** 2026-11-10
- **Supersedes (partial):** [ADR-0005](0005-permission-matrix.md), own-record
  contract access and summary-field detail
- **Extends:** [ADR-0012](0012-m3-auth-audit-seam.md)

## Context

ADR-0005 defines action-level RBAC but leaves three details open for
implementation:

- the Player role's own-contract access, where the PRD says "Own summary" but
  ADR-0005's consequences say "full medical and contract records";
- the exact fields allowed in `medical:summary`;
- the response when a Player requests another player's record.

These decisions affect medical and contract privacy, so they are recorded
before the RBAC implementation.

## Decision

### Contract own access

`contract:own` returns only:

- `id`
- `player_id`
- `contract_status`
- `start_date`
- `end_date`

Salary, currency, period, and renewal data are never returned to the Player
role. The PRD's "Own summary" wording takes precedence for this field.

### Medical summary

`medical:summary` returns only:

- `id`
- `player_id`
- `availability_status`
- `recovery_status`
- `updated_at`

It never returns `rehabilitation_status`, injury type, injury date, diagnosis,
or medical notes.

### Own-record mismatch

A Player requesting another player's record receives a generic
`403 forbidden`. The response does not confirm whether the record exists.

### Enforcement

- Permission checks are server-side and use the signed `role`.
- Own-record checks use only the signed `player_id` claim.
- Unknown roles and permissions return `403 forbidden`.
- Frontend hiding is usability only.

## Consequences

- Player contract access is summary-only, which is stricter than ADR-0005's
  consequence statement and aligns with the PRD's privacy wording.
- Coach and Director receive operational medical availability/recovery data
  without rehabilitation detail or clinical fields.
- A generic 403 avoids confirming the existence of another player's records.

## References

- [ADR-0005](0005-permission-matrix.md)
- [ADR-0009](0009-error-schema.md)
- [ADR-0012](0012-m3-auth-audit-seam.md)
- [ADR-0014](0014-m3-identity-claims.md)
- `tasks/milestone-3/spec-rbac.md`
