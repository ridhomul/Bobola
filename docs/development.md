# Development guide

Pinned versions were verified on 2026-11-03. Update this file when a
version changes.

## Toolchain

| Tool | Version | Location |
| --- | --- | --- |
| Node.js | 24.21.0 | `.nvmrc` |
| npm | 11.19.0 | bundled with Node |
| Go | 1.27.3 locally, 1.27.4 in CI | `~/.local/go1.27.3` |
| gofmt | 1.27.3 locally, 1.27.4 in CI | `~/.local/bin/gofmt` |
| Angular CLI | 22.2.5 | invoked with `npx`, not installed globally |
| Docker Engine | 29.9.1 | host |
| Docker Compose | v5.6.0 | Docker plugin |
| PostgreSQL | 18.6 | `postgres:18.6` image |
| Kong | 3.9.4 | `kong:3.9.4` image |
| Nginx | 1.30.6 | `nginx:1.30.6-alpine` image |

### Base image patches

A pinned image tag keeps a fixed version, but the packages inside it age as
upstream publishes security updates. The Trivy gate blocks the build on `HIGH`
and `CRITICAL` findings, so a base image can fail the pipeline without any
code changing.

When that happens, upgrade the affected package inside the image rather than
lowering the gate:

```dockerfile
FROM nginx:1.30.6-alpine
RUN apk upgrade --no-cache libxslt
```

Remove the line once a pinned upstream tag ships the fixed package.

## Go

CI builds with Go 1.27.4 because 1.27.3 ships `GO-2026-6859` in `net/http` and
the dependency audit rejects it. A local 1.27.3 toolchain still compiles the
modules; use the pinned container above when reproducing a CI failure.

Go is installed at `~/.local/go1.27.3`; `go` and `gofmt` are symlinked into
`~/.local/bin`, which is on `PATH`.

```bash
go version
```

Each service is an independent Go module. Run commands from the service
module, or loop over all five:

```bash
for module in services/*/go.mod; do
  dir="$(dirname "$module")"
  (cd "$dir" && gofmt -l . && go build ./... && go vet ./... && go test ./...)
done
```

`gofmt -l .` prints files that need formatting; empty output is expected.
Do not add a root `go.mod` or import another service's packages; see
[ADR-0001](adr/0001-monorepo-layout.md).

If the local toolchain is unavailable, the pinned container is the fallback:

```bash
docker run --rm -v "$PWD/services/player:/src" -w /src \
  golang:1.27.4 sh -c 'go build ./... && go vet ./... && go test ./...'
```

## Angular

The frontend workspace lives in `frontend/`. Use the local CLI through npm
scripts; do not install a global Angular CLI.

```bash
cd frontend
npm ci
npm run lint
npm run test -- --watch=false
npm run build
```

The Angular CLI that generated the workspace is pinned in
`frontend/package.json`. Use `npx @angular/cli@22.2.5` when a one-off CLI
command is needed. Tests run through Vitest with jsdom.

### Frontend API client

- `src/app/core/api/api-client.ts` provides `get`, `post`, and `put` against
  the relative `/api/v1` base path.
- It sends a generated `X-Request-ID`, applies a 10-second timeout, and maps
  failures to `ApiError`.
- `src/app/core/api/api-error.ts` normalizes the ADR-0009 envelope and keeps
  the stable `code`, `request_id`, and `details`.
- Use `LoadingState`, `EmptyState`, and `ErrorState` for the required screen
  states. `ErrorState` renders validation details and the request ID.
- Feature routes live under `src/app/features/<domain>/` and are lazy-loaded
  from `app.routes.ts`.
- `unauthenticated` and `forbidden` are mapped. The sign-in page and the
  permission-aware application shell are in place.
- The shell hides areas the signed-in role cannot use, and the overview only
  requests data the role is permitted to read. Backend authorization remains
  authoritative.
- The interface uses self-hosted IBM Plex fonts in
  `frontend/public/fonts/ibm-plex/` (SIL Open Font License 1.1).
- The design foundation lives in `src/styles.css`: colour and type roles as
  CSS custom properties, a 13px type floor with a 12px micro step, and flat
  surfaces separated by a tone step. Feature styles are in the component
  stylesheets; page-level styles were folded into the shared foundation.
- The application shell is a tinted sidebar plus a white work sheet. The
  sidebar lists only the areas the signed-in role can use, and the overview
  (`src/app/pages/home/`) loads fixtures, results, and the squad summary from
  the endpoints that role may read.
- `src/app/shared/ui/missing-value.ts` holds the single mark used for a
  missing or not-applicable value, so a blank cell is never read as a zero.
- `src/app/features/players/player-name.service.ts` resolves the player
  names that Performance, Medical, and Contracts reference by ID. It only
  reads the squad when the signed-in role may, and falls back to the
  identifier otherwise.
- Clerk injects its own stylesheet at runtime and replaces the mount node, so
  the overrides that give its buttons a flat fill live in `src/styles.css`
  rather than in the sign-in component stylesheet.

### OpenAPI contracts

Each service publishes `services/<domain>/api/openapi.yaml` following
[docs/api-conventions.md](api-conventions.md). The contract index is
[docs/api/README.md](api/README.md). Update the contract in the same commit as
any behavior change. Internal operations are marked `x-internal: true` and are
not routed through Kong.

A YAML parser and an internal `$ref` check are the current validation baseline.
An OpenAPI linter is not selected yet; the tool and rules are `[VERIFY]`.

### Frontend image

The image build context is the repository root because the image copies the
shared Nginx configuration from `deploy/nginx/`.

```bash
docker build -f frontend/Dockerfile -t fcos/frontend:dev .
docker run --rm fcos/frontend:dev nginx -t

docker run --rm -d --name fcos-frontend-test -p 127.0.0.1:8099:8080 fcos/frontend:dev
curl -fsS http://127.0.0.1:8099/ | grep -q '<app-root'
curl -fsS http://127.0.0.1:8099/some/unknown/route | grep -q '<app-root'
docker rm -f fcos-frontend-test
```

The runtime stage runs as the `nginx` user on port 8080. PID and temporary
paths live under `/tmp`.

## Docker Compose baseline

The local stack starts from `deploy/`.

```bash
cd deploy
cp .env.example .env
# Replace every placeholder in .env. Never commit .env.
docker compose up -d --build
docker compose ps
./smoke.sh
```

The canonical local frontend URL is <http://127.0.0.1:8091/>. If that port is
already in use, set `FRONTEND_PORT` in `.env` before starting; the bind address
stays `127.0.0.1`. Only the frontend is published. PostgreSQL, the Kong Admin
API, and service ports stay inside the Compose networks.

Logs:

```bash
cd deploy
docker compose logs -f
docker compose logs -f player
```

Stop without deleting data:

```bash
cd deploy
docker compose down
```

`docker compose down -v` deletes the PostgreSQL volume. Use it only when a
clean local reset is intended.

### Database bootstrap

[../deploy/postgres/init/01-databases.sh](../deploy/postgres/init/01-databases.sh)
creates one login role and one database per service. It runs only when the
PostgreSQL volume is empty. The roles are not superusers and cannot connect to
each other's databases. No tables are created; schema migrations belong to
each service under [ADR-0007](adr/0007-schema-conventions.md) and
[ADR-0010](adr/0010-migrations.md).

### Database migrations

Migrations use goose and are embedded in the service image. Compose runs a
one-shot `<service>-migrate` container before the service starts. Player and
Match are wired this way.

```bash
cd deploy
docker compose run --rm player-migrate status
docker compose run --rm match-migrate status
docker compose run --rm player-migrate up
docker compose run --rm match-migrate up
```

Against a direct DSN:

```bash
cd services/player
DATABASE_URL='postgres://...' go run ./cmd/migrate up
DATABASE_URL='postgres://...' go run ./cmd/migrate status
DATABASE_URL='postgres://...' go run ./cmd/migrate version
```

The same commands apply in `services/match` with its own DSN.

Production is forward-only. Do not run down migrations outside a disposable
database. A failed migration blocks the new service version; the previous
version remains running until the migration succeeds.

### Integration tests

Repository integration tests use the `integration` build tag and a dedicated
database DSN:

```bash
cd services/player
TEST_DATABASE_URL='postgres://...' go test -tags=integration ./internal/player

cd ../match
TEST_DATABASE_URL='postgres://...' go test -tags=integration ./internal/match

cd ../performance
TEST_DATABASE_URL='postgres://...' go test -tags=integration ./internal/performance

cd ../medical
TEST_DATABASE_URL='postgres://...' go test -tags=integration ./internal/medical

cd ../contract
TEST_DATABASE_URL='postgres://...' go test -tags=integration ./internal/contract
```

Apply migrations to the test database first. The tests insert synthetic rows
and clean them up. Never point `TEST_DATABASE_URL` at staging or production.

### Profile photos

Player profile photos are owned by the Player service and stored in the
`player-photos` volume at `/app/data/profile-photos`
([ADR-0013](adr/0013-profile-photo-storage.md)). Uploads accept JPEG or PNG up
to 5 MiB and are normalized to JPEG; SVG, GIF, WebP, and non-images are
rejected.

The endpoints require Clerk authentication in Milestone 3. The stack stays
local and uses synthetic photos only. The photo volume is part of the
production backup scope.

### Clerk authentication

Milestone 3 validates Clerk session tokens in every Go service
([ADR-0014](adr/0014-m3-identity-claims.md)). The frontend loads the
publishable key from `/config.json`, which is generated at container start from
`CLERK_PUBLISHABLE_KEY`.

Required `deploy/.env` values:

| Variable | Purpose |
| --- | --- |
| `CLERK_PUBLISHABLE_KEY` | Browser key; safe to expose to the frontend |
| `CLERK_ISSUER` | Expected `iss`, the Clerk Frontend API URL |
| `CLERK_JWKS_URL` | Public JWKS endpoint, usually `<issuer>/.well-known/jwks.json` |
| `CLERK_AUTHORIZED_PARTIES` | Comma-separated allowed `azp` origins |
| `CLERK_AUDIENCE` | Optional expected `aud`; leave empty unless configured |

Do not put the Clerk secret key in the service environment. The services use
the public JWKS endpoint only.

Clerk session tokens must include:

```json
{
  "role": "{{user.public_metadata.role}}",
  "player_id": "{{user.public_metadata.player_id}}"
}
```

`role` is one of `admin`, `director`, `coach`, `scout`, `medical`, `player`.
`player_id` is required only for the `player` role. Configure both in the Clerk
Dashboard under **Sessions → Customize session token** and user **Public
metadata**.

The `backend` Compose network stays internal. Services also join the
non-internal `egress` network so they can reach the Clerk JWKS over HTTPS.
Do not add PostgreSQL, Kong, or the frontend to `egress`.

For local browser testing, use Clerk test email addresses containing
`+clerk_test`; the fixed verification code is `424242`. Use synthetic users and
never real staff data.

### Role-based access

Backend permissions follow [ADR-0005](adr/0005-permission-matrix.md) and the
summary clarifications in [ADR-0015](adr/0015-m3-rbac-summaries.md).

- Every `/api/v1/...` operation checks an action permission.
- Unknown roles and missing permissions return `403 forbidden`.
- Player own-record access uses only the signed `player_id` claim; a mismatch
  returns a generic `403`.
- `medical:summary` returns only availability, recovery, and updated time.
- `contract:summary` and Player own-contract access return status and dates
  only; salary and renewal stay hidden.
- Angular hides actions and fields the role cannot use, but the backend is the
  authority.

To test another role, create a Clerk test user, set
`public_metadata.role` to the role name, and sign in. Player users also need
`public_metadata.player_id` with a synthetic player UUID.

### Audit events

Player, Medical, and Contract own an append-only `audit_events` table
([ADR-0012](adr/0012-m3-auth-audit-seam.md)). Events contain the actor subject,
actor role, action, resource type and ID, request ID, outcome, and timestamp.
They never contain diagnosis, medical notes, salary, renewal terms, tokens, or
request bodies.

- Player create, update, and archive write success events.
- Medical and Contract list/get/create/update write events, including Admin
  access.
- Sensitive-module authorization denials write `denied` events.
- A failed audit insert returns `500`; success is not returned without an
  audit row.
- A trigger rejects `UPDATE` and `DELETE` on `audit_events`.
- There is no audit-reading API or UI yet; `audit:read` remains reserved for a
  later read surface.

Domain writes and audit inserts are not yet one database transaction. If the
domain write commits and the audit insert fails, the request returns `500` but
the row remains. This is a recorded follow-up, not a success-without-audit path.

### Internal service authentication

`/internal/v1/...` endpoints require per-caller bearer tokens
([ADR-0012](adr/0012-m3-auth-audit-seam.md)). User tokens are never forwarded
to internal endpoints.

| Callee | Accepted caller tokens |
| --- | --- |
| Player reference | `INTERNAL_PERFORMANCE_TOKEN`, `INTERNAL_MEDICAL_TOKEN`, `INTERNAL_CONTRACT_TOKEN` |
| Match reference | `INTERNAL_PERFORMANCE_TOKEN` |

Performance, Medical, and Contract send `INTERNAL_SERVICE_TOKEN`, which Compose
maps from their caller token. Missing or unknown tokens return
`401 unauthenticated`. The internal endpoints remain off Kong and off the host.

Generate one unique random token per caller in `deploy/.env`; never commit the
values. The `.env.example` entries are placeholders.

### Smoke script

```bash
cd deploy
./smoke.sh
```

The script exits non-zero if a container is not healthy, the frontend does not
serve the Angular shell, a `/api/v1/` prefix does not reach a service, a
protected API does not return `401` without a token, `/internal` is exposed
through the edge, a service readiness check fails, or a stateful/admin port is
published to the host. It prints `ok`, `FAIL`, and `skip` lines and never prints
environment values.

Seeded-data checks run only when `SMOKE_AUTH_TOKEN` contains a valid Clerk
session token. Without it, the script reports those checks as skipped rather
than claiming success.

### Kong configuration

Kong runs DB-less. Validate a route change before restarting it:

```bash
docker run --rm -e KONG_DATABASE=off \
  -v "$PWD/deploy/kong:/kong:ro" \
  kong:3.9.4 kong config parse /kong/kong.yml
```

Then restart Kong with `docker compose restart kong` from `deploy/`.

## Travis CI

`.travis.yml` defines three verification jobs, four security jobs, and one
image-delivery job on Ubuntu Noble. Each job runs its pinned toolchain in a
container instead of relying on Travis's preinstalled versions:

- **Go services:** runs `gofmt`, build, vet, and test in `golang:1.27.4` for
  every `services/*/go.mod`, then checks `docker compose config`.
- **Migrations and integration:** starts a disposable PostgreSQL 18.6
  container, applies every service migration in `golang:1.27.4`, and runs the
  tagged repository integration tests for Player, Match, Performance, Medical,
  and Contract.
- **Frontend:** runs `npm ci`, lint, tests, and the production build in
  `node:24.21.0-alpine`.
- **Gitleaks:** scans the full Git history for committed secrets with redacted
  output.
- **Semgrep SAST:** runs the Go, TypeScript, and OWASP Top Ten rulesets and
  fails on any finding.
- **Dependency audit (SCA):** `tools/ci/sca.sh` runs `govulncheck` on every Go
  module and `npm audit` on the frontend lockfile; a reachable Go vulnerability
  or an `npm` advisory at `high`/`critical` with a fix fails the job.
- **IaC checks:** `tools/ci/iac-check.sh` scans the six Dockerfiles with Trivy's
  `dockerfile` ruleset and asserts the Compose invariants (internal backend
  network, loopback-only publishing, no privilege escalation).
- **Images:** builds the frontend and five service images, fails on `HIGH` or
  `CRITICAL` fixable Trivy vulnerabilities, and generates SPDX JSON SBOMs with
  Syft. On `main`, it also publishes SHA-tagged images to GHCR, attaches the
  SBOM, and signs and verifies the image with Cosign.

Build 279153455 passed the original three verification jobs. `main` requires
the `Travis CI - Pull Request` check for pull requests, with a strict
up-to-date branch. A's direct pushes can bypass protection; B's PRs cannot.

Pull requests build and scan only. Pushes to `main` publish immutable
SHA-tagged images and sign them. Deployment, DAST, and host-side signature
verification remain Milestone 5 work.

See [ci-security-pipeline.md](ci-security-pipeline.md) for tool versions,
Trivy thresholds, required secrets, SBOM retention, and local reproduction.

Validate the file locally:

```bash
python3 -c "import yaml; yaml.safe_load(open('.travis.yml'))"
```

## Secrets and data

- Never commit `deploy/.env` or real credentials.
- `.env.example` contains placeholders only.
- Development and tests use synthetic data. Do not put real club, medical,
  or contract data in fixtures, logs, screenshots, or commits.
- Do not log request bodies, tokens, passwords, medical notes, or salary.
- Use URL-safe passwords in `.env`, or percent-encode them in the
  `DATABASE_URL` values in `deploy/compose.yaml`.

## Checks before committing

```bash
for module in services/*/go.mod; do
  dir="$(dirname "$module")"
  (cd "$dir" && go build ./... && go vet ./... && go test ./...)
done

cd frontend
npm run lint
npm run test -- --watch=false
npm run build

cd ../deploy
docker compose config
./smoke.sh
```

Documentation-only changes still require a link check and
`git diff --check`.

## Baseline measurements

Idle CPU, memory, disk, database, and connection measurements for the
Milestone 1 stack are recorded in
[operations/host-sizing.md](operations/host-sizing.md). Host allocation stays
`[VERIFY]` until load testing; see
[operations/performance-baseline.md](operations/performance-baseline.md).
