#!/usr/bin/env bash
# One command: install, migrate, seed, build the lanes, start everything, print the URLs.
set -euo pipefail
cd "$(dirname "$0")"
DEMO=$PWD; ROOT=$(cd .. && pwd); RUN=$DEMO/.run; mkdir -p "$RUN"
PORT=${PORT:-8080}; PHP_PORT=${PHP_PORT:-8000}; RUST_PORT=${RUST_PORT:-7001}; GO_PORT=${GO_PORT:-7002}; REDIS_PORT=${REDIS_PORT:-6390}
export REDIS_PORT APP_URL="${APP_URL:-http://localhost:$PORT}"
export LANESHIFT_LISTEN="127.0.0.1:$PORT"  # laneshift:top reads the proxy console here
export LANE_RUST_URL="http://127.0.0.1:$RUST_PORT" LANE_GO_URL="http://127.0.0.1:$GO_PORT"  # so the exported route map follows custom ports

say() { printf '\n\033[1m==> %s\033[0m\n' "$*"; }
need() { command -v "$1" >/dev/null || { echo "missing: $1 ($2)"; exit 1; }; }
need php "brew install php"; need composer "brew install composer"; need go "brew install go"
need redis-server "brew install redis"
[ -x "$HOME/.cargo/bin/cargo" ] && export PATH="$HOME/.cargo/bin:$PATH"
need cargo "https://rustup.rs"
php -r 'exit(extension_loaded("redis") ? 0 : 1);' || { echo "missing the PHP redis extension (pecl install redis)"; exit 1; }

PIDS=()
cleanup() { echo; echo "stopping…"; for p in "${PIDS[@]:-}"; do kill "$p" 2>/dev/null || true; done; [ -f "$RUN/redis.pid" ] && kill "$(cat "$RUN/redis.pid")" 2>/dev/null || true; }
trap cleanup EXIT INT TERM
start() { local name=$1; shift; "$@" >"$RUN/$name.log" 2>&1 & PIDS+=($!); echo "  started $name (pid $!, log demo/.run/$name.log)"; }

say "Redis (private instance on port $REDIS_PORT, your own Redis on 6379 is not touched)"
redis-cli -p "$REDIS_PORT" ping >/dev/null 2>&1 || { redis-server --port "$REDIS_PORT" --dir "$RUN" --pidfile "$RUN/redis.pid" --save "" --appendonly no --daemonize yes >/dev/null; sleep 0.5; }
redis-cli -p "$REDIS_PORT" ping >/dev/null || { echo "could not start redis on $REDIS_PORT"; exit 1; }

say "Laravel app"
[ -f .env ] || cp .env.example .env
composer install --no-interaction --quiet
grep -q '^APP_KEY=.\+' .env || php artisan key:generate --quiet
touch database/database.sqlite
php artisan migrate --force --quiet
php artisan db:seed --force --quiet
php artisan config:clear --quiet
php artisan demo:export-config
php artisan laneshift:models

say "Demo assets (Vue + Inertia)"
[ -f package.json ] && command -v npm >/dev/null && { { [ -d node_modules ] || npm ci --silent; } && npm run build --silent >"$RUN/demo-build.log" 2>&1 && echo "  built demo assets (public/build)" || echo "  demo asset build failed, see demo/.run/demo-build.log"; }

say "Docs site"
if [ -f "$ROOT/docs/package.json" ] && command -v npm >/dev/null; then
  (cd "$ROOT/docs" && { [ -d node_modules ] || npm ci --silent; } && npm run build --silent >"$RUN/docs-build.log" 2>&1) && echo "  built docs" || echo "  docs build failed, see demo/.run/docs-build.log"
else echo "  docs/ not present on this branch, /docs will say so"; fi

say "Marketing site"
if [ -f "$ROOT/site/package.json" ] && command -v npm >/dev/null; then
  (cd "$ROOT/site" && { [ -d node_modules ] || npm ci --silent; } && npm run build --silent >"$RUN/site-build.log" 2>&1) && echo "  built site (/site/)" || echo "  site build failed, see demo/.run/site-build.log"
fi

say "Building lanes"
(cd lanes/rust && cargo build --release --quiet) && echo "  rust lane built"
(cd lanes/go && mkdir -p bin && go build -o bin/lane-go .) && echo "  go lane built"
(cd "$ROOT/proxy" && go build -o "$DEMO/lanes/bin-laneshift-proxy" .) && echo "  proxy built"

say "Starting"
export PHP_CLI_SERVER_WORKERS=4
export DEMO_DB="$DEMO/database/database.sqlite" DATABASE_URL="sqlite://$DEMO/database/database.sqlite" REDIS_URL="redis://127.0.0.1:$REDIS_PORT/0"
_rp=$REDIS_PORT; _au=$APP_URL; set -a; . ./.env; set +a; REDIS_PORT=$_rp; APP_URL=$_au   # lanes read the same env as Laravel (APP_KEY, SESSION_*, CACHE_PREFIX, REDIS_*)
export LANESHIFT_CONFIG="$DEMO/storage/laneshift/config.json"
start php php artisan serve --host=127.0.0.1 --port="$PHP_PORT"
start queue php artisan queue:work redis --queue=default --sleep=1 --tries=3
start rust env PORT="$RUST_PORT" lanes/rust/target/release/laneshift-demo-rust
start go env PORT="$GO_PORT" lanes/go/bin/lane-go
mkdir -p storage/laneshift; : > storage/laneshift/access.jsonl
start proxy lanes/bin-laneshift-proxy --listen "127.0.0.1:$PORT" --config "$LANESHIFT_CONFIG" --php "http://127.0.0.1:$PHP_PORT" --access-log "$DEMO/storage/laneshift/access.jsonl"

for i in $(seq 1 40); do curl -fs "http://127.0.0.1:$PORT/__laneshift/health" >/dev/null 2>&1 && break; sleep 0.5; done
curl -fs "http://127.0.0.1:$PORT/__laneshift/health" >/dev/null || { echo "The stack did not come up. Look at demo/.run/*.log"; exit 1; }

B=http://localhost:$PORT
cat <<EOF

  Laneshift demo is up (log in with demo@example.com / password)

  Site            $B/
  Demo home       $B/demo/home
  Shop (php)      $B/shop
  Route map       $B/demo/routes
  Search (rust)   $B/demo/search
  Export (go)     $B/demo/export
  Session / CSRF  $B/demo/session
  Cache + lock    $B/demo/cache
  Queues          $B/demo/queue
  Models          $B/demo/models
  Shadow diffs    $B/demo/shadow
  Edge (SSE, WS) $B/demo/edge
  Benchmarks      $B/demo/bench
  Doctor          $B/demo/doctor
  Docs            $B/docs/

  Ctrl-C stops everything.
EOF
wait
