# ADR-0006: Medical and contract data retention

- **Status:** Accepted (interim)
- **Date:** 2026-11-03
- **Supersedes:** none

## Context

Medical and contract records are restricted data. The PRD leaves their
retention policy open, and the applicable legal periods depend on jurisdiction
and club policy, which are not established. Deleting records without a reviewed
policy is riskier than retaining them, while indefinite growth still needs
operational limits.

## Decision

Until a jurisdiction-specific legal and privacy review is completed:

- Retain medical and contract records. Archive them instead of deleting them.
- Do not run an automated purge, truncation, or anonymization job.
- Deletion or anonymization requires a new ADR that defines the legal basis,
  periods, approval, and procedure.
- Archived records remain subject to the same authorization and audit rules as
  active records.
- Audit records follow the same interim no-purge rule.
- Backups are operational recovery copies with a 30-day retention; backup
  expiry does not authorize deletion of the primary record.
- A legal hold suspends any future purge for the affected records. Backup
  handling under legal hold is `[VERIFY]`.
- Development and test environments use synthetic data only and may be reset.

The review must happen before production use of real club data. The project
owner is responsible for triggering it.

## Consequences

- Storage grows over time; monitor database size and backup size.
- No record is lost through an unreviewed automated process.
- Data-subject access, correction, and erasure requests need a documented
  procedure; that procedure is `[VERIFY]`.
- Backups expire after 30 days even though primary records are retained. This
  is acceptable for recovery, but not for long-term archival.
- A future retention ADR will need a migration or purge plan for existing
  records.

## Alternatives considered

- **Seven or ten years after last activity:** plausible in some jurisdictions,
  but selecting either without legal review would be a guess.
- **Indefinite retention with no review:** simple, but stores sensitive data
  without a defined basis or deletion path.
- **Automated deletion now:** rejected; it could destroy records that must be
  retained.
