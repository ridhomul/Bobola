# Implementation Plan: Milestone 6 — Observability and Runtime Security

## Overview

Make the running platform observable and watch it for hostile behaviour. New
Relic collects metrics, hosts dashboards, aggregates logs, and processes
telemetry for the host and both Compose environments. Falco watches the same
host for suspicious runtime activity and reports what it finds.

This milestone adds instrumentation and detection. It does not change domain
behaviour, API contracts, database schema, deployment mechanics, or
authorization rules. Where a monitoring requirement cannot be met without
touching those, this plan records the gap rather than quietly widening scope.

The PRD's Milestone 6 section lists only "NewRelic" and "Alerting and
dashboards", but the milestone title is Observability **and Runtime Security**,
§6.4 names Falco, and §7.2 assigns Falco runtime security events.
`AGENTS.md` §12 repeats all five responsibilities. **Falco is therefore in
scope**, and treating M6 as New Relic alone would leave the milestone title
unsatisfied.

## Scope

### In scope

- Host metrics: CPU, memory, disk, network, and container state.
- Application metrics: request count, response time, error rate, service
  availability, and database connectivity.
- Log aggregation from both Compose environments, with request/correlation IDs
  preserved.
- New Relic dashboards for the infrastructure, application, and security
  signals the PRD requires.
- Alert policies for the conditions the PRD names.
- Falco on the Ubuntu host, using a driver appropriate to the actual runtime,
  with rules tuned to this workload rather than left at defaults.
- Documentation of what is monitored, what alerts, and what is deliberately
  not collected.

### Out of scope

- Changing service behaviour to emit new business metrics beyond what the
  monitoring requirements need.
- A parallel Prometheus/Grafana/Loki/OpenTelemetry stack. `AGENTS.md` §4 and
  §12 are explicit: run only New Relic.
- Kubernetes or any orchestration change.
- Load testing, capacity planning, and numeric performance targets. Those stay
  `[VERIFY]` and belong to Milestone 7.
- Redis and NATS (ADR-0004).
- Medical or contract record contents in any telemetry. Field-level access is
  audited; the contents are not to be shipped to a third party.

## Current state

What exists and can be built on:

| Capability | State |
| --- | --- |
| Structured logging | Go services use `log/slog` with a request logger |
| Request correlation | `X-Request-ID` is accepted or generated and logged per request |
| Health endpoints | Every service exposes `/healthz` and `/readyz` |
| Audit trail | `audit_events` per service, with an `outcome` of `success`, `denied` or `failure` |
| Deploy records | `last-deployment.txt` per environment with SHA, digests and smoke result |
| Scan reports | ZAP reports retained per staging deploy; Trivy/Syft/Gitleaks/Semgrep run in CI |
| Outbound access | Services join a non-internal `egress` network, verified reaching the internet |
| Container logs | `json-file` with `max-size=50m`, `max-file=3` |

What does not exist:

- No New Relic agent, SDK, exporter, licence key, or account reference anywhere
  in the repository.
- No `/metrics` endpoint on any service.
- No log shipping. Container logs are local only and rotate away at 150 MB per
  container.
- No Falco container, ruleset, driver configuration, or host tuning.
- No alerting of any kind.
- No log or telemetry retention policy.

Measured constraints on the host, which shape the design:

- 2 vCPU, 7.7 GiB RAM, 29 GB disk with 19 GB free.
- 16 containers already running (staging and production).
- 170 MB of container logs on disk.
- BTF is present at `/sys/kernel/btf/vmlinux`, so Falco's modern eBPF driver can
  run without kernel headers.
- UFW allows 443 only from Cloudflare ranges; port 80 is denied.

## Design decisions

### D1 — Agent placement, not SDK instrumentation, for most signals

Run the infrastructure agent on the host and a log forwarder alongside it. The
Go services are not modified to import a New Relic SDK for metrics that can be
observed from the host and the container runtime.

Rationale: the milestone asks for observability, not for a rewrite of five
services. Host and container metrics plus log aggregation satisfy most of §7.3
without touching domain code, which keeps the diff reviewable and avoids
coupling services to a vendor package.

### D2 — Application metrics come from the access log, not from new code

HTTP request count, response time, and error rate are derivable from the
existing nginx and Kong request logs, which already carry `X-Request-ID`.
Parse those rather than hand-instrumenting each handler.

Exception: **database connectivity** cannot be derived from logs alone. Use the
existing `/readyz` probes, which already check the database, and alert on them
failing.

### D3 — Falco uses the modern eBPF driver

BTF is present, so `modern_ebpf` works without installing kernel headers or
compiling a module on the host, and it survives kernel updates that a
probe-based build would not. The legacy kernel module is not used.

### D4 — Falco runs as a container with the minimum privilege it needs

It needs the debugfs/tracefs access and `CAP_SYS_ADMIN`-class access that the
driver requires, which is a real privilege increase on a host where a
root-equivalent `deploy` account already exists. Run it with a read-only root
filesystem, no host network, a dedicated container, and only the mounts the
driver needs. Record what was granted and why.

### D5 — Two environments, one account, tagged rather than separated

Both Compose projects report to the same New Relic account, distinguished by an
`environment` tag (`staging` or `production`). A second account would double the
administration for no benefit at this scale.

### D6 — Sensitive data never reaches the telemetry backend

Medical notes, salary, renewal terms, tokens, and request bodies are excluded
at collection, not filtered later. The audit trail records that access
happened; it does not contain the record contents, and telemetry must not
reintroduce what the audit design deliberately excluded.

## Tasks

### M6-1 — New Relic account, keys, and host agent

- Create the New Relic account and record the licence key outside the repository.
- Install the infrastructure agent on the host, configured for Docker.
- Confirm host CPU, memory, disk, and network metrics arrive.
- Confirm container state and per-container resource metrics arrive.

**Verification:** The host appears in New Relic with live infrastructure and
Docker data.

### M6-2 — Log aggregation

- Ship container logs from both Compose projects to New Relic.
- Preserve `request_id` as a searchable attribute.
- Tag every record with `environment` and service name.
- Confirm the pre-existing `json-file` rotation still bounds local disk use.

**Verification:** A request can be followed from nginx through Kong to a
service using its request ID in New Relic.

### M6-3 — Application metrics

- Derive request count, response time, and error rate from the access logs.
- Define service availability from `/readyz` and container health.
- Define database connectivity from the readiness probe and PostgreSQL
  reachability.

**Verification:** The metrics required by PRD §7.3 Application Monitoring are
present and queryable.

### M6-4 — Dashboards

- Infrastructure dashboard: CPU, memory, disk, container state, network.
- Application dashboard: request count, response time, error rate,
  availability, database connectivity.
- Security dashboard: authentication and authorization failures, suspicious
  runtime events, vulnerability and image verification results, deployment
  failures.

**Verification:** Each dashboard renders with live data and every panel is
traceable to a PRD requirement.

### M6-5 — Alerts

- Alert on each condition named in PRD §7.3, at thresholds agreed with the
  owner.
- Keep thresholds `[VERIFY]` where no approved number exists; do not invent
  targets (`AGENTS.md` §13).
- Route alerts to a destination the owner can actually receive.

**Verification:** A deliberately induced failure produces a notification.

### M6-6 — Falco

- Deploy Falco on the host with the modern eBPF driver.
- Enable rules for shell execution in containers, privilege escalation,
  unexpected file access, and abnormal container behaviour.
- Tune out noise from this workload rather than disabling whole rule groups.
- Forward Falco events to New Relic as the approved telemetry backend, or to
  a documented local sink if shipping is not feasible.

**Verification:** A generated suspicious action produces a Falco event that is
retrievable, and normal operation does not flood the alert channel.

### M6-7 — Documentation and retention

- Document what is monitored, what alerts, and what is intentionally excluded.
- Record the log and telemetry retention policy, and the access restriction on
  sensitive logs.
- Update `host-sizing.md` with measured agent overhead.
- Record the Falco privilege model and the driver choice in an ADR.

**Verification:** The documents let another engineer operate the monitoring
without reading the implementation.

## Risks and mitigations

| Risk | Impact | Mitigation |
| --- | --- | --- |
| Host has 2 vCPU and 19 GB free with 16 containers already running | Agents and Falco starve the platform | Measure overhead before enabling alerts; cap agent memory; Falco's modern eBPF is lighter than a kernel module |
| Sensitive data shipped to a third party | Privacy breach, contradicting §6.4 and §8.5 | Exclude medical and contract fields at collection; review the log pipeline with the redaction requirement in mind |
| Falco floods with noise | Alerts ignored, and the tool becomes theatre | Tune rules against real traffic; verify the signal before declaring the milestone done |
| Falco grants real privilege on a shared host | Wider blast radius if compromised | Minimum mounts, read-only root, documented privilege model |
| Alert thresholds invented rather than measured | False precision, ignored alerts | Keep `[VERIFY]` until observation supports a number |
| Two environments collapse into one | Production noise hides staging problems, or the reverse | Tag every record with `environment`; verify both appear separately |
| Log volume exhausts the 29 GB disk | Platform outage from monitoring | Keep local rotation bounded; alert on disk utilisation |

## Open decisions

These are recorded rather than guessed, per `AGENTS.md` §16.

- **New Relic account and licence key.** Owner action. The free tier's
  retention and ingest limits must be checked against the log volume this
  platform produces before committing to a data plan.
- **Alert destination.** Email, Slack, or a webhook; owner preference.
- **Alert thresholds.** Stay `[VERIFY]` until measured; `AGENTS.md` §13 forbids
  inventing them.
- **Falco event destination.** New Relic is the approved backend, but whether
  Falco events ship through the log pipeline or a dedicated integration is a
  design choice to settle during M6-6.
- **Log retention period.** The PRD requires a policy, not a number. Medical
  and contract retention is governed separately by ADR-0006 and does not
  transfer to logs.
- **Whether staging telemetry is retained** or sampled down, since it is
  noisier than production and consumes the same quota.

## Completion criteria

- [ ] The host reports CPU, memory, disk, network, and container state.
- [ ] Services report request count, response time, error rate, availability,
      and database connectivity.
- [ ] Logs from both environments arrive with request IDs and an environment
      tag.
- [ ] Three dashboards exist and render live data.
- [ ] Alerts fire for the conditions in PRD §7.3.
- [ ] Falco runs with an appropriate driver and detects a generated suspicious
      action.
- [ ] Normal operation does not flood the alert channel.
- [ ] No medical, contract, or credential data reaches the telemetry backend.
- [ ] Retention policy is written and followed.
- [ ] Agent and Falco overhead is measured and recorded.
