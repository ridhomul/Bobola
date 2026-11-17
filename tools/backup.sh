#!/usr/bin/env bash
set -euo pipefail

# Backs up one environment's five databases, the PostgreSQL globals, and the
# profile-photo volume, encrypting every artifact with age before it is written
# to the backup directory.
#
# Run on the deployment host:
#   BACKUP_AGE_RECIPIENT=age1... tools/backup.sh staging
#   BACKUP_AGE_RECIPIENT=age1... tools/backup.sh production
#
# Required:
#   BACKUP_AGE_RECIPIENT   age public key of the off-host key holder.
#
# Optional:
#   COMPOSE_PROJECT        Default: fcos for staging, fcos-prod for production.
#   BACKUP_ROOT            Default: /opt/fcos/backups
#   BACKUP_KEEP_DAYS       Default: 30
#
# The private key never exists on this host. The public key encrypts but cannot
# decrypt, so a stolen disk or backup directory yields ciphertext only. The
# application environment file is deliberately not backed up: it holds secrets
# and does not belong in a database archive.

env_name="${1:-staging}"
case "$env_name" in
  staging) default_project=fcos ;;
  production) default_project=fcos-prod ;;
  *)
    echo "error: environment must be 'staging' or 'production'" >&2
    exit 1
    ;;
esac

project="${COMPOSE_PROJECT:-$default_project}"
recipient="${BACKUP_AGE_RECIPIENT:-}"
root="${BACKUP_ROOT:-/opt/fcos/backups}"
keep_days="${BACKUP_KEEP_DAYS:-30}"
databases=(fcos_player fcos_performance fcos_match fcos_medical fcos_contract)

if [ -z "$recipient" ]; then
  echo "error: BACKUP_AGE_RECIPIENT is not set; refusing to write an unencrypted backup" >&2
  exit 1
fi
command -v age >/dev/null 2>&1 || {
  echo "error: age is not installed" >&2
  exit 1
}

postgres_id="$(docker ps -q \
  -f "label=com.docker.compose.project=$project" \
  -f "label=com.docker.compose.service=postgres" | head -n 1)"
if [ -z "$postgres_id" ]; then
  echo "error: the $project postgres container is not running" >&2
  exit 1
fi

volume="$(docker volume ls -q \
  -f "label=com.docker.compose.project=$project" \
  -f "label=com.docker.compose.volume=player-photos" | head -n 1)"
if [ -z "$volume" ]; then
  echo "error: the $project player-photos volume is missing" >&2
  exit 1
fi

pg_user="$(docker exec "$postgres_id" printenv POSTGRES_USER)"
if [ -z "$pg_user" ]; then
  echo "error: POSTGRES_USER is not set in the postgres container" >&2
  exit 1
fi

stamp="$(date -u +%Y%m%dT%H%M%SZ)"
outdir="$root/$env_name/$stamp"
if ! mkdir -p "$outdir"; then
  echo "error: cannot create $outdir" >&2
  exit 1
fi
chmod 700 "$outdir"

tmp="$(mktemp -d)"
cleanup() { rm -rf "$tmp"; }
trap cleanup EXIT
chmod 700 "$tmp"

echo "==> dumping $env_name databases"
for db in "${databases[@]}"; do
  # pg_dump connects over the container's local socket as the image's own
  # account, so no password is placed on a command line.
  docker exec -i "$postgres_id" pg_dump -U "$pg_user" -d "$db" -Fc \
    > "$tmp/$db.dump"
done

echo "==> dumping globals"
# docker exec runs as the image's OS user, so the database role must be named
# explicitly; without -U, pg_dumpall would try to connect as root.
docker exec -i "$postgres_id" pg_dumpall -U "$pg_user" --globals-only \
  > "$tmp/globals.sql"

echo "==> archiving profile photos"
# Streaming to stdout means the archive is owned by the invoking account on the
# host rather than by root inside the container.
docker run --rm --user 0 -v "$volume:/data:ro" postgres:18.6 \
  tar -czf - -C /data . > "$tmp/player-photos.tar.gz"

# Row counts let a restore prove it recovered the same data, not just a schema.
# They are numbers, not record contents, so they may sit in the manifest.
echo "==> recording row counts"
counts_file="$tmp/counts.txt"
: > "$counts_file"
while IFS=: read -r db table; do
  count="$(docker exec "$postgres_id" psql -U "$pg_user" -d "$db" -tAc \
    "select count(*) from $table")"
  printf '%s.%s=%s\n' "$db" "$table" "$count" >> "$counts_file"
done <<'EOF'
fcos_player:players
fcos_performance:performances
fcos_match:matches
fcos_medical:medical_records
fcos_contract:contracts
EOF

echo "==> encrypting"
artifacts=()
for db in "${databases[@]}"; do
  artifacts+=("$db.dump")
done
artifacts+=(globals.sql player-photos.tar.gz)

for name in "${artifacts[@]}"; do
  age -r "$recipient" -o "$outdir/$name.age" "$tmp/$name"
done

( cd "$outdir" && sha256sum ./*.age > SHA256SUMS )

{
  echo "environment=$env_name"
  echo "project=$project"
  echo "created_at=$(date -u +%Y-%m-%dT%H:%M:%SZ)"
  echo "recipient=$recipient"
  for name in "${artifacts[@]}"; do
    echo "artifact=$name.age size=$(stat -c %s "$outdir/$name.age")"
  done
  echo "-- row counts"
  cat "$counts_file"
} > "$outdir/manifest.txt"

echo "==> pruning backups older than ${keep_days} days"
find "$root/$env_name" -mindepth 1 -maxdepth 1 -type d \
  -mtime "+$keep_days" -print -exec rm -rf {} + 2>/dev/null || true

total="$(du -sh "$outdir" | cut -f1)"
echo "==> backup complete: $outdir ($total, encrypted)"
