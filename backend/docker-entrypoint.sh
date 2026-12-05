#!/bin/sh
# Starts as root only to fix ownership of the mounted disk, then drops to the "app" user.
set -eu

mkdir -p /app/data
if [ "$(id -u)" = "0" ]; then
  [ "$(stat -c %u /app/data)" = "10001" ] || chown -R app:app /app/data
  exec setpriv --reuid=app --regid=app --init-groups "$0" "$@"
fi

# Safe to run on every start: it only adds missing content and creates the admin once.
/app/bin/seed

# Synthetic exhibition accounts and listings. Off unless LOAD_DEMO_DATA=true.
if [ "${LOAD_DEMO_DATA:-false}" = "true" ]; then
  # The default demo password is published in the README, so never use it on a public server.
  if [ -z "${DEMO_PASSWORD:-}" ] || [ "${DEMO_PASSWORD}" = "Demo-pass-2026" ]; then
    echo "LOAD_DEMO_DATA=true needs your own DEMO_PASSWORD (not the README default). Demo data skipped." >&2
  else
    /app/bin/demo
  fi
fi

exec /app/bin/api
