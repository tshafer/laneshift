#!/usr/bin/env bash
# End to end: log in on AdonisJS through laneshift-proxy, then check that the Rust and Go
# lanes recognise the user, check CSRF and share the cache. Once per session driver.
# Needs node 24+, go, cargo, curl and a redis on 127.0.0.1:6379 (only db 14, prefix
# ls-adonis-demo:). Run `npm install` here first. Stops only the processes it started.
set -euo pipefail
cd "$(dirname "$0")"
. ./env.sh
PROXY_PORT=18620
PROXY=http://127.0.0.1:$PROXY_PORT
WORK=$(mktemp -d)
PIDS=()
fails=0

stop() {
  for pid in "${PIDS[@]:-}"; do [ -n "$pid" ] && kill "$pid" 2>/dev/null || true; done
  wait 2>/dev/null || true
  PIDS=()
}
trap 'stop; rm -rf "$WORK"' EXIT

for port in $PROXY_PORT 18621 18622 18623; do
  if (exec 3<>"/dev/tcp/127.0.0.1/$port") 2>/dev/null; then
    echo "port $port is in use; not starting" >&2
    exit 1
  fi
done

(cd ../../../proxy && go build -o "$WORK/proxy" .)
(cd lanes/go && go build -o "$WORK/go-lane" .)
(cd lanes/rust && cargo build -q)

mkdir -p tmp
rm -f tmp/db.sqlite3
node ace migration:run >/dev/null
node ace laneshift:export-config

check() { # name, expected, actual
  if [[ "$3" == *"$2"* ]]; then
    echo "  ok    $1"
  else
    echo "  FAIL  $1: wanted '$2', got '$3'"
    fails=$((fails + 1))
  fi
}
req() { curl -sS -m 10 -b "$WORK/jar" -c "$WORK/jar" -w ' [%{http_code}]' "$@"; }

for driver in cookie redis database; do
  echo "SESSION_DRIVER=$driver"
  export SESSION_DRIVER=$driver
  rm -f "$WORK/jar"

  node --import=@poppinss/ts-exec bin/server.ts >"$WORK/node.log" 2>&1 &
  PIDS+=($!)
  (cd lanes/go && exec "$WORK/go-lane") >"$WORK/go.log" 2>&1 &
  PIDS+=($!)
  (cd lanes/rust && exec ./target/debug/demo-rust-lane) >"$WORK/rust.log" 2>&1 &
  PIDS+=($!)
  # The proxy refuses to start while its fallback lane (AdonisJS) is down.
  for port in 18621 18622 18623; do
    for _ in $(seq 150); do
      curl -sf -m 1 "http://127.0.0.1:$port/__laneshift/health" >/dev/null 2>&1 && break
      node -e 'setTimeout(()=>{},200)'
    done
  done
  "$WORK/proxy" --listen 127.0.0.1:$PROXY_PORT --config tmp/laneshift/config.json --access-log off >"$WORK/proxy.log" 2>&1 &
  PIDS+=($!)

  for _ in $(seq 100); do
    curl -sf -m 1 $PROXY/__laneshift/health >/dev/null 2>&1 && break
    node -e 'setTimeout(()=>{},200)'
  done
  check "every lane healthy" '"ok":true' "$(curl -sS -m 5 $PROXY/__laneshift/health || true)"
  [ "$fails" = 0 ] || { tail -20 "$WORK"/*.log; exit 1; }

  check "guest is rejected by rust" '[401]' "$(req $PROXY/rust/whoami)"
  check "guest is rejected by go" '[401]' "$(req $PROXY/go/whoami)"

  token=$(req $PROXY/ | sed -n 's/.*name="_csrf" value="\([^"]*\)".*/\1/p' | head -1)
  check "log in on adonis" '[302]' "$(req -o /dev/null $PROXY/login --data-urlencode "_csrf=$token" -d email=demo@example.com -d password=secret-password)"

  me=$(req $PROXY/node/whoami)
  token=$(sed -n 's/.*"csrfToken":"\([^"]*\)".*/\1/p' <<<"$me")
  check "node knows user 1" '"userId":1' "$me"
  for lane in node rust go; do
    check "$lane route is served by $lane" "x-laneshift-lane: $lane" "$(req -D - -o /dev/null $PROXY/$lane/whoami | tr '[:upper:]' '[:lower:]')"
  done
  check "rust knows user 1" '"userId":"1"' "$(req $PROXY/rust/whoami)"
  check "go knows user 1" '"userId":"1"' "$(req $PROXY/go/whoami)"

  xsrf=$(awk '$6 == "XSRF-TOKEN" { print $7 }' "$WORK/jar")
  for lane in rust go; do
    url=$PROXY/$lane/cache/from-$lane
    check "$lane POST without token" '[403]' "$(req $url -d value=x)"
    check "$lane POST with a wrong token" '[403]' "$(req $url -d value=x -H 'x-csrf-token: abcdefgh-nope')"
    check "$lane POST with x-csrf-token" '[200]' "$(req $url -d "value=hi-from-$lane" -H "x-csrf-token: $token")"
    check "$lane POST with _csrf field" '[200]' "$(req $url -d "value=hi-from-$lane" --data-urlencode "_csrf=$token")"
    check "$lane POST with x-xsrf-token" '[200]' "$(req $url -d "value=hi-from-$lane" -H "x-xsrf-token: $xsrf")"
    check "adonis reads $lane's cache entry" "\"value\":\"hi-from-$lane\"" "$(req $PROXY/node/cache/from-$lane)"
  done

  check "node writes the cache" '"ok":true' "$(req $PROXY/node/cache/from-node -H "x-csrf-token: $token" -H 'content-type: application/json' -d '{"value":"hi-from-node"}')"
  check "rust reads it" '"value":"hi-from-node"' "$(req $PROXY/rust/cache/from-node)"
  check "go reads it" '"value":"hi-from-node"' "$(req $PROXY/go/cache/from-node)"
  check "rust reads go's entry" '"value":"hi-from-go"' "$(req $PROXY/rust/cache/from-go)"

  req $PROXY/node/cache/tagged -H "x-csrf-token: $token" -H 'content-type: application/json' -d '{"value":"tagged","tag":"demo"}' >/dev/null
  check "rust reads a tagged entry" '"value":"tagged"' "$(req $PROXY/rust/cache/tagged)"
  check "go reads a tagged entry" '"value":"tagged"' "$(req $PROXY/go/cache/tagged)"
  check "adonis deletes by tag" '"ok":true' "$(req -X DELETE $PROXY/node/cache-tags/demo -H "x-csrf-token: $token")"
  check "rust sees the tag deletion" '"value":null' "$(req $PROXY/rust/cache/tagged)"
  check "go sees the tag deletion" '"value":null' "$(req $PROXY/go/cache/tagged)"

  cp "$WORK/jar" "$WORK/before-logout"
  check "log out on adonis" '[302]' "$(req -o /dev/null $PROXY/logout --data-urlencode "_csrf=$token")"
  check "rust sees the logout" '[401]' "$(req $PROXY/rust/whoami)"
  check "go sees the logout" '[401]' "$(req $PROXY/go/whoami)"
  # A stateful store forgets the old id; the cookie store cannot revoke a copied cookie.
  if [ "$driver" != cookie ]; then
    check "old cookie is dead in rust" '[401]' "$(curl -sS -m 5 -b "$WORK/before-logout" -w ' [%{http_code}]' $PROXY/rust/whoami)"
    check "old cookie is dead in go" '[401]' "$(curl -sS -m 5 -b "$WORK/before-logout" -w ' [%{http_code}]' $PROXY/go/whoami)"
  fi
  stop
done

[ "$fails" = 0 ] && echo "all passed" || { echo "$fails failed"; exit 1; }
