#!/usr/bin/env bash
set -euo pipefail

# Restores one encrypted backup into a scratch PostgreSQL container and checks
# that the restored tables hold the row counts recorded at backup time. The
# running stack is never touched: the scratch container is separate and is
# removed on exit.
#
# Run where the age private key is held, not on the deployment host:
#   AGE_IDENTITY_FILE=fcos-backup.key tools/restore-verify.sh <backup-dir>
#
# Required:
#   AGE_IDENTITY_FILE   age private key file.
#   <backup-dir>        a directory produced by tools/backup.sh.

backup_dir="${1:-}"
identity="${AGE_IDENTITY_FILE:-}"

fail() {
  echo "error: $*" >&2
  exit 1
}

[ -n "$backup_dir" ] || fail "usage: AGE_IDENTITY_FILE=<key> $0 <backup-dir>"
[ -d "$backup_dir" ] || fail "backup directory $backup_dir does not exist"
[ -n "$identity" ] || fail "AGE_IDENTITY_FILE is not set"
[ -f "$identity" ] || fail "age identity file $identity does not exist"
command -v age >/dev/null 2>&1 || fail "age is not installed"
command -v docker >/dev/null 2>&1 || fail "docker is not installed"
[ -f "$backup_dir/SHA256SUMS" ] || fail "$backup_dir is not a backup: SHA256SUMS is missing"
[ -f "$backup_dir/manifest.txt" ] || fail "$backup_dir is not a backup: manifest.txt is missing"

echo "==> verifying the encrypted artifacts against SHA256SUMS"
( cd "$backup_dir" && sha256sum -c SHA256SUMS )

tmp="$(mktemp -d)"
name="fcos-restore-verify-$$"
cleanup() {
  docker rm -f "$name" >/dev/null 2>&1 || true
  rm -rf "$tmp"
}
trap cleanup EXIT
chmod 700 "$tmp"

echo "==> decrypting"
for f in "$backup_dir"/*.age; do
  age -d -i "$identity" "$f" > "$tmp/$(basename "${f%.age}")"
done

echo "==> checking the photo archive"
tar -tzf "$tmp/player-photos.tar.gz" >/dev/null

password="$(head -c 24 /dev/urandom | base64 | tr -d '/+=')"

echo "==> starting a scratch database"
docker run -d --name "$name" \
  -e POSTGRES_PASSWORD="$password" \
  -e POSTGRES_USER=postgres \
  -e POSTGRES_DB=postgres \
  postgres:18.6 >/dev/null

for i in $(seq 1 60); do
  if docker exec "$name" pg_isready -U postgres -d postgres >/dev/null 2>&1; then
    break
  fi
  if [ "$i" -eq 60 ]; then
    fail "the scratch database did not become ready"
  fi
  sleep 2
done

# Roles from the source cluster may already exist in the scratch container, so
# global restore tolerates duplicate-object errors; the data restore below is
# what the counts verify.
echo "==> restoring globals"
docker exec -i "$name" psql -U postgres -d postgres -q \
  < "$tmp/globals.sql" >/dev/null 2>&1 || true

for db in fcos_player fcos_performance fcos_match fcos_medical fcos_contract; do
  echo "==> restoring $db"
  docker exec -i "$name" createdb -U postgres "$db"
  docker exec -i "$name" pg_restore -U postgres -d "$db" \
    --no-owner --no-privileges < "$tmp/$db.dump"
done

echo "==> verifying row counts"
failures=0
while IFS='=' read -r key expected; do
  [ -n "$key" ] || continue
  db="${key%%.*}"
  table="${key#*.}"
  actual="$(docker exec "$name" psql -U postgres -d "$db" -tAc \
    "select count(*) from $table")"
  if [ "$actual" = "$expected" ]; then
    printf 'ok   %s.%s = %s\n' "$db" "$table" "$actual"
  else
    printf 'FAIL %s.%s expected %s got %s\n' "$db" "$table" "$expected" "$actual" >&2
    failures=$((failures + 1))
  fi
done < <(sed -n '/^-- row counts$/,$p' "$backup_dir/manifest.txt" | tail -n +2)

if [ "$failures" -ne 0 ]; then
  fail "$failures table count(s) did not match"
fi

echo "restore verification passed"
