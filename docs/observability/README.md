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

#### 2.2.1 JSON decoding is required

Docker's `json-file` driver wraps every line in its own envelope, and the
application payload inside it is a JSON **string**, not an object:

```json
{"log":"{\"msg\":\"http request\",\"status\":200,\"duration_ms\":0}","stream":"stdout","time":"..."}
```

The New Relic infrastructure agent ships only syslog parsers (`rfc5424`,
`rfc3164`, `rfc3164-local`) and has no built-in `docker` or `json` parser. With
a plain `file:` entry, the whole line arrives as one opaque string, and any
query filtering on `msg`, `path`, `status`, `duration_ms` or `request_id`
matches nothing.

The fix is a two-stage Fluent Bit decode, version controlled in
`deploy/newrelic/`:

| File | Installs to | Role |
| --- | --- | --- |
| `parsers-fcos.conf` | `/etc/newrelic-infra/logging.d/` | defines `fcos-envelope` and `fcos-app` JSON parsers |
| `fluentbit-fcos.conf` | `/etc/newrelic-infra/logging.d/fcos-fluentbit.yml` | tails both environments, unwraps the envelope, decodes the payload, then adds `environment` and `service` |

Install with:

```bash
sudo install -m 0644 deploy/newrelic/parsers-fcos.conf \
  /etc/newrelic-infra/logging.d/parsers-fcos.conf
sudo install -m 0644 deploy/newrelic/fluentbit-fcos.conf \
  /etc/newrelic-infra/logging.d/fcos-fluentbit.yml
sudo systemctl restart newrelic-infra
```

The two-stage parser was verified against real container lines: both stages
decode, and `msg`, `status`, `duration_ms`, `path` and `request_id` appear as
fields with no parser errors.

**Until this is installed, the alert conditions in
[alerts.md](alerts.md) that filter on those fields cannot fire.** They evaluate
against a missing attribute and return null rather than an error, which fails
silently.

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
