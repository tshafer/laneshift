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
