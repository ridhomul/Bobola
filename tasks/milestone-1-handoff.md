# Milestone 1 handoff

- **Status:** Complete locally; not pushed and not deployed.
- **Date:** 2026-11-03
- **Scope:** [PRD §10 Milestone 1](../docs/PRD.md) and the
  [Milestone 1 plan](plan.md).

## What exists

- Angular 22 workspace with an accessible shell, home and not-found routes,
  ESLint, and Vitest tests.
- Five independent Go 1.27.3 service modules with configuration, structured
  logging, request IDs, health and readiness endpoints, PostgreSQL readiness,
  graceful shutdown, tests, and multi-stage images.
- PostgreSQL 18.6 bootstrap that creates five databases and five login roles,
  each owning only its own database.
- DB-less Kong 3.9.4 with declarative routes for `/api/v1/<domain>` and no
  `/internal` route.
- Nginx 1.30.6 frontend image running as the `nginx` user, serving the Angular
  SPA, proxying `/api/` to Kong, and denying `/internal` at the edge.
- Docker Compose baseline with eight containers, separate `edge` and
  `backend` networks, health checks, one published loopback port, and
  `no-new-privileges`.
- Smoke script, idle resource measurements, minimal Travis verification, and
  ADR-0008 for the DB-less gateway decision.

The baseline follows
[ADR-0001](../docs/adr/0001-monorepo-layout.md),
[ADR-0002](../docs/adr/0002-database-ownership.md),
[ADR-0003](../docs/adr/0003-api-versioning.md),
[ADR-0004](../docs/adr/0004-service-communication.md), and
[ADR-0007](../docs/adr/0007-schema-conventions.md).

## Validation performed

- Go: `gofmt -l .`, `go build ./...`, `go vet ./...`, and `go test ./...`
  passed for all five modules.
- Frontend: `npm run lint`, `npm run test -- --watch=false` (4 files, 6 tests),
  and `npm run build` passed.
- Compose: `docker compose config` passed; all eight containers reached
  `healthy`.
- Smoke: `deploy/smoke.sh` passed 25 checks, failed as expected after stopping
  the Player service, and passed again after restarting it.
- Kong: `kong config parse` passed with `KONG_DATABASE=off`.
- Frontend image: `nginx -t` passed; `/` and an unknown SPA route returned the
  Angular shell; `/internal` returned 404.
- PostgreSQL: five databases and roles verified, positive and negative
  connections tested, `PUBLIC` denied, zero tables.
- Documentation: 25 Markdown files checked; no missing relative links.
- Quickstart: repeated from a clean `git archive` checkout with a separate
  Compose project and a fresh volume; build, initialization, and smoke passed.
- Repository: no tracked `.env`, build output, or private-key header.

## Security and data handling

- Milestone 1 has no authentication, authorization, or audit logging. That is
  intentional: those are Milestone 3.
- The stack is local-only. Only the frontend is published, on loopback.
  PostgreSQL, the Kong Admin API, and service ports are not host-published.
- `/internal/...` is not routed by Kong and is denied by Nginx.
- `.env` is ignored; `.env.example` contains placeholders only.
- No real club, medical, contract, or personal data was used.
- Logs include request IDs and no passwords.

## Known gaps

- Domain schemas, migrations, endpoints, and screens are Milestone 2.
- Clerk, OIDC, RBAC, protected endpoints, and audit logging are Milestone 3.
- Gitleaks, Semgrep, Trivy, Syft, Cosign, GHCR publishing, staging, DAST,
  New Relic, and Falco are Milestones 4–5.
- Travis has not executed: the repository is not pushed or enabled.
- Host allocation and performance targets remain `[VERIFY]`.
- The repository history is one commit per task rather than one squashed
  Milestone 1 commit. No push was performed.

## Milestone 2 prerequisites

- Approve the [Milestone 2 draft](milestone-2/plan.md), including the ownership
  split and decision gates.
- Push `main`, add the collaborator, and protect `main` with pull requests,
  one approval, and passing checks.
- Add `.github/pull_request_template.md`.
- Close the G1–G8 decision gates before schema code starts.
- Keep Milestone 2 local-only and synthetic-data-only until Milestone 3 adds
  authentication and audit.
