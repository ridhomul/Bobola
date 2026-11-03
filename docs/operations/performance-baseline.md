# Performance baseline

- **Status:** Targets `[VERIFY]`
- **Owner:** project owner
- **Review trigger:** after the core modules exist and before production release

## Decision

Do not set numeric performance or availability targets yet. `AGENTS.md` §13 and
the PRD require them to be established after capacity and load testing. This
document defines what to measure and how; the numbers are recorded only after a
measured baseline.

## Dimensions

- p95 and p99 latency per endpoint.
- Error rate by endpoint and status class.
- Throughput under the agreed workload.
- Availability measured from health checks.
- Database connections and query latency.
- Container CPU, memory, disk, and restart count.

## Workloads

At minimum, measure:

- Player list, search, and filter.
- Player profile read.
- Performance list filtered by player and by match.
- Match list and match detail.
- Medical record read with an authorized role.
- Contract read with an authorized role.
- Authentication and authorization failure paths.

Use synthetic data only. Never load-test production or real medical/contract
records.

## Method

1. Deploy the candidate image to staging.
2. Warm up, then run the workload for a fixed duration.
3. Repeat the run and record variance.
4. Capture endpoint latency, error rate, throughput, database load, and
   container resource usage.
5. Record the load-test tool, version, configuration, dataset size, and commit
   SHA with the results.
6. The owner approves targets from the measured baseline.
7. Update this file, `AGENTS.md` §16, and the PRD open-decisions list.

The load-test tool is not selected yet. The PRD leaves it to the team; do not
add one without approval.

## Results

| Date | Commit | Workload | p95 | p99 | Error rate | Throughput | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- |
| — | — | — | `[VERIFY]` | `[VERIFY]` | `[VERIFY]` | `[VERIFY]` | No baseline yet |

## Availability

Availability is measured from health-check results over a defined window. The
window and target are `[VERIFY]` until the first production-like observation.
Do not claim an uptime percentage without measurement.
