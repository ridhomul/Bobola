# Football Club OS

Internal football-club management platform. It centralizes player
information, performance records, matches, medical and fitness data, and
player contracts.

Football Club OS is a monorepo with an Angular frontend, five Go domain
services, PostgreSQL, Kong, Nginx, and Docker Compose.

## Status

The project is at **Milestone 5 — Deployment and DAST**. Milestones 1 to 4 are
complete: the five domain modules, Clerk authentication with backend-enforced
RBAC and audit logging, and the Travis pipeline with Gitleaks, Semgrep, Trivy,
Syft and Cosign.

Staging and production run as separate Compose projects on the single
deployment host. A push to `main` deploys staging; an annotated `v*` release tag
promotes the staging-tested image digests to production, and each promotion is
checked against the staging deployment record. Database and photo backups are
encrypted with `age` before they are written.

Staging is published through Cloudflare at `staging.bobola.tech`. The Compose
frontend stays bound to loopback and is reachable only from Cloudflare's
published ranges.

Milestone 6 covers New Relic and Falco, and Milestone 7 is final validation.
The per-milestone plans, checklists and handovers are in [tasks/](tasks/).

## Repository layout

```text
frontend/       Angular application
services/       Five Go domain services, one module each
  player/
  performance/
  match/
  medical/
  contract/
deploy/         Docker Compose, Kong, Nginx, PostgreSQL init, env examples
docs/           PRD, ADRs, operations runbooks
tasks/          Implementation plans and checklists
tools/          Developer tooling, including the agent skill pack
```

The layout and module strategy are defined in
[ADR-0001](docs/adr/0001-monorepo-layout.md).

## Prerequisites

- Node.js 24.21.0 with npm 11.19.0
- Go 1.27.3
- Docker Engine 29.9.1 with Docker Compose v5.6.0

Exact commands and fallback toolchains are in
[the development guide](docs/development.md).

## Quickstart

```bash
cd deploy
cp .env.example .env
# Replace every __CHANGE_ME__ value in .env. Never commit .env.
docker compose up -d --build
docker compose ps
./smoke.sh
```

Open <http://127.0.0.1:8091/>. This is the canonical local frontend port. If it
is already in use, set `FRONTEND_PORT` in `deploy/.env` to a free loopback port
and use it in the URL.
Only the frontend is published; PostgreSQL, the Kong Admin API, and every
service port stay inside the Compose networks.

The first start creates the five service databases and roles from
[deploy/postgres/init/01-databases.sh](deploy/postgres/init/01-databases.sh).
It runs only when the PostgreSQL volume is empty. See
[deploy/README.md](deploy/README.md) for logs, reset, and troubleshooting.

Use synthetic data only in the local stack. Do not put real club, medical,
contract, or personal data in it. Real player identity data is permitted in
staging and production per
[ADR-0018](docs/adr/0018-real-player-data-import-and-demo.md).

## Checks

```bash
# Go: run once per module, or loop over all five
for module in services/*/go.mod; do
  dir="$(dirname "$module")"
  (cd "$dir" && go build ./... && go vet ./... && go test ./...)
done

# Frontend
cd frontend
npm run lint
npm run test -- --watch=false
npm run build

# Deployment
cd deploy
docker compose config
./smoke.sh
```

## Documentation

- [Product requirements](docs/PRD.md)
- [Software requirements specification](docs/srs.md) (supporting)
- [Data flow diagram](docs/dfd.md) (supporting)
- [Entity relationship diagram](docs/erd.md) (supporting)
- [Wireframes](docs/wireframes.md) (supporting)
- [API conventions](docs/api-conventions.md)
- [API contracts](docs/api/README.md)
- [Architecture decisions](docs/adr/README.md)
- [Operations runbooks](docs/operations/README.md)
- [Development guide](docs/development.md)
- [Milestone 5 plan](tasks/milestone-5/plan.md)
- [Milestone 5 checklist](tasks/milestone-5/todo.md)
- [Milestone 5 handover](tasks/milestone-5-handoff.md)
- [Milestone 6 plan](tasks/milestone-6/plan.md)
- [Milestone 6 checklist](tasks/milestone-6/todo.md)
- [Milestone 6 handover](tasks/milestone-6/handoff.md)
- [Deployment runbook](docs/operations/deployment-runbook.md)

## Working rules

Read [AGENTS.md](AGENTS.md) before changing code. The
[PRD](docs/PRD.md) is the product source of truth, and
[CONSTRAINTS.md](CONSTRAINTS.md) defines the quality floor.

Do not add fields, roles, permissions, schema, infrastructure, or numeric
targets that the PRD and approved ADRs do not define. Medical and contract
data are restricted; development and tests use synthetic data only.
