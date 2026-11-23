# Milestone 6 checklist — Observability and Runtime Security

Tick a box only when the check has actually run and its result was observed.
Record the observation in the evidence log at the bottom. A box ticked from
reading code does not count.

**Status legend:** `[ ]` not done · `[x]` done and verified

## M6-1 — New Relic account, keys, and host agent

- [ ] A New Relic account exists and the licence key is stored outside the
      repository.
- [ ] The infrastructure agent runs on the host and is configured for Docker.
- [ ] Host CPU, memory, and disk metrics arrive.
- [ ] Host network traffic metrics arrive.
- [ ] Container state is visible per container.
- [ ] Per-container CPU and memory are visible.

**Verification:**
- [ ] The host appears in New Relic with live data.
- [ ] Both Compose projects' containers appear separately.
- [ ] No credential appears in any agent configuration committed to the
      repository.

## M6-2 — Log aggregation

- [ ] Container logs from staging are shipped to New Relic.
- [ ] Container logs from production are shipped to New Relic.
- [ ] Each record carries an `environment` tag.
- [ ] Each record carries the service name.
- [ ] `request_id` is present and searchable where the service logged it.
- [ ] Local `json-file` rotation still bounds disk use.

**Verification:**
- [ ] A single request can be followed across nginx, Kong, and a service by its
      request ID.
- [ ] The same query filtered by `environment` returns only one environment's
      records.
- [ ] No password, token, or medical or contract content appears in the
      shipped logs.

## M6-3 — Application metrics

- [ ] HTTP request count is recorded per service.
- [ ] Response time is recorded.
- [ ] HTTP error rate is recorded.
- [ ] Service availability is recorded from `/readyz`.
- [ ] Database connectivity is recorded.

**Verification:**
- [ ] Every metric required by PRD §7.3 Application Monitoring is queryable.
- [ ] A stopped service shows as unavailable rather than silently absent.

## M6-4 — Dashboards

- [ ] Infrastructure dashboard exists with CPU, memory, disk, container state,
      and network.
- [ ] Application dashboard exists with request count, response time, error
      rate, availability, and database connectivity.
- [ ] Security dashboard exists with authentication failures, authorization
      failures, suspicious runtime events, scan results, and deployment or
      image verification failures.
- [ ] Every panel maps to a PRD requirement.

**Verification:**
- [ ] Each dashboard renders with live data.
- [ ] No panel shows a placeholder or an empty graph on a working system.

## M6-5 — Alerts

- [ ] Alert policies exist for the conditions in PRD §7.3.
- [ ] Thresholds are either measured or explicitly marked `[VERIFY]`.
- [ ] An alert destination is configured and reachable by the owner.

**Verification:**
- [ ] A deliberately induced failure produces a notification.
- [ ] The notification names the environment and the affected service.

## M6-6 — Falco

- [ ] Falco runs on the host.
- [ ] A driver appropriate to the runtime is used and its choice is justified.
- [ ] Rules cover shell execution in containers, privilege escalation,
      unexpected file access, and abnormal container behaviour.
- [ ] Noise from this workload is tuned out without disabling whole rule
      groups.
- [ ] Falco events reach an agreed destination.

**Verification:**
- [ ] A generated suspicious action produces a Falco event.
- [ ] Normal operation over a sustained period does not flood the channel.
- [ ] The privilege model and mounts are documented.

## M6-7 — Documentation and retention

- [ ] Monitored signals are documented.
- [ ] Deliberately excluded data is documented.
- [ ] Alert conditions and thresholds are documented.
- [ ] Log and telemetry retention policy is written.
- [ ] Access restriction on sensitive logs is written.
- [ ] Falco's privilege model and driver choice are recorded in an ADR.
- [ ] Measured agent and Falco overhead is recorded in `host-sizing.md`.

**Verification:**
- [ ] Another engineer can operate the monitoring from the documents alone.

## Evidence log

| Date | Check | Result |
| --- | --- | --- |
