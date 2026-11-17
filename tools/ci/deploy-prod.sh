#!/usr/bin/env bash
set -euo pipefail

# Travis stage that promotes a staging-tested release to production.
#
# It runs only for an annotated release tag that records the owner approval,
# and it promotes the same commit SHA that staging already tested. The host
# refuses a release staging has not deployed and compares the promoted image
# digests against the staging-tested ones, so production never receives a
# different artifact from the one that passed staging.
#
# Required Travis variables:
#   DEPLOY_SSH_KEY_B64   Base64 of the deploy private key.
#   DEPLOY_HOST          Host address.
#   DEPLOY_USER          Host account. Default: deploy.
#   DEPLOY_KNOWN_HOSTS   Pinned host keys, comma separated.
#
# The approval is recorded in the annotated tag message as a line:
#   Approved-by: <name>
# Tag creation is restricted to the owner by a GitHub tag protection rule, so
# the tag is both the approval and the trigger.

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$repo_root"

fail() {
  echo "error: $*" >&2
  exit 1
}

host="${DEPLOY_HOST:-}"
user="${DEPLOY_USER:-deploy}"
known_hosts="${DEPLOY_KNOWN_HOSTS:-}"

[ -n "$host" ] || fail "DEPLOY_HOST is not set"
[ -n "${DEPLOY_SSH_KEY_B64:-}" ] || fail "DEPLOY_SSH_KEY_B64 is not set"
[ -n "$known_hosts" ] || fail "DEPLOY_KNOWN_HOSTS is not set"

tag="${TRAVIS_TAG:-}"
[ -n "$tag" ] || fail "this stage runs only for a release tag, not a branch build"

sha="${TRAVIS_COMMIT:-$(git rev-parse HEAD)}"
[ "${#sha}" -ge 40 ] || fail "the commit SHA looks incomplete"

# The tag must point at the commit the pipeline built.
tag_commit="$(git rev-parse "${tag}^{commit}" 2>/dev/null || true)"
[ "$tag_commit" = "$sha" ] || fail "the tag $tag does not point at $sha"

# A lightweight tag has no message, so this fails closed. The approval has to
# be recorded in the annotated tag itself.
tag_message="$(git tag -l --format='%(contents)' "$tag")"
if ! printf '%s\n' "$tag_message" | grep -qE '^Approved-by: [^[:space:]].*$'; then
  fail "the tag $tag has no 'Approved-by:' line; the owner approval is not recorded"
fi

echo "==> promoting $sha to production"

workdir="$(mktemp -d)"
cleanup() {
  rm -rf "$workdir"
}
trap cleanup EXIT

key_file="$workdir/deploy_key"
printf '%s' "$DEPLOY_SSH_KEY_B64" | base64 -d > "$key_file"
chmod 600 "$key_file"

hosts_file="$workdir/known_hosts"
printf '%s' "$known_hosts" | tr ',' '\n' | grep -v '^$' > "$hosts_file"
chmod 600 "$hosts_file"

ssh_options=(
  -i "$key_file"
  -o "UserKnownHostsFile=$hosts_file"
  -o StrictHostKeyChecking=yes
  -o BatchMode=yes
  -o ConnectTimeout=15
  -o IdentitiesOnly=yes
)

git archive --format=tar "$sha" |
  ssh "${ssh_options[@]}" "$user@$host" "promote $sha" |
  tee "$workdir/promote.out"

echo "==> promoted $sha to production"
