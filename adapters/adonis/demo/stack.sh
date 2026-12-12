# Sourced by run.sh and e2e.sh: build the proxy and lanes, start the four processes,
# stop exactly those processes again.
. ./env.sh
PROXY_PORT=18620
PROXY=http://127.0.0.1:$PROXY_PORT
WORK=$(mktemp -d)
PIDS=()

die() { echo "$*" >&2; exit 1; }

stop() {
  for pid in "${PIDS[@]:-}"; do [ -n "$pid" ] && kill "$pid" 2>/dev/null || true; done
  wait 2>/dev/null || true
  PIDS=()
}
trap 'stop; rm -rf "$WORK"' EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

listening() { (exec 3<>"/dev/tcp/$1/$2") 2>/dev/null; }

prepare() {
  for tool in node npm go cargo curl; do
    command -v "$tool" >/dev/null || die "$tool is not installed"
  done
  node -e 'process.exit(process.versions.node.split(".")[0] >= 24 ? 0 : 1)' || die "needs Node 24 or newer, this is $(node -v)"
  listening "$REDIS_HOST" "$REDIS_PORT" || die "no redis on $REDIS_HOST:$REDIS_PORT; start one first"
  for port in $PROXY_PORT 18621 18622 18623; do
    ! listening 127.0.0.1 "$port" || die "port $port is in use (is the demo already running?)"
  done

  echo "Installing AdonisJS packages..."
  # npm does not notice edits to a copied file: dependency, so always take it again.
  rm -rf node_modules/laneshift-adonis
  npm install --no-audit --no-fund --loglevel=error >/dev/null
  echo "Building the proxy and the Go and Rust lanes (the first Rust build takes a minute)..."
  (cd ../../../proxy && go build -o "$WORK/proxy" .)
  (cd lanes/go && go build -o "$WORK/go-lane" .)
  (cd lanes/rust && cargo build -q --release)
  mkdir -p tmp
}

# Waits for the health endpoint of the process started last.
healthy() { # port, name
  for _ in $(seq 150); do
    curl -sf -m 1 "http://127.0.0.1:$1/__laneshift/health" >/dev/null 2>&1 && return 0
    kill -0 "${PIDS[${#PIDS[@]} - 1]}" 2>/dev/null || break
    node -e 'setTimeout(()=>{},200)'
  done
  tail -20 "$WORK/$2.log" >&2
  die "$2 did not start (log above)"
}

start_stack() {
  node ace migration:run >"$WORK/migrate.log" 2>&1 || { cat "$WORK/migrate.log" >&2; die "migration failed"; }
  node ace laneshift:export-config >/dev/null
  node --import=@poppinss/ts-exec bin/server.ts >"$WORK/node.log" 2>&1 &
  PIDS+=($!)
  healthy 18621 node
  (cd lanes/rust && exec ./target/release/demo-rust-lane) >"$WORK/rust.log" 2>&1 &
  PIDS+=($!)
  healthy 18622 rust
  (cd lanes/go && exec "$WORK/go-lane") >"$WORK/go.log" 2>&1 &
  PIDS+=($!)
  healthy 18623 go
  "$WORK/proxy" --listen 127.0.0.1:$PROXY_PORT --config tmp/laneshift/config.json --access-log off >"$WORK/proxy.log" 2>&1 &
  PIDS+=($!)
  healthy $PROXY_PORT proxy
}
