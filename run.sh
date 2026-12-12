#!/usr/bin/env bash
# One command, whole product: marketing site (/), docs (/docs/) and the live demo (/demo/…),
# all on one origin through laneshift-proxy. Wraps demo/run.sh (which builds everything).
#   ./run.sh                      -> http://localhost:8080/
#   PORT=9090 PHP_PORT=8123 ./run.sh
set -euo pipefail
cd "$(dirname "$0")"

# redis-server: PATH first, then DBngin (newest version), else say exactly what to do.
if ! command -v redis-server >/dev/null; then
  for d in $(ls -d /Users/Shared/DBngin/redis/*/bin 2>/dev/null | sort -V -r); do
    [ -x "$d/redis-server" ] && { export PATH="$d:$PATH"; echo "using redis-server from $d"; break; }
  done
fi
command -v redis-server >/dev/null || {
  echo "!! redis-server not found on PATH or in /Users/Shared/DBngin/redis/*/bin."
  echo "   Install it (brew install redis) or DBngin, then re-run. The demo runs its own private Redis on :${REDIS_PORT:-6390}."
  exit 1
}

# PHP_PORT: honour the override; if busy, pick the next free port and say so.
busy() { lsof -nP -iTCP:"$1" -sTCP:LISTEN >/dev/null 2>&1; }
export PORT=${PORT:-8080} PHP_PORT=${PHP_PORT:-8000}
busy "$PORT" && { echo "!! port $PORT (proxy) is in use. Free it or run: PORT=<other> ./run.sh"; exit 1; }
if busy "$PHP_PORT"; then
  old=$PHP_PORT; while busy "$PHP_PORT"; do PHP_PORT=$((PHP_PORT + 1)); done
  echo "!! :$old is taken, Laravel will use :$PHP_PORT (override with PHP_PORT=<n>)"
fi

exec demo/run.sh
