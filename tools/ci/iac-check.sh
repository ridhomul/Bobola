#!/usr/bin/env bash
set -euo pipefail

# Infrastructure-as-code security checks for the Compose stack.
#
# Why this exists rather than a generic IaC scanner: `trivy config`, KICS, and
# Checkov all have a Docker Compose ruleset, and every one of them flags
# `${VAR:?message}` interpolation as a hard-coded secret and the Falco socket
# mount as an exposed host directory. Those are the intended design here (see
# ADR-0008 for DB-less Kong, ADR-0017 for Falco), so a generic scanner would
# either fail the build permanently or force suppressions, and CONSTRAINTS.md
# forbids both. The invariants below are the ones this project actually asserts,
# and each one is verified against the rendered Compose model, not the YAML
# text, so an anchor, an override, or an overlay cannot slip past it.
#
# Trivy still scans the Dockerfiles separately: `dockerfile` is a real ruleset
# with no project-specific false positives.
#
# Usage:
#   tools/ci/iac-check.sh            # Dockerfile scan + Compose invariants
#   tools/ci/iac-check.sh compose    # Compose invariants only
#   tools/ci/iac-check.sh dockerfile # Dockerfile misconfiguration scan only
#
# Optional:
#   TRIVY_VERSION   Default: 0.76.2 (the version pinned everywhere else)
#   TRIVY_SEVERITY  Default: MEDIUM,HIGH,CRITICAL
#   IMAGE_TAG       Rendered-image tag, so the deploy overlay can be rendered.
#                   Default: 40 * a

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$repo_root"

scope="${1:-all}"
trivy_version="${TRIVY_VERSION:-0.76.2}"
severity="${TRIVY_SEVERITY:-MEDIUM,HIGH,CRITICAL}"
image_tag="${IMAGE_TAG:-$(printf 'a%.0s' {1..40})}"

case "$scope" in
  all | compose | dockerfile) ;;
  *)
    echo "error: unknown scope '$scope'; use all, compose or dockerfile" >&2
    exit 1
    ;;
esac

failures=0
pass() { printf 'ok    %s\n' "$*"; }
fail() { failures=$((failures + 1)); printf 'FAIL  %s\n' "$*" >&2; }

run_dockerfile() {
  echo "== Dockerfile misconfiguration"

  # Trivy's `dockerfile` ruleset only, so Gitleaks stays the single owner of
  # secret detection and this check cannot duplicate it.
  if ! docker run --rm \
    -v "$PWD:/src:ro" \
    -v "$HOME/.cache/trivy:/root/.cache/trivy" \
    "aquasec/trivy:$trivy_version" config \
    --quiet \
    --severity "$severity" \
    --misconfig-scanners dockerfile \
    --exit-code 1 \
    /src; then
    fail "Trivy found a Dockerfile misconfiguration at MEDIUM or above"
  else
    pass "Trivy found no Dockerfile misconfiguration at MEDIUM or above"
  fi
}

run_compose() {
  echo "== Compose invariants"

  # The renderer's stderr is kept, not discarded: on the runner a missing
  # Compose plugin or an unreadable env example is the likely failure, and a
  # one-line "could not render" would hide which.
  local rendered render_err
  render_err="$(mktemp)"
  rendered="$(cd deploy &&
    IMAGE_TAG="$image_tag" docker compose \
      -f compose.yaml -f compose.deploy.yaml \
      --env-file .env.example config --format json 2>"$render_err")" || {
    fail "the Compose model could not be rendered (deploy/compose.yaml + compose.deploy.yaml)"
    sed -n '1,10p' "$render_err" >&2
    rm -f "$render_err"
    return
  }
  rm -f "$render_err"

  if [ -z "$rendered" ]; then
    fail "the Compose renderer printed no model"
    return
  fi

  # The checks read a nested JSON model, so they are a Python heredoc rather
  # than shell conditionals. Passing the model as a file keeps quoting out of
  # the picture.
  local model_file
  model_file="$(mktemp)"
  printf '%s' "$rendered" > "$model_file"

  if python3 - "$model_file" <<'PY'
import json
import sys

with open(sys.argv[1], encoding="utf-8") as handle:
    model = json.load(handle)
services = model.get("services", {})
networks = model.get("networks", {})
problems: list[str] = []
notes: list[str] = []

# 1. Segmentation: service-to-service traffic stays on an internal network, so
#    a compromised service cannot reach the internet by default, and PostgreSQL
#    is never reachable from an external network.
backend = networks.get("backend", {})
if backend.get("internal") is True:
    notes.append("backend network is internal")
else:
    problems.append("the backend network is not internal; service traffic can route externally")

for name in ("postgres", "kong"):
    svc = services.get(name)
    if svc is None:
        problems.append(f"service {name} is missing from the model")
        continue
    nets = set((svc.get("networks") or {}).keys())
    if "backend" not in nets:
        problems.append(f"{name} is not attached to the internal backend network")
    if svc.get("ports"):
        problems.append(f"{name} publishes a host port; it must stay reachable only inside Compose")

# 2. Only the frontend may publish a port, and only on loopback.
for name, svc in services.items():
    ports = svc.get("ports") or []
    if not ports:
        continue
    if name != "frontend":
        problems.append(f"{name} publishes {len(ports)} host port(s); only frontend may")
        continue
    for port in ports:
        host_ip = str(port.get("host_ip") or "")
        if host_ip not in ("127.0.0.1", "::1"):
            problems.append(f"frontend publishes {port.get('published')} on {host_ip or 'every interface'}, not loopback")

# 3. No service escalates privileges through setuid/setgid binaries, and none
#    runs privileged or in the host namespaces.
for name, svc in services.items():
    if svc.get("privileged") is True:
        problems.append(f"{name} runs privileged")
    if svc.get("pid") == "host" or svc.get("network_mode") == "host" or svc.get("ipc") == "host":
        problems.append(f"{name} shares a host namespace")
    opts = svc.get("security_opt") or []
    if not any(str(o).startswith("no-new-privileges") for o in opts):
        problems.append(f"{name} does not set no-new-privileges")

# 4. Capabilities are dropped unless explicitly added. Nothing but Falco (a
#    separate Compose project) needs a capability.
for name, svc in services.items():
    if svc.get("cap_add"):
        problems.append(f"{name} adds capabilities {svc['cap_add']}; the application stack needs none")

# 5. Stateful and configuration volumes are not writable where they need not be.
for name, svc in services.items():
    for volume in svc.get("volumes") or []:
        if not isinstance(volume, dict):
            continue
        source = str(volume.get("source") or "")
        if not source.startswith("/"):
            continue
        if source in ("/etc", "/var/run/docker.sock", "/"):
            read_only = volume.get("read_only") is True or str(volume.get("mode", "")).endswith("ro")
            if not read_only:
                problems.append(f"{name} mounts {source} writable")

for note in notes:
    print(f"note  {note}")
for problem in problems:
    print(f"FAIL  {problem}")
if problems:
    sys.exit(1)
print("ok    Compose invariants hold")
PY
  then
    :
  else
    failures=$((failures + 1))
  fi
  rm -f "$model_file"
}
if [ "$scope" = "all" ] || [ "$scope" = "dockerfile" ]; then
  run_dockerfile
fi
if [ "$scope" = "all" ] || [ "$scope" = "compose" ]; then
  run_compose
fi

if [ "$failures" -ne 0 ]; then
  echo "error: infrastructure-as-code checks failed" >&2
  exit 1
fi

echo "infrastructure-as-code checks completed (scope=$scope)"
