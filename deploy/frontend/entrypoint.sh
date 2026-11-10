#!/bin/sh
set -eu

: "${CLERK_PUBLISHABLE_KEY:?set CLERK_PUBLISHABLE_KEY}"

printf '{"clerkPublishableKey":"%s"}\n' "$CLERK_PUBLISHABLE_KEY" \
  > /usr/share/nginx/html/config.json

exec "$@"
