#!/usr/bin/env bash
# Switches the container log forwarding from the plain file-tailing config to
# the two-stage JSON decode.
#
# Run on the deployment host, after the change is merged to main:
#   sudo ./deploy/newrelic/install-logging.sh
#
# Why the old configs must be removed in the same step: they tail the same
# files. Leaving both installed sends every log line to New Relic twice, which
# doubles ingest and makes counts wrong.

set -euo pipefail

readonly SRC_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
readonly LOGGING_DIR=/etc/newrelic-infra/logging.d

fail() { printf 'error: %s\n' "$*" >&2; exit 1; }

[ "$(id -u)" -eq 0 ] || fail "run as root (sudo)"

for f in parsers-fcos.conf fluentbit-fcos.conf; do
  [ -f "$SRC_DIR/$f" ] || fail "$SRC_DIR/$f is missing"
done

[ -d "$LOGGING_DIR" ] || fail "$LOGGING_DIR does not exist; is the agent installed?"

# The two-stage decode and the parsers it needs.
install -m 0644 "$SRC_DIR/parsers-fcos.conf" "$LOGGING_DIR/parsers-fcos.conf"
install -m 0644 "$SRC_DIR/fluentbit-fcos.conf" "$LOGGING_DIR/fcos-fluentbit.yml"

# Retire the file-tailing configs so lines are not forwarded twice.
for old in staging-containers.yml production-containers.yml; do
  if [ -f "$LOGGING_DIR/$old" ]; then
    mv "$LOGGING_DIR/$old" "$LOGGING_DIR/$old.retired"
    printf 'retired %s\n' "$old"
  fi
done

printf 'restarting the agent\n'
systemctl restart newrelic-infra

# Give the agent time to start Fluent Bit before judging it.
sleep 15
systemctl is-active --quiet newrelic-infra || fail "the agent did not come back up"

errors="$(journalctl -u newrelic-infra --since '1 minute ago' --no-pager 2>/dev/null |
  grep -iE 'parser .* is not registered|\[error\]' | head -5 || true)"
if [ -n "$errors" ]; then
  printf 'errors after restart:\n%s\n' "$errors" >&2
  fail "the agent logged parser errors; the decode is not working"
fi

cat <<'EOF'

Installed. Verify in New Relic with:

  SELECT count(*) FROM Log WHERE msg = 'http request' SINCE 10 minutes ago

A non-zero count means the payload is decoded. If it is zero while the
containers are logging, the parser is not applied.

Then confirm records are not duplicated:

  SELECT count(*) FROM Log WHERE environment = 'staging' SINCE 10 minutes ago

Compare against a short window before the change; a jump of about double means
an old config is still active.
EOF
