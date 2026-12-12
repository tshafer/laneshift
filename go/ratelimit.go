package laneshift

import (
	"context"
	"crypto/md5"
	"crypto/sha1"
	"encoding/hex"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// RateLimiter is Laravel's Illuminate\Cache\RateLimiter on the shared Redis
// cache: same keys (`<cache prefix><key>` and `<key>:timer`), same values,
// same call sequence, so a PHP route and a Go route throttling the same key
// share one counter.
type RateLimiter struct {
	Cache *Cache
	// Now overrides the clock (tests).
	Now func() time.Time
}

// NewRateLimiter wraps a cache (use the store Laravel's `cache.limiter` uses).
func NewRateLimiter(c *Cache) *RateLimiter { return &RateLimiter{Cache: c} }

func (l *RateLimiter) now() time.Time {
	if l.Now != nil {
		return l.Now()
	}
	return time.Now()
}

var entityName = regexp.MustCompile(`(?i)&([a-z])[a-z]+;`)

// CleanKey is RateLimiter::cleanRateLimiterKey:
// preg_replace('/&([a-z])[a-z]+;/i', '$1', htmlentities($key)).
func CleanKey(key string) string {
	var sb strings.Builder
	for i := 0; i < len(key); {
		r, n := utf8.DecodeRuneInString(key[i:])
		if r == utf8.RuneError && n <= 1 {
			sb.WriteRune(utf8.RuneError) // ENT_SUBSTITUTE
			i++
			continue
		}
		if e, ok := htmlEntities[r]; ok {
			sb.WriteString(e)
		} else {
			sb.WriteString(key[i : i+n])
		}
		i += n
	}
	return entityName.ReplaceAllString(sb.String(), "$1")
}

func decaySecs(d time.Duration) time.Duration {
	if d < time.Second {
		return time.Second
	}
	return d
}

// Hit increments the counter (RateLimiter::hit) and returns the new count.
func (l *RateLimiter) Hit(ctx context.Context, key string, decay time.Duration) (int64, error) {
	return l.Increment(ctx, key, decay, 1)
}

// Increment is RateLimiter::increment: add the timer, add the counter, INCRBY,
// and re-put the counter with a ttl when the counter existed without one.
func (l *RateLimiter) Increment(ctx context.Context, key string, decay time.Duration, amount int64) (int64, error) {
	key = CleanKey(key)
	decay = decaySecs(decay)
	if _, err := l.Cache.Add(ctx, key+":timer", l.now().Add(decay).Unix(), decay); err != nil {
		return 0, err
	}
	added, err := l.Cache.Add(ctx, key, 0, decay)
	if err != nil {
		return 0, err
	}
	hits, err := l.Cache.Increment(ctx, key, amount)
	if err != nil {
		return 0, err
	}
	if !added && hits == amount {
		if err := l.Cache.Put(ctx, key, amount, decay); err != nil {
			return 0, err
		}
	}
	return hits, nil
}

// Decrement is RateLimiter::decrement.
func (l *RateLimiter) Decrement(ctx context.Context, key string, decay time.Duration, amount int64) (int64, error) {
	return l.Increment(ctx, key, decay, -amount)
}

// Attempts is RateLimiter::attempts (0 when unset).
func (l *RateLimiter) Attempts(ctx context.Context, key string) (int64, error) {
	v, ok, err := l.Cache.Get(ctx, CleanKey(key))
	if err != nil || !ok {
		return 0, err
	}
	switch x := v.(type) {
	case int64:
		return x, nil
	case float64:
		return int64(x), nil
	case string:
		n, _ := strconv.ParseInt(x, 10, 64)
		return n, nil
	}
	return 0, nil
}

// TooManyAttempts is RateLimiter::tooManyAttempts, including its side effect:
// an exhausted counter whose timer is gone is reset.
func (l *RateLimiter) TooManyAttempts(ctx context.Context, key string, max int64) (bool, error) {
	n, err := l.Attempts(ctx, key)
	if err != nil || n < max {
		return false, err
	}
	has, err := l.Cache.Has(ctx, CleanKey(key)+":timer")
	if err != nil {
		return false, err
	}
	if has {
		return true, nil
	}
	return false, l.ResetAttempts(ctx, key)
}

// ResetAttempts forgets the counter.
func (l *RateLimiter) ResetAttempts(ctx context.Context, key string) error {
	_, err := l.Cache.Forget(ctx, CleanKey(key))
	return err
}

// Remaining is RateLimiter::remaining (also RetriesLeft).
func (l *RateLimiter) Remaining(ctx context.Context, key string, max int64) (int64, error) {
	n, err := l.Attempts(ctx, key)
	if n > max {
		return 0, err
	}
	return max - n, err
}

// RetriesLeft is an alias of Remaining, as in Laravel.
func (l *RateLimiter) RetriesLeft(ctx context.Context, key string, max int64) (int64, error) {
	return l.Remaining(ctx, key, max)
}

// Clear drops the counter and the lockout timer.
func (l *RateLimiter) Clear(ctx context.Context, key string) error {
	if err := l.ResetAttempts(ctx, key); err != nil {
		return err
	}
	_, err := l.Cache.Forget(ctx, CleanKey(key)+":timer")
	return err
}

// AvailableIn is the number of seconds until the key is usable again.
func (l *RateLimiter) AvailableIn(ctx context.Context, key string) (int64, error) {
	v, ok, err := l.Cache.Get(ctx, CleanKey(key)+":timer")
	if err != nil || !ok {
		return 0, err
	}
	var ts int64
	switch x := v.(type) {
	case int64:
		ts = x
	case float64:
		ts = int64(x)
	}
	if d := ts - l.now().Unix(); d > 0 {
		return d, nil
	}
	return 0, nil
}

// Attempt runs fn unless the key is exhausted; it counts a hit after fn
// returns without error (RateLimiter::attempt). ran=false means throttled.
func (l *RateLimiter) Attempt(ctx context.Context, key string, max int64, decay time.Duration, fn func() error) (ran bool, err error) {
	limited, err := l.TooManyAttempts(ctx, key, max)
	if err != nil || limited {
		return false, err
	}
	if err := fn(); err != nil {
		return true, err
	}
	_, err = l.Hit(ctx, key, decay)
	return true, err
}

// ---- limits and keys as ThrottleRequests builds them ----

// Limit mirrors Illuminate\Cache\RateLimiting\Limit.
type Limit struct {
	Key   string
	Max   int64
	Decay time.Duration
}

// PerSecond, PerMinute, PerMinutes, PerHour and PerDay mirror the Limit constructors.
func PerSecond(max int64) Limit { return Limit{Max: max, Decay: time.Second} }

// PerMinute allows max hits per minute.
func PerMinute(max int64) Limit { return Limit{Max: max, Decay: time.Minute} }

// PerMinutes allows max hits per n minutes.
func PerMinutes(n int, max int64) Limit {
	return Limit{Max: max, Decay: time.Duration(n) * time.Minute}
}

// PerHour allows max hits per hour.
func PerHour(max int64) Limit { return Limit{Max: max, Decay: time.Hour} }

// PerDay allows max hits per day.
func PerDay(max int64) Limit { return Limit{Max: max, Decay: 24 * time.Hour} }

// By sets the limit key (Limit::by).
func (l Limit) By(key string) Limit { l.Key = key; return l }

func hexSum(b []byte) string { return hex.EncodeToString(b) }

// NamedKey is the cache key ThrottleRequests uses for RateLimiter::for($name)
// limiters: md5($name . $limit->key).
func NamedKey(name, limitKey string) string {
	h := md5.Sum([]byte(name + limitKey))
	return hexSum(h[:])
}

// UserSignature is the key for `throttle:60,1` on an authenticated request:
// sha1($user->getAuthIdentifier()).
func UserSignature(id string) string {
	h := sha1.Sum([]byte(id))
	return hexSum(h[:])
}

// IPSignature is the key for `throttle:60,1` on a guest request:
// sha1($route->getDomain().'|'.$request->ip()). domain is "" for routes without one.
func IPSignature(domain, ip string) string {
	h := sha1.Sum([]byte(domain + "|" + ip))
	return hexSum(h[:])
}

// ClientIP is the peer address, honouring the first X-Forwarded-For hop the
// laneshift proxy sets.
func ClientIP(r *http.Request) string {
	if f := r.Header.Get("X-Forwarded-For"); f != "" {
		if i := strings.IndexByte(f, ','); i >= 0 {
			f = f[:i]
		}
		return strings.TrimSpace(f)
	}
	if h, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return h
	}
	return r.RemoteAddr
}

// Throttle is the ThrottleRequests middleware for a named limiter: resolve
// returns the limits for the request (several limits all apply). Keys are
// md5(name + limit.Key) like Laravel, so `throttle:name` in PHP and here share counters.
// Responses carry X-RateLimit-Limit/Remaining; a throttled request gets 429 with
// Retry-After and X-RateLimit-Reset, as Laravel sends.
func (l *RateLimiter) Throttle(name string, resolve func(r *http.Request) []Limit) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			limits := resolve(r)
			keys := make([]string, len(limits))
			ctx := r.Context()
			for i, lim := range limits {
				keys[i] = NamedKey(name, lim.Key)
				limited, err := l.TooManyAttempts(ctx, keys[i], lim.Max)
				if err != nil {
					http.Error(w, "rate limiter store error", http.StatusInternalServerError)
					return
				}
				if limited {
					retry, _ := l.AvailableIn(ctx, keys[i])
					h := w.Header()
					h.Set("X-RateLimit-Limit", strconv.FormatInt(lim.Max, 10))
					h.Set("X-RateLimit-Remaining", "0")
					h.Set("Retry-After", strconv.FormatInt(retry, 10))
					h.Set("X-RateLimit-Reset", strconv.FormatInt(l.now().Unix()+retry, 10))
					http.Error(w, "Too Many Attempts.", http.StatusTooManyRequests)
					return
				}
			}
			for i, lim := range limits {
				if _, err := l.Hit(ctx, keys[i], lim.Decay); err != nil {
					http.Error(w, "rate limiter store error", http.StatusInternalServerError)
					return
				}
			}
			// Headers are set before the handler writes, so compute remaining from the hit result.
			for i, lim := range limits {
				rem, _ := l.Remaining(ctx, keys[i], lim.Max)
				// Laravel keeps the smallest remaining when several limits apply.
				if cur := w.Header().Get("X-RateLimit-Remaining"); cur != "" {
					if c, _ := strconv.ParseInt(cur, 10, 64); c <= rem {
						continue
					}
				}
				w.Header().Set("X-RateLimit-Limit", strconv.FormatInt(lim.Max, 10))
				w.Header().Set("X-RateLimit-Remaining", strconv.FormatInt(rem, 10))
			}
			next.ServeHTTP(w, r)
		})
	}
}
