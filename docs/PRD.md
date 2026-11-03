# PRODUCT REQUIREMENTS DOCUMENT (PRD)
# Football Club OS

**Version:** 1.0  
**Status:** Draft  
**Project Type:** Internal Football Club Management Platform  
**Development Approach:** DevSecOps  
**Repository Strategy:** Monorepo  
**Deployment Strategy:** Docker Compose  
**CI/CD Platform:** Travis CI  
**Container Registry:** GitHub Container Registry (GHCR)

---

# 1. Product Overview

## 1.1 Background

Football Club OS is an internal football club management platform designed to integrate various club operational activities into a centralized system.

In football club management, information about players, match performance, medical conditions, and contracts is often managed through separate systems or documents. This can make coordination between departments difficult and increase the risk of data inconsistencies.

Football Club OS is being developed to provide a platform that enables various stakeholders within the club organization to access and manage information according to their respective responsibilities and access privileges.

In addition to application development, this project adopts a DevSecOps approach to ensure that security is incorporated throughout the entire software development lifecycle, from source code management to application deployment.

## 1.2 Product Vision

To become an internal management platform that integrates football club operations through a centralized, secure, structured, and extensible system.

## 1.3 Product Objectives

1. Integrate the management of player, performance, match, medical, and contract data.
2. Provide access based on user roles and permissions.
3. Separate backend responsibilities according to business domains.
4. Implement an automated DevSecOps pipeline.
5. Integrate security scanning into source code and container images.
6. Ensure container image integrity through a Software Bill of Materials (SBOM) and image signing.
7. Implement a staging environment before promoting the application to production.
8. Provide monitoring and observability for the application and its infrastructure.

## 1.4 Target Users

- Club Director
- Team Coach
- Scout
- Medical Staff
- Player
- System Administrator

## 1.5 Project Scope

### In Scope

- Player Management
- Player Performance
- Match Management
- Medical & Fitness
- Contract Management
- Authentication and Role-Based Access Control
- API Gateway
- DevSecOps CI/CD Pipeline
- Containerization and Deployment
- Application Observability
- Runtime Security Monitoring

### Out of Scope

For the initial development phase, the system will not include:

- Ticketing and merchandise.
- Fan engagement and public portal.
- Native mobile application.
- AI-based player recommendation.
- Video analysis and computer vision.
- Automated payroll processing.
- Electronic signatures for contracts.
- Kubernetes orchestration.

---

# 2. User Roles and Permissions

The system uses Role-Based Access Control (RBAC) to restrict user access according to each user's responsibilities.

## 2.1 User Roles

| Role | Description |
|---|---|
| Admin | Manages system configuration and user accounts |
| Director | Oversees club operations and strategic information |
| Coach | Manages players, matches, and performance |
| Scout | Accesses player information for evaluation purposes |
| Medical | Manages medical and fitness information |
| Player | Accesses their own profile and performance information |

## 2.2 Permission Overview

| Module | Admin | Director | Coach | Scout | Medical | Player |
|---|---|---|---|---|---|---|
| Player Management | Full | Read | Manage | Read | Limited | Own profile |
| Player Performance | Full | Read | Manage | Read | Limited | Own data |
| Match Management | Full | Read | Manage | Read | Read | Read |
| Medical & Fitness | Full | Read* | Limited* | No | Manage | Own data* |
| Contract Management | Full | Manage | Limited | No | No | Own summary* |

\*Access is resolved by [ADR-0005](adr/0005-permission-matrix.md) under the club's deny-by-default policy. This table remains the product-level summary; the ADR defines the enforceable action-level permissions.

## 2.3 Authorization Requirements

- Every protected endpoint must validate authentication.
- Every operation must check the user's permissions.
- Frontend route guards must not be the sole security mechanism.
- Access to medical and contract data must be strictly restricted.
- The system must enforce the deny-by-default principle.

---

# 3. Functional Requirements

## 3.1 Player Management

**Description:** Manages basic information about players registered with the club.

### Features

- Create player profile.
- View player profile.
- Update player information.
- Archive player profile.
- Search and filter players.
- Manage player status.
- Upload, replace, and remove profile photo.

### Player Attributes

- Player ID
- Full Name
- Date of Birth
- Nationality
- Position
- Dominant Foot
- Height
- Weight
- Jersey Number
- Current Club Status
- Profile Photo

### Requirements

- Each player must have a unique identifier.
- Player data must be validated before being stored.
- Changes to important information must be auditable.
- Users may only perform operations permitted by their assigned permissions.

---

## 3.2 Player Performance

**Description:** Manages and displays player performance statistics.

### Features

- Create performance record.
- View performance history.
- Filter statistics by player.
- Filter statistics by match.
- Performance summary.

### Performance Attributes

- Player ID
- Match ID
- Minutes Played
- Goals
- Assists
- Passing Statistics
- Defensive Statistics
- Other approved performance metrics

### Requirements

- Each performance record must be associated with a player.
- Match ID can be used as a match reference.
- The system must validate player and match references.
- Performance data can be displayed by period or match.

---

## 3.3 Match Management

**Description:** Manages information about the club's matches.

### Features

- Create match.
- Update match information.
- View match history.
- Manage match results.
- Manage match status.
- Associate player performance with matches.

### Match Attributes

- Match ID
- Opponent
- Competition
- Match Date
- Venue
- Home/Away
- Match Status
- Final Score

### Requirements

- Each match must have a unique identifier.
- The system must validate match dates and statuses.
- Match results may only be updated by authorized users.
- Match data can be used by the Player Performance module.

---

## 3.4 Medical & Fitness

**Description:** Manages players' medical information and fitness conditions.

### Features

- Create medical record.
- Update medical record.
- View injury history.
- Manage rehabilitation status.
- Update fitness status.
- Track player availability.

### Medical Attributes

- Medical Record ID
- Player ID
- Injury Type
- Injury Date
- Diagnosis
- Rehabilitation Status
- Recovery Status
- Availability Status
- Medical Notes

### Requirements

- Medical information may only be accessed by users with specific permissions.
- Access to medical data must generate an audit event.
- Medical data must not be exposed through general Player Management endpoints.
- The system must protect medical data against unauthorized access.
- Medical data used for development and testing must be synthetic.
- Retention follows [ADR-0006](adr/0006-data-retention.md): retain and archive, with no automated purge until legal review.

---

## 3.5 Contract Management

**Description:** Manages player contract information.

### Features

- Create contract.
- Update contract.
- View contract details.
- Track contract duration.
- Track contract expiration.
- Manage contract status.
- Contract history.

### Contract Attributes

- Contract ID
- Player ID
- Start Date
- End Date
- Salary
- Contract Status
- Renewal Information

### Requirements

- Each contract must be associated with a player.
- Contract dates must be validated.
- Contract information may only be accessed by authorized roles.
- Contract changes must generate an audit event.
- The system will not handle payments or electronic signatures in the initial phase.
- Retention follows [ADR-0006](adr/0006-data-retention.md): retain and archive, with no automated purge until legal review.

---

# 4. Technical Architecture

## 4.1 Architecture Overview

Football Club OS uses a service-oriented backend approach, with five Go services separated according to business domains.

The frontend and backend are packaged as Docker containers and run using Docker Compose on Ubuntu Server.

### Architecture Components

| Component | Technology | Responsibility |
|---|---|---|
| Frontend | Angular | User interface |
| Web Server | Nginx | Serve frontend and reverse proxy |
| API Gateway | Kong | API routing and gateway policies |
| Identity Provider | clerk | Authentication and identity |
| Player Service | Go | Player management |
| Performance Service | Go | Player statistics |
| Match Service | Go | Match management |
| Medical Service | Go | Medical and fitness records |
| Contract Service | Go | Contract management |
| Database | PostgreSQL | Persistent relational data |
| Cache | Redis | Caching where required |
| Message Broker | NATS | Asynchronous communication where required |

## 4.2 Logical Architecture

```text
                    USERS
                      |
                      v
                CLOUDFLARE EDGE
                      |
                      v
                 UBUNTU SERVER
                      |
                 +-----------+
                 |   NGINX   |
                 +-----------+
                      |
                      v
                 +-----------+
                 |    KONG   |
                 | API GATEWAY|
                 +-----------+
                      |
           +-----------+-----------+
           |           |           |
           v           v           v
        PLAYER      MATCH      PERFORMANCE
        SERVICE     SERVICE      SERVICE
           |           |           |
           +-----------+-----------+
                      |
           +-----------+-----------+
           |                       |
           v                       v
      MEDICAL SERVICE        CONTRACT SERVICE
           |                       |
           +-----------+-----------+
                      |
                      v
                  POSTGRESQL

        Clerk: Identity and Authentication

        REDIS: Cache (when required)
        NATS: Asynchronous Messaging (when required)
```

Database ownership is defined in [ADR-0002](adr/0002-database-ownership.md) and service communication in [ADR-0004](adr/0004-service-communication.md). Services must not access another service's internal database tables.

## 4.3 Infrastructure

### Hardware

The initial deployment will use a personal computer as a home lab.

Hardware resources:

- CPU: Based on the available PC specifications.
- RAM: Allocated according to container requirements.
- Storage: SSD for the operating system, Docker images, and persistent application data.
- Network: Internet connection for Travis CI, GHCR, and Cloudflare.
- UPS: Recommended to maintain home lab availability.

The final specifications must be determined based on the number of containers, resource consumption, and load test results.

### Operating System

- Host OS: Ubuntu Server 24.04 LTS.
- Container Runtime: Docker Engine.
- Container Orchestration: Docker Compose.

### Network

- Cloudflare is used as the external edge/access layer.
- Internal container communication uses Docker networks.
- The database and message broker must not be exposed directly to the internet.
- The Kong Admin API may only be accessed from authorized administrative networks.
- The host firewall restricts incoming connections according to service requirements.

Example Docker network segmentation:

| Network | Subnet | Purpose |
|---|---|---|
| Edge | 172.28.10.0/24 | External-facing proxy |
| Frontend | 172.28.20.0/24 | Frontend connectivity |
| Backend | 172.28.30.0/24 | Internal backend communication |
| Data | 172.28.40.0/24 | Database and supporting infrastructure |

The subnets above are initial assumptions and must be checked to avoid conflicts with the host network, VPN, or other Docker networks.

---

# 5. DevSecOps CI/CD Architecture

## 5.1 Overview

The DevSecOps pipeline is used to automate code verification, security scanning, container image creation, image distribution, deployment, and application security testing.

The pipeline uses:

- GitHub
- Travis CI
- GitHub Container Registry
- Docker Compose
- Gitleaks
- Semgrep
- Trivy
- Syft
- Cosign
- OWASP ZAP

## 5.2 CI/CD Workflow

```text
               DEVELOPER
                  |
                  v
                GITHUB
                  |
                  v
               TRAVIS CI
                  |
           +-------+-------+
           |               |
           v               v
        GITLEAKS         SEMGREP
        Secrets           SAST
        Scanning
           |               |
           +-------+-------+
                  |
                  v
               UNIT TESTS
                  |
                  v
              DOCKER BUILD
                  |
                  v
                TRIVY
            Image Vulnerability
                Scanning
                  |
                  v
                SYFT
              SBOM Generation
                  |
                  v
                COSIGN
              Image Signing
                  |
                  v
                 GHCR
             Image Registry
                  |
                  v
            STAGING DEPLOYMENT
                  |
            Ubuntu Docker Host
                  |
              Docker Pull
                  |
              Docker Compose
                  |
                  v
              OWASP ZAP
              DAST Testing
                  |
              Security Gate
                  |
                  v
            PRODUCTION DEPLOY
```

## 5.3 Pipeline Stages

### Stage 1 — Source Code Management

**Tool:** GitHub

Requirements:

- Source code is stored in a single monorepo.
- Code changes follow a Git workflow.
- Pull requests are used for code review.
- The main branch serves as the primary integration branch.
- Release tags are used to identify versions promoted to production.

### Stage 2 — CI Execution

**Tool:** Travis CI

Travis CI is responsible for running the pipeline based on repository events.

Triggers:

- Pull request: verification and security checks.
- Push to main: verification, build, publish, staging, and DAST.
- Release tag: production deployment after promotion requirements are met.

Secure environment variables are used to store CI/CD credentials.

### Stage 3 — Secret Detection

**Tool:** Gitleaks

Requirements:

- Detect API keys.
- Detect passwords and tokens.
- Detect private keys.
- Stop the pipeline if valid secrets are detected according to the defined policy.

### Stage 4 — Static Application Security Testing

**Tool:** Semgrep

Requirements:

- Perform static source code analysis.
- Detect potentially vulnerable code patterns.
- Apply security rules to Go and TypeScript.
- Treat findings that meet the blocking policy as pipeline failures.

### Stage 5 — Build and Containerization

**Tool:** Docker

Requirements:

- The frontend and backend are built as container images.
- Each service has its own Dockerfile.
- Images are tagged using the Git commit SHA.
- Builds must be reproducible to the extent possible.
- Containers run with minimum privileges.

### Stage 6 — Container Vulnerability Scanning

**Tool:** Trivy

Requirements:

- Scan container images.
- Detect vulnerabilities in OS packages and application dependencies.
- Report vulnerability severity.
- Block image publication according to the defined severity threshold.

### Stage 7 — SBOM Generation

**Tool:** Syft

Requirements:

- Generate a Software Bill of Materials.
- Identify components and dependencies within the image.
- Generate the SBOM in CycloneDX or SPDX format.
- Store the SBOM as a build artifact.

### Stage 8 — Container Image Signing

**Tool:** Cosign

Requirements:

- Sign container images.
- Use a configured signing key or keyless mechanism.
- The deployment host verifies image signatures.
- Images that fail verification must not be run.

### Stage 9 — Container Image Registry

**Tool:** GitHub Container Registry (GHCR)

Requirements:

- Store build output images.
- Use the commit SHA as an immutable deployment identifier.
- CI has credentials to push images.
- The Ubuntu deployment host uses read-only credentials to pull images.

### Stage 10 — Staging Deployment

**Tools:** Ubuntu Server, Docker Compose, SSH

Requirements:

- Travis triggers deployment through SSH.
- Ubuntu pulls images from GHCR.
- Images are verified using Cosign.
- Docker Compose starts or updates containers.
- Staging uses separate environment variables and persistent volumes.
- Deployment must include health checks.

### Stage 11 — Dynamic Application Security Testing

**Tool:** OWASP ZAP

Requirements:

- Perform DAST against the staging environment.
- Test reachable application endpoints.
- Identify potential vulnerabilities in the running application.
- Store scan results as reports.
- Use a passive baseline scan as the initial stage.

Active scanning may only be performed against authorized environments and within a defined scope.

### Stage 12 — Production Deployment

Requirements:

- Deployment is performed only after release conditions are met.
- Use the same image artifacts that have been tested in staging.
- Verify image signatures before deployment.
- Perform health checks after deployment.
- Provide a rollback procedure.

---

# 6. Security Requirements

## 6.1 Application Security

- OIDC authentication using clerk.
- Backend RBAC.
- Input validation.
- Secure error handling.
- Protection against SQL injection.
- Secure session and token handling.
- TLS for external communication.
- Audit logging.

## 6.2 Infrastructure Security

- Firewall on the Ubuntu host.
- Docker network segmentation.
- The database must not be exposed to public networks.
- Redis and NATS must not be exposed to public networks.
- The Kong Admin API must be restricted.
- Containers use non-root users where possible.
- Secrets must not be stored in source code.
- SSH uses key-based authentication.
- Deployment accounts have minimum required permissions.

## 6.3 Supply Chain Security

| Control | Tool |
|---|---|
| Secret Detection | Gitleaks |
| SAST | Semgrep |
| Image Vulnerability Scanning | Trivy |
| SBOM Generation | Syft |
| Image Signing | Cosign |
| Image Registry | GHCR |
| Dynamic Testing | OWASP ZAP |

## 6.4 Runtime Security

**Tool:** Falco

Falco is used to detect suspicious activity at runtime within containers and on the host.

Examples:

- Unexpected shell execution.
- Suspicious process execution.
- Unexpected file access.
- Privilege escalation indicators.
- Abnormal container behavior.

Falco is deployed as a runtime security component on the monitored Ubuntu host. Its event source, driver, and permission configuration must be adjusted to the host runtime.

---

# 7. Observability

## 7.1 Objective

Observability is used to monitor application conditions, service performance, and infrastructure.

## 7.2 Technology Stack

| Tool | Responsibility |
|---|---|
| NewRelic | Metrics collection |
| NewRelic | Dashboard and visualization |
| NewRelic | Log aggregation |
| NewRelic | Telemetry collection and processing |
| Falco | Runtime security events |

## 7.3 Monitoring Requirements

### Infrastructure Monitoring

- CPU utilization.
- Memory utilization.
- Disk utilization.
- Container status.
- Network traffic.

### Application Monitoring

- HTTP request count.
- Response time.
- HTTP error rate.
- Service availability.
- Database connectivity.

### Security Monitoring

- Authentication failures.
- Authorization failures.
- Suspicious runtime events.
- Vulnerability scan results.
- Deployment and image verification failures.

## 7.4 Logging Requirements

- Use structured logging.
- Include request/correlation IDs.
- Do not log passwords, access tokens, or private keys.
- Restrict access to sensitive logs.
- Define a retention policy.

---

# 8. Non-Functional Requirements

## 8.1 Performance

- API response time must be measurable.
- The system must handle concurrent requests according to home lab capacity.
- Database queries must be optimized.
- Load testing must be performed before final performance targets are established.

## 8.2 Availability

- Containers use restart policies.
- Services have health checks.
- The database uses a persistent volume.
- Backup and restore procedures are available.
- Deployment rollback procedures are available.

## 8.3 Scalability

- Backend services have clearly defined domain responsibilities.
- Containers can be updated independently.
- Supporting components can be scaled according to requirements.
- The initial architecture does not assume high availability because deployment uses a single VM.

## 8.4 Maintainability

- Source code is organized in a monorepo.
- API contracts are documented.
- Database migrations are managed through version control.
- Environment configuration is separated from source code.
- The CI/CD pipeline is documented.

## 8.5 Privacy

- Medical and contract information is classified as restricted data.
- Access follows the principle of least privilege.
- Synthetic data is used for development and demonstrations.
- Access to sensitive data is audited.

---

# 9. Testing Strategy

| Testing Type | Purpose | Tools |
|---|---|---|
| Unit Testing | Test business logic | Go Testing, frontend test runner |
| Integration Testing | Test service and database integration | Go Testing |
| API Testing | Validate endpoints | Postman or automated API tests |
| SAST | Source code security analysis | Semgrep |
| Secret Scanning | Detect secrets | Gitleaks |
| Container Scanning | Vulnerability scanning | Trivy |
| DAST | Test the running application | OWASP ZAP |
| Deployment Testing | Verify deployment functionality | Docker Compose |
| Runtime Security | Detect suspicious activity | Falco |
| Load Testing | Measure performance | Tool to be determined by the team |

## 9.1 Testing Acceptance

- All critical unit tests must pass.
- APIs must validate invalid input.
- Users without the required permissions must not be able to access protected endpoints.
- Security scanning must meet the release policy.
- Images must be successfully verified using Cosign.
- Staging deployment must succeed and pass health checks.
- The ZAP report must satisfy the defined security gate.
- Production deployment must use a previously tested artifact.

---

# 10. Project Milestones

## Milestone 1 — Project Foundation

- Repository initialization.
- Monorepo structure.
- Angular project setup.
- Go service initialization.
- Dockerfile creation.
- Docker Compose baseline.

**Deliverable:** Initial application environment.

## Milestone 2 — Core Application Development

- Player Management.
- Match Management.
- Player Performance.
- Medical & Fitness.
- Contract Management.
- Database integration.
- API Gateway integration.

**Deliverable:** Functional backend and frontend modules.

## Milestone 3 — Authentication and Authorization

- clerk integration.
- OIDC implementation.
- RBAC.
- Protected API endpoints.
- Audit logging.

**Deliverable:** Secured application access.

## Milestone 4 — DevSecOps Pipeline

- GitHub integration.
- Travis CI configuration.
- Gitleaks.
- Semgrep.
- Docker build.
- Trivy.
- Syft.
- Cosign.
- GHCR integration.

**Deliverable:** Automated CI and secure image publishing.

## Milestone 5 — Deployment and DAST

- Ubuntu deployment setup.
- Docker Compose deployment.
- Staging environment.
- Pull-based deployment.
- Cosign verification.
- OWASP ZAP integration.
- Production release workflow.

**Deliverable:** Automated staging-to-production deployment.

## Milestone 6 — Observability and Runtime Security

- NewRelic
- Alerting and dashboards.

**Deliverable:** Application and infrastructure monitoring.

## Milestone 7 — Final Validation

- Integration testing.
- Security validation.
- Load testing.
- Backup and restore validation.
- Deployment rollback testing.
- Documentation.

**Deliverable:** Final project release.

---

# 11. Risks and Mitigation

| Risk | Impact | Mitigation |
|---|---|---|
| Limited home lab resources | Container instability | Resource monitoring and capacity planning |
| CI/CD credential leakage | Unauthorized access | Travis secure variables and least privilege |
| Vulnerable dependencies | Application compromise | Trivy and dependency updates |
| Unauthorized medical access | Sensitive data exposure | Backend RBAC and audit logging |
| Image tampering | Deployment of untrusted artifacts | Cosign signature verification |
| Staging deployment failure | Release delay | Health checks and rollback |
| Inconsistent staging and production | Deployment defects | Promote identical immutable images |
| Docker network misconfiguration | Unauthorized internal access | Network segmentation and firewall |
| Database failure | Data loss | Persistent storage and backups |
| Single VM failure | Full platform downtime | Documented recovery procedure |
| CI pipeline failure | Delayed delivery | Pipeline logs, retry strategy, and troubleshooting documentation |

---

# 12. Success Criteria

Football Club OS is considered successfully implemented when:

1. All five core business modules are functional.
2. Authentication and RBAC are enforced.
3. Protected endpoints reject unauthorized requests.
4. All application components can be deployed using Docker Compose.
5. Travis CI successfully executes the required verification stages.
6. Gitleaks and Semgrep are integrated into the pipeline.
7. Container images are scanned using Trivy.
8. SBOM artifacts are generated using Syft.
9. Container images are signed using Cosign.
10. Images are published to GHCR.
11. Ubuntu successfully pulls and verifies images.
12. Staging deployment is automated.
13. OWASP ZAP performs security testing against staging.
14. Production deployment is restricted to approved release conditions.
15. Monitoring and runtime security components are operational.

---

# 13. Open Decisions

The following details must be confirmed before implementation is considered complete:

- Final tables and migrations for each service (Milestone 2; conventions in [ADR-0007](adr/0007-schema-conventions.md)).
- Final medical and contract retention periods (legal/privacy review; interim policy in [ADR-0006](adr/0006-data-retention.md)).
- Exact resource allocation for the Ubuntu VM ([VERIFY]; measure per [host sizing](operations/host-sizing.md)).
- Numeric performance and availability targets ([VERIFY]; measure per [performance baseline](operations/performance-baseline.md)).

The following decisions are resolved by approved ADRs and runbooks:

- Monorepo layout and Go module strategy — [ADR-0001](adr/0001-monorepo-layout.md).
- Database ownership — [ADR-0002](adr/0002-database-ownership.md).
- API versioning — [ADR-0003](adr/0003-api-versioning.md).
- Service communication and no initial Redis/NATS use — [ADR-0004](adr/0004-service-communication.md).
- Permission matrix — [ADR-0005](adr/0005-permission-matrix.md).
- Medical and contract retention interim policy — [ADR-0006](adr/0006-data-retention.md).
- Schema conventions — [ADR-0007](adr/0007-schema-conventions.md).
- Backup retention and recovery objectives — [backup and restore](operations/backup-restore.md).
- Production release approval — [release process](operations/release-process.md).

Do not reopen a resolved decision silently; supersede it with a new ADR.

---

# 14. Definition of Done

A feature or module is considered complete when:

- Functional requirements are implemented.
- API contracts and data models are documented.
- Backend authorization and validation are implemented.
- Relevant tests pass.
- Security scanning requirements are satisfied.
- Logging and monitoring are integrated where applicable.
- Frontend states are handled appropriately.
- Docker deployment configuration is updated.
- Technical documentation is updated.
- No unresolved critical security issue is introduced.

---

**End of Document**  
**Football Club OS — Product Requirements Document v1.0**
