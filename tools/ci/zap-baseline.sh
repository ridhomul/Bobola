#!/usr/bin/env bash
set -euo pipefail

# Runs the passive OWASP ZAP baseline scan against a deployed environment and
# fails on a high-risk finding.
#
# The scan is passive. It spiders the target and reads the responses; it sends
# no attack payloads. It is only ever pointed at staging.
#
# Usage:
#   ZAP_TARGET=http://frontend:8080 tools/ci/zap-baseline.sh [output-dir]
#
# Required:
#   ZAP_TARGET      URL of the deployed frontend, reachable from the scan
#                   container.
#
# Optional:
#   ZAP_NETWORK     Docker network the scan container joins. Default: the
#                   Compose edge network of the target environment.
#   ZAP_IMAGE       Default: ghcr.io/zaproxy/zaproxy:stable
#   ZAP_MINUTES     Spider budget in minutes. Default: 2
#   ZAP_MAX_MINUTES Overall time budget. Default: 10
#
# The reports are written as zap-report.html, zap-report.md, and zap-report.json.

target="${ZAP_TARGET:-}"
network="${ZAP_NETWORK:-}"
image="${ZAP_IMAGE:-ghcr.io/zaproxy/zaproxy:stable}"
minutes="${ZAP_MINUTES:-2}"
max_minutes="${ZAP_MAX_MINUTES:-10}"

outdir="${1:-$(pwd)}"
mkdir -p "$outdir"
# Docker needs an absolute path for a bind mount source. The scan runs with the
# report directory as its working directory, so a relative path would mount the
# wrong directory and the report would not be written.
outdir="$(cd "$outdir" && pwd)"

if [ -z "$target" ]; then
  echo "error: ZAP_TARGET is required" >&2
  exit 1
fi

# The scan must never reach production. The host name of the target decides
# whether it is allowed, so a misconfigured variable fails before the scan.
case "$target" in
  *production* | *prod*)
    echo "error: refusing to scan a production target" >&2
    exit 1
    ;;
esac

network_args=()
if [ -n "$network" ]; then
  network_args=(--network "$network")
fi

echo "==> passive baseline scan of $target"
# The scan image runs as its own account and needs to write its own working
# files, so it is not overridden to the calling user. The report directory is
# made writable for the container's account instead. It holds only scan
# output, which is not sensitive.
chmod 0777 "$outdir"

docker run --rm \
  "${network_args[@]}" \
  -v "$outdir:/zap/wrk:rw" \
  "$image" \
  zap-baseline.py \
  -t "$target" \
  -m "$minutes" \
  -T "$max_minutes" \
  -r zap-report.html \
  -w zap-report.md \
  -J zap-report.json \
  -I \
  || true

json="$outdir/zap-report.json"
if [ ! -f "$json" ]; then
  echo "error: the scan produced no report" >&2
  exit 1
fi

# The baseline exit code counts warnings, not risk. Read the report instead and
# fail on a high-risk finding, which is the bar the release process sets.
#
# ZAP reports a risk code: 3 is High, 2 Medium, 1 Low, 0 Informational. The
# riskdesc string reads "Medium (High)", where the first word is the risk and
# the word in brackets is the confidence, so the code is the reliable field.
high="$(python3 - "$json" <<'PY'
import json
import sys

HIGH_RISK = 3

with open(sys.argv[1], encoding="utf-8") as handle:
    report = json.load(handle)

risks: dict[str, list[str]] = {}
count = 0
for site in report.get("site", []):
    for finding in site.get("alerts", []):
        risk_code = finding.get("riskcode")
        if risk_code is None:
            desc = finding.get("riskdesc") or "Unknown"
            risk = desc.split("(")[0].strip()
        else:
            risk = {3: "High", 2: "Medium", 1: "Low", 0: "Informational"}.get(
                int(risk_code), "Unknown"
            )
        title = (
            finding.get("alert")
            or finding.get("title")
            or finding.get("name")
            or ""
        )
        risks.setdefault(risk, []).append(title)
        if risk == "High":
            count += 1

for risk, titles in sorted(risks.items()):
    print(f"{risk}: {len(titles)}", file=sys.stderr)
    for title in titles:
        print(f"  - {title}", file=sys.stderr)

print(count)
PY
)"

if [ "${high:-0}" -gt 0 ]; then
  echo "error: the passive scan found ${high} high-risk finding(s)" >&2
  exit 1
fi

echo "passive baseline scan completed with no high-risk finding"
