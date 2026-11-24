#!/usr/bin/env bash
set -euo pipefail

# Deploys Falco runtime security on the host.
# Usage: sudo deploy/falco/deploy-falco.sh

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
target_dir="/opt/fcos/falco"
log_dir="/var/log/falco"

echo "==> installing Falco runtime security..."
mkdir -p "$target_dir" "$log_dir"
chmod 755 "$log_dir"

cp "$script_dir/falco.local.yaml" "$target_dir/falco.local.yaml"
cp "$script_dir/falco_rules.local.yaml" "$target_dir/falco_rules.local.yaml"
cp "$script_dir/compose.falco.yaml" "$target_dir/compose.yaml"

cd "$target_dir"
echo "==> starting Falco container via Docker Compose..."
docker compose pull --quiet
docker compose up -d --remove-orphans

echo "==> verifying Falco is running..."
sleep 3
if docker ps --format '{{.Names}}\t{{.Status}}' | grep -q 'fcos-falco'; then
  echo "ok: fcos-falco container is running"
  docker logs --tail 10 fcos-falco
else
  echo "error: fcos-falco is not running" >&2
  docker compose logs
  exit 1
fi
