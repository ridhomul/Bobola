# Milestone 1 Task Checklist

Detailed, verifiable tasks for
[plan.md](plan.md). Check items only after the command or manual check has
actually been run.

## Task 1: Pin toolchain and update repository metadata

**Description:** Record the verified toolchain versions, install Go 1.27.3
locally, document the development commands, add the Node version file, and
extend `.gitignore` for the Angular and Go build outputs.

**Acceptance criteria:**
- [x] `.nvmrc` contains `24.21.0`.
- [x] Go 1.27.3 is installed at `~/.local/go1.27.3`; `go` and `gofmt`
      resolve from `~/.local/bin`.
- [x] `README.md` explains the project, the Milestone 1 baseline, the
      repository layout, and links to the PRD, ADRs, and operations docs.
- [x] `docs/development.md` lists the pinned versions and exact commands,
      including the local Go path and the container fallback.
- [x] `.gitignore` covers `node_modules/`, `dist/`, `.angular/`,
      `coverage/`, Go build outputs, and `deploy/.env`.
- [x] No application code or invented requirement is added.

**Verification:**
- [x] `node --version` prints `v24.21.0`.
- [x] `npm --version` prints `11.19.0`.
- [x] `go version` prints `go1.27.3 linux/amd64`.
- [x] `command -v go` resolves to `~/.local/bin/go`.
- [x] `docker run --rm golang:1.27.3 go version` also prints `go1.27.3`
      as the fallback.
- [x] `docker run --rm node:24.21.0-alpine node --version` prints
      `v24.21.0`.
- [x] `git check-ignore -v deploy/.env` matches the ignore rule.

**Dependencies:** None

**Files likely touched:**
- `README.md`
- `docs/development.md`
- `.nvmrc`
- `.gitignore`

**Estimated scope:** S (4 files)

---

## Task 2: Player service skeleton

**Description:** Create the Player Go module and the skeleton contract that
the other four services follow: configuration, structured logging, request
IDs, health and readiness endpoints, a PostgreSQL pool used only for
readiness, graceful shutdown, tests, and a multi-stage Dockerfile.

**Acceptance criteria:**
- [x] Module path is `github.com/ridhomul/Bobola/services/player` and it
      declares Go 1.27.3.
- [x] Configuration reads `SERVICE_NAME` (default `player`), `PORT`
      (default `8080`), and a required `DATABASE_URL`; startup fails
      clearly when the DSN is missing.
- [x] `GET /healthz` returns 200 with `{"status":"ok"}` without touching
      the database.
- [x] `GET /readyz` pings the database with a short timeout and returns
      200 or 503; both paths are covered by tests with a fake pinger.
- [x] Incoming `X-Request-ID` is propagated and a missing value is
      generated; logs are JSON and include the request ID.
- [x] SIGTERM and SIGINT trigger a bounded graceful shutdown.
- [x] The Docker image is multi-stage and runs as a non-root user.
- [x] The service imports no package from another service module.

**Verification:**
- [x] `cd services/player && go build ./... && go vet ./... && go test ./...`
- [x] `docker build -t fcos/player:dev services/player`
- [x] `docker run --rm --entrypoint id fcos/player:dev` shows a non-root
      user.
- [x] `docker run --rm -e DATABASE_URL= fcos/player:dev` exits non-zero
      and names the missing configuration.
- [x] Manual check after Task 12: `docker compose exec player wget -qO- http://127.0.0.1:8080/readyz`

**Dependencies:** Task 1

**Files likely touched:**
- `services/player/go.mod`
- `services/player/go.sum`
- `services/player/cmd/server/main.go`
- `services/player/internal/config/config.go`
- `services/player/internal/config/config_test.go`
- `services/player/internal/httpapi/server.go`
- `services/player/internal/httpapi/server_test.go`
- `services/player/internal/db/db.go`
- `services/player/Dockerfile`
- `services/player/.dockerignore`

**Estimated scope:** M (10 files)

---

## Task 3: Performance service skeleton

**Description:** Replicate the Task 2 skeleton for the Performance Service
with its own module, database name, service name, and image.

**Acceptance criteria:**
- [x] Module path is `github.com/ridhomul/Bobola/services/performance`.
- [x] Database name is `fcos_performance`; no other database is
      referenced.
- [x] Health, readiness, request ID, logging, shutdown, and non-root
      behavior match Task 2.
- [x] The service imports no package from another service module.

**Verification:**
- [x] `cd services/performance && go build ./... && go vet ./... && go test ./...`
- [x] `docker build -t fcos/performance:dev services/performance`

**Dependencies:** Task 2

**Files likely touched:** Same ten-file layout as Task 2 under
`services/performance/`.

**Estimated scope:** M (10 files)

---

## Task 4: Match service skeleton

**Description:** Replicate the Task 2 skeleton for the Match Service.

**Acceptance criteria:**
- [x] Module path is `github.com/ridhomul/Bobola/services/match`.
- [x] Database name is `fcos_match`; no other database is referenced.
- [x] Health, readiness, request ID, logging, shutdown, and non-root
      behavior match Task 2.
- [x] The service imports no package from another service module.

**Verification:**
- [x] `cd services/match && go build ./... && go vet ./... && go test ./...`
- [x] `docker build -t fcos/match:dev services/match`

**Dependencies:** Task 2

**Files likely touched:** Same ten-file layout as Task 2 under
`services/match/`.

**Estimated scope:** M (10 files)

---

## Task 5: Medical service skeleton

**Description:** Replicate the Task 2 skeleton for the Medical Service.
This skeleton contains no medical fields, records, or endpoints; it only
opens a pool to its own database for readiness.

**Acceptance criteria:**
- [x] Module path is `github.com/ridhomul/Bobola/services/medical`.
- [x] Database name is `fcos_medical`; no other database is referenced.
- [x] Health, readiness, request ID, logging, shutdown, and non-root
      behavior match Task 2.
- [x] No medical data, diagnosis, notes, or placeholder medical fields
      are added.
- [x] The service imports no package from another service module.

**Verification:**
- [x] `cd services/medical && go build ./... && go vet ./... && go test ./...`
- [x] `docker build -t fcos/medical:dev services/medical`

**Dependencies:** Task 2

**Files likely touched:** Same ten-file layout as Task 2 under
`services/medical/`.

**Estimated scope:** M (10 files)

---

## Task 6: Contract service skeleton

**Description:** Replicate the Task 2 skeleton for the Contract Service.
This skeleton contains no salary, renewal, or contract endpoints; it only
opens a pool to its own database for readiness.

**Acceptance criteria:**
- [x] Module path is `github.com/ridhomul/Bobola/services/contract`.
- [x] Database name is `fcos_contract`; no other database is referenced.
- [x] Health, readiness, request ID, logging, shutdown, and non-root
      behavior match Task 2.
- [x] No salary, renewal, or placeholder contract fields are added.
- [x] The service imports no package from another service module.

**Verification:**
- [x] `cd services/contract && go build ./... && go vet ./... && go test ./...`
- [x] `docker build -t fcos/contract:dev services/contract`

**Dependencies:** Task 2

**Files likely touched:** Same ten-file layout as Task 2 under
`services/contract/`.

**Estimated scope:** M (10 files)

---

## Checkpoint A: Backend skeletons

- [x] All five modules pass `go build`, `go vet`, and `go test`.
- [x] All five Docker images build.
- [x] `go list -m all` in each module shows only that module and its
      dependencies; no sibling service module.
- [x] Health and readiness tests pass for every service.
- [ ] Review the service skeleton with the project owner before continuing.

---

## Task 7: Angular workspace scaffold

**Description:** Generate the Angular workspace in `frontend/` with
standalone components, routing, Vitest, CSS, and no SSR. Keep it inside
the existing repository and do not create a nested Git repository.

**Command:**
```bash
npx --yes @angular/cli@22.2.5 new frontend --directory frontend \
  --routing --style=css --ssr=false --test-runner=vitest \
  --package-manager=npm --skip-git --defaults
```

**Acceptance criteria:**
- [x] `frontend/` is an Angular 22.2.x workspace with a committed
      `package-lock.json`.
- [x] Standalone components, routing, Vitest, strict mode, and CSS are
      configured; SSR is absent.
- [x] No nested `.git` directory exists.
- [x] Node engine range accepts the pinned `24.21.0`.
- [x] The default generated tests pass.

**Verification:**
- [x] `cd frontend && npm ci`
- [x] `cd frontend && npm run build`
- [x] `cd frontend && npm run test -- --watch=false`
- [x] `test ! -d frontend/.git`

**Dependencies:** Task 1

**Files likely touched:** Generated Angular workspace under `frontend/`
(about 25 files).

**Estimated scope:** M (generated workspace)

---

## Task 8: Application shell, lint, and tests

**Description:** Replace the generated welcome page with a minimal
accessible shell: skip link, header, navigation, `<main>` landmark, router
outlet, home route, wildcard not-found route, and footer. Add Angular
ESLint and a `lint` script.

**Command:**
```bash
cd frontend && npx ng add @angular-eslint/schematics@22.6.0 --skip-confirmation
```

**Acceptance criteria:**
- [x] The default Angular logo and welcome markup are removed.
- [x] The shell uses header, nav, main, and footer landmarks.
- [x] A skip link targets the main content and is visible on focus.
- [x] Home and wildcard not-found routes render distinct content.
- [x] `npm run lint` is defined and passes.
- [x] Tests cover the home render and the not-found route.
- [x] No API call, auth code, or domain data is added.
- [x] No secrets or placeholder credentials are present.

**Verification:**
- [x] `cd frontend && npm run lint`
- [x] `cd frontend && npm run test -- --watch=false`
- [x] `cd frontend && npm run build`
- [x] Keyboard check: Tab reaches the skip link first; Enter moves focus
      to the main landmark.
- [x] Narrow-viewport check at 768 px: no horizontal scrolling.

**Dependencies:** Task 7

**Files likely touched:**
- `frontend/src/index.html`
- `frontend/src/styles.css`
- `frontend/src/app/app.ts`
- `frontend/src/app/app.html`
- `frontend/src/app/app.css`
- `frontend/src/app/app.routes.ts`
- `frontend/src/app/pages/home/*`
- `frontend/src/app/pages/not-found/*`
- `frontend/package.json`
- `frontend/eslint.config.js`

**Estimated scope:** M (5–8 files)
---

## Checkpoint B: Frontend

- [x] `npm run lint`, `npm run test -- --watch=false`, and `npm run build`
      pass.
- [x] The welcome page is gone.
- [x] The shell is keyboard-navigable and has no obvious contrast or
      landmark issues.
- [ ] Review the shell with the project owner before continuing.

---

## Task 9: PostgreSQL bootstrap and per-service roles

**Description:** Add the PostgreSQL initialization script and environment
template that create five databases and five login roles, each owning only
its own database. Do not create tables.

**Acceptance criteria:**
- [x] A fresh volume creates `fcos_player`, `fcos_performance`,
      `fcos_match`, `fcos_medical`, and `fcos_contract`.
- [x] Roles `fcos_player`, `fcos_performance`, `fcos_match`, `fcos_medical`,
      and `fcos_contract` exist, each owning its own database.
- [x] Each role can connect to its own database.
- [x] Each role is denied connection to the other four databases.
- [x] `PUBLIC` cannot connect to the five service databases.
- [x] Passwords come from environment variables; no literal password is
      committed.
- [x] `pg_isready` reports healthy.
- [x] No tables, fixtures, or sample records are created.

**Verification:**
- [x] Start a disposable instance:
      `docker run --rm -d --name fcos-pg-test -e POSTGRES_PASSWORD=test-admin -e PLAYER_DB_PASSWORD=test-player -e PERFORMANCE_DB_PASSWORD=test-performance -e MATCH_DB_PASSWORD=test-match -e MEDICAL_DB_PASSWORD=test-medical -e CONTRACT_DB_PASSWORD=test-contract -v "$PWD/deploy/postgres/init:/docker-entrypoint-initdb.d:ro" postgres:18.6`
- [x] `docker exec fcos-pg-test pg_isready -U postgres`
- [x] Positive: `docker exec -e PGPASSWORD=test-player fcos-pg-test psql -U fcos_player -d fcos_player -c 'select 1'`
- [x] Negative: the same role against `fcos_medical` exits non-zero.
- [x] `docker rm -f fcos-pg-test` after the checks.

**Observed results (2026-11-03):**
- Init log reported all five roles and databases created; `pg_isready`
  succeeded and the server restarted normally.
- `pg_database` showed each database owned by its matching role.
- `pg_roles` showed `LOGIN` only: no superuser, createdb, createrole,
  replication, or bypassrls.
- Each role connected over TCP to its own database with its own password.
- `fcos_player` against `fcos_match` failed with
  `permission denied for database`.
- `has_database_privilege('public', …, 'CONNECT')` was false for all five;
  a fresh unprivileged role also had no `CONNECT`.
- A wrong password over the container bridge address failed with
  `password authentication failed`. Loopback is trusted by the upstream
  image, so password checks must use the bridge address.
- Every database had zero user tables.

**Dependencies:** Task 1

**Files likely touched:**
- `deploy/postgres/init/01-databases.sh`
- `deploy/postgres/README.md`
- `deploy/.env.example`

**Estimated scope:** M (3 files)

---

## Task 10: Kong declarative routes

**Description:** Add the DB-less Kong declarative configuration with one
upstream service and one route per domain, matching ADR-0003 paths.

**Acceptance criteria:**
- [x] `_format_version` is `3.0`.
- [x] Services point to `http://player:8080`, `http://performance:8080`,
      `http://match:8080`, `http://medical:8080`, and
      `http://contract:8080`.
- [x] Routes are `/api/v1/players`, `/api/v1/performances`,
      `/api/v1/matches`, `/api/v1/medical`, and `/api/v1/contracts`.
- [x] `strip_path: false` preserves the full path for the service.
- [x] No auth, rate-limiting, or other plugin is added yet.
- [x] Kong Admin API is not routed through the proxy.
- [x] `kong config parse` succeeds without a database.

**Verification:**
- [x] `docker run --rm -e KONG_DATABASE=off -v "$PWD/deploy/kong:/kong:ro" kong:3.9.4 kong config parse /kong/kong.yml`
- [x] `python3 -c "import yaml; d=yaml.safe_load(open('deploy/kong/kong.yml')); assert len(d['services']) == 5; print([s['name'] for s in d['services']])"`

**Dependencies:** Task 1

**Files likely touched:**
- `deploy/kong/kong.yml`
- `deploy/kong/README.md`

**Estimated scope:** S (2 files)

---

## Task 11: Frontend production image and Nginx reverse proxy

**Description:** Add the multi-stage frontend Dockerfile and the Nginx
configuration. Nginx serves the Angular build and proxies `/api/` to Kong
on the `edge` network.

**Acceptance criteria:**
- [x] Builder stage uses `node:24.21.0-alpine` and runs `npm ci` and
      `npm run build`.
- [x] Runtime stage uses `nginx:1.30.6-alpine`, listens on 8080, and runs
      as the `nginx` user.
- [x] PID and temp paths are writable under `/tmp`.
- [x] Unknown non-API paths fall back to `index.html`.
- [x] `/api/` is proxied to `http://kong:8000` with the full path.
- [x] `X-Request-ID` is set from `$request_id` when absent.
- [x] Basic security headers are set: `X-Content-Type-Options`,
      `X-Frame-Options`, and `Referrer-Policy`.
- [x] The image builds from the repository root so the shared Nginx
      config in `deploy/nginx/` can be copied.
- [x] No backend port is exposed by the image.

**Verification:**
- [x] `docker build -f frontend/Dockerfile -t fcos/frontend:dev .`
- [x] `docker run --rm fcos/frontend:dev nginx -t`
- [x] `docker run --rm -d --name fcos-frontend-test -p 127.0.0.1:8099:8080 fcos/frontend:dev`
- [x] `curl -fsS http://127.0.0.1:8099/ | grep -q '<app-root'`
- [x] `curl -fsS http://127.0.0.1:8099/some/unknown/route | grep -q '<app-root'`
- [x] `docker rm -f fcos-frontend-test`

**Observed results (2026-11-03):**
- The image built and `nginx -t` passed without a running Kong container.
  Kong is resolved at request time through Docker's DNS, so the config stays
  valid outside Compose and survives a Kong restart that changes its address.
- `/` and `/some/unknown/route` both returned 200 with `<app-root>`.
- The three security headers were present; the nginx version was hidden.
- `/api/v1/players` returned 502 while Kong was absent, which is the expected
  proxy failure, not a routing error.
- The container ran as `uid=101(nginx)`.

**Files changed:** `frontend/Dockerfile`, `.dockerignore`,
`deploy/nginx/nginx.conf`, `deploy/nginx/default.conf`.

**Dependencies:** Tasks 8 and 10

**Files likely touched:**
- `frontend/Dockerfile`
- `.dockerignore`
- `deploy/nginx/default.conf`

**Estimated scope:** M (3 files)

---

## Task 12: Docker Compose stack and environment template

**Description:** Compose the frontend, Kong, PostgreSQL, and five services
into one local baseline with health checks, dependency ordering, isolated
networks, and a single published port.

**Acceptance criteria:**
- [x] `deploy/compose.yaml` defines frontend, kong, postgres, player,
      performance, match, medical, and contract.
- [x] PostgreSQL has a named volume and a `pg_isready` health check.
- [x] Every Go service waits for PostgreSQL to be healthy and has a
      readiness health check.
- [x] Kong waits for the five services and mounts the declarative config.
- [x] The frontend waits for Kong and is published only on
      `127.0.0.1:${FRONTEND_PORT:-8080}`.
- [x] PostgreSQL, Kong Admin, and service ports are not published.
- [x] `edge` and `backend` networks are separate.
- [x] Containers use `restart: unless-stopped` and
      `security_opt: [no-new-privileges:true]`.
- [x] `deploy/.env.example` documents every required variable with
      placeholders and no real secret.
- [x] `deploy/README.md` documents start, stop, logs, and the destructive
      `down -v` reset.
- [x] `deploy/.env` is ignored by Git.

**Verification:**
- [x] `cd deploy && docker compose config` succeeds.
- [x] `cd deploy && cp .env.example .env` then replace placeholders
      locally; never commit `.env`.
- [x] `cd deploy && docker compose up -d --build`
- [x] `cd deploy && docker compose ps` shows every container healthy
      within 120 seconds.
- [x] `curl -fsS http://127.0.0.1:8080/ | grep -q '<app-root'`
- [x] `curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:8080/api/v1/players`
      returns 404, not 502 or 503, proving Kong reached the service.
- [x] `docker compose port postgres 5432` fails; `docker compose port kong 8001`
      fails; `docker compose port frontend 8080` succeeds.
- [x] `cd deploy && docker compose down` preserves the volume.

**Observed results (2026-11-03):**
- The host already runs an unrelated container on `0.0.0.0:8080`, so the
  local `.env` used `FRONTEND_PORT=8090` for this run. The default remains
  `8080`; the bind address is always `127.0.0.1`.
- All eight containers reached `healthy` in about 35 seconds.
- `/` returned `<app-root>`; `/api/v1/{players,performances,matches,medical,contracts}`
  all returned 404 from the Go mux, proving Kong routed to each service.
  `/internal/v1/...` returned 404 through Nginx and 404 directly from Kong.
- Readiness inside every service returned `{"status":"ready"}`.
- `docker compose config` showed exactly one published port, the frontend.
- `docker port` failed for PostgreSQL `5432` and Kong Admin `8001`. Compose
  v5.6 prints `:0` with exit 0 for an unpublished port instead of failing;
  `docker port` is the reliable check on this host.
- `docker compose down` removed the containers and networks but kept the
  `fcos_postgres-data` volume. A subsequent `up -d` reused it and did not
  rerun the initialization script.
- Logs contained request IDs and no test passwords.

**Files changed:** `deploy/compose.yaml`, `deploy/.env.example`,
`deploy/README.md`, `deploy/nginx/default.conf` (explicit `/internal` 404).

**Host caveat:** this machine already uses port 8080 for an unrelated
service. That is a local port collision, not a stack defect. Document the
chosen `FRONTEND_PORT` before starting the stack.

**Dependencies:** Tasks 2–6, 9, 10, 11

**Files likely touched:**
- `deploy/compose.yaml`
- `deploy/.env.example`
- `deploy/README.md`

**Estimated scope:** L (3 files, configuration-heavy)

---

## Checkpoint C: Compose baseline

- [x] All eight containers are healthy.
- [x] Angular is reachable through Nginx.
- [x] Kong routes reach each service.
- [x] Only the frontend port is published.
- [x] Logs contain request IDs and no secrets.
- [ ] Review the running baseline with the project owner before
      continuing.

---

## Task 13: Smoke script

**Description:** Add a repeatable smoke script that verifies the running
stack, service readiness, frontend delivery, and port isolation.

**Acceptance criteria:**
- [x] Uses `set -euo pipefail`.
- [x] Fails when any container is not `healthy`.
- [x] Fails when the frontend does not return the Angular root element.
- [x] Checks `/readyz` inside every service container.
- [x] Fails when PostgreSQL or the Kong Admin API is host-published.
- [x] Succeeds on a healthy stack and fails after stopping one service.
- [x] Prints a short pass/fail summary without printing secrets.

**Verification:**
- [x] `cd deploy && ./smoke.sh` exits 0 on the healthy stack.
- [x] `docker compose stop player && ./smoke.sh` exits non-zero.
- [x] `docker compose start player` restores the healthy state.

**Observed results (2026-11-03):**
- The healthy stack produced 25 `ok` lines and `smoke: all checks passed`,
  exit 0.
- After `docker compose stop player`, the script reported three failures
  (container missing, Kong route not reaching a service, readiness failing)
  and exited 1.
- After `docker compose start player` and waiting for health, the script
  returned to exit 0.
- The script derives the frontend URL from Compose, so it works with the
  local `FRONTEND_PORT` override, and it never prints environment values.

**Dependencies:** Task 12

**Files likely touched:**
- `deploy/smoke.sh`

**Estimated scope:** S (1 file)

---

## Task 14: Record Compose baseline measurements

**Description:** Measure idle resource use of the running baseline and
record it in the host-sizing document. Do not choose the final host
allocation yet.

**Acceptance criteria:**
- [x] Idle CPU and memory per container are recorded with the date and
      commit SHA.
- [x] PostgreSQL database count and connection count are recorded.
- [x] Image and volume disk usage are recorded.
- [x] `docs/operations/host-sizing.md` keeps the allocation `[VERIFY]`.
- [x] No numeric performance or availability target is invented.

**Verification:**
- [x] `docker stats --no-stream --format 'table {{.Name}}\t{{.CPUPerc}}\t{{.MemUsage}}'`
- [x] `docker system df`
- [x] `docker compose exec postgres psql -U fcos_admin -d postgres -c 'select datname from pg_database order by datname;'`
- [x] Review the recorded numbers against the live output.

**Observed results (2026-11-03):**
- Two idle samples five seconds apart were stable for memory. Kong used about
  510 MiB; PostgreSQL about 37 MiB; the Go services 2.8–3.4 MiB each; the
  frontend 7.9 MiB. The stack total was about 570 MiB.
- CPU was 0.00% for most containers. Kong was 0.87–1.68%, and the Player
  service briefly reported 3.37% during a `/readyz` probe.
- Five service databases existed; `pg_stat_activity` showed six connections
  (five service pools plus the administrator query).
- Application images totalled about 228 MB and the PostgreSQL volume was
  97.02 MB. Host-wide image and build-cache totals were recorded separately
  and are not attributed to this stack.
- The allocation stays `[VERIFY]`. No load test, New Relic, or Falco data
  exists yet.

**Measurement written to:** `docs/operations/host-sizing.md`, section
"Measured baseline — 2026-11-03".

**Dependencies:** Task 12

**Files likely touched:**
- `docs/operations/host-sizing.md`

**Estimated scope:** S (1 file)

---

## Checkpoint D: Baseline verified

- [x] Smoke script passes on a healthy stack and fails on a broken one.
- [x] Idle measurements are recorded.
- [x] Host allocation remains `[VERIFY]`.
- [ ] Review the baseline numbers with the project owner.

---

## Task 15: Minimal Travis verification pipeline

**Description:** Add a minimal `.travis.yml` that verifies the Go modules
and the Angular workspace. Do not add security scanning, image publishing,
deployment, or secrets; those belong to Milestones 4–5.

**Acceptance criteria:**
- [x] `dist: noble`.
- [x] A Go job pins `1.27.3` and loops over every `services/*/go.mod`.
- [x] The Go job runs `go build ./...`, `go vet ./...`, and
      `go test ./...` per module.
- [x] A Node job pins `24.21.0`, runs `npm ci`, `npm run lint`,
      `npm run test -- --watch=false`, and `npm run build` in `frontend/`.
- [x] Build caches are configured for Go and npm.
- [x] No `deploy` stage, registry credentials, or secret variables.
- [x] The file is valid YAML.

**Verification:**
- [x] `python3 -c "import yaml; yaml.safe_load(open('.travis.yml'))"`
- [x] `grep -nE 'deploy:|password|token|secret' .travis.yml` shows no
      credential or deployment entry.
- [ ] Actual Travis execution is `[VERIFY]` until the repository is
      enabled on Travis CI and pushed.

**Observed results (2026-11-03):**
- YAML parsed; `dist` was `noble` and the jobs were `Go services` and
  `Frontend`.
- The credential scan found no match.
- The Go loop and the frontend commands were run locally as written and
  passed: five modules built, vetted, and tested; lint passed; 4 test files
  with 6 tests passed; the production build succeeded.
- Travis itself has not run. The repository is still local and not enabled on
  Travis CI, so the pipeline result is unverified.

**Dependencies:** Tasks 2–8

**Files likely touched:**
- `.travis.yml`

**Estimated scope:** S (1 file)

---

## Task 16: Documentation and ADR-0008

**Description:** Write the root README, development guide, deployment
guide, and the Kong DB-less ADR; update the ADR index and the constraint
inventory to reflect the commands that now exist.

**Acceptance criteria:**
- [x] Root `README.md` has prerequisites, quickstart, test commands, and
      links to `docs/PRD.md`, ADRs, and operations docs.
- [x] `docs/development.md` documents the exact commands used in Tasks
      2–15.
- [x] `deploy/README.md` documents environment variables, ports, logs,
      reset behavior, and the smoke test.
- [x] `docs/adr/0008-kong-dbless.md` records the Kong mode decision,
      consequences, and the DB-mode alternative.
- [x] `docs/adr/README.md` lists ADR-0008.
- [x] `CONSTRAINTS.md` updates the pending dimensions with the real
      commands, without inventing numeric thresholds.
- [x] No secret or real club data appears in documentation.

**Verification:**
- [x] Markdown link check across `README.md`, `docs/`, and `deploy/`.
- [x] Quickstart followed from a clean checkout: copy `.env.example` to
      `.env`, fill placeholders, start Compose, run smoke.
- [x] `git ls-files` contains no tracked `.env` file.
- [x] A private-key header scan returns nothing outside this checklist:
      `git grep -n 'PRIVATE KEY' -- ':!tasks/todo.md'`.
- [x] Manual review confirms `.env.example` contains placeholders only.

**Observed results (2026-11-03):**
- The link check covered 21 Markdown files in `README.md`, `docs/`,
  `deploy/`, and `CONSTRAINTS.md`; no relative link was missing.
- Quickstart validation used `git archive HEAD` in
  `/tmp/opencode/fcos-clean`, a separate Compose project named `fcos-clean`,
  a fresh PostgreSQL volume, and `FRONTEND_PORT=18080`. The build, first
  start, five-database initialization, and `./smoke.sh` all passed. The
  environment was removed with `down -v --rmi local` afterwards.
- `git ls-files` contained no `.env`. `deploy/.env` remains ignored.
- The private-key scan returned nothing once this checklist line was excluded
  (the line itself contains the search phrase).
- `.env.example` contains only `__CHANGE_ME__` values for the six passwords.
- ADR-0008 is listed in the ADR index and no ADR status was changed.

**Dependencies:** Tasks 1–15

**Files likely touched:**
- `README.md`
- `docs/development.md`
- `deploy/README.md`
- `docs/adr/0008-kong-dbless.md`
- `docs/adr/README.md`
- `CONSTRAINTS.md`

**Estimated scope:** M (6 files)

---

## Task 17: Final validation and commit

**Description:** Run the complete local verification set, review the
diff, confirm no secrets or build artifacts are staged, and commit the
milestone.

**Acceptance criteria:**
- [x] Every service passes build, vet, and test.
- [x] Frontend lint, tests, and production build pass.
- [x] Compose configuration is valid and the full stack is healthy.
- [x] Smoke script passes.
- [x] Documentation links resolve.
- [x] Git diff contains no `.env`, `node_modules`, build output, secret,
      or unrelated change.
- [ ] Commitment is a single reviewable commit; no push is performed.

**Verification:**
- [x] Re-run the commands from Checkpoints A–D.
- [x] `git diff --check`
- [x] `git status --short`
- [x] `git diff --stat`
- [x] `git log --oneline -1` after committing.

**Observed results (2026-11-03):**
- Go: `gofmt -l .` returned nothing; build, vet, and tests passed for all five
  modules.
- Frontend: lint passed; 4 test files with 6 tests passed; production build
  succeeded at 221.84 kB initial total.
- Compose: `docker compose config` passed; all eight containers were healthy.
- Smoke: 25 `ok` checks, exit 0.
- Link check: 25 Markdown files, no missing relative links.
- `git ls-files` showed no tracked `.env`, `node_modules`, `dist`,
  `.angular`, or `coverage` path.
- `git grep` found no private-key header outside the checklist line describing
  the check.
- Working tree was clean before the final documentation commit.
- **Deviation:** Milestone 1 is committed as one reviewable commit per task,
  not one squashed commit. History was not rewritten. No push was performed.
  This is recorded in the [handoff](milestone-1-handoff.md).

**Files changed:** `tasks/todo.md`, `tasks/milestone-1-handoff.md`.

**Dependencies:** Tasks 1–16

**Files likely touched:** Only fixes required by failed checks.

**Estimated scope:** S (validation and commit)

---

## Checkpoint E: Complete

- [ ] All task acceptance criteria are met. (All functional criteria pass;
      the single-squashed-commit criterion is intentionally not met — the
      milestone is committed per task, see Task 17.)
- [x] All verification commands have actually been run and recorded.
- [x] The Milestone 1 handoff lists what changed, what was tested, and
      what remains open.
- [x] The handoff does not claim that security scanning, deployment,
      monitoring, or the full platform is complete.
