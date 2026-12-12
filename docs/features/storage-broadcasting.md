# 28. Storage and Broadcasting

Lanes read `disks` and `broadcast` from the exported config. `Storage::disk(name)` covers local and S3 disks (`temporary_url` is an S3 SigV4 presign; local disks get a signed URL per [feature 24](/features/signed-urls)); `Broadcast::event` and `Broadcast::auth` speak Pusher's protocol exactly like Laravel's `PusherBroadcaster`, so Reverb and Pusher both work.

<ClientOnly><StorageBroadcast/></ClientOnly>

```rust
let url = Storage::disk("s3")?.temporary_url("avatars/42.png", Duration::from_secs(900))?;
Broadcast::event(&["private-orders.7"], "order.shipped", json!({"id": 7}), None).await?;
let auth = Broadcast::auth("presence-chat.lobby", &socket_id, Some(user))?; // {"auth": "key:sig", "channel_data": "..."}
```

Channel names follow Laravel: `private-` and `presence-` need authorization, anything else is public.
