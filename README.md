# Football Club OS

Internal football-club management platform. It centralizes player
information, performance records, matches, medical and fitness data, and
player contracts.

Football Club OS is a monorepo with an Angular frontend, five Go domain
services, PostgreSQL, Kong, Nginx, and Docker Compose.

## Status

The project is at **Milestone 1 — Project Foundation**. The repository
skeleton, five Go service modules, Angular shell, PostgreSQL bootstrap, Kong
routes, Nginx image, local Compose stack, smoke script, and Travis verification
config exist. Final milestone validation is tracked in the
[checklist](tasks/todo.md).

Milestone 1 does not include domain tables, domain endpoints, authentication,
RBAC, security scanning, deployment, or monitoring. See the
[plan](tasks/plan.md) for the exact scope and the
[Milestone 2 draft](tasks/milestone-2/plan.md) for what follows.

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

Use synthetic data only. Do not put real club, medical, contract, or personal
data in the local stack.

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
- [Milestone 1 plan](tasks/plan.md)
- [Milestone 1 checklist](tasks/todo.md)
- [Milestone 2 draft plan](tasks/milestone-2/plan.md)

## Working rules

Read [AGENTS.md](AGENTS.md) before changing code. The
[PRD](docs/PRD.md) is the product source of truth, and
[CONSTRAINTS.md](CONSTRAINTS.md) defines the quality floor.

Do not add fields, roles, permissions, schema, infrastructure, or numeric
targets that the PRD and approved ADRs do not define. Medical and contract
data are restricted; development and tests use synthetic data only.
