//! Laravel Redis queue bridge: push/pop/reserve/release/fail in Laravel's own key layout and payload JSON.
use crate::{php, Error, Laneshift, Result, Value};
use redis::aio::ConnectionManager;
use serde_json::{json, Value as J};
use sqlx::Row;
use std::{future::Future, time::Duration};

pub const RUN_LANE_JOB: &str = "Laneshift\\Bridge\\RunLaneJob";

/// A lane job popped from Redis. `args` is the handler's data as JSON.
#[derive(Debug, Clone)]
pub struct Job {
    pub id: String,
    pub uuid: String,
    pub queue: String,
    pub lane: String,
    pub handler: String,
    pub args: J,
    pub attempts: i64,
    pub payload: J,
}

#[derive(Clone)]
pub struct Queue {
    ls: Laneshift,
    conn: ConnectionManager,
    lane: String,
}

// Verbatim from Illuminate\Queue\LuaScripts (pop without the blocking-notify list; migrate).
const POP: &str = r#"
local job = redis.call('lpop', KEYS[1])
local reserved = false
if(job ~= false) then
    reserved = cjson.decode(job)
    reserved['attempts'] = reserved['attempts'] + 1
    reserved = cjson.encode(reserved)
    redis.call('zadd', KEYS[2], ARGV[1], reserved)
end
return {job, reserved}"#;
const MIGRATE: &str = r#"
local val = redis.call('zrangebyscore', KEYS[1], '-inf', ARGV[1])
if(next(val) ~= nil) then
    redis.call('zremrangebyscore', KEYS[1], '-inf', ARGV[1])
    for i = 1, #val, 100 do
        redis.call('rpush', KEYS[2], unpack(val, i, math.min(i+99, #val)))
    end
end
return val"#;

fn now() -> i64 {
    chrono::Utc::now().timestamp()
}

impl Queue {
    pub(crate) fn new(ls: &Laneshift, lane: &str) -> Result<Self> {
        Ok(Self { ls: ls.clone(), conn: ls.redis()?, lane: lane.into() })
    }

    fn key(&self, queue: &str, suffix: &str) -> String {
        format!("{}queues:{queue}{suffix}", self.ls.config().redis.prefix)
    }

    /// Push a job for this lane. Returns the job id.
    pub async fn push(&self, queue: &str, display_name: &str, handler: &str, data: &J, delay: Option<Duration>) -> Result<String> {
        self.push_to(&self.lane, queue, display_name, handler, data, delay).await
    }

    /// Push a job addressed to any lane (`rust`, `go`, ...). Laravel can also push these via `RunLaneJob`.
    pub async fn push_to(&self, lane: &str, queue: &str, display_name: &str, handler: &str, data: &J, delay: Option<Duration>) -> Result<String> {
        let id = uuid::Uuid::new_v4().to_string();
        let command = php::serialize(&Value::Object {
            class: RUN_LANE_JOB.into(),
            props: vec![
                ("lane".into(), Value::str(lane)),
                ("handler".into(), Value::str(handler)),
                ("args".into(), data.into()),
                ("connection".into(), Value::Null),
                ("queue".into(), Value::str(queue)),
                ("delay".into(), delay.map_or(Value::Null, |d| Value::Int(d.as_secs() as i64))),
                ("middleware".into(), Value::Array(vec![])),
                ("chained".into(), Value::Array(vec![])),
            ],
        });
        let payload = json!({
            "uuid": id, "displayName": display_name,
            "job": "Illuminate\\Queue\\CallQueuedHandler@call",
            "maxTries": null, "maxExceptions": null, "failOnTimeout": false, "backoff": null, "timeout": null, "retryUntil": null,
            "data": {"commandName": RUN_LANE_JOB, "command": String::from_utf8_lossy(&command), "batchId": null,
                     "lane": lane, "handler": handler, "args": data},
            "createdAt": now(), "id": id, "attempts": 0, "delay": delay.map(|d| d.as_secs()),
        });
        let body = serde_json::to_string(&payload)?;
        let mut c = self.conn.clone();
        match delay {
            Some(d) => redis::cmd("ZADD").arg(self.key(queue, ":delayed")).arg(now() + d.as_secs() as i64).arg(body).query_async::<()>(&mut c).await?,
            None => redis::cmd("RPUSH").arg(self.key(queue, "")).arg(body).query_async::<()>(&mut c).await?,
        }
        Ok(id)
    }

    async fn migrate(&self, from: &str, queue: &str) -> Result<()> {
        redis::Script::new(MIGRATE)
            .key(self.key(queue, from))
            .key(self.key(queue, ""))
            .arg(now())
            .invoke_async::<Vec<String>>(&mut self.conn.clone())
            .await?;
        Ok(())
    }

    /// Run until the future is dropped; poll every second when idle. Wrap in `tokio::select!` to stop.
    pub async fn work<F, Fut>(&self, queue: &str, handler: F) -> Result<()>
    where
        F: Fn(Job) -> Fut,
        Fut: Future<Output = std::result::Result<(), String>>,
    {
        loop {
            if !self.work_once(queue, &handler).await? {
                tokio::time::sleep(Duration::from_secs(1)).await;
            }
        }
    }

    /// Process at most one job. Returns whether a job was popped.
    pub async fn work_once<F, Fut>(&self, queue: &str, handler: F) -> Result<bool>
    where
        F: Fn(Job) -> Fut,
        Fut: Future<Output = std::result::Result<(), String>>,
    {
        if self.ls.db().is_none() {
            return Err(Error::Config("database.url (or DATABASE_URL) required for failed_jobs".into()));
        }
        let mut c = self.conn.clone();
        self.migrate(":delayed", queue).await?;
        self.migrate(":reserved", queue).await?;
        let (raw, reserved): (Option<String>, Option<String>) = redis::Script::new(POP)
            .key(self.key(queue, ""))
            .key(self.key(queue, ":reserved"))
            .arg(now() + self.ls.config().queue.retry_after)
            .invoke_async(&mut c)
            .await
            .or_else(|e| if e.kind() == redis::ErrorKind::TypeError { Ok((None, None)) } else { Err(e) })?;
        let (Some(raw), Some(reserved)) = (raw, reserved) else { return Ok(false) };
        let payload: J = serde_json::from_str(&reserved)?;
        let job = parse_job(queue, &payload);
        let rk = self.key(queue, ":reserved");
        if job.lane != self.lane {
            // Not ours: hand it back untouched in a second so its own lane (or PHP) can take it.
            redis::cmd("ZREM").arg(&rk).arg(&reserved).query_async::<()>(&mut c).await?;
            redis::cmd("ZADD").arg(self.key(queue, ":delayed")).arg(now() + 1).arg(raw).query_async::<()>(&mut c).await?;
            return Ok(true);
        }
        let tries = payload["maxTries"].as_i64().filter(|&t| t > 0).unwrap_or(1);
        let outcome = if job.attempts > tries { Err("MaxAttemptsExceededException: job has been attempted too many times".to_string()) } else { handler(job.clone()).await };
        match outcome {
            Ok(()) => {
                redis::cmd("ZREM").arg(&rk).arg(&reserved).query_async::<()>(&mut c).await?;
            }
            Err(_) if job.attempts < tries => {
                let backoff = payload["backoff"].as_i64().unwrap_or(0);
                redis::cmd("ZREM").arg(&rk).arg(&reserved).query_async::<()>(&mut c).await?;
                redis::cmd("ZADD").arg(self.key(queue, ":delayed")).arg(now() + backoff).arg(&reserved).query_async::<()>(&mut c).await?;
            }
            Err(e) => {
                self.fail(queue, &job.uuid, &reserved, &e).await?;
                redis::cmd("ZREM").arg(&rk).arg(&reserved).query_async::<()>(&mut c).await?;
            }
        }
        Ok(true)
    }

    async fn fail(&self, queue: &str, uuid: &str, payload: &str, exception: &str) -> Result<()> {
        let t = &self.ls.config().queue.failed_table;
        if !t.bytes().all(|b| b.is_ascii_alphanumeric() || b == b'_') {
            return Err(Error::Config("bad failed_jobs table name".into()));
        }
        let ph: Vec<String> = (1..=6).map(|n| self.ls.ph(n)).collect();
        let sql = format!("INSERT INTO {t} (uuid, connection, queue, payload, exception, failed_at) VALUES ({})", ph.join(", "));
        sqlx::query(&sql)
            .bind(uuid.to_string())
            .bind("redis".to_string())
            .bind(queue.to_string())
            .bind(payload.to_string())
            .bind(exception.to_string())
            .bind(chrono::Utc::now().format("%Y-%m-%d %H:%M:%S").to_string())
            .execute(self.ls.db().unwrap())
            .await?;
        Ok(())
    }

    /// Number of failed job rows for a uuid (handy for callers/tests).
    pub async fn failed_count(&self, uuid: &str) -> Result<i64> {
        let sql = format!("SELECT COUNT(*) FROM {} WHERE uuid = {}", self.ls.config().queue.failed_table, self.ls.ph(1));
        let row = sqlx::query(&sql).bind(uuid.to_string()).fetch_one(self.ls.db().ok_or_else(|| Error::Config("no database".into()))?).await?;
        Ok(row.try_get::<i64, _>(0).or_else(|_| row.try_get::<i32, _>(0).map(i64::from))?)
    }
}

fn parse_job(queue: &str, p: &J) -> Job {
    let data = &p["data"];
    let command = data["command"].as_str().and_then(|c| php::unserialize(c.as_bytes()).ok());
    let from_cmd = |k: &str| command.as_ref().and_then(|c| c.get(k));
    let s = |k: &str| {
        data[k].as_str().map(String::from).or_else(|| from_cmd(k).and_then(|v| v.as_str()).map(String::from)).unwrap_or_default()
    };
    Job {
        id: p["id"].as_str().unwrap_or_default().into(),
        uuid: p["uuid"].as_str().unwrap_or_default().into(),
        queue: queue.into(),
        lane: s("lane"),
        handler: s("handler"),
        args: if data.get("args").is_some_and(|a| !a.is_null()) { data["args"].clone() } else { from_cmd("args").map(Value::to_json).unwrap_or(J::Null) },
        attempts: p["attempts"].as_i64().unwrap_or(0),
        payload: p.clone(),
    }
}
