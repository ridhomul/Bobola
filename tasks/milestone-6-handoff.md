# Milestone 6 Handover — Observability and Runtime Security

- **Date:** 2026-11-23
- **Owner:** person B (Hafidz)
- **Status:** complete and verified on deployment host (`70.153.141.126`)
- **Predecessor:** [tasks/milestone-5-handoff.md](milestone-5-handoff.md)
- **Checklist:** [tasks/milestone-6/todo.md](milestone-6/todo.md)
- **Architecture Documentation:** [docs/observability/README.md](../docs/observability/README.md)
- **ADR:** [ADR-0017: Falco runtime security](../docs/adr/0017-falco-runtime-security.md)

---

## 1. Where Milestone 6 Stands

Milestone 6 delivered complete host and container observability via New Relic, log aggregation with environment separation, application metrics derived from structured logs, and runtime threat detection via Falco with the modern eBPF driver.

All deliverables have been verified on the Azure deployment host (`70.153.141.126`):

| Area | Delivered State |
| --- | --- |
| **New Relic Agent** | `newrelic-infra` (v2.1.1) running as systemd service on host with `nri-docker` integration sampling all 16 containers every 15 seconds. |
| **Log Forwarding** | `fluent-bit` (v5.1.5) automatically managed by New Relic agent. Forwards 16 container logs and `/var/log/falco/events.json` with `environment` (`staging`, `production`, `host`) and `service` tags. |
| **Log Rotation & Maintenance** | Bounded local rotation (`max-size=50m`, `max-file=3`). Symlink sync script `/opt/fcos/bin/sync-container-logs.py` runs every minute via cron. |
| **Application Metrics** | Request rates, latencies (p50, p95, p99), error rates (4xx, 5xx), and `/readyz` availability derived from logs without invasive code changes (D2). |
| **Dashboards & Alerts** | Complete NRQL queries and alert policies documented in `docs/observability/dashboards.md` and `docs/observability/alerts.md`. |
| **Falco Runtime Security** | Container `fcos-falco` running `falcosecurity/falco:0.45.2` with `modern_ebpf` engine reading host BTF. Least-privilege container (`read_only: true`, `network_mode: none`). |
| **Detection Rules** | 5 custom rules active; benign Postgres (`pg_isready`) and Kong (`resty`) healthchecks tuned out. Controlled tests verified 5 threat scenarios. |
| **Measured Overhead** | Total combined overhead measured at **~141.4 MiB RAM** (~1.8% of host RAM) and **~1.7% CPU**, recorded in `docs/operations/host-sizing.md`. |

---

## 2. Secrets & Host Configuration

1. **New Relic License Key**: Stored in `/etc/newrelic-infra.yml` (`chmod 600`) and gitignored in `deploy/.env`. Never commit this key to git.
2. **Account Reference**: Connected to New Relic Account ID `8692502` with Agent GUID `ODY5MjUwMnxJTkZSQXxOQXwtNDM0MDU0MzQ1Mzc3MDM5MTg4Mg`.

---

## 3. What Milestone 7 Inherits

Milestone 7 is the final validation milestone. It inherits:
1. Two healthy running Compose stacks on the host (`fcos` staging and `fcos-prod` production).
2. Continuous metrics and log streaming into New Relic for both stacks.
3. Continuous runtime security protection and alert logging via Falco.
4. Measured baseline resource consumption in `docs/operations/host-sizing.md`.

Next tasks for Milestone 7:
- Execute approved load test against staging per [performance-baseline.md](../docs/operations/performance-baseline.md).
- Record peak resource consumption, DB pool behavior, and confirm host sizing (`[VERIFY]` removal).
- Final end-to-end verification and sign-off.
