# Milestone 3 Handoff — Authentication, Authorization, and Audit

- **Date:** 2026-11-10
- **Status:** Backend complete and merged. Frontend development paused by the
  product owner and will resume separately.
- **Product source:** [PRD §2 and §10](../../docs/PRD.md)
- **Architecture:** [ADR-0005](../../docs/adr/0005-permission-matrix.md),
  [ADR-0012](../../docs/adr/0012-m3-auth-audit-seam.md),
  [ADR-0014](../../docs/adr/0014-m3-identity-claims.md),
  [ADR-0015](../../docs/adr/0015-m3-rbac-summaries.md)

## 1. Delivered modules

### Identity

- Clerk development instance with `role` and optional `player_id` session
  claims.
- Angular sign-in, sign-out, runtime `/config.json`, bearer interceptor, and
  route guard.
- Go JWKS validation in all five services: RS256, issuer, `azp`, expiry,
  subject, role, and player ID.
- Health and readiness remain public.

### RBAC

- Per-service `internal/policy` packages from ADR-0005.
- Server-side permission checks on every protected operation.
- Own-record scoping from the signed player ID; mismatches return `403`.
- Medical summary and Contract summary/Player-own shapes exclude restricted
  fields.
- Frontend role map and permission-aware visibility.

### Audit

- Append-only `audit_events` tables in Player, Medical, and Contract.
- Player create/update/archive events.
- Medical and Contract read/write events, including Admin.
- Sensitive-module denial events.
- Fail-closed responses on audit failure.
- Database trigger rejects `UPDATE` and `DELETE`.

### Internal authentication

- Per-caller service tokens on `/internal/v1/...`.
- Player accepts Performance, Medical, and Contract.
- Match accepts only Performance.
- Reference clients send `Authorization`; missing/wrong tokens return `401`.

## 2. Merges

| Module | PR | Merge commit |
| --- | --- | --- |
| Identity | #23 | `a58631e` |
| RBAC | #24 | `e1d246a` |
| Audit + internal auth | #25 | `2a6509f` |

## 3. Validation

- Go: all five modules pass gofmt, build, vet, and unit tests.
- Integration: Player, Match, Performance, Medical, and Contract migrations and
  repository suites pass on PostgreSQL 18.6; audit append-only tests pass.
- Frontend at RBAC merge: lint, 19 test files / 56 tests, production build.
- Compose: config valid; stack healthy; smoke passes.
- Browser: Admin, Coach, Player, Scout, and Medical roles verified. Player
  own-record and summary behavior verified.
- Internal auth: allowed callers return 200; missing and wrong caller tokens
  return 401.
- CI: PR #25 Travis PR build #68 passed all three jobs.

## 4. Security posture

- Services do not hold the Clerk secret key; they validate public JWKS.
- Clerk secret key was removed from `deploy/.env`.
- Deny by default for unknown roles and permissions.
- User tokens are not forwarded to internal endpoints.
- Audit events contain no diagnosis, medical notes, salary, renewal terms,
  tokens, or request bodies.
- Medical and Contract return no success without an audit row.

## 5. Known gaps and follow-ups

1. **Audit transaction boundary:** domain write and audit insert are separate.
   A failed audit insert returns `500` but the domain row may remain. Follow up
   with per-service transactions.
2. **Audit read surface:** no API/UI yet; `audit:read` is reserved.
3. **Frontend paused:** the product owner paused frontend development. The
   uncommitted frontend redesign is preserved in the working tree and must not
   be overwritten. Director browser verification is deferred.
4. **Dev-server config:** the paused `8090` dev server does not serve the
   runtime `/config.json`; the Compose frontend on `8091` does.
5. **M4–M6:** MFA policy, Gitleaks/Semgrep/Trivy/Syft/Cosign, GHCR, staging,
   OWASP ZAP, New Relic, and Falco are not part of Milestone 3.

## 6. Operational notes

- `deploy/.env` requires the Clerk keys and the three internal caller tokens.
  The internal tokens are generated locally and never committed.
- `backend` remains `internal: true`; services join `egress` for Clerk JWKS.
- `dev` and `main` are protected with the Travis PR check and one approving
  review. A retains the administrator bypass.
- The audit tables retain records under ADR-0006's interim policy.

## 7. Next milestone

Milestone 4 is the DevSecOps pipeline: Gitleaks, Semgrep, Docker build, Trivy,
Syft, Cosign, and GHCR, followed by Milestone 5 deployment and DAST.
