# Football Club OS

Internal football-club management platform. It centralizes player
information, performance records, matches, medical and fitness data, and
player contracts.

Football Club OS is a monorepo with an Angular frontend, five Go domain
services, PostgreSQL, Kong, Nginx, and Docker Compose.

## Status

The project is at **Milestone 1 — Project Foundation**. The architecture
and operational decisions are recorded; the application skeleton and
local Docker Compose baseline are being implemented.

Milestone 1 does not include domain tables, domain endpoints,
authentication, RBAC, security scanning, deployment, or monitoring. See
[the plan](tasks/plan.md) for the exact scope.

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
tasks/          Implementation plan and task checklist
tools/          Developer tooling, including the agent skill pack
```

The layout and module strategy are defined in
[ADR-0001](docs/adr/0001-monorepo-layout.md).

## Documentation

- [Product requirements](docs/PRD.md)
- [Architecture decisions](docs/adr/README.md)
- [Operations runbooks](docs/operations/README.md)
- [Development guide](docs/development.md)
- [Milestone 1 plan](tasks/plan.md)
- [Milestone 1 checklist](tasks/todo.md)

## Prerequisites

- Node.js 24.21.0 with npm 11.19.0
- Go 1.27.3
- Docker Engine 29.9.1 with Docker Compose v5.6.0

Exact commands and fallback toolchains are in
[the development guide](docs/development.md).

## Working rules

Read [AGENTS.md](AGENTS.md) before changing code. The
[PRD](docs/PRD.md) is the product source of truth, and
[CONSTRAINTS.md](CONSTRAINTS.md) defines the quality floor.

Do not add fields, roles, permissions, schema, infrastructure, or numeric
targets that the PRD and approved ADRs do not define. Medical and contract
data are restricted; development and tests use synthetic data only.
