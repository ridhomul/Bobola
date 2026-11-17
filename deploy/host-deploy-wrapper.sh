#!/usr/bin/env bash
# Forced command for the CI deploy key on the deployment host.
#
# The CI key may run exactly three things: deploy a release to staging, promote
# a staging-tested release to production, and fetch the scan reports a staging
# deploy produced. Everything else is rejected.
#
# A release arrives as a tar stream on standard input, produced by
# `git archive` in CI, so the files on the host are exactly the ones committed
# with the images. The host needs no repository credentials of its own.
#
# Usage over SSH:
#   git archive --format=tar <commit-sha> | ssh deploy@host deploy <commit-sha>
#   git archive --format=tar <commit-sha> | ssh deploy@host promote <commit-sha>
#   ssh deploy@host reports <commit-sha> > reports.tar.gz
#
# Staging and production are separate Compose projects on the same host. They
# have separate release directories, environment files, volumes and networks.
# Promotion refuses a release that staging has not deployed and passed.

set -euo pipefail

readonly ROOT=/opt/fcos
readonly STAGING_RELEASES="$ROOT/releases"
readonly STAGING_ENV="$ROOT/env/staging.env"
readonly PRODUCTION_RELEASES="$ROOT/production/releases"
readonly PRODUCTION_ENV="$ROOT/env/production.env"
readonly PRODUCTION_PROJECT=fcos-prod

log() { printf '[fcos-deploy] %s\n' "$*"; }
fail() { printf '[fcos-deploy] error: %s\n' "$*" >&2; exit 1; }

if [ "${SSH_ORIGINAL_COMMAND:-}" = "" ]; then
  fail "no command given. Use: deploy <commit-sha>, promote <commit-sha> or reports <commit-sha>"
fi

read -r -a args <<<"$SSH_ORIGINAL_COMMAND"
command="${args[0]:-}"
case "$command" in
  deploy | promote | reports) ;;
  *) fail "only the 'deploy', 'promote' and 'reports' commands are permitted" ;;
esac
if [ "${#args[@]}" -ne 2 ]; then
  fail "usage: $command <commit-sha>"
fi

sha="${args[1]}"
case "$sha" in
  *[!0-9a-f]* | "")
    fail "the commit SHA must be lowercase hexadecimal"
    ;;
esac
if [ "${#sha}" -lt 40 ]; then
  fail "the commit SHA looks incomplete"
fi

# Fetching the reports is read-only and needs no release on disk beyond the one
# the staging deploy left behind.
if [ "$command" = "reports" ]; then
  scan_dir="$STAGING_RELEASES/$sha/scan"
  [ -d "$scan_dir" ] || fail "no scan reports for $sha"
  if ! tar -cf - -C "$scan_dir" .; then
    fail "the scan reports could not be read"
  fi
  exit 0
fi

if [ "$command" = "deploy" ]; then
  releases="$STAGING_RELEASES"
  env_file="$STAGING_ENV"
  deploy_env=staging
  project=fcos
  run_scan=1
else
  releases="$PRODUCTION_RELEASES"
  env_file="$PRODUCTION_ENV"
  deploy_env=production
  project="$PRODUCTION_PROJECT"
  run_scan=0
fi

# The compose file names the project fcos, which owns the staging volumes. A
# production deploy that reused that name would attach to staging's databases.
if [ "$deploy_env" = "production" ] && [ "$project" = "fcos" ]; then
  fail "production must not use the fcos compose project"
fi

[ -f "$env_file" ] || fail "the environment file $env_file is missing"

staging_record="$STAGING_RELEASES/$sha/deploy/last-deployment.txt"

# Only a release that staging already deployed and that passed its smoke
# checks may reach production.
if [ "$command" = "promote" ]; then
  [ -f "$staging_record" ] ||
    fail "$sha has not been deployed to staging; promote only a staging-tested release"
  grep -qx 'smoke=0' "$staging_record" ||
    fail "$sha did not pass the staging smoke checks"
fi

release_dir="$releases/$sha"
mkdir -p "$releases"

# The stream carries the whole repository tree, so the release directory holds
# a checkout of the commit.
work="$(mktemp -d "$releases/.unpack.XXXXXX")"
cleanup() { rm -rf "$work"; }
trap cleanup EXIT

log "receiving the release"
if ! tar -xf - -C "$work"; then
  fail "the release stream could not be read"
fi

[ -f "$work/deploy/compose.yaml" ] || fail "the release is missing deploy/compose.yaml"
[ -f "$work/deploy/compose.deploy.yaml" ] || fail "the release is missing deploy/compose.deploy.yaml"
[ -f "$work/tools/ci/verify-images.sh" ] || fail "the release is missing the verification script"

# Replace any previous checkout of the same SHA so the release directory holds
# exactly this release.
rm -rf "$release_dir"
mv "$work" "$release_dir"
trap - EXIT

log "deploying $sha to $deploy_env"
cd "$release_dir/deploy"
IMAGE_TAG="$sha" \
DEPLOY_ENV="$deploy_env" \
COMPOSE_PROJECT="$project" \
ENV_FILE="$env_file" \
DEPLOY_DIR="$release_dir/deploy" \
VERIFY_SCRIPT="$release_dir/tools/ci/verify-images.sh" \
  ./deploy.sh

# The promoted images must be the exact ones staging tested. The digest lives
# in each environment's deployment record, so the two can be compared.
if [ "$command" = "promote" ]; then
  production_record="$release_dir/deploy/last-deployment.txt"
  for key in image_player image_performance image_match image_medical image_contract image_frontend; do
    tested="$(grep -m1 "^$key=" "$staging_record" | cut -d= -f2-)"
    promoted="$(grep -m1 "^$key=" "$production_record" | cut -d= -f2-)"
    if [ -z "$tested" ] || [ -z "$promoted" ] || [ "$tested" != "$promoted" ]; then
      fail "the promoted $key digest does not match the staging-tested digest"
    fi
  done
  log "the promoted digests match the staging-tested digests"
fi

# The passive scan runs on the host, so it reaches the frontend on the Compose
# edge network without publishing a port. It runs for staging only and is never
# pointed at production.
if [ "$run_scan" = "1" ] && [ "${SKIP_SCAN:-0}" != "1" ]; then
  log "running the passive baseline scan"
  scan_dir="$release_dir/scan"
  mkdir -p "$scan_dir"
  if ZAP_TARGET="http://frontend:8080" \
     ZAP_NETWORK="${project}_edge" \
     ZAP_MINUTES="${ZAP_MINUTES:-2}" \
       "$release_dir/tools/ci/zap-baseline.sh" "$scan_dir"; then
    log "the passive scan found no high-risk finding"
  else
    echo "error: the passive scan found a high-risk finding" >&2
    exit 1
  fi
fi

log "done ($deploy_env)"
