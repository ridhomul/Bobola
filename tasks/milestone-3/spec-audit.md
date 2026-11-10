# Spec: `audit` — append-only security events

- **Status:** Approved for implementation
- **Date:** 2026-11-10
- **Capability map:** [capability-map.md](capability-map.md)
- **Architecture inputs:** [ADR-0006](../../docs/adr/0006-data-retention.md),
  [ADR-0007](../../docs/adr/0007-schema-conventions.md),
  [ADR-0012](../../docs/adr/0012-m3-auth-audit-seam.md)
- **Module id:** `audit`
- **Depends on:** `identity`, `rbac`

## 1. Objective

Record security-relevant events in append-only tables owned by the Player,
Medical, and Contract services. Medical and Contract reads/writes fail closed
when the audit write fails. No sensitive field is copied into an audit event.

## 2. Scope

### In scope

- `audit_events` migration in Player, Medical, and Contract.
- `internal/audit` package with `Event`, `Recorder`, and `PostgresRecorder`.
- Player create/update/archive events.
- Medical and Contract read/write events, including Admin.
- Sensitive-module denial events.
- Append-only trigger rejecting `UPDATE` and `DELETE`.
- Handler tests with a fake recorder and integration tests for the table.

### Out of scope

- An audit-reading API or UI. `audit:read` remains a permission reserved for a
  later read surface.
- Audit export, tamper-evident hashing, and external log shipping.
- Automatic retention/purge. ADR-0006's interim retain policy applies.

## 3. Event shape

| Field | Source |
| --- | --- |
| `id` | generated UUID |
| `occurred_at` | database `now()` |
| `actor_subject` | signed token `sub` |
| `actor_role` | signed token `role` |
| `action` | domain action such as `player.create` |
| `resource_type` | `player`, `medical_record`, `contract` |
| `resource_id` | UUID or empty for a list |
| `request_id` | request ID from the HTTP layer |
| `outcome` | `success`, `denied`, or `failure` |

No diagnosis, medical notes, salary, renewal terms, tokens, or request bodies.

## 4. Behavior

- Player create/update/archive writes a `success` event after the domain write.
- Medical/Contract list/get/create/update writes an event before returning
  success.
- A failed audit write returns `500 internal_error`; success is never returned.
- Medical/Contract authorization denials write `denied` events.
- The audit table has a trigger that rejects `UPDATE` and `DELETE`.

## 5. Known limitation

Domain writes and audit writes are not yet in one database transaction. If the
domain write commits and the audit insert fails, the service returns `500` but
the row remains. This is recorded for follow-up; it does not return success
without an audit row.

## 6. Testing

- Unit tests for the recorder and event mapping.
- Handler tests assert success, denial, and audit-failure behavior.
- Integration tests insert an event and verify `UPDATE`/`DELETE` fail.
- Existing identity/RBAC and domain tests remain green.

## 7. Success criteria

- Medical/Contract reads and writes cannot return success without an audit row.
- Denials for sensitive modules produce audit rows.
- Audit rows contain no sensitive fields.
- Append-only behavior is enforced by the database.
- All local and CI checks pass.
