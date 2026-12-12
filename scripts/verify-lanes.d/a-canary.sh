# Canary + live canary: php is stable, go or rust is on trial. The split routes are random on purpose, so each canary lane is
# proven twice: its own failing-switch endpoint (exact lane), and the split route forced to 100% through Redis (the real path).
canary_lane() {   # $1 = go|rust, $2 = route path
  local l=$1 path=$2
  check GET "/lane/$l/canary/failing" $l 200 '"failing"'
  check POST "/demo/canary-live/percent" php 200 '"percent"' "${JSON[@]}" -d "{\"percent\":100,\"lane\":\"$l\"}"
  for _ in 1 2 3 4 5 6 7 8 9 10; do sleep 1; curl -s -m 5 -o /dev/null -D "$T/head" "$BASE$path"; [ "$(hdr x-laneshift-lane)" = "$l" ] && break; done   # the proxy re-reads the Redis hash every ~2 s
  check GET "$path" $l 200 '"ok"'
  check POST "/demo/canary-live/percent" php 200 '"percent"' "${JSON[@]}" -d "{\"percent\":20,\"lane\":\"$l\"}"
}
for k in canary-live canary; do
  pk $k
  check GET /demo/canary-live/state php 200 'key'
  canary_lane go   /demo/canary-live/hit
  canary_lane rust /demo/canary-live/hit-rust
  PL=; check GET /demo/canary-live/hit      'php|go'   200 '"ok"'
  PL=; check GET /demo/canary-live/hit-rust 'php|rust' 200 '"ok"'
done
pk canary
check GET /lane/go/ping 'go|php' 200 'pong|lane'; PL=
