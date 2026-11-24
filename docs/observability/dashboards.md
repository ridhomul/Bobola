# New Relic Dashboards Specification

This document defines the structure, panels, and exact NRQL queries for the three dashboards required by PRD §7.3 and Milestone 6.

---

## 1. Infrastructure Dashboard

Monitors host compute, memory, storage, network, and container states across staging and production.

### Panel 1.1: Host CPU Utilization (%)
- **Type**: Line Chart
- **NRQL**:
  ```sql
  SELECT average(cpuPercent) AS 'CPU Utilization (%)'
  FROM SystemSample
  WHERE hostname = 'bobola'
  TIMESERIES AUTO
  ```

### Panel 1.2: Host Memory Usage (%)
- **Type**: Line Chart / Gauge
- **NRQL**:
  ```sql
  SELECT average(memoryUsedPercent) AS 'Memory Used (%)',
         average(memoryFreePercent) AS 'Memory Free (%)'
  FROM SystemSample
  WHERE hostname = 'bobola'
  TIMESERIES AUTO
  ```

### Panel 1.3: Host Disk Storage Utilization (%)
- **Type**: Bar / Table
- **NRQL**:
  ```sql
  SELECT latest(diskUsedPercent) AS 'Used (%)',
         latest(diskFreePercent) AS 'Free (%)'
  FROM StorageSample
  WHERE mountPoint = '/'
  ```

### Panel 1.4: Host Network Throughput
- **Type**: Area Chart
- **NRQL**:
  ```sql
  SELECT rate(sum(receiveBytesPerSecond), 1 second) * 8 / 1000000 AS 'Inbound (Mbps)',
         rate(sum(transmitBytesPerSecond), 1 second) * 8 / 1000000 AS 'Outbound (Mbps)'
  FROM NetworkSample
  WHERE interfaceName != 'lo'
  TIMESERIES AUTO
  ```

### Panel 1.5: Container CPU Utilization by Service
- **Type**: Line Chart
- **NRQL**:
  ```sql
  SELECT average(cpuPercent) AS 'CPU (%)'
  FROM ProcessSample
  WHERE containerId IS NOT NULL
  FACET containerName
  TIMESERIES AUTO
  ```

### Panel 1.6: Container Memory Consumption (MB)
- **Type**: Line Chart / Table
- **NRQL**:
  ```sql
  SELECT average(memoryResidentSizeBytes) / (1024 * 1024) AS 'Memory (MB)'
  FROM ProcessSample
  WHERE containerId IS NOT NULL
  FACET containerName
  TIMESERIES AUTO
  ```

### Panel 1.7: Active Container Inventory
- **Type**: Table
- **NRQL**:
  ```sql
  SELECT uniqueCount(containerId) AS 'Containers'
  FROM ProcessSample
  WHERE containerId IS NOT NULL
  FACET containerName
  ```

---

## 2. Application Dashboard

Tracks HTTP traffic volume, latency, error rates, service availability, and database connectivity.

### Panel 2.1: HTTP Request Rate by Service & Environment
- **Type**: Line Chart
- **NRQL**:
  ```sql
  SELECT count(*) AS 'Requests'
  FROM Log
  WHERE service IS NOT NULL AND service != 'falco'
  FACET environment, service
  TIMESERIES AUTO
  ```

### Panel 2.2: Application Response Latency (p50, p95, p99)
- **Type**: Line Chart
- **NRQL**:
  ```sql
  SELECT percentile(numeric(duration_ms), 50, 95, 99)
  FROM Log
  WHERE duration_ms IS NOT NULL
  TIMESERIES AUTO
  ```

### Panel 2.3: HTTP Error Rate (%) by Service
- **Type**: Line Chart
- **NRQL**:
  ```sql
  SELECT percentage(count(*), WHERE numeric(status) >= 400 OR status >= '400') AS 'Error Rate (%)'
  FROM Log
  WHERE status IS NOT NULL AND service != 'falco'
  FACET environment, service
  TIMESERIES AUTO
  ```

### Panel 2.4: Service Health & Availability (/readyz Success Rate)
- **Type**: Billboard / Gauge
- **NRQL**:
  ```sql
  SELECT percentage(count(*), WHERE numeric(status) = 200 OR status = '200') AS 'Availability (%)'
  FROM Log
  WHERE path = '/readyz'
  FACET environment, service
  ```

### Panel 2.5: Database Connectivity Status
- **Type**: Table
- **NRQL**:
  ```sql
  SELECT count(*) AS 'Failed Probes'
  FROM Log
  WHERE path = '/readyz' AND (numeric(status) != 200 AND status != '200')
  FACET environment, service
  SINCE 1 hour ago
  ```

### Panel 2.6: Request Trace Search by Request ID
- **Type**: Table (Log Stream)
- **NRQL**:
  ```sql
  SELECT timestamp, environment, service, request_id, method, path, status, duration_ms, message
  FROM Log
  WHERE request_id IS NOT NULL
  LIMIT 50
  ```

---

## 3. Security Dashboard

Provides visibility into authentication failures, unauthorized access attempts, runtime threat alerts from Falco, and deployment integrity.

### Panel 3.1: Authentication & Authorization Failures (401 & 403)
- **Type**: Line Chart
- **NRQL**:
  ```sql
  SELECT count(*) AS 'Access Denials'
  FROM Log
  WHERE status IN (401, 403, '401', '403')
  FACET status, service, environment
  TIMESERIES AUTO
  ```

### Panel 3.2: Runtime Security Events by Priority (Falco)
- **Type**: Bar Chart / Area Chart
- **NRQL**:
  ```sql
  SELECT count(*) AS 'Security Alerts'
  FROM Log
  WHERE logtype = 'falco'
  FACET priority
  TIMESERIES AUTO
  ```

### Panel 3.3: Falco Detection Rules Triggered
- **Type**: Table
- **NRQL**:
  ```sql
  SELECT count(*) AS 'Occurrences',
         latest(output) AS 'Latest Alert Detail'
  FROM Log
  WHERE logtype = 'falco'
  FACET rule, priority
  SINCE 1 day ago
  ```

### Panel 3.4: Recent Suspicious Container Activity Feed
- **Type**: Table
- **NRQL**:
  ```sql
  SELECT timestamp, priority, rule, container_name, output
  FROM Log
  WHERE logtype = 'falco'
  ORDER BY timestamp DESC
  LIMIT 25
  ```

### Panel 3.5: Failed Deployment / Verification Monitoring
- **Type**: Table / Billboard
- **NRQL**:
  ```sql
  SELECT count(*) AS 'Deployment Errors'
  FROM Log
  WHERE message LIKE '%deploy%failed%' OR message LIKE '%verification failed%'
  SINCE 1 day ago
  ```
