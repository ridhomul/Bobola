> **Project rule — New Relic is the observability backend.** `AGENTS.md` §12 (and
> PRD §7) specify New Relic for metrics, dashboards, log aggregation and telemetry;
> use it instead of the Prometheus/`prom-client`/`OpenTelemetry Collector` examples
> below. Translate the principles, not the SDKs:
> - Go services: New Relic Go agent (`newrelic.NewApplication`), one app per
>   service, license key from `NEW_RELIC_LICENSE_KEY` — never in config or logs.
> - Angular: New Relic Browser agent, initialized once, route-aware page views;
>   never send medical/contract data, user identifiers or form contents.
> - Logs: structured JSON with request/correlation IDs, shipped to New Relic;
>   exclude passwords, tokens, medical notes and salary (`AGENTS.md` §8, §12).
> - Alerts: NRQL conditions on user-facing symptoms (error rate, p95/p99 latency,
>   availability, DB connectivity); two severities only (page, ticket); every
>   alert links to a runbook in `docs/runbooks/`.
> - Dashboards: New Relic dashboards. PRD §7.2 and Milestone 6 both specify
>   New Relic; do not add a parallel Prometheus/Grafana/Loki stack.
> - Cardinality rules still apply: route templates and status classes, never user
>   IDs, raw URLs or error text as dimensions.
> - Targets such as p95 latency or error-rate SLOs are not defined in the PRD
>   (`AGENTS.md` §13); mark them `[VERIFY]` until measured.
