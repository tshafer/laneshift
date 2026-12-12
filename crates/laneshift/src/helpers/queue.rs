//! `app.queue()`: `push(queue, name, &data).delay(5).await?` and `handle(name, f)` + `work(queue)`.
use super::App;
use crate::{queue::Job, Result};
use serde::Serialize;
use std::{
    collections::HashMap,
    future::{Future, IntoFuture},
    pin::Pin,
    sync::{Arc, RwLock},
    time::Duration,
};

type Fut = Pin<Box<dyn Future<Output = std::result::Result<(), String>> + Send>>;
type Handler = Arc<dyn Fn(Job) -> Fut + Send + Sync>;
pub(crate) type Handlers = Arc<RwLock<HashMap<String, Handler>>>;

pub struct Queues {
    ls: crate::Laneshift,
    raw: Option<crate::Queue>,
    handlers: Handlers,
}

impl App {
    /// raw: `laneshift.queue()?`
    pub fn queue(&self) -> Queues {
        Queues { ls: self.raw().clone(), raw: self.raw().queue().ok(), handlers: self.handlers.clone() }
    }
}

pub struct Push {
    raw: Option<crate::Queue>,
    queue: String,
    name: String,
    data: serde_json::Value,
    delay: Option<Duration>,
    lane: Option<String>,
}

impl Queues {
    /// Queue a job for this lane (or `.to("go")`). Await the result: it is the job uuid.
    /// raw: `queue.push(queue, name, name, &data, delay).await?` (`push_to` for another lane)
    pub fn push<T: Serialize>(&self, queue: &str, name: &str, data: &T) -> Push {
        Push {
            raw: self.raw.clone(),
            queue: queue.into(),
            name: name.into(),
            data: serde_json::to_value(data).unwrap_or(serde_json::Value::Null),
            delay: None,
            lane: None,
        }
    }

    /// Register the handler for jobs whose handler name is `name`.
    pub fn handle<F, R>(&self, name: &str, f: F)
    where
        F: Fn(Job) -> R + Send + Sync + 'static,
        R: Future<Output = std::result::Result<(), String>> + Send + 'static,
    {
        self.handlers.write().unwrap().insert(name.into(), Arc::new(move |j| Box::pin(f(j))));
    }

    fn q(&self) -> Result<&crate::Queue> {
        self.raw.as_ref().ok_or_else(|| crate::Error::Config("redis.url (or REDIS_URL) not set".into()))
    }

    fn dispatcher(&self) -> impl Fn(Job) -> Fut {
        let h = self.handlers.clone();
        move |job: Job| -> Fut {
            let f = h.read().unwrap().get(&job.handler).cloned();
            match f {
                Some(f) => f(job),
                None => Box::pin(std::future::ready(Err(format!("no handler registered for '{}'", job.handler)))),
            }
        }
    }

    /// Run forever, dispatching by handler name. raw: `queue.work(queue, |job| ..)`
    pub async fn work(&self, queue: &str) -> Result<()> {
        self.q()?.work(queue, self.dispatcher()).await
    }
    /// Pending jobs. raw: n/a (`LLEN queues:<name>`)
    pub async fn size(&self, queue: &str) -> Result<i64> {
        let key = format!("{}queues:{queue}", self.ls.config().redis.prefix);
        Ok(redis::cmd("LLEN").arg(key).query_async(&mut self.ls.redis()?).await?)
    }
    /// Process at most one job. raw: `queue.work_once(..)`
    pub async fn work_once(&self, queue: &str) -> Result<bool> {
        self.q()?.work_once(queue, self.dispatcher()).await
    }
}

impl Push {
    pub fn delay(mut self, secs: u64) -> Self {
        self.delay = Some(Duration::from_secs(secs));
        self
    }
    pub fn to(mut self, lane: &str) -> Self {
        self.lane = Some(lane.into());
        self
    }
}

impl IntoFuture for Push {
    type Output = Result<String>;
    type IntoFuture = Pin<Box<dyn Future<Output = Result<String>> + Send>>;
    fn into_future(self) -> Self::IntoFuture {
        Box::pin(async move {
            let raw = self.raw.ok_or_else(|| crate::Error::Config("redis.url (or REDIS_URL) not set".into()))?;
            match self.lane {
                Some(l) => raw.push_to(&l, &self.queue, &self.name, &self.name, &self.data, self.delay).await,
                None => raw.push(&self.queue, &self.name, &self.name, &self.data, self.delay).await,
            }
        })
    }
}
