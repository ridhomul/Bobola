# Host sizing

- **Status:** `[VERIFY]`
- **Owner:** project owner
- **Review trigger:** after the Compose baseline exists, and again before Milestone 5

## Decision

Do not allocate a fixed CPU, memory, or disk size yet. The PRD requires the
final specifications to be determined from container count, measured resource
consumption, and load-test results. Guessing now would turn an unmeasured number
into an operational constraint.

The initial deployment is a single Ubuntu Server 24.04 LTS host running Docker
Compose. High availability and multi-host orchestration are out of scope.

## Workload to measure

- Angular frontend served by Nginx.
- Kong API gateway.
- Five Go services.
- One PostgreSQL instance with five databases.
- New Relic agents and log shipping.
- Falco.
- Redis and NATS are excluded until an approved use case exists.

## Measurement method

1. Build and start the Compose baseline.
2. Record idle CPU, memory, disk, and database connections per container.
3. Run the approved load test from
   [performance-baseline](performance-baseline.md) against staging.
4. Record peak CPU, memory, disk growth, database connections, and restart
   count.
5. Add headroom for backups, logs, image layers, and future growth.
6. Record the chosen allocation here and remove the `[VERIFY]` status.

Measurements belong in this file, not in chat. Do not set a number without the
corresponding observation.

## Constraints

- Single host, Docker Compose, no Kubernetes.
- Persistent storage is required for PostgreSQL and backups.
- The host firewall exposes only required ports.
- PostgreSQL, Redis, NATS, and the Kong Admin API are never public.
- Backups need enough disk for the 30-day retention defined in
  [backup-restore](backup-restore.md).

## Open items

- Exact CPU, memory, and disk allocation: `[VERIFY]`.
- Whether the deployment host is the current development machine, a VM, or a
  separate machine: `[VERIFY]`.
- Backup destination size and off-host storage: `[VERIFY]`.
