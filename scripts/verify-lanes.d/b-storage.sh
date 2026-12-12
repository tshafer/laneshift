# php's half of the storage contract (rust and go are in the main script); same checks, same expectations.
# (the main script's rust/go loop makes its own png: $png)
pk storage
l=php
check POST "/lane/$l/upload" $l 200 'stored_as' -H "X-CSRF-TOKEN: $csrf" -F "file=@$png;type=image/png;filename=v.png"
sp=$(jqs stored_as)
check GET "/lane/$l/uploads?ttl=30" $l 200 "$sp"
su=$(python3 -c 'import json,sys;d=json.load(sys.stdin)
print(next((f["signed_url"] for f in d["files"] if f["path"]=="'"$sp"'"),""))' <"$T/body"); su=/${su#*://*/}
if [ "$su" != / ]; then check GET "$su" $l 200 ''; else PL=$l; bad "/lane/$l/uploads gave no signed url"; fi
check GET "${su}x" $l 403 ''
# a not-image is refused by content, whatever its name says
printf 'not an image' >"$T/fake.png"
check POST "/lane/$l/upload" $l 422 'not a png' -H "X-CSRF-TOKEN: $csrf" -F "file=@$T/fake.png;type=image/png;filename=fake.png"
check POST "/lane/$l/uploads/delete?path=uploads/../x" $l 422 'directly in uploads' -H "X-CSRF-TOKEN: $csrf"
check POST "/lane/$l/uploads/delete?path=$sp" $l 200 'deleted' -H "X-CSRF-TOKEN: $csrf"
check GET "/lane/$l/s3/presign?path=a.txt" $l 200 'X-Amz-Signature'
