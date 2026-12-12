package main

import (
	"context"
	"crypto/md5"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func rlSetup(t *testing.T, limit string, mod func(*Proxy)) (srvURL string, rdb *RedisClient, p *Proxy, hits *atomic.Int64) {
	t.Helper()
	url := startRedis(t)
	n := new(atomic.Int64)
	rust := lane("rust", func(w http.ResponseWriter, r *http.Request) { n.Add(1); w.Write([]byte("ok")) })
	t.Cleanup(rust.Close)
	srv, p := newProxyServer(t, `{"path":"/limited*","lane":"rust","rate_limit":`+limit+`},{"path":"/free*","lane":"rust"}`,
		map[string]string{"rust": rust.URL}, `,"rate_limit":{"redis":"`+url+`","prefix":"app-cache-"}`, mod)
	rdb, _ = ParseRedisURL(url)
	return srv.URL, rdb, p, n
}

func redisGet(t *testing.T, rdb *RedisClient, key string) (string, int64) {
	t.Helper()
	v, err := rdb.Do(context.Background(), "GET", key)
	if err != nil {
		t.Fatal(err)
	}
	ttl, _ := rdb.Do(context.Background(), "TTL", key)
	s, _ := v.(string)
	n, _ := ttl.(int64)
	return s, n
}

func TestRateLimitBlocksAfterMaxWithLaravelHeaders(t *testing.T) {
	u, _, _, hits := rlSetup(t, `{"max":3,"window":30}`, nil)
	for i := 1; i <= 3; i++ {
		resp, _ := get(t, u+"/limited")
		if resp.StatusCode != 200 || resp.Header.Get("X-RateLimit-Limit") != "3" || resp.Header.Get("X-RateLimit-Remaining") != strconv.Itoa(3-i) {
			t.Fatalf("request %d: %d %v", i, resp.StatusCode, resp.Header)
		}
	}
	resp, body := get(t, u+"/limited")
	ra, _ := strconv.Atoi(resp.Header.Get("Retry-After"))
	if resp.StatusCode != 429 || ra < 1 || ra > 30 || resp.Header.Get("X-RateLimit-Remaining") != "0" || resp.Header.Get("X-Served-By") != "proxy" ||
		!strings.Contains(body, "Too Many Attempts") || resp.Header.Get("X-RateLimit-Reset") == "" {
		t.Fatalf("4th: %d ra=%d %v %s", resp.StatusCode, ra, resp.Header, body)
	}
	if hits.Load() != 3 {
		t.Errorf("lane served %d requests, blocked ones must not reach it", hits.Load())
	}
	// blocked requests do not count (Laravel's throttle throws before hit())
	resp, _ = get(t, u+"/limited")
	if resp.StatusCode != 429 {
		t.Error("still blocked")
	}
	// other routes and unlimited routes are unaffected
	if resp, _ := get(t, u+"/free"); resp.StatusCode != 200 || resp.Header.Get("X-RateLimit-Limit") != "" {
		t.Errorf("unlimited route: %d %v", resp.StatusCode, resp.Header)
	}
}

// The counter lives where Laravel's RateLimiter keeps it: <cache prefix><sha1(domain|ip)>
// as a raw integer plus <key>:timer holding the unix time the window ends.
func TestRateLimitUsesLaravelKeysAndFormat(t *testing.T) {
	u, rdb, _, _ := rlSetup(t, `{"max":5,"window":60}`, nil)
	get(t, u+"/limited")
	get(t, u+"/limited")
	sum := sha1.Sum([]byte("|127.0.0.1"))
	key := "app-cache-" + hex.EncodeToString(sum[:])
	v, ttl := redisGet(t, rdb, key)
	if v != "2" || ttl < 55 || ttl > 60 {
		t.Fatalf("counter %q ttl %d", v, ttl)
	}
	timer, ttl2 := redisGet(t, rdb, key+":timer")
	at, _ := strconv.ParseInt(timer, 10, 64)
	if d := at - time.Now().Unix(); d < 55 || d > 60 || ttl2 < 55 || ttl2 > 60 {
		t.Errorf("timer %q (in %ds) ttl %d", timer, d, ttl2)
	}
}

// What PHP's RateLimiter::hit() leaves behind is honoured by the proxy.
func TestRateLimitSharesCounterWithPHP(t *testing.T) {
	u, rdb, _, hits := rlSetup(t, `{"max":5,"window":60}`, nil)
	sum := sha1.Sum([]byte("|127.0.0.1"))
	key := "app-cache-" + hex.EncodeToString(sum[:])
	ctx := context.Background()
	// as Illuminate\Cache\RedisStore::add/increment would leave it after 4 PHP hits
	rdb.Do(ctx, "SET", key+":timer", time.Now().Unix()+60, "EX", 60)
	rdb.Do(ctx, "SET", key, 4, "EX", 60)
	if resp, _ := get(t, u+"/limited"); resp.StatusCode != 200 || resp.Header.Get("X-RateLimit-Remaining") != "0" {
		t.Fatalf("5th shared hit: %d %v", resp.StatusCode, resp.Header)
	}
	if resp, _ := get(t, u+"/limited"); resp.StatusCode != 429 {
		t.Fatalf("6th should be blocked, got %d", resp.StatusCode)
	}
	if hits.Load() != 1 {
		t.Errorf("lane hits %d", hits.Load())
	}
	// ...and PHP would now see 5 attempts (RateLimiter::attempts)
	if v, _ := redisGet(t, rdb, key); v != "5" {
		t.Errorf("php would read %q", v)
	}
}

func TestRateLimitNamedLimiterKey(t *testing.T) {
	u, rdb, _, _ := rlSetup(t, `{"max":2,"window":30,"name":"api"}`, nil)
	get(t, u+"/limited")
	sum := md5.Sum([]byte("api127.0.0.1"))
	if v, _ := redisGet(t, rdb, "app-cache-"+hex.EncodeToString(sum[:])); v != "1" {
		t.Errorf("named key counter %q", v)
	}
}

func TestRateLimitWindowExpires(t *testing.T) {
	u, _, _, _ := rlSetup(t, `{"max":1,"window":1}`, nil)
	get(t, u+"/limited")
	if resp, _ := get(t, u+"/limited"); resp.StatusCode != 429 {
		t.Fatal("expected 429")
	}
	time.Sleep(1200 * time.Millisecond)
	if resp, _ := get(t, u+"/limited"); resp.StatusCode != 200 {
		t.Errorf("window should have reset, got %d", resp.StatusCode)
	}
}

func TestRateLimitLostTimerResets(t *testing.T) {
	// attempts >= max but the timer key is gone: Laravel resets attempts and lets the request through
	u, rdb, _, _ := rlSetup(t, `{"max":2,"window":30}`, nil)
	sum := sha1.Sum([]byte("|127.0.0.1"))
	rdb.Do(context.Background(), "SET", "app-cache-"+hex.EncodeToString(sum[:]), 9, "EX", 30)
	if resp, _ := get(t, u+"/limited"); resp.StatusCode != 200 {
		t.Errorf("got %d", resp.StatusCode)
	}
}

func TestRateLimitFailsOpenWhenRedisDown(t *testing.T) {
	rust := lane("rust", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	defer rust.Close()
	al, entries := tempAccessLog(t)
	srv, _ := newProxyServer(t, `{"path":"/limited*","lane":"rust","rate_limit":{"max":1,"window":30}}`, map[string]string{"rust": rust.URL},
		`,"rate_limit":{"redis":"redis://127.0.0.1:1/0"}`, func(p *Proxy) { p.AccessLog = al })
	for i := 0; i < 3; i++ {
		if resp, _ := get(t, srv.URL+"/limited"); resp.StatusCode != 200 {
			t.Fatalf("redis outage must not block traffic, got %d", resp.StatusCode)
		}
	}
	if es := entries(); len(es) != 3 || !strings.Contains(es[0].Error, "rate limit unavailable") {
		t.Errorf("outage not visible in access log: %+v", es)
	}
}

func TestRateLimitDefaultAndFlagOverrides(t *testing.T) {
	url := startRedis(t)
	rust := lane("rust", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	defer rust.Close()
	php := lane("php", nil)
	defer php.Close()
	prefix := "flag-prefix-"
	srv, _ := newProxyServer(t, `{"path":"/api/*","lane":"rust"}`, map[string]string{"rust": rust.URL, "php": php.URL},
		`,"rate_limit":{"redis":"redis://127.0.0.1:1/0","prefix":"cfg-","default":{"max":1,"window":30}}`,
		func(p *Proxy) { p.RedisURL = url; p.CachePrefix = &prefix })
	if resp, _ := get(t, srv.URL+"/api/x"); resp.StatusCode != 200 {
		t.Fatal(resp.StatusCode)
	}
	if resp, _ := get(t, srv.URL+"/api/x"); resp.StatusCode != 429 {
		t.Errorf("default limit not applied: %d", resp.StatusCode)
	}
	if resp, _ := get(t, srv.URL+"/anything-php"); resp.Header.Get("X-RateLimit-Limit") != "" {
		t.Error("default limit must only cover lane routes, not the PHP fallback")
	}
	rdb, _ := ParseRedisURL(url)
	sum := sha1.Sum([]byte("|127.0.0.1"))
	if v, _ := redisGet(t, rdb, prefix+hex.EncodeToString(sum[:])); v != "1" {
		t.Errorf("flag redis/prefix not used, counter %q", v)
	}
}

func TestRateLimitConcurrentIsExact(t *testing.T) {
	u, _, _, hits := rlSetup(t, `{"max":20,"window":30}`, nil)
	res := make(chan int, 60)
	for i := 0; i < 60; i++ {
		go func() { resp, _ := get(t, u+"/limited"); res <- resp.StatusCode }()
	}
	ok := 0
	for i := 0; i < 60; i++ {
		if <-res == 200 {
			ok++
		}
	}
	if ok != 20 || hits.Load() != 20 {
		t.Errorf("%d allowed, lane saw %d; want exactly 20", ok, hits.Load())
	}
}

func TestRateLimitedWebSocketHandshake(t *testing.T) {
	url := startRedis(t)
	gol := lane("go", wsEchoHandler(nil, ""))
	defer gol.Close()
	srv, _ := newProxyServer(t, `{"path":"/ws*","lane":"go","rate_limit":{"max":1,"window":30}}`, map[string]string{"go": gol.URL},
		`,"rate_limit":{"redis":"`+url+`"}`, nil)
	if c := wsDial(t, srv.URL, "/ws"); c.resp.StatusCode != 101 {
		t.Fatal(c.resp.StatusCode)
	}
	if c := wsDial(t, srv.URL, "/ws"); c.resp.StatusCode != 429 {
		t.Errorf("second handshake: %d", c.resp.StatusCode)
	}
}

func TestParseRedisURL(t *testing.T) {
	for in, want := range map[string][3]string{
		"redis://127.0.0.1:6390/2":        {"127.0.0.1:6390", "", "2"},
		"redis://:s3cret@cache.local/0":   {"cache.local:6379", "s3cret", "0"},
		"127.0.0.1:6379":                  {"127.0.0.1:6379", "", "0"},
		"redis://user:pw@10.0.0.1:6380/5": {"10.0.0.1:6380", "pw", "5"},
	} {
		c, err := ParseRedisURL(in)
		if err != nil || c.addr != want[0] || c.password != want[1] || fmt.Sprint(c.db) != want[2] {
			t.Errorf("%s: %+v %v", in, c, err)
		}
	}
	if _, err := ParseRedisURL("http://x"); err == nil {
		t.Error("http scheme accepted")
	}
	// a malformed URL must not leak its password through the error
	for _, bad := range []string{"redis://:hunter2@host:notaport/0", "redis://:hunter2@host/abc", "http://u:hunter2@host"} {
		if _, err := ParseRedisURL(bad); err == nil || strings.Contains(err.Error(), "hunter2") {
			t.Errorf("%s -> %v", bad, err)
		}
	}
}

func TestConfigRateLimitValidation(t *testing.T) {
	if _, err := ParseConfig([]byte(`{"lanes":{"rust":{"url":"http://x"}},"routes":[{"path":"/a","lane":"rust","rate_limit":{"max":0,"window":5}}]}`), "http://p"); err == nil {
		t.Error("max=0 accepted")
	}
	if _, err := ParseConfig([]byte(`{"lanes":{"rust":{"url":"http://x"}},"rate_limit":{"default":{"max":5}}}`), "http://p"); err == nil {
		t.Error("default without window accepted")
	}
}
