# ADR-0001: Monorepo layout and Go module strategy

- **Status:** Accepted
- **Date:** 2026-11-03
- **Supersedes:** none

## Context

Football Club OS is a monorepo containing an Angular frontend, five Go domain
services, Docker Compose deployment assets, documentation, and developer
tooling. The PRD left the exact frontend and backend repository structure open.
The services must stay within their domain boundaries while remaining simple to
build and deploy on a single Ubuntu host.

## Decision

Use this top-level layout:

```text
frontend/                 Angular application
services/
  player/                 Player Service
  performance/            Performance Service
  match/                  Match Service
  medical/                Medical Service
  contract/               Contract Service
deploy/                   Docker Compose, Kong, Nginx, environment examples
docs/                     PRD, ADRs, runbooks, operational documentation
tools/                    Developer tooling, including the skill pack
.opencode/                Project-local OpenCode skills and references
```

Each service directory is an independent Go module with its own `go.mod`,
`cmd/<service>/`, `internal/`, `migrations/`, `api/`, and `Dockerfile`.
Services must not import one another's packages. Shared Go code must be
introduced as a separately versioned module through a new ADR; duplicating a
small amount of platform code is preferred over coupling services.

There is no root `go.mod`. A `go.work` file may be added later for local
development, but it must not change service ownership or permit cross-service
imports in production builds.

## Consequences

- Each Docker build context is `services/<domain>`, keeping images small and
  preventing accidental dependency coupling.
- CI must run Go commands per module, either as a matrix or an explicit loop.
- Dependency updates happen per service, so versions can diverge deliberately.
- A shared library requires an explicit decision instead of growing silently.
- Root-level tooling must not assume a single Go module.

## Alternatives considered

- **One root Go module:** simpler dependency management, but weakens domain
  isolation and lets any service import another service's packages.
- **`apps/frontend` plus `services/`:** workable, but adds a directory level
  without a current need.
- **`backend/<domain>`:** groups services under a name that suggests one
  application rather than five independently deployable services.
