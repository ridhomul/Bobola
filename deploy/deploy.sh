#!/usr/bin/env bash
set -euo pipefail

# Deploys one release to a host. Run on the host, or from a workstation with
# SSH access to it.
#
# The release is identified by the Git commit SHA of the images. The script
# verifies every signature before it pulls, pulls the exact tags the pipeline
# published, starts the stack, waits for every container to become healthy,
# and runs the smoke checks. Nothing is rebuilt.
#
# Usage:
#   IMAGE_TAG=<commit-sha> deploy/deploy.sh
#
# Required:
#   IMAGE_TAG            Full Git commit SHA of the release.
#
# Optional:
#   DEPLOY_DIR           Directory holding compose.yaml, compose.deploy.yaml,
#                        the seed SQL, the Kong config, and smoke.sh.
#                        Default: the directory of this script.
#   DEPLOY_ENV           staging or production. Default: staging.
#   IMAGE_REPOSITORY     Default: ghcr.io/ridhomul/bobola
#   COMPOSE_PROJECT      Default: fcos for staging. Production must set its
#                        own project name and must never use fcos.
#   ENV_FILE             Default: $DEPLOY_DIR/.env
#   DOCKER_CONFIG_DIR    Default: $HOME/.docker
#   WAIT_SECONDS         Default: 180
#   SKIP_VERIFY          Set to 1 only for a local rehearsal.
#
# The script never prints a credential. It writes a deployment record to
# $DEPLOY_DIR/last-deployment.txt.

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
deploy_dir="${DEPLOY_DIR:-$script_dir}"
deploy_env="${DEPLOY_ENV:-staging}"
repository="${IMAGE_REPOSITORY:-ghcr.io/ridhomul/bobola}"
project="${COMPOSE_PROJECT:-fcos}"
env_file="${ENV_FILE:-$deploy_dir/.env}"
wait_seconds="${WAIT_SECONDS:-180}"
verify_script="${VERIFY_SCRIPT:-$script_dir/../tools/ci/verify-images.sh}"

case "$deploy_env" in
  staging) ;;
  production)
    # A production deploy that kept the staging project name would attach to
    # the staging volumes and databases in compose.yaml, which names the
    # project fcos. Refuse rather than risk the two environments sharing data.
    if [ "$project" = "fcos" ]; then
      echo "error: production must use its own COMPOSE_PROJECT, not 'fcos'" >&2
      exit 1
    fi
    ;;
  *)
    echo "error: DEPLOY_ENV must be 'staging' or 'production'" >&2
    exit 1
    ;;
esac

if [ -z "${IMAGE_TAG:-}" ]; then
  echo "error: IMAGE_TAG is required and must be the release commit SHA" >&2
  exit 1
fi

case "$IMAGE_TAG" in
  *[!0-9a-f]* | "")
    echo "error: IMAGE_TAG must be a lowercase commit SHA" >&2
    exit 1
    ;;
esac

for required in compose.yaml compose.deploy.yaml smoke.sh; do
  if [ ! -f "$deploy_dir/$required" ]; then
    echo "error: $deploy_dir/$required is missing" >&2
    exit 1
  fi
done

if [ ! -f "$env_file" ]; then
  echo "error: environment file $env_file is missing" >&2
  exit 1
fi

cd "$deploy_dir"

# The overlay is applied through the environment so that every compose call in
# this script, and the smoke script it runs, resolve the same services.
# COMPOSE_ENV_FILE matters: smoke.sh resolves its own environment, and without
# this a production deploy would smoke-test against the staging environment
# file that it falls back to on the host.
export COMPOSE_FILE="compose.yaml:compose.deploy.yaml"
export COMPOSE_PROJECT_NAME="$project"
export COMPOSE_ENV_FILE="$env_file"

compose() {
  docker compose --env-file "$env_file" "$@"
}

echo "==> verifying signatures for $IMAGE_TAG"
if [ "${SKIP_VERIFY:-0}" = "1" ]; then
  echo "skip signature verification (SKIP_VERIFY=1)"
else
  IMAGE_TAG="$IMAGE_TAG" \
  IMAGE_REPOSITORY="$repository" \
  DOCKER_CONFIG_DIR="${DOCKER_CONFIG_DIR:-$HOME/.docker}" \
    "$verify_script"
fi

echo "==> pulling $repository/*:$IMAGE_TAG"
compose pull --quiet

echo "==> starting the stack"
compose up -d --remove-orphans --no-build

echo "==> waiting for healthy containers"
deadline=$(( $(date +%s) + wait_seconds ))
while :; do
  unhealthy=""
  for service in postgres player performance match medical contract kong frontend; do
    id="$(compose ps -q "$service" 2>/dev/null | head -n 1)"
    if [ -z "$id" ]; then
      unhealthy="$unhealthy $service(absent)"
      continue
    fi
    health="$(docker inspect --format '{{if .State.Health}}{{.State.Health.Status}}{{else}}none{{end}}' "$id")"
    if [ "$health" != "healthy" ]; then
      unhealthy="$unhealthy $service($health)"
    fi
  done

  if [ -z "$unhealthy" ]; then
    break
  fi

  if [ "$(date +%s)" -ge "$deadline" ]; then
    echo "error: containers did not become healthy within ${wait_seconds}s:$unhealthy" >&2
    compose ps
    exit 1
  fi
  sleep 5
done

echo "==> running the smoke checks"
smoke_status=0
./smoke.sh || smoke_status=$?

echo "==> recording the deployment"
{
  echo "sha=$IMAGE_TAG"
  echo "environment=$deploy_env"
  echo "repository=$repository"
  echo "project=$project"
  echo "deployed_at=$(date -u +%Y-%m-%dT%H:%M:%SZ)"
  for service in player performance match medical contract frontend; do
    image="$(compose ps -q "$service" 2>/dev/null | head -n 1)"
    if [ -n "$image" ]; then
      digest="$(docker inspect --format '{{if .Image}}{{.Image}}{{end}}' "$image")"
      echo "image_$service=$digest"
    fi
  done
  echo "smoke=$smoke_status"
} > last-deployment.txt

if [ "$smoke_status" -ne 0 ]; then
  echo "error: the smoke checks failed; the deployment is not healthy" >&2
  exit 1
fi

echo "deployed $IMAGE_TAG to $project"
