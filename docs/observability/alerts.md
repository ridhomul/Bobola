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

> **These conditions do not work as written.** They filter on `path`,
> `status` and `duration_ms`, which are not attributes: the agent has no JSON
> parser, so those fields live inside the raw `message` string. A predicate on
> a missing attribute returns null rather than an error, so **these alerts will
> never fire and will never report a problem.** See
> [README §2.2.1](README.md#221-log-records-are-not-decoded-and-that-limits-what-can-be-queried).
>
> Working substitutes, which lose numeric aggregation:
> `WHERE message LIKE '%readiness check failed%'` for availability, and
> `WHERE message LIKE '%"status":5%'` for 5xx volume. Latency percentiles
> cannot be reproduced without decoding.

### Policy Name: `fcos-application-alerts`

| Alert Condition | Metric / NRQL | Threshold | Duration | Severity | Status |
| --- | --- | --- | --- | --- | --- |
| **Service Unavailability** | `SELECT count(*) FROM Log WHERE path = '/readyz' AND numeric(status) != 200 FACET service, environment` | > 3 consecutive failures | 2 minutes | Critical | Needs parser |
| **Database Pool Exhaustion** | `SELECT count(*) FROM Log WHERE msg LIKE '%connection pool%exhausted%' OR msg LIKE '%db connection error%'` | > 0 | 1 minute | Critical | Measured |
| **Elevated HTTP 5xx Error Rate** | `SELECT percentage(count(*), WHERE numeric(status) >= 500) FROM Log WHERE service IS NOT NULL AND service != 'falco'` | > 5% | 5 minutes | Warning | `[VERIFY]` |
| **Critical HTTP 5xx Spikes** | `SELECT percentage(count(*), WHERE numeric(status) >= 500) FROM Log WHERE service IS NOT NULL AND service != 'falco'` | > 15% | 2 minutes | Critical | `[VERIFY]` |
| **High Response Latency (p95)** | `SELECT percentile(numeric(duration_ms), 95) FROM Log WHERE duration_ms IS NOT NULL` | > 500 ms | 5 minutes | Warning | `[VERIFY]` |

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
