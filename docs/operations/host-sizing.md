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

## Measurements

Measurements belong in this file, not in chat. Do not set a number without the
corresponding observation.

### Method

1. Build and start the Compose baseline.
2. Record idle CPU, memory, disk, and database connections per container.
3. Run the approved load test from
   [performance-baseline](performance-baseline.md) against staging.
4. Record peak CPU, memory, disk growth, database connections, and restart
   count.
5. Add headroom for backups, logs, image layers, and future growth.
6. Record the chosen allocation here and remove the `[VERIFY]` status.

### Measured baseline — 2026-11-03

- **Commit:** `1e0ef7266be4e7dceb2571991198b88143c21d54`
- **Stack:** Milestone 1 Compose baseline, eight containers healthy.
- **Host:** 8 logical CPUs, 15 GiB RAM, `/var/lib/docker` on a 248 GiB
  filesystem with 197 GiB free.
- **Local port note:** the host already used `8080` for an unrelated service,
  so this run published the frontend on `127.0.0.1:8090`.
- **Method:** `docker stats --no-stream` twice, five seconds apart, after the
  stack had settled. Memory was stable; CPU varied with health checks.

| Container | Memory (MiB) | CPU | Notes |
| --- | --- | --- | --- |
| frontend | 7.9 | 0.00% | Nginx and the built Angular assets |
| kong | 509.8 | 0.87–1.68% | Dominates idle memory |
| postgres | 37.4 | 0.00–0.02% | Five databases, no domain tables yet |
| player | 2.8 | 0.00–3.37% | CPU spike coincided with `/readyz` |
| performance | 2.9 | 0.00% | |
| match | 3.4 | 0.00% | |
| medical | 3.0 | 0.00% | |
| contract | 3.2 | 0.00% | |
| **Total** | **~570** | — | Sum of the sample above |

The Go services stay small because Milestone 1 only serves health endpoints.
Domain handlers, migrations, and seed data will change these numbers; re-measure
after Milestone 2.

### Measured Observability and Runtime Security overhead — 2026-11-23

- **Commit / Packages:** `falcosecurity/falco:0.45.2` (modern eBPF), `newrelic-infra` v2.1.1, `fluent-bit` v5.1.5
- **Stack:** Falco runtime security container (`fcos-falco`), New Relic Infrastructure Agent, and Fluent Bit log forwarder with container log symlinks.
- **Host:** Azure VM `70.153.141.126`, Ubuntu 24.04.5 LTS, kernel `7.0.0-1017-azure`, 2 vCPU, 7.7 GiB RAM.
- **Method:** `docker stats --no-stream fcos-falco` and `ps -o pid,user,%cpu,%mem,vsz,rss,comm` during steady-state monitoring with 16 application containers (8 staging, 8 production) actively logging and health-checking.

| Process / Container | Memory RSS (MiB) | Memory % | CPU | Net I/O | PIDs / Tasks | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| fcos-falco | 51.8 | 0.66% | 0.28%–1.00% | 0B / 0B | 11 | CPU briefly bursts to ~5.6% during rule load |
| newrelic-infra | 44.3 | 0.56% | 0.90%–1.20% | Outbound HTTPS | 17 | Host & Docker metrics collector |
| fluent-bit | 40.5 | 0.51% | 0.20%–0.40% | Outbound HTTPS | 2 | Tails 16 container logs + Falco events |
| newrelic-infra-service | 4.8 | 0.06% | 0.00% | — | 1 | Supervisor process |
| **Total Observability Overhead** | **~141.4** | **~1.79%** | **~1.5%–2.6%** | — | **31** | Well within 2 vCPU / 7.7 GiB host bounds |

### Database

- Five service databases: `fcos_player`, `fcos_performance`, `fcos_match`,
  `fcos_medical`, `fcos_contract`.
- `pg_stat_activity` showed six connections at rest: one per service database
  plus one administrator session running the check.
- Each service pool is configured with `MinConns=1` and `MaxConns=5`, so the
  connection count grows with concurrent requests.
- No domain tables existed at measurement time.

### Disk

- Application images: `fcos-frontend` 94.5 MB; each of the five Go service
  images 26.7 MB; total about 228 MB.
- PostgreSQL volume `fcos_postgres-data`: 97.02 MB.
- `docker system df` reported 5.624 GB of images, 3.197 GB of build cache, and
  13.23 GB of container layers across every project on the host. Those totals
  are not attributable to this stack alone.
- Base images are shared through the containerd image store and do not appear
  as separately attributable sizes in `docker image ls`.
- Build cache is a development artifact and can be pruned; it is not part of
  the runtime footprint.

### What this does not decide

- The allocation stays `[VERIFY]`.
- New Relic agent, log shipping, and Falco runtime security have been measured on 2026-11-23 above.
- No load test has been run, so peak CPU, memory, and connection counts are
  unknown.
- The deployment host is still undecided.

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
