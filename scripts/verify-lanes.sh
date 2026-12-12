#!/usr/bin/env bash
# Curl every endpoint the demo pages call and FAIL unless the lane that answered (the proxy's X-Laneshift-Lane
# response header, never the body) is the expected one. Real stack only: nothing is mocked.
#   ./run.sh &                                  # or PORT=18180 PHP_PORT=18101 RUST_PORT=17101 GO_PORT=17102 REDIS_PORT=16391 ./run.sh &
#   BASE=http://localhost:8080 scripts/verify-lanes.sh
# Env: BASE, EMAIL, PASSWORD. Exit 1 on any FAIL. Works on macOS bash 3.2; needs curl, awk, sed, grep, python3.
set -uo pipefail
BASE=${BASE:-http://localhost:8080}; BASE=${BASE%/}
EMAIL=${EMAIL:-demo@example.com}; PASSWORD=${PASSWORD:-password}
HERE=$(cd "$(dirname "$0")/.." && pwd)
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT; J=$T/jar
pass=0; fail=0
ok()  { pass=$((pass+1)); printf 'PASS  %s\n' "$*"; }
bad() { fail=$((fail+1)); printf 'FAIL  %s\n' "$*"; }
get() { curl -s -m 20 -b "$J" -c "$J" -o "$T/body" -D "$T/head" -w '%{http_code}' "$@"; }
hdr() { tr -d '\r' <"$T/head" | awk -F': ' -v k="$1" 'tolower($1)==k{print $2}' | tail -1; }

# check METHOD PATH EXPECTED_LANE EXPECTED_STATUS BODY_REGEX [curl args...]
# EXPECTED_LANE is exact ("php"); a "|" alternation is allowed for the one route that is split on purpose (canary).
check() {
  local m=$1 path=$2 want=$3 st=$4 re=$5; shift 5
  local code got; code=$(get -X "$m" "$@" "$BASE$path"); got=$(hdr x-laneshift-lane)
  if [ "$code" != "$st" ]; then bad "$m $path -> $code, want $st ($(head -c 100 "$T/body" | tr '\n' ' '))"
  elif ! [[ $got =~ ^($want)$ ]]; then bad "$m $path answered by '${got:-none}', want '$want'"
  elif [ -n "$re" ] && ! grep -Eq -- "$re" "$T/body"; then bad "$m $path ($got) body lacks /$re/"
  else ok "$m $path -> $got"; fi
}
jqs() { python3 -c 'import sys,json
d=json.load(sys.stdin)
for k in sys.argv[1:]:
    d=d.get(k) if isinstance(d,dict) else None
print("" if d is None else d)' "$@" <"$T/body"; }

# ---- login (the CSRF form, like the browser) ----
get "$BASE/login" >/dev/null
tok=$(grep -o 'name="_token" value="[^"]*"' "$T/body" | head -1 | sed 's/.*value="//;s/"//')
get -X POST --data-urlencode "_token=$tok" --data-urlencode "email=$EMAIL" --data-urlencode "password=$PASSWORD" "$BASE/login" >/dev/null
get "$BASE/demo/home" >/dev/null; grep -q "$EMAIL" "$T/body" && ok "login as $EMAIL" || bad "login as $EMAIL"
get "$BASE/demo/session" >/dev/null; csrf=$(grep -o 'name="csrf-token" content="[^"]*"' "$T/body" | sed 's/.*content="//;s/"//')
JSON=(-H 'Content-Type: application/json' -H "X-CSRF-TOKEN: $csrf")

# ---- every /demo page is rendered by PHP ----
for v in "$HERE"/demo/resources/views/demo/*.blade.php; do
  n=$(basename "$v" .blade.php); [ "$n" = canary-live ] && n=canary-live
  check GET "/demo/$n" php 200 '<h1'
done
check GET /demo/home php 200 '[Ll]aneshift'
# the pages' live badge reads the proxy's header; no page may trust a lane name the lane wrote about itself
if grep -rniE "x-served-by|data\.lane" "$HERE"/demo/resources/views/demo "$HERE"/demo/public/demo/demo.js >/dev/null 2>&1; then
  bad "a demo page still reads X-Served-By / data.lane: $(grep -rniE 'x-served-by|data\.lane' "$HERE"/demo/resources/views/demo "$HERE"/demo/public/demo/demo.js | cut -c1-120 | head -3 | tr '\n' ' ')"
else ok "demo pages read only X-Laneshift-Lane"; fi
# switchable pages: each lane renders its own copy
for l in php rust go; do for p in shop cart; do check GET "/lane/$l/$p" "$l" 200 'laneshift'; done; done

# the status-bar badge asks the page's own URL with HEAD: the proxy must route HEAD to the same lane that renders it
for l in rust go php; do
  got=$(curl -s -I -m 10 -b "$J" "$BASE/lane/$l/shop" | tr -d '\r' | awk -F': ' 'tolower($1)=="x-laneshift-lane"{print $2}')
  [ "$got" = "$l" ] && ok "HEAD /lane/$l/shop -> $l" || bad "HEAD /lane/$l/shop answered by '${got:-none}', want $l"
done

# ---- route-map routes ----
check GET '/search?q=lamp' rust 200 '"count"'
check GET '/export/products.csv' go 200 'slug'
check GET '/export/products.json' go 200 '"products"'
check GET '/api/v2/products?q=mug' rust 200 '"data"'
check GET /lane/go/tagged go 200 '.'
check GET '/demo/rcache/catalog' php 200 '.'
check GET /demo/canary-live/hit 'php|go' 200 '"ok"|"lane"'
check GET /lane/go/ping 'go|php' 200 'pong|lane'     # canary: 30% of these go to php on purpose

# ---- shared lane contract, one row per lane ----
for l in php rust go; do
  check GET "/lane/$l/session"                  $l 200 "$EMAIL|user"
  check GET "/lane/$l/ping"                     "$l$([ $l = go ] && echo '|php')" 200 'pong|lane'   # go: canary sends 30% to php on purpose
  check GET "/lane/$l/products?limit=3"         $l 200 '"products"'
  check GET "/lane/$l/search?q=lamp"            $l 200 '"results"'
  check GET "/lane/$l/cache?key=greeting"       $l 200 'key'
  check GET "/lane/$l/cache/remember?key=verify&ttl=30" $l 200 'computed_by'
  check POST "/lane/$l/csrf"                    $l 200 '"csrf":"valid"' "${JSON[@]}" -d '{}'
  check POST "/lane/$l/csrf"                    $l 419 'invalid|mismatch' -H 'X-CSRF-TOKEN: wrong' -H 'Content-Type: application/json' -d '{}'
  check POST "/lane/$l/cache"                   $l 200 'stored|ok' "${JSON[@]}" -d "{\"key\":\"verify-$l\",\"value\":\"v-$l-$$\"}"
  check GET  "/lane/$l/cache?key=verify-$l"     $l 200 "v-$l-$$"
  check POST "/lane/$l/queue"                   $l 200 'queued|lane|pushed' "${JSON[@]}" -d '{"target":"php","note":"verify-lanes"}'
done
for l in rust go; do
  check GET "/lane/$l/sse?count=2&interval=50" $l 200 'data:' -m 5
  h=$(curl -s -m 3 -i -H 'Connection: Upgrade' -H 'Upgrade: websocket' -H 'Sec-WebSocket-Version: 13' -H 'Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==' "$BASE/lane/$l/ws" | head -1)
  case $h in *101*) ok "WS /lane/$l/ws -> 101";; *) bad "WS /lane/$l/ws -> ${h:-none}";; esac
done

# ---- 24 signed URLs: sign in one lane, verify in every lane (the nine-cell matrix the page shows) ----
for s in php rust go; do
  check GET "/lane/$s/signed/link?name=a.txt&ttl=30" $s 200 '"url"'
  url=$(jqs url)
  for v in php rust go; do
    check POST "/lane/$v/signed/verify" $v 200 '"valid":\s*true' "${JSON[@]}" -d "{\"url\":\"$url\"}"
    check POST "/lane/$v/signed/verify" $v 200 '"valid":\s*false' "${JSON[@]}" -d "{\"url\":\"${url/a.txt/stolen.txt}\"}"
  done
  path=${url#*://*/}; check GET "/$path" $s 200 'Report #42'
  check GET "/${path/a.txt/stolen.txt}" $s 403 'ignature'
done

# ---- 25 Crypt + Hash: encrypt in A, decrypt in B ----
for a in php rust go; do for b in php rust go; do
  get -X POST "${JSON[@]}" -d '{"text":"verify me"}' "$BASE/lane/$a/crypt/encrypt" >/dev/null; [ "$(hdr x-laneshift-lane)" = "$a" ] || bad "crypt/encrypt not answered by $a"
  pl=$(jqs payload)
  check POST "/lane/$b/crypt/decrypt" $b 200 'verify me' "${JSON[@]}" -d "{\"payload\":\"$pl\"}"
done; done
for a in php rust go; do for b in php rust go; do   # a cookie set by A is read by B (the jar keeps the Set-Cookie)
  check POST "/lane/$a/crypt/cookie" $a 200 'cookie_value|set' "${JSON[@]}" -d "{\"value\":\"from-$a\"}"
  check GET  "/lane/$b/crypt/cookie" $b 200 "from-$a"
done; done
for a in php rust go; do
  get -X POST "${JSON[@]}" -d '{"plain":"s3cret"}' "$BASE/lane/$a/hash/make" >/dev/null; [ "$(hdr x-laneshift-lane)" = "$a" ] || bad "hash/make not answered by $a"
  hh=$(jqs hash)
  for b in php rust go; do
    check POST "/lane/$b/hash/check" $b 200 '"check":\s*true'  "${JSON[@]}" -d "{\"plain\":\"s3cret\",\"hashed\":\"$hh\"}"
    check POST "/lane/$b/hash/check" $b 200 '"check":\s*false' "${JSON[@]}" -d "{\"plain\":\"wrong\",\"hashed\":\"$hh\"}"
  done
done

# ---- 26 validation: the same input gives the same status and the same Laravel body in every lane ----
bad_in='{"name":"Al","email":"demo@example.com","age":12,"password":"short","password_confirmation":"different","role":"admin","tos":null,"tags":["ok","not ok!"]}'
good_in='{"name":"Alice","email":"alice-verify@new.test","age":31,"password":"a long password","password_confirmation":"a long password","role":"seller","tos":"on","tags":["red","blue"]}'
for l in php rust go; do
  check POST "/lane/$l/validate" $l 422 '"errors"' "${JSON[@]}" -d "$bad_in"; python3 -c 'import json,sys;d=json.load(sys.stdin);d.pop("lane",None);print(json.dumps(d))' <"$T/body" >"$T/v422.$l"
  check POST "/lane/$l/validate" $l 200 '"valid":\s*true' "${JSON[@]}" -d "$good_in"
done
cmp -s "$T/v422.php" "$T/v422.rust" && cmp -s "$T/v422.php" "$T/v422.go" && ok "validation: the 422 body is identical in php, rust and go" || bad "validation: 422 bodies differ between lanes"

# ---- 27 resources + pagination ----
for k in length simple cursor; do
  for l in php rust go; do
    check GET "/lane/$l/products/page?kind=$k&per_page=4" $l 200 '"data"'
    python3 -c 'import sys,json;sys.stdout.write(json.dumps(json.load(sys.stdin)).replace("/lane/'$l'/","/lane/X/"))' <"$T/body" >"$T/pg.$k.$l"
  done
  cmp -s "$T/pg.$k.php" "$T/pg.$k.rust" && cmp -s "$T/pg.$k.php" "$T/pg.$k.go" && ok "pagination ($k): php, rust and go bodies are identical" || bad "pagination ($k): lane bodies differ"
done

# ---- 28 storage + broadcasting (rust and go; PHP lists) ----
png=$T/p.png; printf 'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==' | base64 -d >"$png"
check GET /lane/php/storage/list php 200 '.'
for l in rust go; do
  check POST "/lane/$l/upload" $l 200 'stored_as' -H "X-CSRF-TOKEN: $csrf" -F "file=@$png;type=image/png;filename=v.png"
  sp=$(jqs stored_as)
  check GET "/lane/$l/uploads?ttl=30" $l 200 "$sp"
  su=$(python3 -c 'import json,sys;d=json.load(sys.stdin)
print(next((f["signed_url"] for f in d["files"] if f["path"]=="'"$sp"'"),""))' <"$T/body"); su=/${su#*://*/}
  [ "$su" != / ] && check GET "$su" $l 200 '' || bad "/lane/$l/uploads gave no signed url"
  check GET "${su}x" $l 403 ''
  check POST "/lane/$l/uploads/delete?path=$sp" $l 200 'deleted' -H "X-CSRF-TOKEN: $csrf"
  check GET "/lane/$l/s3/presign?path=a.txt" $l 200 'X-Amz-Signature'
  check POST "/lane/$l/broadcast" $l 200 'body_md5' "${JSON[@]}" -d '{"channel":"demo.verify","event":"Ping","message":"hi"}'
  check POST "/lane/$l/broadcast" $l 403 'demo' "${JSON[@]}" -d '{"channel":"orders","event":"Ping","message":"hi"}'
  check POST "/lane/$l/broadcast/auth" $l 200 '"auth"' -H "X-CSRF-TOKEN: $csrf" --data-urlencode socket_id=1.2 --data-urlencode channel_name=private-demo.x
  check GET "/lane/$l/broadcast/log" $l 200 'requests'
  h=$(curl -s -m 3 -i -H 'Connection: Upgrade' -H 'Upgrade: websocket' -H 'Sec-WebSocket-Version: 13' -H 'Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==' "$BASE/lane/$l/broadcast/ws" | head -1)
  case $h in *101*) ok "WS /lane/$l/broadcast/ws -> 101";; *) bad "WS /lane/$l/broadcast/ws -> ${h:-none}";; esac
done

printf '\n%d passed, %d failed\n' "$pass" "$fail"
[ "$fail" -eq 0 ]
