#!/usr/bin/env bash
set -euo pipefail

# Software Composition Analysis: audits the dependency graphs committed to the
# repository and fails on a HIGH or CRITICAL advisory that has a fix available.
#
# Trivy scans built images, so a vulnerable dependency shipped in an image is
# caught there. This gate covers what the image scan cannot see: the Go module
# graph before a binary is built, and the npm lockfile before an install.
#
# A failure to *run* the audit is reported separately from a finding. An audit
# that could not reach the advisory database proves nothing, so it fails the
# gate with a distinct message instead of being mistaken for a vulnerability.
#
# Usage:
#   tools/ci/sca.sh            # audit everything
#   tools/ci/sca.sh go         # Go modules only
#   tools/ci/sca.sh npm        # frontend lockfile only
#
# Optional:
#   GO_IMAGE             Default: golang:1.27.4 (the Go release that fixes
#                        GO-2026-6859 in net/http; 1.27.3 fails the gate).
#   NODE_IMAGE           Default: node:24.21.0-alpine
#   GOVULNCHECK_VERSION  Default: v1.10.0
#   SCA_SEVERITY         npm audit threshold. Default: high
#   SCA_ATTEMPTS         Retries when an audit cannot reach its database.
#                        Default: 3

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$repo_root"

scope="${1:-all}"
go_image="${GO_IMAGE:-golang:1.27.4}"
node_image="${NODE_IMAGE:-node:24.21.0-alpine}"
govulncheck_version="${GOVULNCHECK_VERSION:-v1.10.0}"
severity="${SCA_SEVERITY:-high}"
attempts="${SCA_ATTEMPTS:-3}"

case "$scope" in
  all | go | npm) ;;
  *)
    echo "error: unknown scope '$scope'; use all, go or npm" >&2
    exit 1
    ;;
esac

findings=0
unavailable=0

# Runs a command with retries and classifies the outcome from the exit status.
#
#   0  the audit ran and found nothing
#   1  the audit ran and found something
#   2  the audit could not run (its data source was unreachable)
#
# govulncheck reserves exit 3 for findings and exit 1 for an operational
# failure. `go run` rewrites both to 1, so the installed binary is invoked
# directly; collapsing them would report a network blip as a vulnerability.
with_retry() {
  local name="$1" log="$2"
  shift 2

  local attempt=1 code
  while :; do
    echo "==> $name (attempt $attempt/$attempts)"
    code=0
    "$@" >"$log" 2>&1 || code=$?
    cat "$log"

    case "$code" in
      0) return 0 ;;
      3) return 1 ;;
      1 | 2)
        if grep -qiE 'could not|failed to (download|fetch|query|install)|connection reset|temporary failure|no such host|i/o timeout|fetching vulnerabilities|network is unreachable|dial tcp|proxyconnect' "$log"; then
          if [ "$attempt" -lt "$attempts" ]; then
            echo "==> $name could not reach its data source; retrying" >&2
            attempt=$((attempt + 1))
            sleep $((attempt * 5))
            continue
          fi
          echo "error: $name could not run after $attempts attempts" >&2
        else
          echo "error: $name failed to run; see the output above" >&2
        fi
        return 2
        ;;
      *)
        echo "error: $name exited with unexpected status $code" >&2
        return 2
        ;;
    esac
  done
}

run_go() {
  # One container audits every module. govulncheck is installed once instead of
  # once per module: five installs meant five chances to hit the module proxy
  # and roughly five times the wall-clock for no extra coverage.
  #
  # govulncheck reads the module graph and the call sites, so it reports only
  # vulnerabilities the code can actually reach, not every advisory in go.sum.
  local log
  log="$(mktemp)"
  with_retry "govulncheck (all modules)" "$log" \
    docker run --rm \
    -v "$PWD:/repo" \
    -w /repo \
    -v "$HOME/go/pkg/mod:/go/pkg/mod" \
    -v "$HOME/.cache/go-build:/root/.cache/go-build" \
    "$go_image" sh -c "
      set -e
      go install golang.org/x/vuln/cmd/govulncheck@$govulncheck_version >/dev/null 2>&1
      bin=\"\$(go env GOPATH)/bin/govulncheck\"
      status=0
      for dir in services/*/; do
        [ -f \"\$dir/go.mod\" ] || continue
        echo \"== \$dir\"
        module_status=0
        (cd \"\$dir\" && \"\$bin\" ./...) || module_status=\$?
        if [ \"\$module_status\" -eq 3 ]; then
          status=3
        elif [ \"\$module_status\" -ne 0 ] && [ \"\$status\" -eq 0 ]; then
          status=1
        fi
      done
      exit \$status
    "
  case $? in
    0) ;;
    1) findings=$((findings + 1)) ;;
    *) unavailable=$((unavailable + 1)) ;;
  esac
  rm -f "$log"
}

run_npm() {
  # `npm ci` is not used here: the audit reads the committed lockfile and the
  # manifest, and does not need node_modules to resolve the advisory tree.
  # Installing would also run lifecycle scripts, which a dependency gate must
  # not do on a machine it does not trust.
  local log
  log="$(mktemp)"
  with_retry "npm audit" "$log" \
    docker run --rm \
    -v "$PWD/frontend:/app:ro" \
    -w /app \
    -v "$HOME/.npm:/root/.npm" \
    "$node_image" sh -c "npm audit --audit-level=$severity"
  case $? in
    0) ;;
    1) findings=$((findings + 1)) ;;
    *) unavailable=$((unavailable + 1)) ;;
  esac
  rm -f "$log"
}

if [ "$scope" = "all" ] || [ "$scope" = "go" ]; then
  run_go
fi
if [ "$scope" = "all" ] || [ "$scope" = "npm" ]; then
  run_npm
fi

if [ "$unavailable" -ne 0 ]; then
  echo "error: $unavailable audit(s) could not run because the data source was unreachable" >&2
  echo "this is not a clean result: rerun the job once the network recovers" >&2
fi
if [ "$findings" -ne 0 ]; then
  echo "error: the dependency audit found a HIGH or CRITICAL advisory with a fix available" >&2
  echo "hint: fix or upgrade the dependency, or record an approved exception with a review date in docs/ci-security-pipeline.md" >&2
fi

if [ "$unavailable" -ne 0 ] || [ "$findings" -ne 0 ]; then
  exit 1
fi

echo "dependency audit completed with no blocking advisory (scope=$scope)"
