# Response cache: each lane's cacheable route is a MISS then a HIT through the proxy, and its own ForgetTag makes it a MISS again.
# the proxy never caches a request that carries a session cookie, so the cached GETs go out anonymously (no cookie jar)
rc_get() {   # lane path want-state
  local code; code=$(curl -s -m 20 -o "$T/body" -D "$T/head" -w '%{http_code}' "$BASE$2"); PL=$1
  [ "$code" = 200 ] && [ "$(hdr x-laneshift-lane)" = "$1" ] && [ "$(hdr x-laneshift-cache)" = "$3" ] && grep -q generated_at "$T/body" && ok "rcache: GET $2 -> $1 $3" || bad "rcache: GET $2 -> $code by '$(hdr x-laneshift-lane)' cache='$(hdr x-laneshift-cache)', want $1 $3"
}
rc_lane() {   # lane, get path, forget method+path
  local l=$1 path=$2 fm=$3 fp=$4
  check "$fm" "$fp" $l 200 '"forgot_entries"|"cached_responses_removed"' "${JSON[@]}" -H 'X-Laneshift-Demo: 1' -d '{}'
  rc_get $l "$path" MISS
  rc_get $l "$path" HIT
  check "$fm" "$fp" $l 200 '"forgot_entries"|"cached_responses_removed"' "${JSON[@]}" -H 'X-Laneshift-Demo: 1' -d '{}'
  rc_get $l "$path" MISS
}
pk rcache
rc_lane php  /demo/rcache/catalog   POST /demo/rcache/product
rc_lane rust /lane/rust/tagged      POST /lane/rust/tagged/forget
rc_lane go   /lane/go/tagged        POST /lane/go/tagged/forget
