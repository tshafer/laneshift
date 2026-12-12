#!/usr/bin/env bash
# Rails + Rust lane + Go lane behind laneshift-proxy. Needs ruby >= 3.2, go, cargo and a running Redis.
#   ./run.sh          serve on http://127.0.0.1:3920 until Ctrl-C
#   ./run.sh smoke    start everything, run smoke.rb against the proxy, stop
# SESSION_STORE=cache keeps sessions in Redis. REDIS_URL defaults to redis://127.0.0.1:6379/0.
set -euo pipefail
cd "$(dirname "$0")"
RAILS_PORT=${RAILS_PORT:-3917} RUST_PORT=${RUST_PORT:-3918} GO_PORT=${GO_PORT:-3919} PORT=${PORT:-3920}
export LANESHIFT_RAILS_URL=http://127.0.0.1:$RAILS_PORT
export LANESHIFT_RUST_URL=http://127.0.0.1:$RUST_PORT LANESHIFT_GO_URL=http://127.0.0.1:$GO_PORT
export LANESHIFT_CONFIG="$PWD/storage/laneshift/config.json" DEMO_DB="$PWD/storage/development.sqlite3"
export BUNDLE_PATH=vendor/bundle

for p in "$RAILS_PORT" "$RUST_PORT" "$GO_PORT" "$PORT"; do
  if (exec 3<>"/dev/tcp/127.0.0.1/$p") 2>/dev/null; then echo "port $p is taken" >&2; exit 1; fi
done

mkdir -p storage tmp
bundle install --quiet
bin/rails db:schema:load db:seed
bin/rails laneshift:export
(cd go && go build -o go-lane .)
(cd rust && cargo build --quiet)
(cd ../../../proxy && go build -o "$OLDPWD/tmp/laneshift-proxy" .)

pids=()
trap 'kill "${pids[@]}" 2>/dev/null || true' EXIT
bundle exec puma -b "tcp://127.0.0.1:$RAILS_PORT" config.ru >tmp/rails.log 2>&1 & pids+=($!)
LISTEN=127.0.0.1:$RUST_PORT rust/target/debug/rust-lane >tmp/rust.log 2>&1 & pids+=($!)
LISTEN=127.0.0.1:$GO_PORT go/go-lane >tmp/go.log 2>&1 & pids+=($!)
tmp/laneshift-proxy --listen "127.0.0.1:$PORT" --config "$LANESHIFT_CONFIG" --access-log off >tmp/proxy.log 2>&1 & pids+=($!)

for p in "$RAILS_PORT" "$RUST_PORT" "$GO_PORT" "$PORT"; do
  for _ in $(seq 100); do
    (exec 3<>"/dev/tcp/127.0.0.1/$p") 2>/dev/null && continue 2
    sleep 0.2
  done
  echo "nothing came up on port $p; see demo/tmp/*.log" >&2; exit 1
done

if [ "${1:-}" = smoke ]; then
  ruby smoke.rb "http://127.0.0.1:$PORT"
else
  echo "http://127.0.0.1:$PORT  (ada@example.com / correct-horse-demo)"
  wait
fi
