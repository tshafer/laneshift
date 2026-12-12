# php is a Pusher *sender* only (no WebSocket server): a genuine signed POST /apps/{id}/events to the rust and go receivers.
pk broadcast
l=php
for r in rust go; do
  check POST "/lane/$l/broadcast/signed" $l 200 '"signature_ok":true' "${JSON[@]}" -d '{"receiver":"'$r'","channel":"demo.verify","event":"Ping","message":"from php"}'
  check POST "/lane/$l/broadcast/signed" $l 200 'body_md5' "${JSON[@]}" -d '{"receiver":"'$r'","channel":"demo.verify","event":"Ping","message":"from php"}'
  check GET "/lane/$l/broadcast/signed/log?receiver=$r" $l 200 'signature_ok'
  check POST "/lane/$l/broadcast/signed/auth" $l 200 '"auth"' -H "X-CSRF-TOKEN: $csrf" --data-urlencode receiver=$r --data-urlencode socket_id=1.2 --data-urlencode channel_name=private-demo.x
done
check POST "/lane/$l/broadcast/signed" $l 403 'demo' "${JSON[@]}" -d '{"channel":"orders","event":"Ping","message":"hi"}'
check POST "/lane/$l/broadcast/signed/auth" $l 200 'channel_data' -H "X-CSRF-TOKEN: $csrf" --data-urlencode socket_id=1.2 --data-urlencode channel_name=presence-demo.room
check POST "/lane/$l/broadcast/signed/auth" $l 403 'private-demo' -H "X-CSRF-TOKEN: $csrf" --data-urlencode socket_id=1.2 --data-urlencode channel_name=private-orders.1
