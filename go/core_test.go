package laneshift

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestPHPSerializeRoundTrip(t *testing.T) {
	in := map[string]any{"a": int64(1), "b": []any{true, nil, 1.5, "x\"y"}, "c": "héllo"}
	b, err := PHPSerialize(in)
	if err != nil {
		t.Fatal(err)
	}
	want := `a:3:{s:1:"a";i:1;s:1:"b";a:4:{i:0;b:1;i:1;N;i:2;d:1.5;i:3;s:3:"x"y";}s:1:"c";s:6:"héllo";}`
	if string(b) != want {
		t.Fatalf("got %s\nwant %s", b, want)
	}
	v, err := PHPUnserialize(b)
	if err != nil {
		t.Fatal(err)
	}
	m := v.(*Array).Map()
	if m["a"] != int64(1) || m["c"] != "héllo" {
		t.Fatalf("bad decode %#v", m)
	}
	list := m["b"].(*Array)
	if list.Len() != 4 || list.Values[3] != `x"y` {
		t.Fatalf("bad list %#v", list)
	}
}

func TestPHPUnserializeObjectAndErrors(t *testing.T) {
	v, err := PHPUnserialize([]byte("O:3:\"Foo\":2:{s:1:\"a\";i:5;s:4:\"\x00*\x00b\";s:1:\"x\";}"))
	if err != nil {
		t.Fatal(err)
	}
	o := v.(*Object)
	if o.Class != "Foo" {
		t.Fatal(o.Class)
	}
	if x, _ := o.Props.Get("b"); x != "x" {
		t.Fatalf("protected prop not unmangled: %#v", o.Props)
	}
	for _, bad := range []string{"", "a:1:{i:0;}", "s:5:\"ab\";", "z:1;", "a:1:{d:1;i:1;}"} {
		if _, err := PHPUnserialize([]byte(bad)); err == nil {
			t.Errorf("expected error for %q", bad)
		}
	}
}

func TestGlobAndMatch(t *testing.T) {
	cases := []struct {
		pat, p string
		want   bool
	}{
		{"/search*", "/search", true}, {"/search*", "/search/a/b", true}, {"/search*", "/searching", true},
		{"/export/*", "/export/a/b.csv", true}, {"/export/*", "/export", false},
		{"/a/*/c", "/a/x/y/c", true}, {"/a/*/c", "/a/c", false}, {"/exact", "/exact", true}, {"/exact", "/exact/", false},
	}
	for _, c := range cases {
		if got := GlobMatch(c.pat, c.p); got != c.want {
			t.Errorf("GlobMatch(%q,%q)=%v want %v", c.pat, c.p, got, c.want)
		}
	}
}

const cfgJSON = `{
 "lanes": {"rust": {"url": "http://127.0.0.1:7001"}, "go": {"url": "http://127.0.0.1:7002"}},
 "routes": [
  {"path": "/search*", "lane": "rust"},
  {"path": "/export/*", "lane": "go", "methods": ["GET","POST"]},
  {"path": "/api/v2/*", "lane": "rust", "shadow": true}
 ],
 "shadow": {"sample": 0.1, "report": "/tmp/shadow.jsonl"}
}`

func TestConfigLoadAndMatch(t *testing.T) {
	t.Setenv("APP_NAME", "My Shop")
	t.Setenv("APP_KEY", testAppKey)
	t.Setenv("APP_PREVIOUS_KEYS", "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=, ")
	t.Setenv("SESSION_DRIVER", "redis")
	p := filepath.Join(t.TempDir(), "config.json")
	os.WriteFile(p, []byte(cfgJSON), 0o600)
	c, err := LoadConfig(p)
	if err != nil {
		t.Fatal(err)
	}
	if c.Session.Cookie != "my_shop_session" || c.Cache.Prefix != "my-shop-cache-" || c.Redis.Prefix != "my-shop-database-" {
		t.Fatalf("env defaults wrong: %+v %+v", c.Session, c.Cache)
	}
	if c.Session.Driver != "redis" || len(c.App.PreviousKeys) != 1 || c.Shadow.Sample != 0.1 {
		t.Fatalf("bad config %+v", c)
	}
	for _, tc := range []struct{ m, p, lane string }{
		{"GET", "/search/x", "rust"}, {"GET", "/export/a", "go"}, {"DELETE", "/export/a", "php"},
		{"GET", "/api/v2/users", "rust"}, {"GET", "/", "php"},
	} {
		if lane, _ := c.Match(tc.m, tc.p); lane != tc.lane {
			t.Errorf("%s %s -> %s want %s", tc.m, tc.p, lane, tc.lane)
		}
	}
	if _, r := c.Match("GET", "/api/v2/z"); r == nil || !r.Shadow {
		t.Error("shadow flag lost")
	}
}

func TestConfigValidation(t *testing.T) {
	bad := []string{
		`{"lanes":{"php":{"url":"http://x"}},"routes":[]}`,
		`{"lanes":{"go":{"url":"ftp://x"}},"routes":[]}`,
		`{"lanes":{},"routes":[{"path":"/a","lane":"nope"}]}`,
		`{"lanes":{"go":{"url":"http://x"}},"routes":[{"path":"a","lane":"go"}]}`,
		`not json`,
	}
	for _, b := range bad {
		if _, err := ParseConfig([]byte(b)); err == nil {
			t.Errorf("expected error for %s", b)
		}
	}
	if _, err := LoadConfig(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Error("expected missing file error")
	}
}

func TestHealth(t *testing.T) {
	mux := http.NewServeMux()
	MountHealth(mux, "go")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", HealthPath, nil))
	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != `{"lane":"go","ok":true}` {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

func TestEncrypterRoundTripAndKeys(t *testing.T) {
	e, err := NewEncrypter(testAppKey)
	if err != nil {
		t.Fatal(err)
	}
	c, _ := e.EncryptCookie("laravel_session", "abc")
	if v, err := e.DecryptCookie("laravel_session", c); err != nil || v != "abc" {
		t.Fatalf("%q %v", v, err)
	}
	if _, err := e.DecryptCookie("other_cookie", c); err == nil {
		t.Fatal("cookie name must be bound by the HMAC prefix")
	}
	// rotated keys: payload made with the old key still decrypts.
	old, _ := NewEncrypter("base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=")
	oc, _ := old.EncryptCookie("s", "id1")
	rot, _ := NewEncrypter(testAppKey, "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=")
	if v, err := rot.DecryptCookie("s", oc); err != nil || v != "id1" {
		t.Fatalf("previous key: %q %v", v, err)
	}
	if _, err := e.DecryptCookie("s", oc); err == nil {
		t.Fatal("old key must fail without APP_PREVIOUS_KEYS")
	}
	// tamper
	b := []byte(c)
	b[len(b)/2] ^= 1
	if _, err := e.Decrypt(string(b)); err == nil {
		t.Fatal("tampered payload accepted")
	}
	if _, err := NewEncrypter("base64:c2hvcnQ="); err == nil {
		t.Fatal("short key accepted")
	}
}

func TestCacheValueEncoding(t *testing.T) {
	cases := []struct {
		in   any
		raw  string
		back any
	}{
		{42, "42", int64(42)}, {int64(-7), "-7", int64(-7)}, {1.5, "1.5", 1.5}, {"12", "12", int64(12)},
		{"hello", `s:5:"hello";`, "hello"}, {true, "b:1;", true}, {nil, "N;", nil},
	}
	for _, c := range cases {
		enc, err := encodeCacheValue(c.in)
		if err != nil || enc != c.raw {
			t.Errorf("encode %v: %v %v want %s", c.in, enc, err, c.raw)
			continue
		}
		dec, err := decodeCacheValue(c.raw)
		if err != nil || !reflect.DeepEqual(dec, c.back) {
			t.Errorf("decode %s: %#v %v want %#v", c.raw, dec, err, c.back)
		}
	}
}
