#!/usr/bin/env bash
set -euo pipefail

# Software Composition Analysis: audits the dependency graphs committed to the
# repository and fails on a HIGH or CRITICAL advisory that has a fix available.
#
# Trivy scans built images, so a vulnerable dependency shipped in an image is
# caught there. This gate covers what the image scan cannot see: the Go module
# graph before a binary is built, and the npm lockfile before an install.
#
# Usage:
#   tools/ci/sca.sh            # audit everything
#   tools/ci/sca.sh go         # Go modules only
#   tools/ci/sca.sh npm        # frontend lockfile only
#
# Optional:
#   GO_IMAGE          Default: golang:1.27.4 (the Go release that fixes
#                     GO-2026-6859 in net/http; 1.27.3 fails the gate).
#   NODE_IMAGE        Default: node:24.21.0-alpine
#   GOVULNCHECK_VERSION  Default: v1.10.0
#   SCA_SEVERITY      npm audit threshold. Default: high

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$repo_root"

scope="${1:-all}"
go_image="${GO_IMAGE:-golang:1.27.4}"
node_image="${NODE_IMAGE:-node:24.21.0-alpine}"
govulncheck_version="${GOVULNCHECK_VERSION:-v1.10.0}"
severity="${SCA_SEVERITY:-high}"

case "$scope" in
  all | go | npm) ;;
  *)
    echo "error: unknown scope '$scope'; use all, go or npm" >&2
    exit 1
    ;;
esac

fail=0

run_go() {
  # govulncheck reads the module graph and the call sites, so it reports only
  # vulnerabilities the code can actually reach, not every advisory in go.sum.
  for module in services/*/go.mod; do
    dir="$(dirname "$module")"
    echo "==> govulncheck $dir"
    # The exit code is captured rather than propagated so one failing module
    # does not hide the others. All modules are audited before the gate fails.
    if ! docker run --rm \
      -v "$PWD/$dir:/src" \
      -w /src \
      -v "$HOME/go/pkg/mod:/go/pkg/mod" \
      -v "$HOME/.cache/go-build:/root/.cache/go-build" \
      "$go_image" sh -c "go run golang.org/x/vuln/cmd/govulncheck@$govulncheck_version ./..."; then
      fail=1
    fi
  done
}

run_npm() {
  # `npm ci` is not used here: the audit reads the committed lockfile and the
  # manifest, and does not need node_modules to resolve the advisory tree.
  # Installing would also execute lifecycle scripts, which this gate must not
  # do on a machine it does not trust.
  echo "==> npm audit frontend/package-lock.json"
  if ! docker run --rm \
    -v "$PWD/frontend:/app:ro" \
    -w /app \
    -v "$HOME/.npm:/root/.npm" \
    "$node_image" sh -c "npm audit --audit-level=$severity" ; then
    fail=1
  fi
}

if [ "$scope" = "all" ] || [ "$scope" = "go" ]; then
  run_go
fi
if [ "$scope" = "all" ] || [ "$scope" = "npm" ]; then
  run_npm
fi

if [ "$fail" -ne 0 ]; then
  echo "error: the dependency audit found a HIGH or CRITICAL advisory with a fix available" >&2
  echo "hint: fix or upgrade the dependency, or record an approved exception with a review date in docs/ci-security-pipeline.md" >&2
  exit 1
fi

echo "dependency audit completed with no blocking advisory (scope=$scope)"
