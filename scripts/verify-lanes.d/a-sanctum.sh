# Sanctum: mint in one lane, call the protected route in every lane with only the bearer token (no cookie, so the session
# guard cannot answer for the token): 200 with the ability, 403 without it, 401 with no token. Nine cells like signed URLs.
pk sanctum
tc() {   # call-lane ability token want-status body-regex
  local c=$1 ab=$2 tk=$3 st=$4 re=$5 code got
  code=$(curl -s -m 20 -o "$T/body" -D "$T/head" -w '%{http_code}' ${tk:+-H "Authorization: Bearer $tk"} "$BASE/lane/$c/protected?ability=$ab"); got=$(hdr x-laneshift-lane); PL=$c
  if [ "$code" = "$st" ] && [ "$got" = "$c" ] && grep -Eq -- "$re" "$T/body"; then ok "sanctum: GET /lane/$c/protected?ability=$ab -> $code ($got)"
  else bad "sanctum: GET /lane/$c/protected?ability=$ab -> $code by '${got:-none}', want $st by $c ($(head -c 100 "$T/body"))"; fi
}
for m in php rust go; do
  check POST "/lane/$m/tokens" $m 200 '"token"' "${JSON[@]}" -H 'X-Laneshift-Demo: 1' -d '{"name":"verify-lanes","abilities":["read"]}'; tok=$(jqs token)
  for c in php rust go; do
    tc $c read  "$tok" 200 '"ok"'
    tc $c admin "$tok" 403 'lacks ability'
  done
done
for c in php rust go; do tc $c read '' 401 'Unauthenticated'; done
