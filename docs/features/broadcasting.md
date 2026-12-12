# 28. Broadcasting

A lane can publish events to Reverb or Pusher and sign channel authorisations, using the same protocol as Laravel's `PusherBroadcaster`. Config comes from `config/broadcasting.php` (or `REVERB_*` / `PUSHER_*`):

```json
"broadcast": {"driver": "reverb", "app_id": "42", "key": "app-key", "secret": "app-secret", "host": "127.0.0.1", "port": 8080, "scheme": "http"}
```

::: code-group
```php [PHP]
broadcast(new OrderShipped($order))->toOthers();   // event class, to a channel
// routes/channels.php + POST /broadcasting/auth for private- and presence- channels
```
```rust [Rust]
// Same shape, snake_case (contract §28).
broadcast.event(&["orders"], "OrderShipped", &data, Some("1234.5678")).await?;
let a = broadcast.auth("presence-room.1", "1234.5678", Some(user))?;
```
```go [Go]
bc, _ := laneshift.NewBroadcast(cfg)
bc.Event(ctx, []string{"orders"}, "OrderShipped", map[string]any{"id": 7}, "1234.5678")

// POST /broadcasting/auth: channel_name + socket_id in, {"auth":"key:sig"} out
a, err := bc.Auth("presence-room.1", "1234.5678", &laneshift.ChannelUser{ID: "9", Info: map[string]any{"name": "Ada"}})

// or a ready-made handler; resolve decides who may join (return ok=false for a 403)
mux.Handle("POST /broadcasting/auth", bc.AuthHandler(func(r *http.Request, channel string) (*laneshift.ChannelUser, bool) { … }))
```
:::

## What goes on the wire

`Event` POSTs `{"name", "data", "channel" | "channels", "socket_id"}` to `/apps/{app_id}/events` with `auth_key`, `auth_timestamp`, `auth_version=1.0` and `body_md5` in the query, signed with HMAC-SHA256 over `POST\n<path>\n<query>`. `data` is JSON-encoded the way PHP does it (`/` escaped, non-ASCII as `\uXXXX`), so the bytes match what Laravel sends. More than 100 channels are split into several requests. Pass `socket_id` to leave the sender out (`toOthers()`).

`Auth` signs `socket_id:channel` (plus `:channel_data` for `presence-` channels). `channel_data` is `{"user_id": …, "user_info": …}`; `user_info` is left out when empty, like pusher-php-server. Only `private-` and `presence-` channels are authorised, and channel names and socket ids are validated first.

`VerifyEventRequest` checks an incoming request the way Reverb does. It lets a test (or the demo) stand in for the server.

## Tested against

Event requests (query, signature and body) and channel auth responses are compared byte for byte with `pusher-php-server`. The end-to-end test runs `Event` against an HTTP server that verifies signatures with `VerifyEventRequest`; it does not run a real Reverb.

## Rust lane notes

What goes on the wire, byte for byte as the PHP SDK sends it:

- body: `{"name":…,"data":"<JSON string>","channel":…}` (one channel) or `"channels":[…]` (several, split in chunks of 100), plus `"socket_id"` to exclude the sender. JSON is escaped like PHP's `json_encode` (`\/`, `\uXXXX`).
- query: `auth_key, auth_timestamp, auth_version=1.0, body_md5`, then `auth_signature = hmac_sha256(secret, "POST\n/apps/{id}/events\n" + sorted "k=v&…")`.
- channel names must match `[-a-zA-Z0-9_=@,.;]+` (164 chars max); socket ids look like `123.456`.

`Broadcast::auth(channel, socket_id, user)` answers `/broadcasting/auth`: `{"auth":"<key>:<sig>"}`; presence channels add `channel_data` (`{"user_id":"7","user_info":{…}}`, signed with the socket id and channel). Public channels are refused, as in Laravel. Whether the user may join is your decision, not the library's.

::: code-group
```php [PHP]
broadcast(new OrderShipped($order))->toOthers();
```
```rust [Rust]
let b = ls.broadcast();
b.event(&["private-orders.1"], "OrderShipped", &json!({"id": 1}), Some("123.456")).await?;
let auth = b.auth("presence-room.1", &socket_id, Some(&PresenceUser { id: "7".into(), info: Some(json!({"name": "Ann"})) }))?;
```
```go [Go]
b := ls.Broadcast()
b.Event(ctx, []string{"private-orders.1"}, "OrderShipped", map[string]any{"id": 1}, "123.456")
auth, _ := b.Auth("presence-room.1", socketID, &laneshift.PresenceUser{ID: "7", Info: map[string]any{"name": "Ann"}})
```
:::

`prepare_event` returns the signed request without sending it (URL, body, `string_to_sign`, signature). `verify_request` and `verify_auth` are the server side, for tests or a small receiver.

## Demo

`/demo/rust-broadcast` shows the signed request and the delivery to your browser over WebSocket. No Reverb is installed in the demo, so the Rust lane hosts a small Pusher-protocol receiver (HTTP API with signature check, WebSocket with `connection_established`, public/private/presence subscribe and auth). The page prints which receiver answered. With `REVERB_*` set and `php artisan reverb:start` running, the same call goes to Reverb instead.
