# PostgreSQL bootstrap

The Compose stack runs one PostgreSQL 18.6 instance with one database and one
login role per service, following
[ADR-0002](../../docs/adr/0002-database-ownership.md). The initialization
script runs only when the data volume is empty.

## Databases and roles

| Database | Owning role |
| --- | --- |
| `fcos_player` | `fcos_player` |
| `fcos_performance` | `fcos_performance` |
| `fcos_match` | `fcos_match` |
| `fcos_medical` | `fcos_medical` |
| `fcos_contract` | `fcos_contract` |

Each role owns only its database. The roles are not superusers and cannot
create databases or roles. `PUBLIC` cannot connect to the five service
databases. No tables are created here; each service owns its migrations under
[ADR-0007](../../docs/adr/0007-schema-conventions.md).

## Environment variables

`deploy/.env` supplies:

| Variable | Purpose |
| --- | --- |
| `POSTGRES_USER` | Cluster administrator created by the image |
| `POSTGRES_PASSWORD` | Administrator password |
| `POSTGRES_DB` | Administrator database; use `postgres` |
| `PLAYER_DB_PASSWORD` | `fcos_player` role password |
| `PERFORMANCE_DB_PASSWORD` | `fcos_performance` role password |
| `MATCH_DB_PASSWORD` | `fcos_match` role password |
| `MEDICAL_DB_PASSWORD` | `fcos_medical` role password |
| `CONTRACT_DB_PASSWORD` | `fcos_contract` role password |

Copy `.env.example` to `.env` and replace every `__CHANGE_ME__` value. The
initialization script refuses empty passwords and values that still contain
the example placeholder. It never writes passwords to logs or files.

## First start only

The PostgreSQL entrypoint runs `init/01-databases.sh` only when the data
volume is empty. Changing a password in `.env` after the first start does not
change the role password. Rotate it explicitly with `ALTER ROLE`, or recreate
the volume for a deliberate local reset.

## Verification

```bash
cd deploy
docker compose exec postgres pg_isready -U "$POSTGRES_USER"
docker compose exec -e PGPASSWORD='<player password>' postgres \
  psql -U fcos_player -d fcos_player -c 'select 1'
```

The same role against another service database must fail. The administrator
password and the service-role passwords come from `deploy/.env`; do not paste
real values into a terminal transcript, issue, or commit.

## Reset

`docker compose down -v` deletes the PostgreSQL volume and every local record.
It is destructive. Use it only when a clean local reset is intended.
