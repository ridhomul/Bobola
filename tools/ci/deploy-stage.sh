#!/usr/bin/env bash
set -euo pipefail

# Travis stage that deploys the release to the staging host.
#
# The release travels to the host as a tar stream produced by `git archive`, so
# the host receives exactly the committed tree and needs no repository
# credentials of its own. The host verifies every image signature before it
# pulls, starts the stack, waits for health, and runs the smoke checks.
#
# Required Travis variables:
#   DEPLOY_SSH_KEY_B64   Base64 of the deploy private key.
#   DEPLOY_HOST          Host address.
#   DEPLOY_USER          Host account. Default: deploy.
#   DEPLOY_KNOWN_HOSTS   Pinned host keys, comma separated.
#
# The key never reaches the log: it is written to a file with mode 600 and
# removed on exit.

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$repo_root"

host="${DEPLOY_HOST:-}"
user="${DEPLOY_USER:-deploy}"
known_hosts="${DEPLOY_KNOWN_HOSTS:-}"

if [ -z "$host" ]; then
  echo "error: DEPLOY_HOST is not set" >&2
  exit 1
fi
if [ -z "${DEPLOY_SSH_KEY_B64:-}" ]; then
  echo "error: DEPLOY_SSH_KEY_B64 is not set" >&2
  exit 1
fi
if [ -z "$known_hosts" ]; then
  echo "error: DEPLOY_KNOWN_HOSTS is not set" >&2
  exit 1
fi

sha="${TRAVIS_COMMIT:-$(git rev-parse HEAD)}"
if [ "${#sha}" -lt 40 ]; then
  echo "error: the commit SHA looks incomplete" >&2
  exit 1
fi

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

echo "==> deploying $sha to $user@$host"
git archive --format=tar "$sha" |
  ssh "${ssh_options[@]}" "$user@$host" "deploy $sha" |
  tee "$workdir/deploy.out"

# The host returns the scan reports over the same channel. Extract them so they
# can be kept as build artifacts.
mkdir -p scan
python3 - "$workdir/deploy.out" scan <<'PY'
import base64
import pathlib
import sys

log = pathlib.Path(sys.argv[1]).read_text(errors="replace")
outdir = pathlib.Path(sys.argv[2])

begin = "[fcos-deploy] report-begin "
end = "[fcos-deploy] report-end "

for line in log.splitlines():
    if line.startswith(begin):
        name = line[len(begin):].strip()
        continue
    if line.startswith(end):
        name = None
        continue
    if name:
        (outdir / name).write_bytes(base64.b64decode(line))

written = sorted(p.name for p in outdir.iterdir())
if written:
    print(f"==> retrieved {', '.join(written)}")
PY

echo "==> deployed $sha"
