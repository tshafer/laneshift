package laneshift

import (
	"context"
	"net/http"
	"testing"
)

func TestSetCacheTags(t *testing.T) {
	h := http.Header{}
	SetCacheTags(h, "posts", " post:1 ", "", "a,b")
	if got := h.Get("X-Laneshift-Cache-Tags"); got != "posts,post:1,ab" {
		t.Errorf("header %q", got)
	}
	SetCacheTags(h)
	if _, ok := h["X-Laneshift-Cache-Tags"]; ok {
		t.Error("empty tag list should remove the header")
	}
}

// ForgetTag deletes exactly the keys indexed under the tag plus the tag set, with the same key layout
// laneshift-proxy writes: <prefix>laneshift:rcache:<sha1> and <prefix>laneshift:rctag:<tag>.
func TestForgetTag(t *testing.T) {
	flush(t)
	ctx := context.Background()
	rc := NewResponseCache(testRDB, "app_cache_")
	e := func(n string) string { return "app_cache_laneshift:rcache:" + n }
	for _, n := range []string{"aaa", "bbb", "ccc"} {
		testRDB.Set(ctx, e(n), "payload", 0)
	}
	testRDB.SAdd(ctx, "app_cache_laneshift:rctag:posts", e("aaa"), e("bbb"))
	testRDB.SAdd(ctx, "app_cache_laneshift:rctag:news", e("bbb"), e("ccc"))
	testRDB.Set(ctx, "unrelated", "keep", 0)

	n, err := rc.ForgetTag(ctx, "posts")
	if err != nil || n != 2 {
		t.Fatalf("ForgetTag = %d, %v", n, err)
	}
	for k, want := range map[string]int64{e("aaa"): 0, e("bbb"): 0, e("ccc"): 1, "unrelated": 1, rc.TagKey("posts"): 0, rc.TagKey("news"): 1} {
		if got, _ := testRDB.Exists(ctx, k).Result(); got != want {
			t.Errorf("exists(%s) = %d, want %d", k, got, want)
		}
	}
	if n, err := rc.ForgetTag(ctx, "never"); err != nil || n != 0 {
		t.Errorf("unknown tag: %d %v", n, err)
	}
	// prefix isolation
	other := NewResponseCache(testRDB, "other_")
	testRDB.Set(ctx, "other_laneshift:rcache:z", "1", 0)
	testRDB.SAdd(ctx, "other_laneshift:rctag:posts", "other_laneshift:rcache:z")
	rc.ForgetTag(ctx, "posts")
	if ok, _ := testRDB.Exists(ctx, "other_laneshift:rcache:z").Result(); ok != 1 {
		t.Error("ForgetTag crossed prefixes")
	}
	if n, _ := other.ForgetTag(ctx, "posts"); n != 1 {
		t.Errorf("other prefix: %d", n)
	}
}
