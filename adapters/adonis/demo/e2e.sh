#!/usr/bin/env bash
# End to end: log in on AdonisJS through laneshift-proxy, then check that the Rust and Go
# lanes recognise the user, render the console, check CSRF and share the cache. Once per
# session driver. Same needs as run.sh (redis db 14, prefix ls-adonis-demo:, ports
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

for driver in cookie redis database; do
  echo "SESSION_DRIVER=$driver"
  export SESSION_DRIVER=$driver
  rm -f "$WORK/jar"
  start_stack

  check "every lane healthy" '"ok":true' "$(curl -sS -m 5 $PROXY/__laneshift/health || true)"

  check "guest is rejected by rust" '[401]' "$(req $PROXY/rust/whoami)"
  check "guest is rejected by go" '[401]' "$(req $PROXY/go/whoami)"
  check "guest sees the login page" 'Sign in</button>' "$(req $PROXY/)"
  check "guest console goes to login (node)" '[302]' "$(req -o /dev/null $PROXY/node/console)"
  check "guest console goes to login (rust)" '[303]' "$(req -o /dev/null $PROXY/rust/console)"
  check "guest console goes to login (go)" '[303]' "$(req -o /dev/null $PROXY/go/console)"

  token=$(req $PROXY/ | sed -n 's/.*name="_csrf" value="\([^"]*\)".*/\1/p' | head -1)
  check "wrong password goes back to the form" 'did not match' "$(req -L $PROXY/login --data-urlencode "_csrf=$token" -d email=demo@example.com -d password=nope)"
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

  for lane in node rust go; do
    page=$(req $PROXY/$lane/console)
    check "$lane renders the console" "data-lane=\"$lane\"" "$page"
    check "$lane console shows the user" 'id="email">demo@example.com</dd>' "$page"
    check "$lane console shows the store" "<dd>$driver</dd>" "$page"
    [[ "$page" != *'{{'* ]] || check "$lane console has no unfilled placeholders" 'none' '{{'
  done
  check "rust whoami has the email" '"email":"demo@example.com"' "$(req $PROXY/rust/whoami)"
  check "go whoami has the email" '"email":"demo@example.com"' "$(req $PROXY/go/whoami)"

  for lane in node rust go; do
    button=(req $PROXY/$lane/cache/e2e-button -H 'accept: application/json' -H "referer: $PROXY/$lane/console" -d value=button)
    check "$lane console: 'Try without CSRF token' is refused" '[403]' "$("${button[@]}")"
    check "$lane console: 'Write' succeeds" '[200]' "$("${button[@]}" -H "x-csrf-token: $token")"
  done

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
  minter=rust
  [ $driver = redis ] && minter=go
  token=$(req $PROXY/$minter/console | sed -n 's/.*name="_csrf" value="\([^"]*\)".*/\1/p' | head -1)
  check "adonis accepts the token $minter minted" '[302]' "$(req -o /dev/null $PROXY/logout --data-urlencode "_csrf=$token")"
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
