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
// Dispatch work addressed to a lane. RunLaneJob ships in the demo app (demo/app/Bridge/RunLaneJob.php):
// copy it into your app; Laneshift\Bridge\RunLaneJob is the class name the lanes serialize.
dispatch(new \Laneshift\Bridge\RunLaneJob(lane: 'rust', handler: 'resize_image', payload: ['id' => 7]));
```
```rust [Rust]
use laneshift::Laneshift;
use serde_json::json;

async fn jobs(ls: &Laneshift) -> laneshift::Result<()> {
    let queue = ls.queue()?;   // this lane is "rust"; needs database.url for failed_jobs
    queue.push("default", "ResizeImage", "resize_image", &json!({"id": 7}), None).await?;

    queue.work("default", |job| async move {
        match job.args["id"].as_i64() {
            Some(_id) => Ok(()),   // resize(_id).await
            None => Err("missing id".to_string()),
        }
    }).await
}
```
```go [Go]
import (
	"context"
	"errors"

	laneshift "github.com/dply-io/laneshift/go"
)

func jobs(ctx context.Context, q *laneshift.Queue) error {
	// q := laneshift.NewQueue(cfg, rdb, db, "go")
	if _, err := q.Push(ctx, "default", "ResizeImage", "resize_image", map[string]any{"id": 7}, 0); err != nil {
		return err
	}
	return q.Work(ctx, "default", func(ctx context.Context, job *laneshift.Job) error {
		var args struct{ ID int }
		if err := job.Decode(&args); err != nil {
			return err
		}
		if args.ID == 0 {
			return errors.New("missing id")
		}
		return nil // resize(args.ID)
	})
}
```
:::
