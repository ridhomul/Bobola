# Implementation Plan: Milestone 3 — Internal Authentication

- **Status:** Approved for implementation
- **Spec:** [spec-internal-auth.md](spec-internal-auth.md)
- **Architecture:** [ADR-0012](../../docs/adr/0012-m3-auth-audit-seam.md)

## Slices

### IA-1 — Service-auth package

- Add `internal/serviceauth` to Player and Match.
- Validate bearer tokens against a caller token map.
- Store the caller in context.
- Add unit tests.

### IA-2 — Protect internal endpoints

- Wrap `/internal/v1/players/{id}/reference` with service auth.
- Wrap `/internal/v1/matches/{id}/reference` with service auth.
- Keep health/readiness and `/api/v1/...` behavior unchanged.
- Add handler tests for missing, wrong, and valid callers.

### IA-3 — Caller tokens

- Add `INTERNAL_SERVICE_TOKEN` to Performance, Medical, and Contract config.
- Send the token from each reference client.
- Add client tests for the Authorization header.

### IA-4 — Compose, docs, validation

- Add caller tokens to `deploy/.env.example` and Compose.
- Update development docs.
- Run Go, integration, Compose, smoke, and CI checks.

## Risks

| Risk | Mitigation |
| --- | --- |
| Shared token instead of per-caller | Separate token per caller; callee maps caller names |
| Token leaked in logs | Never log Authorization; tests assert absence |
| Missing env breaks startup | Config validation with clear errors; Compose placeholders |
| Reference calls break | End-to-end smoke and browser checks |
