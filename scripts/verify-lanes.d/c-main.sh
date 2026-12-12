# Pages that came from main: inertia (same page from every lane), contracts (the matrix runs each lane), livewire (PHP by design).
# The session bounce (/demo/inertia/start) is followed with -L; the header is read from the last response.
pk inertia
check GET /demo/inertia php 200 'data-page' -L
for l in rust go; do check GET "/lane/$l/inertia" $l 200 'data-page' -L; done

pk livewire; check GET /demo/livewire php 200 'livewire'

# contracts: POST the real matrix (every case over HTTP through the proxy, once per lane with X-Laneshift-Force-Lane);
# a lane counts when none of its cells failed. The proxy must run with allow_force_lane (the demo config does).
pk contracts
code=$(get -m 240 -X POST "${JSON[@]}" -H 'Accept: application/json' "$BASE/demo/contracts/matrix")
for l in php rust go; do
  PL=$l
  if [ "$code" != 200 ]; then bad "POST /demo/contracts/matrix -> $code"; continue; fi
  n=$(python3 -c 'import sys,json
d=json.load(open(sys.argv[1])); l=sys.argv[2]
c=[r["cells"].get(l) for r in d["rows"]]
print(len(c), sum(1 for x in c if not (x and x.get("ok"))))' "$T/body" "$l")
  case $n in "0 "*|"") bad "contracts matrix has no cells for $l";; *" 0") ok "contracts matrix: all ${n% 0} cases pass in $l";; *) bad "contracts matrix: ${n#* } of ${n% *} cases fail in $l";; esac
done

# fallback ("Serve everything with"): switch for real through the page's endpoint, wait until the proxy reports the new
# fallback lane, then an unpinned page must be answered by that lane. Needs the lanes to run with LANESHIFT_PAGES (run.sh does).
pk fallback
for l in rust go php; do
  PL=$l
  get -X POST "${JSON[@]}" -H 'Accept: application/json' -d "{\"lane\":\"$l\"}" "$BASE/demo/serve-all" >/dev/null
  for _i in $(seq 1 30); do [ "$(curl -s -m 3 "$BASE/__laneshift/fallback" | python3 -c 'import sys,json;print(json.load(sys.stdin).get("lane"))' 2>/dev/null)" = "$l" ] && break; sleep 0.3; done
  code=$(get "$BASE/demo/home" -H 'Accept: text/html'); got=$(hdr x-laneshift-lane)
  if [ "$code" = 200 ] && [ "$got" = "$l" ]; then ok "fallback=$l: GET /demo/home -> $got"; else bad "fallback=$l: GET /demo/home -> $code answered by '${got:-none}'"; fi
done
