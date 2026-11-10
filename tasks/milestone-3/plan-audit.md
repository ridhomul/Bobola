# Implementation Plan: Milestone 3 — Audit

- **Status:** Approved for implementation
- **Spec:** [spec-audit.md](spec-audit.md)
- **Architecture:** [ADR-0012](../../docs/adr/0012-m3-auth-audit-seam.md)

## Slices

### AUD-1 — Shared audit package and migrations

- Add `internal/audit` to Player, Medical, and Contract.
- Add `audit_events` migration to each service.
- Add the append-only trigger and indexes.
- Add integration tests for insert and rejected update/delete.

### AUD-2 — Player events

- Pass the recorder into the Player server.
- Record create, update, and archive events.
- Fail the response with `500` if the audit write fails.
- Add handler tests with a fake recorder.

### AUD-3 — Medical and Contract events

- Record list/get/create/update events, including Admin.
- Record sensitive-module denials.
- Fail closed on audit errors.
- Add handler tests for success, denial, and failure.

### AUD-4 — Wiring and validation

- Create the Postgres recorder in each service's `main`.
- Update tests and README/development docs.
- Run all Go, integration, frontend, Compose, smoke, and CI checks.

## Risks

| Risk | Mitigation |
| --- | --- |
| Audit failure after a committed write | Return 500, record the limitation, follow up with transactions |
| Sensitive fields copied into events | Fixed event shape; no free-form metadata |
| Missing denial events | Central `forbidden` helper records before responding |
| Append-only bypass by owner role | Trigger rejects update/delete; owner remains a residual DB-level risk |
