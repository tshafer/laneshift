#!/usr/bin/env bash
# End to end: log in on AdonisJS through laneshift-proxy, then check that the Rust and Go
# lanes recognise the user, render the console, check CSRF, share the cache, and that a route
# can be moved to any lane and back. Once per session driver. Same needs as run.sh (redis db 14, prefix ls-adonis-demo:, ports
# 18620-18623). Stops only the processes it started.
set -euo pipefail
cd "$(dirname "$0")"
. ./stack.sh
fails=0

prepare
rm -f tmp/db.sqlite3

check() { # name, expected, actual
  if [[ "$3" == *"$2"* ]]; then
    echo "  ok    $1"
  else
    echo "  FAIL  $1: wanted '$2', got '$3'"
    fails=$((fails + 1))
  fi
}
req() { curl -sS -m 10 -b "$WORK/jar" -c "$WORK/jar" -w ' [%{http_code}]' "$@"; }
# Ask one lane, whatever the route map says (loopback only, allow_force_lane).
as() { local lane=$1; shift; req -H "X-Laneshift-Force-Lane: $lane" "$@"; }
headers() { req -D - -o /dev/null "$@" | tr -d '\r' | tr '[:upper:]' '[:lower:]'; }
served_by() { headers "$@" | sed -n 's/^x-laneshift-lane: //p'; }
# Rewrite the exported route map in place, as a re-export would, and let the proxy hot-reload.
remap() { # JSON merged over the exported config
  node -e '
    const fs = require("node:fs"), file = "tmp/laneshift/config.json"
    const next = { ...JSON.parse(fs.readFileSync(file)), ...JSON.parse(process.argv[1]) }
    fs.writeFileSync(file + ".tmp", JSON.stringify(next))
    fs.renameSync(file + ".tmp", file)' "$1"
}
# Waits until /whoami is answered by the lane.
moved_to() { # lane, curl arguments
  local want=$1 got=; shift
  for _ in $(seq 50); do
    got=$(served_by "$@" $PROXY/whoami)
    [ "$got" = "$want" ] && break
    node -e 'setTimeout(()=>{},200)'
  done
  echo "$got"
}

for driver in cookie redis database; do
  echo "SESSION_DRIVER=$driver"
  export SESSION_DRIVER=$driver
  rm -f "$WORK/jar"
  start_stack

  check "every lane healthy" '"ok":true' "$(curl -sS -m 5 $PROXY/__laneshift/health || true)"

  for lane in rust go; do
    check "guest is rejected by $lane" '[401]' "$(as $lane $PROXY/whoami)"
    check "guest console goes to login ($lane)" '[303]' "$(as $lane -o /dev/null $PROXY/console)"
    direct=$(headers http://127.0.0.1:1862$([ $lane = rust ] && echo 2 || echo 3)/__laneshift/health -H 'x-laneshift-request-id: e2e-1' -H 'traceparent: 00-0af7651916cd43dd8448eb211c80319c-b7ad6b7169203331-01')
    check "$lane echoes the request id" 'x-laneshift-request-id: e2e-1' "$direct"
    check "$lane continues the trace" 'traceparent: 00-0af7651916cd43dd8448eb211c80319c-' "$direct"
  done
  direct=$(headers http://127.0.0.1:18621/__laneshift/health -H 'x-laneshift-request-id: e2e-1')
  check "adonis echoes the request id" 'x-laneshift-request-id: e2e-1' "$direct"
  check "guest sees the login page" 'Sign in</button>' "$(req $PROXY/)"
  check "guest console goes to login (node)" '[302]' "$(req -o /dev/null $PROXY/console)"

  token=$(req $PROXY/ | sed -n 's/.*name="_csrf" value="\([^"]*\)".*/\1/p' | head -1)
  check "wrong password goes back to the form" 'did not match' "$(req -L $PROXY/login --data-urlencode "_csrf=$token" -d email=demo@example.com -d password=nope)"
  token=$(req $PROXY/ | sed -n 's/.*name="_csrf" value="\([^"]*\)".*/\1/p' | head -1)
  check "log in on adonis" '[302]' "$(req -o /dev/null $PROXY/login --data-urlencode "_csrf=$token" -d email=demo@example.com -d password=secret-password)"

  me=$(req $PROXY/whoami)
  token=$(sed -n 's/.*"csrfToken":"\([^"]*\)".*/\1/p' <<<"$me")
  check "node knows user 1" '"userId":1' "$me"
  check "rust knows user 1" '"userId":"1"' "$(as rust $PROXY/whoami)"
  check "go knows user 1" '"userId":"1"' "$(as go $PROXY/whoami)"
  check "rust whoami has the email" '"email":"demo@example.com"' "$(as rust $PROXY/whoami)"
  check "go whoami has the email" '"email":"demo@example.com"' "$(as go $PROXY/whoami)"

  check "the switcher is told every lane" '"lanes":["go","node","rust"]' "$(req $PROXY/__laneshift/fallback)"
  for lane in node rust go; do
    cookie=(-H "cookie: laneshift_lane=$lane")
    check "switcher cookie moves /whoami to $lane" "$lane" "$(served_by "${cookie[@]}" $PROXY/whoami)"
    check "with cookie=$lane, /login stays on the origin" 'node' "$(served_by "${cookie[@]}" $PROXY/login)"
    page=$(as $lane $PROXY/console)
    check "$lane renders the console" "data-lane=\"$lane\"" "$page"
    check "$lane console shows the user" 'id="email">demo@example.com</dd>' "$page"
    check "$lane console shows the store" "<dd>$driver</dd>" "$page"
    [[ "$page" != *'{{'* ]] || check "$lane console has no unfilled placeholders" 'none' '{{'
    button=(as $lane $PROXY/cache/e2e-button -H 'accept: application/json' -H "referer: $PROXY/console" -d value=button)
    check "$lane console: 'Try without CSRF token' is refused" '[403]' "$("${button[@]}")"
    check "$lane console: 'Write' succeeds" '[200]' "$("${button[@]}" -H "x-csrf-token: $token")"
  done

  # Move a route with the route map: node -> rust -> go -> node, the same session throughout.
  for lane in rust go node; do
    remap "{\"routes\":[{\"path\":\"/whoami\",\"lane\":\"$lane\"}]}"
    check "route map moves /whoami to $lane" "$lane" "$(moved_to $lane)"
    check "$lane answers it for the same user" 'demo@example.com' "$(req $PROXY/whoami)"
  done
  check "a route rule beats the visitor's cookie" 'node' "$(served_by -H 'cookie: laneshift_lane=go' $PROXY/whoami)"
  canary='{"routes":[{"path":"/whoami","lane":"rust","canary":{"lane":"go","percent":PERCENT}}]}'
  remap "${canary/PERCENT/100}"
  check "canary 100% from rust to go" 'go' "$(moved_to go)"
  remap "${canary/PERCENT/0}"
  check "canary rolled back to rust" 'rust' "$(moved_to rust)"
  rm -f "$WORK/shadow.jsonl"
  remap "{\"shadow\":{\"report\":\"$WORK/shadow.jsonl\",\"sample\":1},\"routes\":[{\"path\":\"/whoami\",\"lane\":\"go\",\"shadow\":true,\"shadow_lane\":\"rust\"}]}"
  check "rust shadows go: go answers" 'go' "$(moved_to go)"
  for _ in $(seq 25); do [ -s "$WORK/shadow.jsonl" ] && break; req -o /dev/null $PROXY/whoami >/dev/null; node -e 'setTimeout(()=>{},200)'; done
  report=$(head -1 "$WORK/shadow.jsonl" 2>/dev/null || true)
  check "the shadow report compares go" '"lane":"go"' "$report"
  check "the shadow report compares rust" '"lane":"rust"' "$report"
  remap '{"routes":[]}'
  check "route removed: back on the origin" 'node' "$(moved_to node)"

  xsrf=$(awk '$6 == "XSRF-TOKEN" { print $7 }' "$WORK/jar")
  for lane in rust go; do
    url=$PROXY/cache/from-$lane
    post=(as $lane $url)
    check "$lane POST without token" '[403]' "$("${post[@]}" -d value=x)"
    check "$lane POST with a wrong token" '[403]' "$("${post[@]}" -d value=x -H 'x-csrf-token: abcdefgh-nope')"
    check "$lane POST with x-csrf-token" '[200]' "$("${post[@]}" -d "value=hi-from-$lane" -H "x-csrf-token: $token")"
    check "$lane POST with _csrf field" '[200]' "$("${post[@]}" -d "value=hi-from-$lane" --data-urlencode "_csrf=$token")"
    check "$lane POST with x-xsrf-token" '[200]' "$("${post[@]}" -d "value=hi-from-$lane" -H "x-xsrf-token: $xsrf")"
    check "adonis reads $lane's cache entry" "\"value\":\"hi-from-$lane\"" "$(req $PROXY/cache/from-$lane)"
  done

  check "node writes the cache" '"ok":true' "$(req $PROXY/cache/from-node -H "x-csrf-token: $token" -H 'content-type: application/json' -d '{"value":"hi-from-node"}')"
  check "rust reads it" '"value":"hi-from-node"' "$(as rust $PROXY/cache/from-node)"
  check "go reads it" '"value":"hi-from-node"' "$(as go $PROXY/cache/from-node)"
  check "rust reads go's entry" '"value":"hi-from-go"' "$(as rust $PROXY/cache/from-go)"

  req $PROXY/cache/tagged -H "x-csrf-token: $token" -H 'content-type: application/json' -d '{"value":"tagged","tag":"demo"}' >/dev/null
  check "rust reads a tagged entry" '"value":"tagged"' "$(as rust $PROXY/cache/tagged)"
  check "go reads a tagged entry" '"value":"tagged"' "$(as go $PROXY/cache/tagged)"
  check "adonis deletes by tag" '"ok":true' "$(req -X DELETE $PROXY/cache-tags/demo -H "x-csrf-token: $token")"
  check "rust sees the tag deletion" '"value":null' "$(as rust $PROXY/cache/tagged)"
  check "go sees the tag deletion" '"value":null' "$(as go $PROXY/cache/tagged)"

  cp "$WORK/jar" "$WORK/before-logout"
  minter=rust
  [ $driver = redis ] && minter=go
  token=$(as $minter $PROXY/console | sed -n 's/.*name="_csrf" value="\([^"]*\)".*/\1/p' | head -1)
  check "adonis accepts the token $minter minted" '[302]' "$(req -o /dev/null $PROXY/logout --data-urlencode "_csrf=$token")"
  check "rust sees the logout" '[401]' "$(as rust $PROXY/whoami)"
  check "go sees the logout" '[401]' "$(as go $PROXY/whoami)"
  # A stateful store forgets the old id; the cookie store cannot revoke a copied cookie.
  if [ "$driver" != cookie ]; then
    check "old cookie is dead in rust" '[401]' "$(curl -sS -m 5 -b "$WORK/before-logout" -w ' [%{http_code}]' -H 'X-Laneshift-Force-Lane: rust' $PROXY/whoami)"
    check "old cookie is dead in go" '[401]' "$(curl -sS -m 5 -b "$WORK/before-logout" -w ' [%{http_code}]' -H 'X-Laneshift-Force-Lane: go' $PROXY/whoami)"
  fi
  stop
done

[ "$fails" = 0 ] && echo "all passed" || { echo "$fails failed"; exit 1; }
