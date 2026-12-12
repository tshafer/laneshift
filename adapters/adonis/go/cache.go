package adonis

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

// Cache reads and writes the entries of a redis-only @adonisjs/cache store.
type Cache struct {
	rdb    *redis.Client
	prefix string
}

// NewCache takes the redis connection's keyPrefix; "bentocache:" is the driver's default prefix.
func NewCache(rdb *redis.Client, keyPrefix string) *Cache {
	return &Cache{rdb, keyPrefix + "bentocache:"}
}

type entry struct {
	Value             json.RawMessage `json:"value"`
	CreatedAt         int64           `json:"createdAt"`
	LogicalExpiration int64           `json:"logicalExpiration"`
	Tags              []string        `json:"tags"`
}

func (c *Cache) entry(ctx context.Context, key string) (*entry, error) {
	raw, err := c.rdb.Get(ctx, c.prefix+key).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	var e entry
	if err := json.Unmarshal(raw, &e); err != nil {
		return nil, err
	}
	return &e, nil
}

// Get fills out and reports a hit. Expired and tag-invalidated entries are misses.
func (c *Cache) Get(ctx context.Context, key string, out any) (bool, error) {
	e, err := c.entry(ctx, key)
	if err != nil || e == nil || time.Now().UnixMilli() >= e.LogicalExpiration {
		return false, err
	}
	for _, tag := range e.Tags {
		t, err := c.entry(ctx, "___bc:t:"+tag)
		if err != nil {
			return false, err
		}
		var invalidatedAt int64
		if t != nil && json.Unmarshal(t.Value, &invalidatedAt) == nil && e.CreatedAt <= invalidatedAt {
			return false, nil
		}
	}
	return true, json.Unmarshal(e.Value, out)
}

// Put writes an entry AdonisJS reads with cache.get. ttl must be positive.
func (c *Cache) Put(ctx context.Context, key string, value any, ttl time.Duration) error {
	if ttl < time.Millisecond {
		return errors.New("adonis: cache ttl must be at least 1ms")
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	now := time.Now()
	body, err := json.Marshal(entry{raw, now.UnixMilli(), now.Add(ttl).UnixMilli(), []string{}})
	if err != nil {
		return err
	}
	return c.rdb.Set(ctx, c.prefix+key, body, ttl).Err()
}

func (c *Cache) Delete(ctx context.Context, key string) error {
	return c.rdb.Del(ctx, c.prefix+key).Err()
}
