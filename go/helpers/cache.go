package helpers

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	laneshift "github.com/tshafer/laneshift/go"
)

// Cache is Laravel's Cache facade over the shared Redis store: seconds are plain ints, values are
// typed through generics. Same keys and PHP-serialized format as the raw laneshift.Cache.
//
// Values of type string, int*, float64 and bool are stored exactly as Laravel stores them. Any other
// type (struct, map, slice) is stored as its JSON text in a PHP string, so PHP reads it with
// json_decode(Cache::get(...)). Rust's helpers store the same JSON text.
type Cache struct{ raw *laneshift.Cache }

// Raw is the raw cache (time.Duration TTLs, any values). Use it when you want no helper at all.
func (c *Cache) Raw() *laneshift.Cache { return c.raw }

// Prefix is the Redis key prefix in use (cache.prefix).
func (c *Cache) Prefix() string { return c.raw.Prefix }

func secs(n int) time.Duration { return time.Duration(n) * time.Second }

// encode leaves what the raw cache already handles natively alone and JSON-encodes the rest.
func encode(v any) (any, error) {
	switch v.(type) {
	case string, bool, nil, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64,
		*laneshift.Array, *laneshift.Object:
		return v, nil
	}
	b, err := json.Marshal(v)
	return string(b), err
}

// Put stores value for seconds (<= 0 = forever).
//
// raw: cache.Put(ctx, key, value, time.Duration(seconds)*time.Second)
func (c *Cache) Put(ctx context.Context, key string, value any, seconds int) error {
	v, err := encode(value)
	if err != nil {
		return err
	}
	return c.raw.Put(ctx, key, v, secs(seconds))
}

// Forever stores value without expiry (Cache::forever).
func (c *Cache) Forever(ctx context.Context, key string, value any) error {
	return c.Put(ctx, key, value, 0)
}

// Add stores only if the key is missing (Cache::add) and reports whether it did.
//
// raw: cache.Add(ctx, key, value, ttl)
func (c *Cache) Add(ctx context.Context, key string, value any, seconds int) (bool, error) {
	v, err := encode(value)
	if err != nil {
		return false, err
	}
	return c.raw.Add(ctx, key, v, secs(seconds))
}

// Has reports whether key exists (Cache::has).
//
// raw: cache.Has(ctx, key)
func (c *Cache) Has(ctx context.Context, key string) (bool, error) { return c.raw.Has(ctx, key) }

// Forget deletes key (Cache::forget) and reports whether it existed.
//
// raw: cache.Forget(ctx, key)
func (c *Cache) Forget(ctx context.Context, key string) (bool, error) { return c.raw.Forget(ctx, key) }

// Increment adds n to an integer key (Cache::increment).
//
// raw: cache.Increment(ctx, key, n)
func (c *Cache) Increment(ctx context.Context, key string, n int64) (int64, error) {
	return c.raw.Increment(ctx, key, n)
}

// Get is the untyped read: the decoded PHP value (string, int64, float64, *laneshift.Array, ...).
// Prefer the typed Get[T].
//
// raw: cache.Get(ctx, key)
func (c *Cache) Get(ctx context.Context, key string) (any, bool, error) { return c.raw.Get(ctx, key) }

// Get reads key as T. A miss returns the zero value and ok=false.
//
//	n, ok, err := helpers.Get[int](ctx, app.Cache, "visits")
//	u, ok, err := helpers.Get[User](ctx, app.Cache, "user:7")   // stored by Put as JSON
//
// raw: v, ok, err := cache.Get(ctx, key)  // then v.(T) / strconv / json.Unmarshal by hand
func Get[T any](ctx context.Context, c *Cache, key string) (T, bool, error) {
	var zero T
	v, ok, err := c.raw.Get(ctx, key)
	if err != nil || !ok {
		return zero, false, err
	}
	out, err := decode[T](v)
	if err != nil {
		return zero, false, err
	}
	return out, true, nil
}

// GetOr is Get with a default (Cache::get($key, $default)).
func GetOr[T any](ctx context.Context, c *Cache, key string, def T) (T, error) {
	v, ok, err := Get[T](ctx, c, key)
	if err != nil || !ok {
		return def, err
	}
	return v, nil
}

// Remember returns the cached value or runs fn, stores its result for seconds and returns it
// (Cache::remember).
//
// raw: cache.Remember(ctx, key, ttl, func() (any, error) { ... })  // + the assertions Get[T] does
func Remember[T any](ctx context.Context, c *Cache, key string, seconds int, fn func() (T, error)) (T, error) {
	if v, ok, err := Get[T](ctx, c, key); err != nil || ok {
		return v, err
	}
	v, err := fn()
	if err != nil {
		var zero T
		return zero, err
	}
	return v, c.Put(ctx, key, v, seconds)
}

// RememberForever is Remember without expiry.
func RememberForever[T any](ctx context.Context, c *Cache, key string, fn func() (T, error)) (T, error) {
	return Remember(ctx, c, key, 0, fn)
}

// Pull reads key as T and deletes it (Cache::pull).
func Pull[T any](ctx context.Context, c *Cache, key string) (T, bool, error) {
	v, ok, err := Get[T](ctx, c, key)
	if err != nil || !ok {
		return v, ok, err
	}
	_, err = c.Forget(ctx, key)
	return v, true, err
}

// decode converts a raw cache value to T. The type switch is on the static zero value, so the
// common scalar cases are a branch and one assertion; only non-scalars go through encoding/json.
func decode[T any](v any) (T, error) {
	if t, ok := v.(T); ok {
		return t, nil
	}
	var out T
	switch p := any(&out).(type) {
	case *int:
		if n, ok := asInt64(v); ok {
			*p = int(n)
			return out, nil
		}
	case *int64:
		if n, ok := asInt64(v); ok {
			*p = n
			return out, nil
		}
	case *float64:
		switch x := v.(type) {
		case int64:
			*p = float64(x)
			return out, nil
		}
	case *string:
		switch x := v.(type) {
		case int64:
			*p = fmt.Sprint(x)
			return out, nil
		case float64:
			*p = fmt.Sprint(x)
			return out, nil
		}
	case *bool:
		if n, ok := v.(int64); ok {
			*p = n != 0
			return out, nil
		}
	}
	if s, ok := v.(string); ok {
		if err := json.Unmarshal([]byte(s), &out); err != nil {
			return out, fmt.Errorf("laneshift: cache value is not %T: %w", out, err)
		}
		return out, nil
	}
	return out, fmt.Errorf("laneshift: cache value %T cannot be read as %T", v, out)
}

func asInt64(v any) (int64, bool) {
	switch x := v.(type) {
	case int64:
		return x, true
	case float64:
		return int64(x), x == float64(int64(x))
	}
	return 0, false
}

// Lock runs fn while holding the lock `name` for at most seconds and releases it afterwards, even
// when fn fails or panics. It tries once (Cache::lock()->get(fn)): acquired=false means somebody
// else holds it and fn did not run.
//
// raw: cache.WithLock(ctx, name, ttl, fn)
func (c *Cache) Lock(ctx context.Context, name string, seconds int, fn func() error) (acquired bool, err error) {
	return c.raw.WithLock(ctx, name, secs(seconds), fn)
}

// LockBlock waits up to wait seconds for the lock, then runs fn (Cache::lock()->block(wait, fn)).
//
// raw: l := cache.Lock(name, ttl); ok, _ := l.Block(ctx, wait); defer l.Release(ctx); fn()
func (c *Cache) LockBlock(ctx context.Context, name string, seconds, wait int, fn func() error) (acquired bool, err error) {
	l := c.raw.Lock(name, secs(seconds))
	ok, err := l.Block(ctx, secs(wait))
	if err != nil || !ok {
		return false, err
	}
	defer l.Release(context.WithoutCancel(ctx))
	return true, fn()
}

// TryLock takes the lock once and hands it back so you can release it yourself; nil when busy.
// Prefer Lock, which cannot forget to release.
//
// raw: l := cache.Lock(name, ttl); ok, _ := l.Acquire(ctx)
func (c *Cache) TryLock(ctx context.Context, name string, seconds int) (*laneshift.Lock, error) {
	l := c.raw.Lock(name, secs(seconds))
	ok, err := l.Acquire(ctx)
	if err != nil || !ok {
		return nil, err
	}
	return l, nil
}
