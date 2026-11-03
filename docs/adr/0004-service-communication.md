# ADR-0004: Service-to-service communication

- **Status:** Accepted
- **Date:** 2026-11-03
- **Supersedes:** none

## Context

The PRD leaves the interaction contract between the five services open and
lists Redis and NATS as "when required". The initial deployment is a single
Ubuntu host, and no asynchronous event flow, event schema, replay requirement,
or caching use case has been defined.

## Decision

Services communicate through synchronous internal HTTP on the backend Docker
network. Public traffic reaches services only through Nginx and Kong; service
ports are not published to the host or the internet.

Internal calls must define a documented contract, set timeouts, propagate
request/correlation IDs, and retry only idempotent operations with a bounded
retry policy. Cross-service writes must not rely on distributed transactions;
where a business operation spans services, the owning service defines the
compensation or consistency rule explicitly.

NATS and Redis are not deployed initially. Introducing either requires a new
ADR that names the concrete use case, the data or event contract, failure and
replay handling, and the operational plan. Until then, no feature may depend on
them.

Every service exposes health and readiness endpoints for Docker Compose health
checks. Readiness must reflect database connectivity. Internal authorization
still applies: network location is not a substitute for authentication and
permission checks.

## Consequences

- The system avoids operating a message broker and cache without a proven need.
- Synchronous calls create runtime coupling: a slow or unavailable service can
  affect its callers, so timeouts and health checks are mandatory.
- Partial failures must be handled explicitly by the calling service.
- Cross-domain consistency is application-level and must be documented per
  operation.
- Adding NATS or Redis later is a deliberate, reviewable decision rather than
  an accidental dependency.

## Alternatives considered

- **NATS events from day one:** better decoupling, but requires event schemas,
  idempotency, replay, and another stateful service before a use case exists.
- **gRPC internally:** strong typing and performance, but adds code generation
  and a second protocol to operate without a current need.
