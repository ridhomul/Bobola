#!/usr/bin/env bash
# Forced command for the CI deploy key on the deployment host.
#
# The CI key may run exactly two things: deploy a release, and fetch the scan
# reports that a deploy produced. Everything else is rejected.
#
# A release arrives as a tar stream on standard input, produced by
# `git archive` in CI, so the files on the host are exactly the ones committed
# with the images. The host needs no repository credentials of its own.
#
# Usage over SSH:
#   git archive --format=tar <commit-sha> | ssh deploy@host deploy <commit-sha>
#   ssh deploy@host reports <commit-sha> > reports.tar.gz

set -euo pipefail

readonly ROOT=/opt/fcos
readonly RELEASES="$ROOT/releases"
readonly STAGING_ENV="$ROOT/env/staging.env"

log() { printf '[fcos-deploy] %s\n' "$*"; }
fail() { printf '[fcos-deploy] error: %s\n' "$*" >&2; exit 1; }

if [ "${SSH_ORIGINAL_COMMAND:-}" = "" ]; then
  fail "no command given. Use: deploy <commit-sha> or reports <commit-sha>"
fi

read -r -a args <<<"$SSH_ORIGINAL_COMMAND"
command="${args[0]:-}"
if [ "$command" != "deploy" ] && [ "$command" != "reports" ]; then
  fail "only the 'deploy' and 'reports' commands are permitted"
fi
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

release_dir="$RELEASES/$sha"

# Fetching the reports is read-only and needs no release on disk beyond the
# one the deploy left behind.
if [ "$command" = "reports" ]; then
  scan_dir="$release_dir/scan"
  [ -d "$scan_dir" ] || fail "no scan reports for $sha"
  if ! tar -cf - -C "$scan_dir" .; then
    fail "the scan reports could not be read"
  fi
  exit 0
fi

[ -f "$STAGING_ENV" ] || fail "the environment file $STAGING_ENV is missing"

mkdir -p "$release_dir"

# The stream carries the whole repository tree, so the release directory holds
# a checkout of the commit.
work="$(mktemp -d "$RELEASES/.unpack.XXXXXX")"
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

log "deploying $sha"
cd "$release_dir/deploy"
IMAGE_TAG="$sha" \
ENV_FILE="$STAGING_ENV" \
DEPLOY_DIR="$release_dir/deploy" \
VERIFY_SCRIPT="$release_dir/tools/ci/verify-images.sh" \
  ./deploy.sh

# The passive scan runs on the host, so it reaches the frontend on the Compose
# edge network without publishing a port. It is never pointed at production.
if [ "${SKIP_SCAN:-0}" != "1" ]; then
  log "running the passive baseline scan"
  scan_dir="$release_dir/scan"
  mkdir -p "$scan_dir"
  if ZAP_TARGET="http://frontend:8080" \
     ZAP_NETWORK="${COMPOSE_PROJECT_NAME:-fcos}_edge" \
     ZAP_MINUTES="${ZAP_MINUTES:-2}" \
       "$release_dir/tools/ci/zap-baseline.sh" "$scan_dir"; then
    log "the passive scan found no high-risk finding"
  else
    echo "error: the passive scan found a high-risk finding" >&2
    exit 1
  fi
fi

log "done (staging)"
