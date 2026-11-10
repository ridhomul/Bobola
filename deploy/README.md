# Local Docker Compose baseline

This directory holds the Milestone 1 runtime: PostgreSQL, the five Go
services, Kong, and Nginx serving the Angular build. It is a local baseline,
not a staging or production deployment.

## Containers

| Container | Role | Published port |
| --- | --- | --- |
| `frontend` | Nginx + Angular | `127.0.0.1:${FRONTEND_PORT:-8091}` |
| `kong` | DB-less API gateway | none |
| `postgres` | PostgreSQL 18.6 | none |
| `player` | Player Service | none |
| `performance` | Performance Service | none |
| `match` | Match Service | none |
| `medical` | Medical Service | none |
| `contract` | Contract Service | none |

Only the frontend is reachable from the host. The frontend proxies `/api/` to
Kong; Kong routes each `/api/v1/<domain>` prefix to the matching service. The
Kong Admin API listens on loopback inside its own container and is never
published.

Two networks keep traffic separated: `edge` carries frontend-to-Kong traffic,
and `backend` carries Kong-to-service and service-to-PostgreSQL traffic.
`backend` is internal, so those containers cannot reach the internet.

## Prerequisites

- Docker Engine with the Compose v2 plugin (verified with v5.6.0).
- The repository checked out locally.
- No real club, medical, contract, or personal data. Use synthetic records
  only.

## First start

```bash
cd deploy
cp .env.example .env
```

Replace every `__CHANGE_ME__` value in `.env`. Use URL-safe passwords
(`A-Z`, `a-z`, `0-9`, `-`, `.`, `_`, `~`). A password with other characters
must be percent-encoded in the `DATABASE_URL` values in
[compose.yaml](compose.yaml). Never commit `.env`.

### Environment variables

| Variable | Required | Purpose |
| --- | --- | --- |
| `POSTGRES_USER` | yes | Cluster administrator created by the image |
| `POSTGRES_PASSWORD` | yes | Administrator password, used only by the database container and init script |
| `POSTGRES_DB` | yes | Administrator database; use `postgres` |
| `PLAYER_DB_PASSWORD` | yes | Password for role and database `fcos_player` |
| `PERFORMANCE_DB_PASSWORD` | yes | Password for role and database `fcos_performance` |
| `MATCH_DB_PASSWORD` | yes | Password for role and database `fcos_match` |
| `MEDICAL_DB_PASSWORD` | yes | Password for role and database `fcos_medical` |
| `CONTRACT_DB_PASSWORD` | yes | Password for role and database `fcos_contract` |
| `FRONTEND_PORT` | no | Loopback host port for the frontend; default `8091` |

```bash
docker compose up -d --build
docker compose ps
```

Wait until every container reports `healthy`. The first start also runs
[postgres/init/01-databases.sh](postgres/init/01-databases.sh), which creates
the five databases and roles. It runs only when the PostgreSQL volume is
empty.

Open <http://127.0.0.1:8091/>. This is the canonical local frontend port.
`/healthz` and `/readyz` on a service are reachable only from other containers
on the `backend` network.

## Published ports

Only the frontend publishes a host port:

```text
127.0.0.1:${FRONTEND_PORT:-8091} -> frontend:8080
```

If `8091` is already in use, set `FRONTEND_PORT` in `.env` to a free loopback
port before starting. The bind address is always `127.0.0.1`; do not change it
to `0.0.0.0`. PostgreSQL, the Kong Admin API, and every service port remain
unpublished.

## Smoke test

```bash
cd deploy
./smoke.sh
```

The script checks container health, frontend delivery, Kong routing for every
`/api/v1/` prefix, the `/internal` deny rule, service readiness, and port
isolation. It prints `ok` and `FAIL` lines and exits non-zero if any check
fails. It never prints environment values.

## Migrations

Each service owns its schema. Migrations run as one-shot Compose services
before the service starts, following
[ADR-0010](../docs/adr/0010-migrations.md).

`docker compose up -d --build` runs `player-migrate` and `match-migrate`,
and starts each service only after its migration exits successfully. The
migrate containers are expected to finish and will not appear in
`docker compose ps` without `-a`.

Check the applied version:

```bash
cd deploy
docker compose run --rm player-migrate status
docker compose run --rm match-migrate status
```

Production is forward-only. Do not run down migrations outside a disposable
database.

## Seed data

`player-seed` and `match-seed` run after their migrations and insert synthetic
records for local development. They are idempotent and use fixed UUIDs.
Dependent services add their own seed jobs in later slices.

The seed data is synthetic only. Do not put real club, medical, contract, or
personal data in it. `docker compose down -v` removes the database volume and
all seeded records.

## Profile photos

The Player service stores one normalized JPEG per player in the
`player-photos` named volume, mounted at `/app/data/profile-photos`. Uploads
are unauthenticated in Milestone 2: keep the stack local and use synthetic
photos only.

The photos are personal data and are part of the production backup scope. They
are not served as a static directory; access goes through
`/api/v1/players/{id}/photo`.

## Logs

```bash
docker compose logs -f            # all containers
docker compose logs -f player     # one service
docker compose logs --tail=100 kong
```

Logs are JSON from the Go services and JSON-ish from Kong. They include request
IDs. They must never contain passwords, tokens, medical notes, or salary data.

## Stop and reset

```bash
docker compose down        # stop and remove containers; keep the database volume
docker compose down -v     # also delete postgres-data; destructive
```

`down -v` deletes every local record and forces the initialization script to
run again on the next start. Use it only for a deliberate local reset.

## Common problems

- **Compose stops with `set … in deploy/.env`:** a required variable is
  missing. Copy `.env.example` to `.env` and replace the placeholders.
- **PostgreSQL exits with a placeholder error:** `.env` still contains a
  `__CHANGE_ME__` password. Replace it, then recreate the volume if it was
  already initialized with the old value.
- **A service is unhealthy:** check `docker compose logs <service>`. Readiness
  fails when the service cannot reach its own PostgreSQL database.
- **The frontend returns 502 for `/api/…`:** Kong is not healthy or the target
  service is down. Check `docker compose ps` and the Kong logs.
- **`Bind for 127.0.0.1:… failed: port is already allocated`:** another process
  owns `FRONTEND_PORT`. Set a free port in `.env` and recreate the frontend.
- **A password change does not take effect:** the init script runs only on an
  empty volume. Rotate the role password explicitly or reset the volume.

## Scope

This baseline has no authentication, authorization, audit logging, security
scanning, or deployment configuration. Those belong to Milestones 3–5. Do not
expose this stack outside the local host.
