# Observability and Telemetry Architecture

## 1. Overview

Football Club OS implements centralized observability and runtime threat detection using **New Relic** (for metrics, logs, dashboards, and alerting) and **Falco** (for runtime security event detection on the host and container level), strictly adhering to `AGENTS.md` §4, §12 and PRD §7.2–§7.3.

The architecture monitors both the `staging` (`fcos`) and `production` (`fcos-prod`) Compose stacks running on the single deployment host (`70.153.141.126`), maintaining logical separation without doubling infrastructure overhead.

```
                      +---------------------------------------+
                      |            New Relic Cloud            |
                      |  - Infrastructure & Docker Metrics   |
                      |  - Aggregated Application Logs        |
                      |  - Dashboards (Infra, App, Security)  |
                      |  - Alert Policies & Incident Routing  |
                      +-------------------+-------------------+
                                          ^
                                          | HTTPS (Outbound)
                                          |
                      +-------------------+-------------------+
                      |      Bobola VM (Ubuntu 24.04 LTS)     |
                      |                                       |
                      |  [newrelic-infra] + [fluent-bit]      |
                      |   - Host & Container metrics sampler  |
                      |   - Log forwarder with env tags       |
                      |                                       |
                      |  [fcos-falco (modern eBPF)]           |
                      |   - Runtime security event detection  |
                      |   - Logs to /var/log/falco/events.json|
                      +-------------------+-------------------+
                                          |
             +----------------------------+----------------------------+
             |                                                         |
  +----------v-----------+                                  +----------v-----------+
  |    Staging Stack     |                                  |   Production Stack   |
  |  Project: fcos       |                                  |  Project: fcos-prod  |
  |  - frontend (nginx)  |                                  |  - frontend (nginx)  |
  |  - kong (API GW)     |                                  |  - kong (API GW)     |
  |  - 5 Go Services     |                                  |  - 5 Go Services     |
  |  - postgres (5 DBs)  |                                  |  - postgres (5 DBs)  |
  +----------------------+                                  +----------------------+
```

---

## 2. Telemetry Components & Signals

### 2.1 Infrastructure & Host Monitoring (`newrelic-infra`)
- **Host Metrics**: CPU utilization (`SystemSample`), RAM usage, disk usage and I/O (`StorageSample`), and network throughput (`NetworkSample`).
- **Container Metrics (`nri-docker`)**: Per-container CPU percent, resident memory bytes, I/O rates, and container lifecycle status (`ContainerSample`, `ProcessSample`).
- **Separation**: The agent automatically captures Docker compose labels (`com.docker.compose.project`), allowing queries and dashboards to filter by `fcos` (staging) or `fcos-prod` (production).

### 2.2 Log Aggregation (`fluent-bit` via `newrelic-infra`)
Log forwarding uses the embedded Fluent Bit instance configured via `/etc/newrelic-infra/logging.d/`:
- **Staging Logs**: `/etc/newrelic-infra/logging.d/staging-containers.yml` maps each staging container log via `/var/log/fcos/containers/staging-<service>.log` with attributes `environment: staging` and `service: <service>`.
- **Production Logs**: `/etc/newrelic-infra/logging.d/production-containers.yml` maps each production container log via `/var/log/fcos/containers/production-<service>.log` with attributes `environment: production` and `service: <service>`.
- **Falco Security Events**: `/etc/newrelic-infra/logging.d/falco.yml` tails `/var/log/falco/events.json` with attributes `environment: host`, `service: falco`, and `logtype: falco`.
- **Automatic Log Link Sync**: `/opt/fcos/bin/sync-container-logs.py` runs periodically via cron (`/etc/cron.d/fcos-log-sync`) to ensure symlinks point to active container JSON logs across redeployments and restarts.

#### 2.2.1 Log records are not decoded, and that limits what can be queried

Docker's `json-file` driver wraps every line in its own envelope, and the
application payload inside it is a JSON **string**:

```json
{"log":"{\"msg\":\"http request\",\"status\":200}","stream":"stdout","time":"..."}
```

The New Relic infrastructure agent ships only syslog parsers (`rfc5424`,
`rfc3164`, `rfc3164-local`). It has no built-in `docker` or `json` parser, and
its `logging.d` YAML does not accept native Fluent Bit syntax.

**Consequence:** `msg`, `path`, `status`, `duration_ms` and `request_id` are
not attributes. They exist only inside the `message` string, so any query that
filters or aggregates on them returns nothing, silently.

The dashboards in `deploy/newrelic/dashboards/` therefore match on substrings of
`message`:

```sql
WHERE message LIKE '%"msg":"http request"%'
WHERE message LIKE '%"status":5%'
```

This works and needs no host change, but it has real costs:

- No numeric aggregation. `percentile(duration_ms, 95)` is impossible;
  latency percentiles are unavailable.
- Every query scans the full log volume, so it is slower and consumes more
  query capacity than a parsed attribute would.
- Substring matching is brittle: it depends on the exact JSON serialisation.

**A decode was attempted and reverted.** A two-stage parser was written, passed
`fluent-bit --dry-run`, and then failed under the agent with `exit status 255`.
The agent reports that only as a process exit and does not log its invocation,
so the cause was not identified. The attempt also exposed a rollback bug in the
install script that left log forwarding down until it was restored by hand.

Any future attempt should be developed on a disposable host, not the machine
running staging and production, and the install script must restore the previous
configuration on *every* failure path, not only a YAML parse error.

**What this means for alerts:** the conditions in [alerts.md](alerts.md) that
use `numeric(status)`, `numeric(duration_ms)` or `path =` **cannot work as
written.** They must be rewritten to substring matches, or the decode must be
made to work first. Leaving them as they are means they never fire and never
report an error.

### 2.3 Application Metrics
Following Design Decision D2 in `tasks/milestone-6/plan.md`, application metrics are parsed directly from access logs without invasive SDK dependencies in the domain services:
- **Request Count**: Total HTTP requests parsed from Nginx, Kong, and service logs.
- **Latency**: Upstream and proxy latency recorded in Kong logs (`X-Kong-Upstream-Latency`, `X-Kong-Proxy-Latency`) and Go service access logs (`duration_ms`).
- **Error Rate**: Ratio of 4xx and 5xx status codes to total requests.
- **Availability & DB Connectivity**: Continuous `/readyz` probes executed across services, alerting immediately if a database connection pool drops or readiness fails.
- **Correlation**: `X-Request-ID` is preserved across Nginx -> Kong -> Backend Go Services and indexed in New Relic logs.

### 2.4 Runtime Security (`Falco`)
- **Driver**: Modern eBPF (`engine.kind: modern_ebpf`) leveraging host BTF at `/sys/kernel/btf/vmlinux`.
- **Privilege Model**: Read-only root filesystem, `network_mode: none`, minimal capabilities (`SYS_ADMIN`, `SYS_RESOURCE`, `SYS_PTRACE`), and unconfined AppArmor. See [ADR-0017](../adr/0017-falco-runtime-security.md).
- **Custom Rules**: Interactive terminal shells in containers, privilege escalation (`su`/`sudo`), sensitive shadow file access, system binary directory modifications, and private key access.

---

## 3. Deliberately Excluded & Sensitive Data

Strictly adhering to `AGENTS.md` §8, §12 and PRD §6.4, §8.5, the following data is **never collected or transmitted** to New Relic:
1. **Medical Data**: Medical notes, diagnoses, rehabilitation status, and recovery records. Only access events with outcome (`success`/`denied`) in `audit_events` are observable; raw medical content is excluded.
2. **Contract Data**: Player salary, compensation amounts, and renewal terms.
3. **Credentials & Secrets**: Passwords, access/refresh tokens, private keys (`.pem`, `.key`), Clerk secret keys, and GHCR tokens.
4. **Request/Response Bodies**: Payload bodies are not forwarded in application logs; only request metadata (`method`, `path`, `status`, `duration_ms`, `request_id`) is emitted.
