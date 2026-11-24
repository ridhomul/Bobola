# Alert Policies and Thresholds

## 1. Overview

This document specifies the alerting policies, trigger conditions, thresholds, and routing channels for Football Club OS according to PRD §7.3 and Milestone 6.

In accordance with `AGENTS.md` §13, unmeasured numeric targets remain explicitly marked `[VERIFY]` until empirically validated by production load and operational baselines.

---

## 2. Infrastructure Alert Policy

### Policy Name: `fcos-infra-alerts`

| Alert Condition | Metric / NRQL | Threshold | Duration | Severity | Status |
| --- | --- | --- | --- | --- | --- |
| **High Host CPU** | `SELECT average(cpuPercent) FROM SystemSample WHERE hostname = 'bobola'` | > 85% | 5 minutes | Warning | `[VERIFY]` |
| **Host CPU Saturation** | `SELECT average(cpuPercent) FROM SystemSample WHERE hostname = 'bobola'` | > 95% | 2 minutes | Critical | `[VERIFY]` |
| **High Memory Usage** | `SELECT average(memoryUsedPercent) FROM SystemSample WHERE hostname = 'bobola'` | > 90% | 5 minutes | Warning | `[VERIFY]` |
| **Host Out of Memory Risk** | `SELECT average(memoryUsedPercent) FROM SystemSample WHERE hostname = 'bobola'` | > 95% | 2 minutes | Critical | `[VERIFY]` |
| **Low Disk Space** | `SELECT latest(diskUsedPercent) FROM StorageSample WHERE mountPoint = '/'` | > 85% | 5 minutes | Warning | `[VERIFY]` |
| **Critical Disk Space** | `SELECT latest(diskUsedPercent) FROM StorageSample WHERE mountPoint = '/'` | > 92% | 2 minutes | Critical | Measured (Host has 29GB disk) |

---

## 3. Application Alert Policy

The agent parses the services' structured JSON. New Relic maps the JSON `msg`
key onto its standard `message` attribute, so that is the field to filter on;
`path`, `status`, `duration_ms`, `request_id`, `service` and `environment` keep
their own names. No substring matching is needed.

### Policy Name: `fcos-application-alerts`

| Alert Condition | Metric / NRQL | Threshold | Duration | Severity | Status |
| --- | --- | --- | --- | --- | --- |
| **Service Unavailability** | `SELECT count(*) FROM Log WHERE message = 'http request' AND path = '/readyz' AND status != 200 FACET service, environment` | > 3 | 2 minutes | Critical | Measured (probes every 10s) |
| **Readiness Check Failure** | `SELECT count(*) FROM Log WHERE message = 'readiness check failed' FACET service, environment` | > 0 | 1 minute | Critical | Measured |
| **Elevated HTTP 5xx Error Rate** | `SELECT percentage(count(*), WHERE status >= 500) FROM Log WHERE message = 'http request'` | > 5% | 5 minutes | Warning | `[VERIFY]` |
| **Critical HTTP 5xx Spikes** | `SELECT percentage(count(*), WHERE status >= 500) FROM Log WHERE message = 'http request'` | > 15% | 2 minutes | Critical | `[VERIFY]` |
| **High Response Latency (p95)** | `SELECT percentile(duration_ms, 95) FROM Log WHERE message = 'http request' AND path != '/readyz'` | > 500 ms | 5 minutes | Warning | `[VERIFY]` |
| **Database Pool Exhaustion** | `SELECT count(*) FROM Log WHERE message LIKE '%connection pool%exhausted%' OR message LIKE '%db connection error%'` | > 0 | 1 minute | Critical | Measured |

#### Latency exclusion

Every long-lived service answers `/readyz` every 10 seconds. Those probes are
sub-millisecond and would drag the p95 down, hiding real request latency. Every
latency condition therefore excludes `/readyz` and `/healthz`. Availability
conditions use them deliberately.

> **Field name note.** `duration_ms` is emitted by all five services. Three of
> them previously emitted `duration` as a formatted string (`"481.149µs"`),
> which is not numerically comparable. That was corrected in the services, so
> latency percentile queries work against any log produced after that change.
> Older records still carry `duration` and are ignored by these queries.

---

## 4. Security & Runtime Alert Policy

### Policy Name: `fcos-security-alerts`

| Alert Condition | Metric / NRQL | Threshold | Duration | Severity | Status |
| --- | --- | --- | --- | --- | --- |
| **Falco Critical Threat** | `SELECT count(*) FROM Log WHERE logtype = 'falco' AND priority = 'Critical'` | > 0 | Immediate | Critical | Measured (verified with `su`/shadow read) |
| **Falco Error Threat** | `SELECT count(*) FROM Log WHERE logtype = 'falco' AND priority = 'Error'` | > 0 | Immediate | High | Measured (verified with binary dir write) |
| **Falco Terminal Shell Spawn** | `SELECT count(*) FROM Log WHERE logtype = 'falco' AND rule = 'Terminal Shell in Container'` | > 0 | Immediate | Warning | Measured (verified with container shell) |
| **Authentication Spike (Brute Force)** | `SELECT count(*) FROM Log WHERE status IN (401, '401')` | > 25 attempts | 2 minutes | Warning | `[VERIFY]` |
| **Access Denial Spike** | `SELECT count(*) FROM Log WHERE status IN (403, '403')` | > 20 attempts | 5 minutes | Warning | `[VERIFY]` |

---

## 5. Notification & Incident Routing

Alert notifications are dispatched via New Relic Destinations configured by the project owner:
1. **Email Destination**: Primary administrator alerts.
2. **Slack / Webhook Channel**: Integrated with operational chat channels for security and infrastructure events.
3. **Escalation**: Critical security alerts (Falco Critical and service outages) bypass suppression windows.
