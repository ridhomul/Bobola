#!/usr/bin/env bash
set -euo pipefail

# Host posture check: the CIS Benchmark controls this deployment can actually
# enforce. It runs against a live host and asserts the expected value rather
# than printing a report a human has to interpret, so it can gate a release.
#
# The controls are the subset of the CIS Docker Benchmark and the CIS Ubuntu
# Linux Benchmark that this architecture depends on. Controls that do not apply
# (Kubernetes, an audit daemon the host does not run) are listed in
# docs/operations/host-hardening.md with the reason, not asserted here.
#
# Usage, on the deployment host:
#   tools/ci/host-posture.sh
#
# Usage against a remote host:
#   ssh <host> 'tools/ci/host-posture.sh'
#
# Exit status: 0 when every asserted control holds, 1 otherwise.

failures=0
checks=0

pass() { checks=$((checks + 1)); printf 'ok    %s\n' "$*"; }
fail() {
  checks=$((checks + 1))
  failures=$((failures + 1))
  printf 'FAIL  %s\n' "$*" >&2
}

# Runs a command as root. The checks read root-owned configuration.
root() { sudo -n "$@" 2>/dev/null; }

if ! sudo -n true 2>/dev/null; then
  echo "error: this script needs passwordless sudo to read root-owned configuration" >&2
  exit 1
fi

echo "== SSH"

sshd_config="$(root sshd -T || true)"
if [ -z "$sshd_config" ]; then
  fail "sshd -T produced no configuration; cannot verify SSH controls"
else
  value() { printf '%s\n' "$sshd_config" | awk -v key="$1" '$1 == key { print $2 }'; }

  if [ "$(value permitrootlogin)" = "no" ]; then
    pass "PermitRootLogin is disabled"
  else
    fail "PermitRootLogin is not 'no' (got '$(value permitrootlogin)')"
  fi

  if [ "$(value passwordauthentication)" = "no" ]; then
    pass "PasswordAuthentication is disabled"
  else
    fail "PasswordAuthentication is not 'no' (got '$(value passwordauthentication)')"
  fi

  if [ "$(value permitemptypasswords)" = "no" ]; then
    pass "PermitEmptyPasswords is disabled"
  else
    fail "PermitEmptyPasswords is not 'no'"
  fi

  if [ "$(value x11forwarding)" = "no" ]; then
    pass "X11Forwarding is disabled"
  else
    fail "X11Forwarding is not 'no'"
  fi

  maxauth="$(value maxauthtries)"
  if [ -n "$maxauth" ] && [ "$maxauth" -le 4 ] 2>/dev/null; then
    pass "MaxAuthTries is bounded (${maxauth} <= 4)"
  else
    fail "MaxAuthTries is not bounded at 4 or below (got '${maxauth:-unset}')"
  fi
fi

echo "== Firewall"

if root ufw status | grep -q "^Status: active"; then
  pass "UFW is active"
else
  fail "UFW is not active"
fi

# The origin must not answer on the public interface. Only 22 and 443 may be
# published; every other port is reachable at most from loopback.
unexpected="$(root ufw status | awk '/ALLOW IN/ { print $1 }' | grep -vE '^(22/tcp|443/tcp)$' | tr '\n' ' ' || true)"
if [ -z "$unexpected" ]; then
  pass "UFW publishes only SSH and HTTPS"
else
  fail "UFW allows unexpected inbound ports: $unexpected"
fi
echo "== Docker daemon"

daemon_json="/etc/docker/daemon.json"
if root test -f "$daemon_json"; then
  pass "$daemon_json is present"
else
  fail "$daemon_json is missing; Docker defaults are in effect unrecorded"
fi

# A restart policy does not replace health checks, but an unbounded log driver
# fills the 29 GB disk and takes both environments down with it.
if root grep -q '"max-size"' "$daemon_json" 2>/dev/null; then
  pass "Docker log driver is size-bounded"
else
  fail "Docker log driver has no max-size bound; the disk can fill"
fi

if root docker info --format '{{.LiveRestoreEnabled}}' 2>/dev/null | grep -qi true; then
  pass "Live restore is enabled; containers survive a daemon restart"
else
  # Not a blocking control: the Compose restart policy already recovers the
  # stack, and live restore changes daemon behaviour on upgrade. Recorded so a
  # reader is not surprised when a daemon restart bounces containers.
  printf 'note  live restore is disabled; a daemon restart stops every container\n'
fi

echo "== Kernel and container isolation"

# A container escape via a user namespace is far cheaper when the host allows
# unprivileged user namespaces without restriction.
if [ -f /proc/sys/kernel/unprivileged_userns_clone ]; then
  if [ "$(cat /proc/sys/kernel/unprivileged_userns_clone)" = "1" ]; then
    printf 'note  unprivileged user namespaces are enabled (kernel default)\n'
  fi
fi

if root sysctl -n kernel.randomize_va_space 2>/dev/null | grep -qx 2; then
  pass "ASLR is fully enabled"
else
  fail "ASLR is not fully enabled (kernel.randomize_va_space != 2)"
fi

if root sysctl -n net.ipv4.ip_forward 2>/dev/null | grep -qx 0; then
  pass "IP forwarding is disabled on the host"
else
  printf 'note  IP forwarding is enabled; expected when Docker publishes ports\n'
fi

printf '\n%d checks, %d failure(s)\n' "$checks" "$failures"
if [ "$failures" -ne 0 ]; then
  exit 1
fi
