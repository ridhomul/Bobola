# Player Service

Owns player profiles and player status for Football Club OS. The service has
its own PostgreSQL database and does not read another service's database.

## Endpoints

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/healthz` | Liveness |
| `GET` | `/readyz` | Readiness, including a database ping |
| `GET` | `/api/v1/players` | List, search, filter, and paginate players |
| `POST` | `/api/v1/players` | Create a player |
| `GET` | `/api/v1/players/{id}` | Player detail |
| `PUT` | `/api/v1/players/{id}` | Replace a player |
| `POST` | `/api/v1/players/{id}/archive` | Archive a player |
| `PUT` | `/api/v1/players/{id}/photo` | Upload or replace the profile photo |
| `GET` | `/api/v1/players/{id}/photo` | Serve the normalized profile photo |
| `DELETE` | `/api/v1/players/{id}/photo` | Delete the profile photo |
| `GET` | `/internal/v1/players/{id}/reference` | Minimal reference for Performance, Medical, and Contract |

The reference response is:

```json
{ "id": "5b0e2f9a-3c4d-4e5f-8a9b-0c1d2e3f4a5b", "archived": false }
```

A missing player returns `404 not_found`; a malformed UUID returns
`400 validation_error`. Errors use
[ADR-0009](../../docs/adr/0009-error-schema.md).

`/internal/...` is not routed through Kong. It is reachable only from other
containers on the backend network. Milestone 2 has no authentication; do not
expose it outside the local stack.

## Configuration

| Variable | Required | Purpose |
| --- | --- | --- |
| `SERVICE_NAME` | no | Log field; defaults to `player` |
| `PORT` | no | HTTP port; defaults to `8080` |
| `DATABASE_URL` | yes | PostgreSQL DSN for `fcos_player` |
| `PROFILE_PHOTO_DIR` | no | Photo directory; defaults to `data/profile-photos` |

The API contract is [api/openapi.yaml](api/openapi.yaml).

## Profile photos

The Player service owns the photo. Uploads accept one JPEG or PNG up to 5 MiB,
normalize it to a white-backed JPEG, strip metadata, and store one file per
player on a local volume. Compose mounts `player-photos` at
`/app/data/profile-photos`.

Milestone 2 has no authentication. The upload and delete endpoints are
local-only and must not be deployed. [ADR-0013](../../docs/adr/0013-profile-photo-storage.md)
records the storage, validation, and backup rules.

## Migrations

Migrations use goose and are embedded in the service image
([ADR-0010](../../docs/adr/0010-migrations.md)).

From the repository root:

```bash
cd services/player
DATABASE_URL='postgres://...' go run ./cmd/migrate up
DATABASE_URL='postgres://...' go run ./cmd/migrate status
```

In Compose, `player-migrate` runs `up` once before the Player service starts.
Check it with:

```bash
cd deploy
docker compose run --rm player-migrate status
```

Production is forward-only. Do not use `down` outside a disposable database.

## Tests

```bash
cd services/player
gofmt -l .
go build ./...
go vet ./...
go test ./...
```

### Integration tests

Repository integration tests use a build tag and a dedicated database DSN:

```bash
TEST_DATABASE_URL='postgres://...' go test -tags=integration ./internal/player
```

Apply migrations to that database first. The tests insert synthetic rows and
delete them afterwards. Never point `TEST_DATABASE_URL` at production.
