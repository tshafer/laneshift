package laneshift

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

const rlPrefix = "laneshift-cache-"

func rlCmd(extra map[string]any) map[string]any {
	m := map[string]any{"redis_url": testRedisURL, "cache_prefix": rlPrefix}
	for k, v := range extra {
		m[k] = v
	}
	return m
}

func newLimiter() *RateLimiter { return NewRateLimiter(NewCache(testRDB, rlPrefix)) }

// CleanKey must agree with PHP's real cleanRateLimiterKey (htmlentities + regex) for tricky keys.
func TestCleanKeyMatchesLaravel(t *testing.T) {
	keys := []string{
		"plain", "a&b", "é<ü>", "it's", `say "hi"`, "½ x²", "日本語", "ñandú@example.com|127.0.0.1",
		"Ünïcödé ß Æ œ €", "a&amp;b", "&eacute;", "x\xffy", "tab\there", "©2026 ™", "λ→∞", "ÀÉÎÕÜ",
	}
	got := php(t, rlCmd(map[string]any{"op": "rl_clean", "keys": keys}))["cleaned"].([]any)
	for i, k := range keys {
		if CleanKey(k) != got[i].(string) {
			t.Errorf("CleanKey(%q) = %q, PHP says %q", k, CleanKey(k), got[i])
		}
	}
}

func TestRateLimiterSharesStateWithLaravel(t *testing.T) {
	flush(t)
	ctx := context.Background()
	rl := newLimiter()
	key := "login:ñandú@example.com|10.0.0.1"

	// PHP hits twice, Go sees the same counter and timer.
	php(t, rlCmd(map[string]any{"op": "rl_hit", "key": key, "decay": 60}))
	out := php(t, rlCmd(map[string]any{"op": "rl_hit", "key": key, "decay": 60}))
	if out["hits"].(float64) != 2 {
		t.Fatalf("php hits %v", out["hits"])
	}
	if n, _ := rl.Attempts(ctx, key); n != 2 {
		t.Fatalf("go attempts = %d", n)
	}
	if in, _ := rl.AvailableIn(ctx, key); in < 58 || in > 60 {
		t.Fatalf("go availableIn = %d", in)
	}
	if rem, _ := rl.Remaining(ctx, key, 3); rem != 1 {
		t.Fatalf("remaining = %d", rem)
	}

	// Go hits to the limit, PHP agrees it is throttled and agrees on the numbers.
	if h, err := rl.Hit(ctx, key, time.Minute); err != nil || h != 3 {
		t.Fatalf("go hit = %d %v", h, err)
	}
	if limited, _ := rl.TooManyAttempts(ctx, key, 3); !limited {
		t.Fatal("go: should be limited")
	}
	st := php(t, rlCmd(map[string]any{"op": "rl_state", "key": key, "max": 3}))
	if st["attempts"].(float64) != 3 || st["too_many"] != true || st["remaining"].(float64) != 0 {
		t.Fatalf("php state %v", st)
	}
	goIn, _ := rl.AvailableIn(ctx, key)
	if d := st["available_in"].(float64) - float64(goIn); d < -1 || d > 1 {
		t.Fatalf("availableIn php=%v go=%d", st["available_in"], goIn)
	}

	// Raw Redis layout is the one Laravel writes: raw integer counter and raw timestamp timer, both with a ttl.
	clean := CleanKey(key)
	if v, _ := testRDB.Get(ctx, rlPrefix+clean).Result(); v != "3" {
		t.Fatalf("counter raw = %q", v)
	}
	if ttl, _ := testRDB.TTL(ctx, rlPrefix+clean).Result(); ttl <= 0 || ttl > time.Minute {
		t.Fatalf("counter ttl %v", ttl)
	}
	if v, _ := testRDB.Get(ctx, rlPrefix+clean+":timer").Int64(); v < time.Now().Unix() {
		t.Fatalf("timer %d", v)
	}

	// Clear from Go: PHP sees a clean slate.
	if err := rl.Clear(ctx, key); err != nil {
		t.Fatal(err)
	}
	st = php(t, rlCmd(map[string]any{"op": "rl_state", "key": key}))
	if st["attempts"].(float64) != 0 || st["too_many"] != false {
		t.Fatalf("after clear %v", st)
	}
	// Clear from PHP: Go sees it.
	rl.Hit(ctx, key, time.Minute)
	php(t, rlCmd(map[string]any{"op": "rl_clear", "key": key}))
	if n, _ := rl.Attempts(ctx, key); n != 0 {
		t.Fatalf("attempts after php clear = %d", n)
	}
}

// An exhausted counter whose timer expired is reset, as in Laravel.
func TestTooManyAttemptsResetsWhenTimerGone(t *testing.T) {
	flush(t)
	ctx := context.Background()
	rl := newLimiter()
	rl.Hit(ctx, "k", time.Minute)
	rl.Hit(ctx, "k", time.Minute)
	testRDB.Del(ctx, rlPrefix+"k:timer")
	if limited, _ := rl.TooManyAttempts(ctx, "k", 2); limited {
		t.Fatal("must not be limited without a timer")
	}
	if n, _ := rl.Attempts(ctx, "k"); n != 0 {
		t.Fatalf("counter not reset: %d", n)
	}
}

func TestDecrementAndAttempt(t *testing.T) {
	flush(t)
	ctx := context.Background()
	rl := newLimiter()
	rl.Increment(ctx, "d", time.Minute, 5)
	if n, _ := rl.Decrement(ctx, "d", time.Minute, 2); n != 3 {
		t.Fatalf("decrement -> %d", n)
	}
	runs := 0
	for i := 0; i < 4; i++ {
		ran, err := rl.Attempt(ctx, "a", 2, time.Minute, func() error { runs++; return nil })
		if err != nil || ran != (i < 2) {
			t.Fatalf("attempt %d ran=%v err=%v", i, ran, err)
		}
	}
	if runs != 2 {
		t.Fatalf("runs = %d", runs)
	}
}

func TestSignatureAndNamedKeysMatchLaravel(t *testing.T) {
	for _, id := range []string{"42", "7f3a-uuid"} {
		got := php(t, rlCmd(map[string]any{"op": "rl_signature", "ip": "1.2.3.4", "user_id": id}))["signature"]
		if UserSignature(id) != got {
			t.Errorf("user %s: go %s php %v", id, UserSignature(id), got)
		}
	}
	for _, dom := range []string{"", "api.example.com"} {
		got := php(t, rlCmd(map[string]any{"op": "rl_signature", "ip": "9.9.9.9", "domain": dom}))["signature"]
		if IPSignature(dom, "9.9.9.9") != got {
			t.Errorf("domain %q: go %s php %v", dom, IPSignature(dom, "9.9.9.9"), got)
		}
	}
}

// The real ThrottleRequests middleware and the Go middleware share one counter per (limiter, key).
func TestThrottleSharedWithRealThrottleRequests(t *testing.T) {
	flush(t)
	ctx := context.Background()
	rl := newLimiter()
	goSide := rl.Throttle("api", func(r *http.Request) []Limit { return []Limit{PerMinute(3).By(ClientIP(r))} })(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) }))

	do := func() *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", "/x", nil)
		req.RemoteAddr = "203.0.113.9:5555"
		rec := httptest.NewRecorder()
		goSide.ServeHTTP(rec, req)
		return rec
	}

	// 1st hit from Go, 2nd from real Laravel, 3rd from Go, 4th must be throttled by both.
	r1 := do()
	if r1.Code != 200 || r1.Header().Get("X-RateLimit-Limit") != "3" || r1.Header().Get("X-RateLimit-Remaining") != "2" {
		t.Fatalf("go #1: %d %v", r1.Code, r1.Header())
	}
	p := php(t, rlCmd(map[string]any{"op": "rl_throttle", "name": "api", "max": 3, "by": "203.0.113.9"}))
	if p["status"].(float64) != 200 || fmt.Sprint(p["headers"].(map[string]any)["x-ratelimit-remaining"]) != "[1]" {
		t.Fatalf("laravel #2: %v", p)
	}
	if r3 := do(); r3.Code != 200 || r3.Header().Get("X-RateLimit-Remaining") != "0" {
		t.Fatalf("go #3: %d %v", r3.Code, r3.Header())
	}
	r4 := do()
	if r4.Code != 429 || r4.Header().Get("Retry-After") == "" || r4.Header().Get("X-RateLimit-Reset") == "" || r4.Header().Get("X-RateLimit-Remaining") != "0" {
		t.Fatalf("go #4: %d %v", r4.Code, r4.Header())
	}
	p = php(t, rlCmd(map[string]any{"op": "rl_throttle", "name": "api", "max": 3, "by": "203.0.113.9"}))
	if p["status"].(float64) != 429 {
		t.Fatalf("laravel #4 should be 429: %v", p)
	}
	ra, _ := strconv.Atoi(r4.Header().Get("Retry-After"))
	pra, _ := strconv.Atoi(fmt.Sprint(p["headers"].(map[string]any)["Retry-After"]))
	if ra < 55 || pra < 55 || ra-pra > 2 || pra-ra > 2 {
		t.Fatalf("retry-after go=%d php=%d (%v)", ra, pra, p["headers"])
	}
	// The key both used is md5("api" + "203.0.113.9").
	if n, _ := testRDB.Get(ctx, rlPrefix+NamedKey("api", "203.0.113.9")).Int(); n != 3 {
		t.Fatalf("shared counter = %d", n)
	}
}

func TestThrottleMultipleLimits(t *testing.T) {
	flush(t)
	rl := newLimiter()
	h := rl.Throttle("multi", func(r *http.Request) []Limit {
		return []Limit{PerMinute(5).By("a"), PerMinute(2).By("b")}
	})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	codes := []int{}
	var last string
	for i := 0; i < 3; i++ {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
		codes = append(codes, rec.Code)
		last = rec.Header().Get("X-RateLimit-Limit")
	}
	if codes[0] != 200 || codes[1] != 200 || codes[2] != 429 || last != "2" {
		t.Fatalf("codes %v limit %s", codes, last)
	}
}

func TestClientIPOnlyTrustsForwardedForFromTrustedProxies(t *testing.T) {
	mk := func(remote, xff string) *http.Request {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = remote
		if xff != "" {
			r.Header.Set("X-Forwarded-For", xff)
		}
		return r
	}
	// Untrusted peer: header ignored, the client cannot choose its key.
	if ip := ClientIP(mk("198.51.100.7:1", "1.1.1.1")); ip != "198.51.100.7" {
		t.Fatalf("spoofed header honoured: %s", ip)
	}
	// Loopback peer (the laneshift proxy): right-most untrusted hop, not the client-supplied first one.
	if ip := ClientIP(mk("127.0.0.1:1", "6.6.6.6, 203.0.113.5")); ip != "203.0.113.5" {
		t.Fatalf("got %s", ip)
	}
	if ip := ClientIP(mk("127.0.0.1:1", "")); ip != "127.0.0.1" {
		t.Fatalf("got %s", ip)
	}
	if err := SetTrustedProxies("10.0.0.0/8"); err != nil {
		t.Fatal(err)
	}
	defer SetTrustedProxies("127.0.0.0/8", "::1/128")
	if ip := ClientIP(mk("10.1.2.3:1", "203.0.113.5, 10.9.9.9")); ip != "203.0.113.5" {
		t.Fatalf("got %s", ip)
	}
	if ip := ClientIP(mk("127.0.0.1:1", "203.0.113.5")); ip != "127.0.0.1" {
		t.Fatalf("loopback no longer trusted, got %s", ip)
	}
}
