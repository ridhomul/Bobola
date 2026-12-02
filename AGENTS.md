# AGENTS.md --- Football Club OS

## 1. Purpose of This File

This file defines the working rules for AI coding agents and human
contributors working in the **Football Club OS** repository.

Football Club OS is an internal football-club management platform. It
centralizes player information, player performance, matches, medical and
fitness records, and player contracts. The project uses a monorepo, a
service-oriented Go backend, an Angular frontend, Docker Compose, and a
DevSecOps delivery approach.

**The Product Requirements Document (PRD) is the primary product source
of truth.** Follow the requirements in the repository's current PRD. If
this file and the PRD conflict, follow the PRD for product scope and
requirements, and flag the conflict rather than silently choosing an
interpretation.

Do not assume that a feature, integration, permission, schema, or
infrastructure decision exists merely because it would be common in
another project.

## 2. Agent Operating Principles

Before changing code:

1.  Inspect the repository structure, existing implementation,
    configuration, and documentation.
2.  Read the relevant PRD sections and any module-specific
    documentation.
3.  Identify the affected services, API contracts, database ownership,
    frontend routes, tests, and deployment configuration.
4.  Prefer the smallest change that satisfies the request.
5.  Preserve established project conventions unless they conflict with
    an explicit requirement or create a security issue.
6.  Explain important assumptions and unresolved decisions.

When implementing a task:

-   Make changes only within the requested scope.
-   Do not replace working implementations or restructure the monorepo
    without a clear need.
-   Do not add dependencies, services, infrastructure, or external
    integrations without justification.
-   Do not invent product requirements, user roles, permission grants,
    business rules, or data fields.
-   Do not silently change API contracts or database behavior.
-   Keep changes understandable, testable, and documented.
-   If a requirement is ambiguous and the ambiguity affects security,
    data integrity, or architecture, ask for clarification before making
    an irreversible decision. Otherwise, choose the least surprising
    reversible implementation and document the assumption.

After implementing a task:

1.  Run the relevant formatting, linting, tests, and build checks
    available in the repository.
2.  Review the diff for accidental changes, secrets, debug code, and
    unrelated modifications.
3.  Update relevant documentation, API specifications, migrations, and
    deployment files.
4.  Report what changed, what was tested, test results, and any
    remaining risks or decisions.

Never claim that a test, scan, build, deployment, or verification passed
unless it was actually run and its result was observed.

## 3. Product Scope

### 3.1 In-Scope Modules

Implement and maintain these product areas:

-   **Player Management:** create, view, update, archive, search,
    filter, and manage player status.
-   **Player Performance:** create and view performance records, filter
    by player or match, and provide performance summaries.
-   **Match Management:** create and update matches, view match history,
    manage results and status, and associate player performance with
    matches.
-   **Medical & Fitness:** manage medical records, injury history,
    rehabilitation, recovery, fitness, and player availability.
-   **Contract Management:** manage contract details, duration,
    expiration, status, renewal information, and contract history.
-   **Identity and Access:** authentication and backend-enforced
    role-based access control (RBAC).
-   **Platform capabilities:** API gateway, containerization, CI/CD,
    observability, and runtime security.

### 3.2 Out of Scope

Do not implement these as part of the initial product unless the product
owner explicitly changes the scope:

-   Ticketing or merchandise.
-   Fan engagement or a public portal.
-   Native mobile applications.
-   AI-based player recommendations.
-   Video analysis or computer vision.
-   Automated payroll processing.
-   Electronic contract signatures.
-   Kubernetes orchestration.

Do not introduce these capabilities indirectly as dependencies of an
unrelated feature.

### 3.3 Product Users and Roles

The PRD identifies the following roles:

-   Admin
-   Director
-   Coach
-   Scout
-   Medical
-   Player

The permission matrix in the PRD is a starting point, not permission to
broaden access. Some permissions are explicitly marked as dependent on
club privacy policy. Enforce **deny by default** and do not infer access
from frontend visibility.

## 4. Technology Stack

Use the technologies specified by the PRD unless an approved project
decision changes them.

  -----------------------------------------------------------------------
  Area                    Technology              Intended responsibility
  ----------------------- ----------------------- -----------------------
  Frontend                Angular                 User interface

  Web server / reverse    Nginx                   Serve frontend and
  proxy                                           proxy requests

  API gateway             Kong                    API routing and gateway
                                                  policies

  Identity provider       Clerk                Identity and OIDC
                                                  authentication

  Backend services        Go                      Domain-specific
                                                  business logic

  Relational database     PostgreSQL              Persistent relational
                                                  data

  Cache                   Redis                   Caching when required

  Message broker          NATS                    Asynchronous
                                                  communication when
                                                  required

  Host operating system   Ubuntu Server 24.04 LTS Deployment host

  Container runtime       Docker Engine           Container execution

  Container orchestration Docker Compose          Multi-container
                                                  deployment

  Source control          GitHub                  Monorepo and pull
                                                  requests

  CI/CD                   Travis CI               Automated verification
                                                  and delivery

  Container registry      GitHub Container        Container image storage
                          Registry (GHCR)         

  Edge layer              Cloudflare              External edge/access
                                                  layer

  Secret scanning         Gitleaks                Detect committed
                                                  secrets

  SAST                    Semgrep                 Static application
                                                  security testing

  Image scanning          Trivy                   Container and
                                                  dependency
                                                  vulnerability scanning

  SBOM                    Syft                    Software Bill of
                                                  Materials generation

  Image signing           Cosign                  Container image signing
                                                  and verification

  DAST                    OWASP ZAP               Dynamic testing against
                                                  authorized staging
                                                  targets

  Runtime security        Falco                   Runtime and
                                                  host/container threat
                                                  detection

  Metrics                 New Relic               Metrics collection

  Dashboards              New Relic               Metrics visualization

  Log aggregation         New Relic               Centralized logs

  Telemetry               New Relic               Telemetry collection
                                                  and processing
  -----------------------------------------------------------------------

PRD §7.2 and Milestone 6 both specify New Relic for all four
responsibilities. Run only New Relic; do not add a parallel
Prometheus/Grafana/Loki/OpenTelemetry stack.

Do not add Redis or NATS to a feature path unless there is a defined use
case. The PRD explicitly leaves their exact use cases open.

## 5. Monorepo and Architecture Rules

The repository is a monorepo. The directory structure and Go module
strategy are defined in `docs/adr/0001-monorepo-layout.md`.

-   Inspect the existing repository before proposing or creating
    directories.
-   Follow the layout in ADR-0001; do not add top-level directories
    without an approved decision.
-   Keep the Angular frontend, shared infrastructure/configuration,
    documentation, and Go services clearly organized.
-   The backend consists of five domain services:
    -   Player Service
    -   Performance Service
    -   Match Service
    -   Medical Service
    -   Contract Service
-   Keep each service's business logic within its domain boundary.
-   Do not let one service directly read or modify another service's
    internal database tables.
-   Use documented APIs or an explicitly designed messaging contract for
    cross-service communication.
-   PostgreSQL is one instance with one database per service
    (`docs/adr/0002-database-ownership.md`). Services must not query
    another service's database.
-   Service-to-service calls use internal HTTP
    (`docs/adr/0004-service-communication.md`). NATS and Redis stay out
    until an approved ADR defines a use case.
-   Keep API Gateway responsibilities separate from domain business
    logic.
-   Keep authentication/identity responsibilities in Clerk; enforce
    application authorization in backend services.

### 5.1 Architecture Changes

Before introducing or changing a service boundary, database ownership
model, network boundary, or inter-service communication pattern:

1.  Describe the current behavior.
2.  Explain the problem the change solves.
3.  Identify affected services and data.
4.  Consider security, operational complexity, and deployment impact.
5.  Update the relevant architecture documentation and decision record
    if the repository uses ADRs.
6.  Do not present an unresolved proposal as an established project
    decision.

## 6. Domain and Data Rules

Use the PRD's domain attributes as the baseline. Do not add fields or
business rules without a requirement or an explicitly documented
decision.

### 6.1 Player Management

The PRD identifies these player attributes:

-   Player ID
-   Full Name
-   Date of Birth
-   Nationality
-   Position
-   Dominant Foot
-   Height
-   Weight
-   Jersey Number
-   Current Club Status
-   Profile Photo

Requirements:

-   Every player must have a unique identifier.
-   Validate data before persistence.
-   Restrict create, update, archive, and read operations according to
    backend permissions.
-   Important changes must be auditable.
-   Prefer archiving over destructive deletion when implementing the
    PRD's archive behavior.

### 6.2 Player Performance

The PRD identifies:

-   Player ID
-   Match ID
-   Minutes Played
-   Goals
-   Assists
-   Passing Statistics
-   Defensive Statistics
-   Other approved performance metrics

Requirements:

-   Every performance record must reference a valid player.
-   A supplied Match ID must reference a valid match.
-   Validate references and values before persistence.
-   Support filtering by player, match, and period where the feature
    requires it.
-   Do not invent statistical definitions or calculations for
    unspecified metrics.

### 6.3 Match Management

The PRD identifies:

-   Match ID
-   Opponent
-   Competition
-   Match Date
-   Venue
-   Home/Away
-   Match Status
-   Final Score

Requirements:

-   Every match must have a unique identifier.
-   Validate match dates and status transitions.
-   Only authorized users may update results.
-   Keep match references consistent with Player Performance.
-   Do not invent competition formats or match-state workflows that are
    not specified.

### 6.4 Medical & Fitness

The PRD identifies:

-   Medical Record ID
-   Player ID
-   Injury Type
-   Injury Date
-   Diagnosis
-   Rehabilitation Status
-   Recovery Status
-   Availability Status
-   Medical Notes

This is sensitive information. Apply strict authorization, audit access,
and avoid exposing medical fields through general Player Management
endpoints.

-   Only users with explicit medical-data permission may access the
    relevant records.
-   Every access to medical data must generate an audit event.
-   Use synthetic data in development, testing, and demonstrations.
-   Do not include medical details in general application logs,
    analytics, error messages, or unrelated API responses.
-   Do not assume that Director, Coach, or Player access marked with an
    asterisk in the PRD is automatically enabled. It requires an
    explicit club privacy/permission decision.

### 6.5 Contract Management

The PRD identifies:

-   Contract ID
-   Player ID
-   Start Date
-   End Date
-   Salary
-   Contract Status
-   Renewal Information

Requirements:

-   Every contract must reference a valid player.
-   Validate contract dates and status.
-   Restrict contract details to authorized roles.
-   Audit contract changes.
-   Do not implement payroll processing or electronic signatures in the
    initial scope.
-   Do not expose salary or other restricted contract details through
    general player endpoints.

### 6.6 Database and Migrations

-   Use version-controlled database migrations; do not rely on
    undocumented manual schema changes.
-   Preserve referential integrity and appropriate constraints.
-   Use transactions when a business operation requires atomic changes.
-   Avoid destructive migrations unless explicitly approved and
    accompanied by a safe migration plan.
-   PostgreSQL is one instance with one database per service
    (`docs/adr/0002-database-ownership.md`); the schema inside each
    database remains open.
-   Do not put credentials or production data in migrations, fixtures,
    tests, or source control.
-   Use synthetic records for tests and local development, especially
    for medical and contract data.

## 7. API and Backend Guidelines

-   Implement backend APIs in Go, following the patterns already
    established in the relevant service.
-   Keep handlers/controllers thin; place business rules in testable
    domain or service-layer code.
-   Validate request payloads at the API boundary and enforce domain
    invariants before persistence.
-   Return consistent HTTP status codes and a consistent error response
    format. Follow an existing repository convention if one exists.
-   Do not expose stack traces, SQL errors, secrets, internal hostnames,
    or sensitive record contents to clients.
-   Ensure every protected endpoint authenticates the caller and checks
    the required permission server-side.
-   Do not rely on Angular route guards or hidden UI controls for
    authorization.
-   Document API contracts and update them when request/response
    behavior changes.
-   Avoid breaking changes. If a breaking change is necessary, document
    the migration and update all known consumers.
-   Apply pagination and bounded filtering to list endpoints where
    appropriate; do not return unbounded collections by default.
-   Use request/correlation IDs where supported by the project's logging
    and observability setup.

API versioning is defined in `docs/adr/0003-api-versioning.md`, the canonical
error schema in `docs/adr/0009-error-schema.md`, and transport conventions in
`docs/api-conventions.md`. Follow these decisions; otherwise propose and
document a convention rather than silently treating one as approved.

## 8. Authentication, Authorization, and Privacy

Security requirements apply to every layer, not only the UI.

-   Use Clerk and OIDC for authentication as specified by the PRD.
-   Validate authentication and authorization on every protected backend
    operation.
-   Apply least privilege and deny by default.
-   Treat the PRD's role matrix as a baseline; resolve all asterisked
    permissions before enabling them.
-   Separate authentication (who the user is) from authorization (what
    the user may do).
-   Do not trust role or permission values supplied by the client.
-   Protect access and refresh tokens; never log them.
-   Use TLS for external communication.
-   Validate and normalize user input; use parameterized database
    operations.
-   Use secure session and token handling consistent with the chosen
    OIDC flow.
-   Generate audit events for important player changes, medical record
    access, and contract changes.
-   Keep audit records protected against unauthorized modification.
-   Do not log passwords, access tokens, private keys, medical notes,
    salary, or unnecessary personal data.
-   Use synthetic data for development, testing, and demos. Real player
    identity data is permitted in staging and production only, under
    `docs/adr/0018-real-player-data-import-and-demo.md`.

When a permission is unclear, deny access until the product owner
confirms the policy.

## 9. Angular Frontend Guidelines

-   Use the Angular version and project conventions already present in
    the repository. Do not upgrade major versions as part of an
    unrelated feature.
-   Keep components focused and reusable; separate presentation concerns
    from data access and business logic.
-   Reuse established services, routing patterns, forms, and UI
    components.
-   Handle loading, empty, success, validation-error,
    authorization-error, and general-error states.
-   Validate forms for usability, but treat backend validation as
    authoritative.
-   Use route guards to improve navigation experience, never as the only
    security boundary.
-   Do not store secrets or long-lived credentials in frontend source
    code.
-   Do not expose restricted medical or contract data in the DOM,
    browser storage, or client logs when the user is not authorized.
-   Make layouts usable on common desktop and tablet viewport sizes; the
    PRD does not specify a detailed design system, so follow the
    existing UI conventions.
-   Add or update frontend tests for meaningful behavior changes.

## 10. Docker and Deployment Guidelines

-   Use Dockerfiles for the frontend and each backend service as
    required by the PRD.
-   Prefer reproducible builds, pinned or controlled dependency
    versions, and minimal runtime images where practical.
-   Run containers as non-root users where possible.
-   Do not bake secrets or environment-specific configuration into
    images.
-   Use environment variables or the repository's approved
    secret-management mechanism for deployment configuration.
-   Use Docker Compose for local, staging, and production deployment as
    appropriate.
-   Keep staging and production environment variables, networks, and
    persistent volumes separate.
-   Add meaningful container health checks.
-   Use persistent storage for PostgreSQL and any other stateful
    component.
-   Apply restart policies thoughtfully; restart policies do not replace
    health checks or monitoring.
-   Do not expose PostgreSQL, Redis, NATS, or Kong Admin API directly to
    the public internet.
-   Restrict published ports to those required by the architecture.
-   Verify Docker subnet ranges do not conflict with host, VPN, or other
    Docker networks before deployment.
-   Document backup, restore, rollback, and recovery procedures. See
    `docs/operations/backup-restore.md` and
    `docs/operations/release-process.md`.
-   Do not introduce Kubernetes; it is explicitly out of scope.

The initial deployment target is an Ubuntu Server 24.04 LTS home lab on
a single host. Do not assume high availability or multi-host
orchestration.

## 11. DevSecOps and CI/CD Rules

The CI/CD platform is Travis CI, the source repository is GitHub, and
the image registry is GHCR.

Follow the PRD's intended workflow:

  -----------------------------------------------------------------------
  Trigger                             Expected pipeline behavior
  ----------------------------------- -----------------------------------
  Pull request                        Verification and security checks

  Push to `main`                      Verification, build, publish,
                                      staging deployment, and DAST

  Release tag                         Production deployment only after
                                      release conditions are satisfied
  -----------------------------------------------------------------------

Required pipeline controls:

1.  **Gitleaks:** detect secrets; fail the pipeline for findings that
    meet the configured blocking policy.
2.  **Semgrep:** run SAST using rules relevant to Go and TypeScript;
    enforce the configured blocking policy.
3.  **Tests:** run required unit and integration tests.
4.  **Docker build:** build the required frontend and backend images.
5.  **Trivy:** scan images and dependencies; apply an explicitly
    configured severity threshold.
6.  **Syft:** generate an SBOM in CycloneDX or SPDX format and retain it
    as a build artifact.
7.  **Cosign:** sign images and verify signatures before deployment.
8.  **GHCR:** publish images with the Git commit SHA as an immutable
    deployment identifier.
9.  **Staging:** deploy to the Ubuntu host using the approved SSH
    workflow and separate staging configuration.
10. **OWASP ZAP:** run the approved passive baseline scan against the
    staging environment and retain the report.
11. **Production:** promote the same immutable image artifact that
    passed staging; verify its signature and perform post-deployment
    health checks.

Additional rules:

-   Store CI credentials in Travis secure environment variables or
    another approved secret mechanism.
-   Never commit CI tokens, SSH private keys, signing keys, passwords,
    or registry credentials.
-   Use least-privilege credentials. The deployment host should use
    read-only GHCR credentials for pulling images.
-   Do not bypass failed security gates without explicit approval and a
    documented exception.
-   Do not run active ZAP scans against production or any target outside
    the explicitly authorized scope.
-   Do not rebuild a different image for production after staging
    validation. Promote the tested artifact.
-   Keep rollback procedures available and documented; see
    `docs/operations/release-process.md`.
-   Do not claim that an image is trusted merely because it exists in
    GHCR; verify its signature and provenance according to the
    configured policy.

## 12. Observability and Runtime Security

Use the PRD's observability stack:

-   NewRelic for metrics.
-   NewRelic for dashboards.
-   NewRelic for log aggregation.
-   NewRelic for telemetry collection and processing.
-   Falco for runtime security events.

Monitor, where applicable:

-   Host CPU, memory, disk, container state, and network traffic.
-   HTTP request count, response time, error rate, service availability,
    and database connectivity.
-   Authentication and authorization failures.
-   Vulnerability scan results and image verification failures.
-   Suspicious runtime activity and deployment failures.

Logging rules:

-   Use structured logs.
-   Include request/correlation IDs where available.
-   Never log passwords, tokens, private keys, or unnecessary sensitive
    medical/contract information.
-   Restrict access to sensitive logs.
-   Define and follow a retention policy once approved.
-   Avoid logging full request bodies by default.

Falco configuration must account for the actual Ubuntu host, Docker
runtime, event source, driver, and required permissions. Do not assume a
Falco deployment is effective merely because its container is running.

## 13. Testing and Quality

Use the testing tools and categories identified in the PRD:

  Test type               Expected purpose
  ----------------------- ----------------------------------------------------------
  Go unit tests           Verify backend business logic
  Frontend tests          Verify Angular behavior
  Integration tests       Verify service and database interactions
  API tests               Verify endpoint contracts, validation, and authorization
  Gitleaks                Detect committed secrets
  Semgrep                 Detect insecure source patterns
  Trivy                   Detect image/dependency vulnerabilities
  OWASP ZAP               Test the authorized running staging application
  Docker Compose checks   Validate deployment behavior
  Falco                   Validate runtime security monitoring
  Load tests              Measure performance against agreed targets

For a feature, add tests for relevant success paths, invalid input,
missing resources, and authorization boundaries. For sensitive modules,
explicitly test that unauthorized roles cannot read or mutate protected
records.

Do not invent numeric performance or availability targets. The PRD says
these targets must be established after capacity and load testing.

Before marking work complete:

-   Relevant tests pass.
-   API input validation and authorization are covered.
-   Migrations are tested where applicable.
-   Frontend states are handled.
-   Relevant security checks pass or have documented approved
    exceptions.
-   Docker Compose configuration remains valid.
-   Documentation is updated.
-   No unresolved critical security issue is introduced.

## 14. Code Quality and Style

-   Follow idiomatic Go and the existing Go formatting/linting
    configuration.
-   Run `gofmt` on changed Go files.
-   Follow the existing Angular/TypeScript lint and formatting
    configuration.
-   Use clear, domain-oriented names.
-   Keep functions and components focused.
-   Avoid unnecessary abstractions and speculative generalization.
-   Handle errors explicitly; do not silently discard errors.
-   Avoid global mutable state unless the existing architecture requires
    it and the trade-off is documented.
-   Add comments to explain non-obvious decisions, not to restate the
    code.
-   Keep configuration separate from business logic.
-   Remove temporary debugging output before submitting changes.
-   Do not disable linters or tests merely to make a pipeline pass.

If the repository already defines formatting, linting, naming, or commit
conventions, those conventions take precedence over generic preferences
in this section.

## 15. Documentation Expectations

Update documentation when a change affects:

-   Product behavior or user permissions.
-   API request/response contracts.
-   Database schema or migrations.
-   Service boundaries or communication.
-   Environment variables or secrets configuration.
-   Docker Compose services, ports, volumes, or networks.
-   CI/CD stages or release conditions.
-   Security controls, audit events, or data handling.
-   Monitoring, alerting, backup, restore, or rollback.

Document required environment variables with their purpose and whether
they are required, but never include real secret values.

Use architecture decision records (ADRs) if the repository adopts them.
Record material decisions such as database ownership, API versioning,
service communication, and permission policy.

## 16. Open Decisions --- Do Not Guess

The PRD leaves these items unresolved:

-   Final tables for each service (Milestone 2; conventions in ADR-0007 and
    ADR-0010).
-   Final medical and contract retention periods (legal/privacy review;
    interim policy in ADR-0006).
-   Ubuntu VM resource allocation (`[VERIFY]`; measure the Compose
    baseline per `docs/operations/host-sizing.md`).
-   Numeric performance and availability targets (`[VERIFY]`; measure per
    `docs/operations/performance-baseline.md`).

Resolved by approved ADRs and runbooks:

-   Monorepo layout and Go module strategy ---
    `docs/adr/0001-monorepo-layout.md`.
-   Database ownership --- `docs/adr/0002-database-ownership.md`.
-   API versioning --- `docs/adr/0003-api-versioning.md`.
-   Service communication and no initial Redis/NATS use ---
    `docs/adr/0004-service-communication.md`.
-   Permission matrix --- `docs/adr/0005-permission-matrix.md`.
-   Medical and contract retention interim policy ---
    `docs/adr/0006-data-retention.md`.
-   Schema conventions --- `docs/adr/0007-schema-conventions.md`.
-   Kong DB-less mode --- `docs/adr/0008-kong-dbless.md`.
-   Canonical API error schema --- `docs/adr/0009-error-schema.md`.
-   Database migrations --- `docs/adr/0010-migrations.md`.
-   Player and Match domain values ---
    `docs/adr/0011-player-match-domain-values.md`.
-   M3 authorization and audit seam ---
    `docs/adr/0012-m3-auth-audit-seam.md`.
-   Profile photo upload and storage ---
    `docs/adr/0013-profile-photo-storage.md`.
-   Backup retention and recovery objectives ---
    `docs/operations/backup-restore.md`.
-   Production release approval ---
    `docs/operations/release-process.md`.

Do not reopen a resolved decision silently. Supersede it with a new ADR.

When a task depends on one of these decisions:

1.  Check whether the repository already contains an approved decision.
2.  If not, identify the options and consequences.
3.  Ask the project owner when the choice materially affects security,
    privacy, data integrity, or architecture.
4.  If a temporary implementation is unavoidable, keep it reversible and
    label the assumption in code or documentation.

## 17. Definition of Done

A feature or module is done only when all applicable items are
satisfied:

-   [ ] Functional requirements are implemented.
-   [ ] API contract and data model are documented.
-   [ ] Backend authorization and validation are implemented.
-   [ ] Relevant tests pass.
-   [ ] Security scanning requirements are satisfied.
-   [ ] Logging and monitoring are integrated where applicable.
-   [ ] Frontend states are handled appropriately.
-   [ ] Docker deployment configuration is updated where necessary.
-   [ ] Technical documentation is updated.
-   [ ] No unresolved critical security issue is introduced.

## 18. Expected Agent Handoff

At the end of a task, provide a concise handoff containing:

1.  **Summary:** what was implemented.
2.  **Files changed:** the important files and why they changed.
3.  **Validation:** commands executed and their actual results.
4.  **Security considerations:** relevant authorization, privacy, and
    scanning implications.
5.  **Outstanding items:** assumptions, unresolved PRD decisions, or
    follow-up work.

Do not state that the entire platform is complete when only one module,
endpoint, or pipeline stage has been implemented.

## 19. Agent Skills

The project-adapted process skills live in this repository under
`.opencode/skills/`; they are advertised by OpenCode with their IDs. The
generic `design-taste-frontend` skill lives globally at
`~/.config/opencode/skills/design-taste-frontend`. Load the matching skill
with the `skill` tool before acting. Skills define process only; the PRD and
this file override them on scope, permissions, data handling, deployment,
and any numeric target.

Do not edit `.opencode/skills/` by hand. Change
`tools/skills/patches/` or the lock file and re-run
`node tools/skills/install-agent-skills.mjs`; see
`tools/skills/README.md`.

Read `CONSTRAINTS.md` before writing code. Do not weaken it to make a
change pass.

| Intent | Skill |
| --- | --- |
| New feature / significant change | `spec-driven-development` → `planning-and-task-breakdown` → `incremental-implementation` → `test-driven-development` |
| Bug / failure / unexpected behavior | `debugging-and-error-recovery` |
| Code review | `code-review-and-quality` |
| Refactor / simplification | `code-simplification` |
| API or interface design | `api-and-interface-design` |
| UI / frontend work | `frontend-ui-engineering`; use `design-taste-frontend` for visual direction |
| Security-sensitive change | `security-and-hardening` |
| Documentation / ADR | `documentation-and-adrs` |
| CI/CD change | `ci-cd-and-automation` (Travis CI, GHCR, Docker Compose only) |
| Production launch | `shipping-and-launch` |
| Observability | `observability-and-instrumentation` (New Relic) |
| Performance work | `performance-optimization` (measure first) |
| Browser verification | `browser-testing-with-devtools` (localhost/staging only) |
| Unclear request | `interview-me` or `idea-refine` |
| Choosing a skill | `using-agent-skills` |

Constraints on skill use:

-   `spec-driven-development` reads `docs/PRD.md`; it must not author a
    competing PRD or mark new requirements approved.
-   `constraint-driven-development` may create `CONSTRAINTS.md`; unknown
    thresholds stay `[VERIFY]` until capacity and load testing (§13).
-   Skills may propose tool installs or new files; do not perform either
    without approval.
-   Medical and contract data rules (§6.4–§6.5, §8) apply to every skill,
    including browser inspection, logging, and observability.
-   Skills may not change CI/CD, observability, or deployment targets
    without an approved decision.
-   Implementation plans use `tasks/plan.md` and task checklists use
    `tasks/todo.md` unless an external tracker is adopted.
