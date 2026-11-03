# Implementation Plan: Milestone 1 — Project Foundation

## Overview

Stand up the first runnable Football Club OS environment: an Angular 22
frontend, five Go 1.27 service skeletons, multi-stage Dockerfiles, an
Nginx reverse proxy, a Kong gateway, and one PostgreSQL instance with five
databases and roles. The result is a local Docker Compose baseline that
builds, starts, passes health checks, and can be smoke-tested.

This milestone establishes the application environment only. It does not
add domain tables, domain endpoints, authentication, RBAC, audit logging,
security scanning, image signing, deployment, or monitoring. Those belong
to Milestones 2–6.

## Scope

### In scope

- Repository metadata, pinned toolchain, and developer documentation.
- Five Go service skeletons with health and readiness endpoints.
- Angular workspace with routing, linting, tests, and a minimal shell.
- PostgreSQL bootstrap for `fcos_player`, `fcos_performance`, `fcos_match`,
  `fcos_medical`, and `fcos_contract`, each with its own role.
- Kong declarative routes under `/api/v1/<domain>`.
- Nginx serving the Angular build and proxying `/api/` to Kong.
- Docker Compose baseline with health checks and isolated networks.
- Smoke script and idle resource baseline.
- Minimal Travis CI verification configuration.
- ADR for the Kong deployment mode.

### Out of scope

- Domain schema, tables, and migrations (Milestone 2; conventions already
  fixed by ADR-0007).
- Domain API endpoints and OpenAPI contracts (Milestone 2).
- Clerk, OIDC, RBAC, and audit logging (Milestone 3).
- Gitleaks, Semgrep, Trivy, Syft, Cosign, GHCR publishing, staging, and
  production deployment (Milestones 4–5).
- OWASP ZAP, New Relic, and Falco (Milestones 5–6).
- Load testing, numeric performance targets, and host allocation
  (Milestone 7; stay `[VERIFY]`).
- Redis and NATS (ADR-0004; no approved use case).
- Real or synthetic club, medical, or contract records.

## Pinned toolchain

Versions were checked against their upstream registries on 2026-11-03.

| Component | Version | Source |
| --- | --- | --- |
| Go | 1.27.3 | installed at `~/.local/go1.27.3` (owner-approved) |
| Angular CLI | 22.2.5 | npm |
| Angular runtime | 22.2.4 | npm |
| Node.js | 24.21.0 | installed; satisfies Angular `^24.15.0` |
| npm | 11.19.0 | installed |
| pgx | v5.12.0 | `proxy.golang.org` |
| Angular ESLint | 22.6.0 | npm |
| PostgreSQL | 18.6 | `postgres:18.6` |
| Kong | 3.9.4 | `kong:3.9.4` |
| Nginx | 1.30.6 | `nginx:1.30.6-alpine` |
| Alpine | 3.24.3 | `alpine:3.24.3` |
| Docker Engine | 29.9.1 | installed |
| Docker Compose | v5.6.0 | installed |
| Travis CI | `dist: noble` | Travis documentation |

Go 1.27.3 is installed locally at `~/.local/go1.27.3` with `go` and
`gofmt` symlinked into `~/.local/bin`. The `golang:1.27.3` image remains
the fallback for CI parity and for reproducing a clean toolchain.

## Architecture decisions taken here

1. **Kong runs DB-less.** Routes live in `deploy/kong/kong.yml` with
   `KONG_DATABASE=off`. This avoids adding a sixth PostgreSQL database for
   Kong and keeps route changes reviewable in Git. If Kong later needs
   DB-backed administration, that is a new decision. Task 16 records
   ADR-0008.
2. **One Nginx container serves the frontend and proxies the API.** It
   serves the Angular build from `/usr/share/nginx/html` and forwards
   `/api/` to `http://kong:8000`. No separate frontend and proxy
   containers.
3. **Services use the Go standard library.** `net/http`, `log/slog`, and
   `pgx/v5` for readiness database pings. No web framework, ORM, or
   migration tool yet.
4. **Two Docker networks.** `edge` connects Nginx and Kong; `backend`
   connects Kong, the five services, and PostgreSQL. Only the frontend is
   published, bound to `127.0.0.1` by default.
5. **No schema in this milestone.** Each service opens a pool to its own
   database and pings it for `/readyz`. No tables are created.
6. **Secrets stay out of Git.** `deploy/.env` is ignored. A committed
   `deploy/.env.example` contains placeholders only; the PostgreSQL init
   script reads passwords from environment variables.
7. **Angular uses standalone components, routing, Vitest, and CSS.** No
   SSR and no state-management library. Linting uses Angular ESLint.
8. **CI is verification-only.** Travis builds and tests what exists.
   Security gates, image publishing, and deployment stay in Milestones
   4–5; this plan does not claim those controls are satisfied.

## Dependency graph

```text
Task 1 (toolchain, README)
  |
  +--> Tasks 2-6 (Go services) ----------------+
  |                                            |
  +--> Tasks 7-8 (Angular workspace) --+       |
  |                                     |       |
  Task 10 (Kong config) ----------------+       |
  Task 11 (Nginx + frontend image) -----+       |
                                                v
Task 9 (PostgreSQL init) -------------> Task 12 (Compose stack)
                                                |
                                                v
                                   Task 13 (smoke) -> Task 14 (baseline)
                                                |
                                                v
                          Tasks 15-17 (Travis, docs, final validation)
```

## Task list

### Phase 1: Toolchain and backend skeleton

- [ ] Task 1: Pin toolchain and update repository metadata
- [ ] Task 2: Player service skeleton
- [ ] Task 3: Performance service skeleton
- [ ] Task 4: Match service skeleton
- [ ] Task 5: Medical service skeleton
- [ ] Task 6: Contract service skeleton

### Checkpoint A: Backend skeletons

- [ ] All five modules build, vet, and test in `golang:1.27.3`
- [ ] All five images build
- [ ] No service imports another service's packages
- [ ] Health and readiness behavior is covered by tests

### Phase 2: Frontend

- [ ] Task 7: Angular workspace scaffold
- [ ] Task 8: Application shell, lint, and tests

### Checkpoint B: Frontend

- [ ] `npm run lint`, tests, and production build pass
- [ ] No default Angular welcome page remains
- [ ] Shell is keyboard-navigable and uses landmarks

### Phase 3: Runtime baseline

- [ ] Task 9: PostgreSQL bootstrap and per-service roles
- [ ] Task 10: Kong declarative routes
- [ ] Task 11: Frontend production image and Nginx reverse proxy
- [ ] Task 12: Docker Compose stack and environment template

### Checkpoint C: Compose baseline

- [ ] `docker compose config` is valid
- [ ] All containers become healthy
- [ ] Angular app is reachable through Nginx
- [ ] Only the frontend port is published
- [ ] PostgreSQL, Kong Admin, and service ports are not host-published

### Phase 4: Smoke test and baseline

- [ ] Task 13: Smoke script
- [ ] Task 14: Record Compose baseline measurements

### Checkpoint D: Baseline verified

- [ ] Smoke script exits 0 on a healthy stack and non-zero on a broken one
- [ ] Idle CPU, memory, and disk are recorded in `docs/operations/host-sizing.md`
- [ ] Host allocation remains `[VERIFY]`

### Phase 5: CI and close-out

- [ ] Task 15: Minimal Travis verification pipeline
- [ ] Task 16: Documentation and ADR-0008
- [ ] Task 17: Final validation and commit

### Checkpoint E: Complete

- [ ] Every task acceptance criterion is met
- [ ] Local checks pass and results are recorded
- [ ] Working tree contains no secrets, build artifacts, or `.env`
- [ ] Milestone 1 handoff is written; no claim of full platform completion

## Risks and mitigations

| Risk | Impact | Mitigation |
| --- | --- | --- |
| Go version drifts between the host and CI | Medium | Pin 1.27.3 in `go.mod` and Travis; document the local install path |
| Angular CLI version drift or prompts | Medium | Use exact `npx @angular/cli@22.2.5` and `--defaults` |
| Travis configuration cannot be executed before the repository is enabled | Medium | Validate YAML locally; mark the first Travis run `[VERIFY]` |
| Kong DB-less config has a routing typo | Medium | `kong config parse`, smoke test, explicit `strip_path: false` |
| PostgreSQL init only runs on an empty volume | Medium | Test on a fresh volume; document `down -v` as destructive |
| Nginx cannot write PID/temp files as non-root | Medium | Move PID and temp paths to `/tmp`; verify with `nginx -t` |
| Host port 8080 is already used | Low | Make the port configurable with `FRONTEND_PORT` |
| Single-host resource pressure | Medium | Record idle baseline; do not set allocation without load data |
| Secrets leak through env files or logs | High | `.env` ignored, placeholders only, no request-body logging |
| Service duplication drifts | Low | Identical skeleton contract; per-module build and tests |
| Scope creep into Milestone 2 | Medium | No tables, domain endpoints, or auth in this plan |

## Decisions to confirm before implementation

1. **Kong DB-less mode** — recommended, avoids a sixth database. The
   alternative is Kong DB mode with a `kong` database, which adds a
   schema and migration path outside the five service databases.
2. **Angular ESLint** — adds `@angular-eslint` dev dependencies. This is
   tooling, not a runtime dependency, and satisfies the lint dimension in
   `CONSTRAINTS.md`.
3. **Local frontend port** — default `127.0.0.1:8080`, configurable via
   `FRONTEND_PORT`. Production binding is decided in Milestone 5.

## Definition of done for this milestone

- All Milestone 1 deliverables in `docs/PRD.md` §10 exist and run.
- Every service builds and tests from its own module.
- The Angular app builds and its tests and lint pass.
- Compose starts the full baseline and all health checks pass.
- The smoke script verifies the baseline and fails on a broken stack.
- No domain schema, endpoint, permission, or numeric target is invented.
- `docs/development.md`, `deploy/README.md`, and `README.md` describe the
  commands that were actually run.
- Full security scanning, signing, deployment, and monitoring remain
  explicitly assigned to later milestones.

## Next milestone

Milestone 2 planning and the proposed two-person work split are in
[milestone-2/plan.md](milestone-2/plan.md). That plan is a draft until both
owners approve it.
