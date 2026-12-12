# 7. Queue bridge

<ClientOnly><QueueBridgeFlow/></ClientOnly>

Lanes push and consume jobs in Laravel's Redis queue format:

| Key | Contents |
|---|---|
| `queues:<name>` | list of ready jobs |
| `queues:<name>:delayed` | zset of delayed jobs |
| `queues:<name>:reserved` | zset of reserved jobs |

Payloads are Laravel's JSON (`uuid`, `displayName`, `job`, `maxTries`, `data{commandName, command}`, `attempts`, `id`). A job created in a lane uses the handler class `Laneshift\Bridge\RunLaneJob` and carries `data.lane = "rust" | "go"`, so the lane worker picks up its own jobs. Failures are written to `failed_jobs` (`uuid, connection, queue, payload, exception, failed_at`).

::: code-group
```php [PHP]
// Dispatch work addressed to a lane
dispatch(new \Laneshift\Bridge\RunLaneJob(lane: 'rust', handler: 'resize_image', data: ['id' => 7]));
```
```rust [Rust]
Queue::push("default", "ResizeImage", "resize_image", json!({"id": 7}), None).await?;

Queue::work("default", |job| async move {
    resize(job.data["id"].as_i64().unwrap()).await
}).await?;
```
```go [Go]
q.Push(ctx, "default", "ResizeImage", "resize_image", map[string]any{"id": 7}, 0)

q.Work(ctx, "default", func(ctx context.Context, job laneshift.Job) error {
    return resize(job.Data["id"])
})
```
:::
