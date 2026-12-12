//! `app.lock(name, secs)`: closure form that always releases (Laravel `Cache::lock($n, $s)->get($fn)` / `->block($w, $fn)`).
use super::App;
use crate::{Cache, Lock, Result};
use std::{future::Future, time::Duration};

pub struct LockHelper {
    cache: Option<Cache>,
    name: String,
    secs: u64,
}

impl App {
    /// raw: `Lock::acquire(&cache, name, Duration::from_secs(secs)).await?` + `guard.release().await?`
    pub fn lock(&self, name: &str, secs: u64) -> LockHelper {
        LockHelper { cache: self.raw().cache().ok(), name: name.into(), secs }
    }
}

impl LockHelper {
    /// Try once: `Some(result)` if the lock was free (released after `f`), `None` if someone holds it.
    pub async fn get<T, F, Fut>(self, f: F) -> Result<Option<T>>
    where
        F: FnOnce() -> Fut,
        Fut: Future<Output = T>,
    {
        let cache = self.cache.as_ref().ok_or_else(|| crate::Error::Config("redis.url (or REDIS_URL) not set".into()))?;
        let Some(guard) = Lock::acquire(cache, &self.name, Duration::from_secs(self.secs)).await? else { return Ok(None) };
        let out = f().await;
        guard.release().await?;
        Ok(Some(out))
    }

    /// Wait up to `wait_secs` for the lock (polls every 250 ms), run `f`, release. `None` = timed out.
    pub async fn block<T, F, Fut>(self, wait_secs: u64, f: F) -> Result<Option<T>>
    where
        F: FnOnce() -> Fut,
        Fut: Future<Output = T>,
    {
        let cache = self.cache.as_ref().ok_or_else(|| crate::Error::Config("redis.url (or REDIS_URL) not set".into()))?;
        let deadline = tokio::time::Instant::now() + Duration::from_secs(wait_secs);
        loop {
            if let Some(g) = Lock::acquire(cache, &self.name, Duration::from_secs(self.secs)).await? {
                let out = f().await;
                g.release().await?;
                return Ok(Some(out));
            }
            if tokio::time::Instant::now() >= deadline {
                return Ok(None);
            }
            tokio::time::sleep(Duration::from_millis(250)).await;
        }
    }
}
