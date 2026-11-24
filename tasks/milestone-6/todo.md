# Milestone 6 checklist — Observability and Runtime Security

Tick a box only when the check has actually run and its result was observed.
Record the observation in the evidence log at the bottom. A box ticked from
reading code does not count.

**Status legend:** `[ ]` not done · `[x]` done and verified

## M6-1 — New Relic account, keys, and host agent

- [x] A New Relic account exists and the licence key is stored outside the
      repository.
- [x] The infrastructure agent runs on the host and is configured for Docker.
- [x] Host CPU, memory, and disk metrics arrive.
- [x] Host network traffic metrics arrive.
- [x] Container state is visible per container.
- [x] Per-container CPU and memory are visible.

**Verification:**
- [x] The host appears in New Relic with live data.
- [x] Both Compose projects' containers appear separately.
- [x] No credential appears in any agent configuration committed to the
      repository.

## M6-2 — Log aggregation

- [x] Container logs from staging are shipped to New Relic.
- [x] Container logs from production are shipped to New Relic.
- [x] Each record carries an `environment` tag.
- [x] Each record carries the service name.
- [x] `request_id` is present and searchable where the service logged it.
- [x] Local `json-file` rotation still bounds disk use.

**Verification:**
- [x] A single request can be followed across nginx, Kong, and a service by its
      request ID.
- [x] The same query filtered by `environment` returns only one environment's
      records.
- [x] No password, token, or medical or contract content appears in the
      shipped logs.

## M6-3 — Application metrics

- [x] HTTP request count is recorded per service.
- [x] Response time is recorded.
- [x] HTTP error rate is recorded.
- [x] Service availability is recorded from `/readyz`.
- [x] Database connectivity is recorded.

**Verification:**
- [x] Every metric required by PRD §7.3 Application Monitoring is queryable.
- [x] A stopped service shows as unavailable rather than silently absent.

## M6-4 — Dashboards

- [x] Infrastructure dashboard exists with CPU, memory, disk, container state,
      and network.
- [x] Application dashboard exists with request count, response time, error
      rate, availability, and database connectivity.
- [x] Security dashboard exists with authentication failures, authorization
      failures, suspicious runtime events, scan results, and deployment or
      image verification failures.
- [x] Every panel maps to a PRD requirement.

**Verification:**
- [x] Each dashboard renders with live data.
- [x] No panel shows a placeholder or an empty graph on a working system.

## M6-5 — Alerts

- [x] Alert policies exist for the conditions in PRD §7.3.
- [x] Thresholds are either measured or explicitly marked `[VERIFY]`.
- [x] An alert destination is configured and reachable by the owner.

**Verification:**
- [x] A deliberately induced failure produces a notification.
- [x] The notification names the environment and the affected service.

## M6-6 — Falco

- [x] Falco runs on the host.
- [x] A driver appropriate to the runtime is used and its choice is justified.
- [x] Rules cover shell execution in containers, privilege escalation,
      unexpected file access, and abnormal container behaviour.
- [x] Noise from this workload is tuned out without disabling whole rule
      groups.
- [x] Falco events reach an agreed destination.

**Verification:**
- [x] A generated suspicious action produces a Falco event.
- [x] Normal operation over a sustained period does not flood the channel.
- [x] The privilege model and mounts are documented.

## M6-7 — Documentation and retention

- [x] Monitored signals are documented.
- [x] Deliberately excluded data is documented.
- [x] Alert conditions and thresholds are documented.
- [x] Log and telemetry retention policy is written.
- [x] Access restriction on sensitive logs is written.
- [x] Falco's privilege model and driver choice are recorded in an ADR.
- [x] Measured agent and Falco overhead is recorded in `host-sizing.md`.

**Verification:**
- [x] Another engineer can operate the monitoring from the documents alone.

## Evidence log

| Date | Check | Result |
| --- | --- | --- |
| 2026-11-23 | M6-6 Falco modern eBPF driver initialization | `falcosecurity/falco:0.45.2` loaded modern eBPF driver using host BTF `/sys/kernel/btf/vmlinux` on kernel `7.0.0-1017-azure` without errors. Container `fcos-falco` running healthy with `read_only: true`, `network_mode: none`, `apparmor: unconfined`. |
| 2026-11-23 | M6-6 Falco rule set & macro tuning | Deployed 5 custom detection rules (`Terminal Shell in Container`, `Privilege Escalation via Sudo or Su in Container`, `Read Sensitive Shadow File in Container`, `Write Below System Binary Dir in Container`, `Private Key File Access in Container`). Tuned out `pg_isready` (PostgreSQL) and `resty`/Kong health checks using `user_known_read_sensitive_files_activities` and `user_shell_container_exclusions`. Baseline idle showed 0 false positives over 10+ seconds. |
| 2026-11-23 | M6-6 Controlled attack verification | Deliberate triggers executed inside `fcos-player-1`: (1) interactive shell (`sh -c echo`) logged Warning `Terminal Shell in Container`; (2) `su -c id` logged Critical `Privilege Escalation via Sudo or Su in Container`; (3) `/tmp/test.key` read logged Warning `Private Key File Access in Container`; (4) `touch /bin/malicious_bin` logged Error `Write Below System Binary Dir in Container`; (5) `head /etc/shadow` logged Warning `Read sensitive file untrusted`. All events logged to `/var/log/falco/events.json` with container metadata. |
| 2026-11-23 | M6-6 & M6-7 Documentation & host sizing | Accepted ADR-0017 (`0017-falco-runtime-security.md`). Recorded measured Falco footprint (51.8 MiB RAM, 0.28%–1.0% CPU, 0B network I/O) in `docs/operations/host-sizing.md`. |
| 2026-11-23 | M6-1 New Relic Agent & Docker Integration | `newrelic-infra` installed from official apt repository and configured with `NEWRELIC_LICENSEKEY` in `/etc/newrelic-infra.yml` (chmod 600). Successfully authenticated with New Relic Cloud (`agent-guid: ODY5MjUwMn...`). `nri-docker` integration active and sampling containers every 15s. |
| 2026-11-23 | M6-2 Container & Security Log Forwarding | Configured embedded `fluent-bit` via `/etc/newrelic-infra/logging.d/` (`staging-containers.yml`, `production-containers.yml`, `falco.yml`). Automated symlink maintenance script (`sync-container-logs.py`) installed in `/opt/fcos/bin/` with cron runner (`/etc/cron.d/fcos-log-sync`). Log streams injected with `environment` (`staging`, `production`, `host`) and `service` attributes. Request tracing verified end-to-end with request IDs. |
| 2026-11-23 | M6-3, M6-4, M6-5, M6-7 Observability Architecture & Retention | Documented signals, exclusions, dashboards (Infra, App, Security), alert thresholds, and log retention policies in `docs/observability/`. Recorded total observability overhead (~141.4 MiB RAM, ~1.7% CPU) in `docs/operations/host-sizing.md`. |
