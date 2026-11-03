# Kong gateway

Kong runs DB-less and loads [kong.yml](kong.yml) at startup. The file is the
single source of truth for routes; there is no Admin API workflow and no
database to migrate.

## Routes

| Public path | Upstream | Service |
| --- | --- | --- |
| `/api/v1/players` | `http://player:8080` | Player |
| `/api/v1/performances` | `http://performance:8080` | Performance |
| `/api/v1/matches` | `http://match:8080` | Match |
| `/api/v1/medical` | `http://medical:8080` | Medical |
| `/api/v1/contracts` | `http://contract:8080` | Contract |

`strip_path: false` keeps the full path, so the Player service receives
`/api/v1/players/...` unchanged. Each path also matches its subpaths, which is
how detail and collection routes share one prefix.

Routes and versioning follow [ADR-0003](../../docs/adr/0003-api-versioning.md).
No authentication, rate-limiting, or other plugin is enabled yet. Those arrive
with Milestone 3 and later milestones.

## Isolation

- `/internal/...` is not routed. Internal reference endpoints are reachable
  only from other services on the internal Docker network.
- The Kong Admin API (port `8001`) is not published by Compose and is not
  routed through the proxy.
- Kong is the only component that talks to the five service containers. The
  frontend reaches Kong through Nginx on the internal `edge` network.

## Validation

```bash
docker run --rm -e KONG_DATABASE=off \
  -v "$PWD/deploy/kong:/kong:ro" \
  kong:3.9.4 kong config parse /kong/kong.yml
```

`kong config parse` validates the file without a running Kong node.
`KONG_DATABASE=off` stops the CLI from trying to reach a PostgreSQL database,
which DB-less Kong does not use. A syntax error exits non-zero.

## Changing routes

1. Edit `kong.yml`.
2. Run the parse command above.
3. Restart the Kong container so it reloads the file; DB-less Kong does not
   watch the file for changes.
4. Update this table and the route list in
   [ADR-0003](../../docs/adr/0003-api-versioning.md) if a public path changes.
