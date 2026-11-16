#!/usr/bin/env bash
set -euo pipefail

# Verifies the Compose stack. Run from any directory:
#   deploy/smoke.sh
#
# It never prints passwords or environment values. It exits non-zero on the
# first summary with one or more failures.
#
# The environment file is resolved so the script works unchanged on a
# workstation and on the deployment host:
#   1. COMPOSE_ENV_FILE, when set
#   2. the .env next to this script, which is the local one
#   3. /opt/fcos/env/staging.env, which is the one on the host
#
# The checks address the running containers by service name, so they work
# against a locally built stack and against one pulled from the registry.

script_dir="$(cd "$(dirname "$0")" && pwd)"
cd "$script_dir"

env_file="${COMPOSE_ENV_FILE:-}"
if [ -z "$env_file" ]; then
  for candidate in "$script_dir/.env" /opt/fcos/env/staging.env; do
    if [ -f "$candidate" ]; then
      env_file="$candidate"
      break
    fi
  done
fi

# The base file is enough to address the running containers by service name.
# The deployment overlay only changes the image tags, and it needs IMAGE_TAG,
# so it is not used here.
compose_args=()
if [ -n "$env_file" ]; then
  compose_args=(--env-file "$env_file")
fi
export COMPOSE_FILE="compose.yaml"

compose() {
  docker compose "${compose_args[@]}" "$@"
}

services=(player performance match medical contract)
containers=(postgres player performance match medical contract kong frontend)
failures=0

pass() { printf 'ok   %s\n' "$*"; }
fail() { printf 'FAIL %s\n' "$*" >&2; failures=$((failures + 1)); }
skip() { printf 'skip %s\n' "$*"; }

container_id() {
  compose ps -q "$1" 2>/dev/null | head -n 1
}

# 1. Every container exists and is healthy.
for name in "${containers[@]}"; do
  id=$(container_id "$name")
  if [ -z "$id" ]; then
    fail "container $name is not running"
    continue
  fi

  health=$(docker inspect --format '{{if .State.Health}}{{.State.Health.Status}}{{else}}none{{end}}' "$id")
  if [ "$health" = "healthy" ]; then
    pass "container $name healthy"
  else
    fail "container $name health is '$health'"
  fi
done

# 2. The frontend is published on loopback and serves the Angular shell.
mapping=$(compose port frontend 8080 2>/dev/null | head -n 1 || true)
case "$mapping" in
  127.0.0.1:*)
    pass "frontend published on $mapping"
    ;;
  "")
    fail "frontend port is not published"
    ;;
  *)
    fail "frontend published on $mapping, expected 127.0.0.1"
    ;;
esac

if [ -n "$mapping" ]; then
  base_url="http://$mapping"
  if curl -fsS --max-time 5 "$base_url/" 2>/dev/null | grep -q '<app-root'; then
    pass "frontend serves the Angular root element"
  else
    fail "frontend did not return <app-root>"
  fi

  # 3. Every public API prefix reaches a service. Protected endpoints return
  # 401 without a token, but only the service sets X-Request-ID.
  for prefix in players performances matches medical contracts; do
    headers=$(curl -sS --max-time 5 -D - -o /dev/null "$base_url/api/v1/$prefix" 2>/dev/null || true)
    code=$(awk 'NR==1 {print $2}' <<<"$headers")
    if grep -qi '^x-request-id:' <<<"$headers" && [ "$code" = "401" ]; then
      pass "Kong routed /api/v1/$prefix and auth rejected the anonymous request"
    elif grep -qi '^x-request-id:' <<<"$headers"; then
      fail "Kong routed /api/v1/$prefix but returned $code without a token, expected 401"
    else
      fail "Kong did not route /api/v1/$prefix to a service"
    fi
  done

  # 3b. With an optional Clerk session token, every module list endpoint
  # returns seeded data. Never print the token.
  if [ -n "${SMOKE_AUTH_TOKEN:-}" ]; then
    for module in players matches performances medical contracts; do
      body=$(curl -fsS --max-time 5 \
        -H "Authorization: Bearer $SMOKE_AUTH_TOKEN" \
        "$base_url/api/v1/$module?limit=1" 2>/dev/null || true)
      if grep -q '"items"' <<<"$body" && ! grep -q '"total":0' <<<"$body"; then
        pass "$module API returned seeded data"
      else
        fail "$module API did not return seeded data"
      fi
    done
  else
    skip "seeded-data API checks (set SMOKE_AUTH_TOKEN to a Clerk session token)"
  fi

  # 4. Internal service endpoints never reach the edge.
  internal_code=$(curl -sS --max-time 5 -o /dev/null -w '%{http_code}' \
    "$base_url/internal/v1/players/00000000-0000-0000-0000-000000000000" 2>/dev/null || true)
  if [ "$internal_code" = "404" ]; then
    pass "/internal is not exposed through the edge"
  else
    fail "/internal returned $internal_code, expected 404"
  fi
fi

# 5. Readiness inside every service container.
for service in "${services[@]}"; do
  body=$(compose exec -T "$service" wget -qO- http://127.0.0.1:8080/readyz 2>/dev/null || true)
  if grep -q '"status":"ready"' <<<"$body"; then
    pass "$service readiness"
  else
    fail "$service readiness endpoint did not return ready"
  fi
done

# 6. Stateful and admin ports stay off the host.
for pair in "postgres 5432" "kong 8001" "player 8080" "performance 8080" \
  "match 8080" "medical 8080" "contract 8080"; do
  service=${pair%% *}
  port=${pair##* }
  id=$(container_id "$service")
  if [ -z "$id" ]; then
    continue
  fi

  if docker port "$id" "$port" >/dev/null 2>&1; then
    fail "$service port $port is published to the host"
  else
    pass "$service port $port is not published"
  fi
done

if [ "$failures" -ne 0 ]; then
  printf '\nsmoke: %d check(s) failed\n' "$failures" >&2
  exit 1
fi

printf '\nsmoke: all checks passed\n'
