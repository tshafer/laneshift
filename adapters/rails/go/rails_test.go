package rails

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

// Bytes produced by Rails itself (../test/vectors.rb).
type vector struct {
	Cipher    string `json:"cipher"`
	Key       []byte `json:"key"`
	SignedKey []byte `json:"signed_key"`
	Digest    string `json:"signed_digest"`
	Namespace string `json:"cache_namespace"`
	Login     request
	Guest     request
	Cache     map[string]struct {
		Raw  []byte
		JSON json.RawMessage
	} `json:"cache"`
	Expired []byte `json:"expired_entry"`
}

type request struct {
	Global     string
	PerForm    string `json:"per_form"`
	Salt       string
	Warden     []any
	Cookie     string
	RedisKey   string `json:"redis_key"`
	RedisValue []byte `json:"redis_value"`
}

func vectors(t *testing.T, store string) (*App, vector) {
	t.Helper()
	data, err := os.ReadFile("../test/vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var all map[string]vector
	if err := json.Unmarshal(data, &all); err != nil {
		t.Fatal(err)
	}
	v := all[store]
	var cfg Config
	cfg.Session.Store, cfg.Session.Cookie, cfg.Session.Key = "cookie", "_app_session", v.Key
	cfg.SignedCookie.Key, cfg.SignedCookie.Digest = v.SignedKey, strings.ToLower(v.Digest)
	cfg.CSRF.PerForm, cfg.CSRF.OriginCheck = true, true
	a, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return a, v
}

func req(method, path, cookie string, form url.Values) *http.Request {
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	r := httptest.NewRequest(method, "http://app.test"+path, body)
	r.Header.Set("Cookie", cookie)
	if form != nil {
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	return r
}

func TestCookieSessionDeviseAndRailsAuth(t *testing.T) {
	a, v := vectors(t, "cookie")
	r := req("GET", "/", v.Login.Cookie, nil)
	s, err := a.Session(r)
	if err != nil {
		t.Fatal(err)
	}
	if s.Data["greeting"] != "héllo/wörld" {
		t.Fatalf("greeting = %v", s.Data["greeting"])
	}
	id, salt, ok := s.Warden("user")
	if !ok || id != int64(1) || salt != v.Login.Salt {
		t.Fatalf("warden = %v %q %v", id, salt, ok)
	}
	if sid, ok := a.RailsSessionID(r); !ok || sid != 42 {
		t.Fatalf("rails session id = %v %v", sid, ok)
	}

	// a tampered cookie, or one presented under another name, is a guest
	bad := strings.Replace(v.Login.Cookie, "_app_session=", "_app_session=AAAA", 1)
	if _, err := a.Session(req("GET", "/", bad, nil)); err != ErrNoSession {
		t.Fatalf("tampered: %v", err)
	}
	a.Cfg.Session.Cookie = "_other"
	renamed := strings.Replace(v.Login.Cookie, "_app_session=", "_other=", 1)
	if _, err := a.Session(req("GET", "/", renamed, nil)); err != ErrNoSession {
		t.Fatalf("purpose not enforced: %v", err)
	}
	// the permanent signed cookie expires in 20 years, and we enforce it
	a.Now = func() time.Time { return time.Now().AddDate(25, 0, 0) }
	if _, ok := a.RailsSessionID(r); ok {
		t.Fatal("expired signed cookie accepted")
	}
}

// A password change (new salt) or a deleted user must sign the session out.
func TestDeviseUserID(t *testing.T) {
	a, v := vectors(t, "cookie")
	r := req("GET", "/", v.Login.Cookie, nil)
	broken := errors.New("db down")
	for _, c := range []struct {
		name  string
		salt  string
		found bool
		err   error
		ok    bool
	}{
		{"current salt", v.Login.Salt, true, nil, true},
		{"password changed", "$2a$12$somethingelse", true, nil, false},
		{"user gone", "", false, nil, false},
		{"lookup failed", "", false, broken, false},
	} {
		id, ok, err := a.UserID(r, Auth{DeviseScope: "user", DeviseSalt: func(context.Context, any) (string, bool, error) {
			return c.salt, c.found, c.err
		}})
		if ok != c.ok || err != c.err || (ok && id != int64(1)) {
			t.Errorf("%s: id=%v ok=%v err=%v", c.name, id, ok, err)
		}
	}
}

// A per-form token is for one method: `_method` must not let a DELETE token
// through a POST handler, but must work when it really reroutes the request.
func TestMethodOverride(t *testing.T) {
	a, v := vectors(t, "cookie")
	s, err := a.Session(req("GET", "/", v.Login.Cookie, nil))
	if err != nil {
		t.Fatal(err)
	}
	real, _ := decodeToken(s.CSRFToken)
	masked := append(make([]byte, 32), tokenHMAC(real, "/thing#delete")...) // zero one-time pad
	form := url.Values{"_method": {"delete"}, "authenticity_token": {base64.RawURLEncoding.EncodeToString(masked)}}
	if a.VerifyCSRF(req("POST", "/thing", "", form), s) {
		t.Fatal("a DELETE token was accepted by a request still routed as POST")
	}
	var method string
	var ok bool
	MethodOverride(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		method, ok = r.Method, a.VerifyCSRF(r, s)
	})).ServeHTTP(httptest.NewRecorder(), req("POST", "/thing", "", form))
	if method != "DELETE" || !ok {
		t.Fatalf("method %s verified %v", method, ok)
	}
}

func TestCSRF(t *testing.T) {
	a, v := vectors(t, "cookie")
	s, err := a.Session(req("GET", "/", v.Login.Cookie, nil))
	if err != nil {
		t.Fatal(err)
	}
	post := func(path, header, param, origin string) bool {
		var form url.Values
		if param != "" {
			form = url.Values{"authenticity_token": {param}}
		}
		r := req("POST", path, "", form)
		if header != "" {
			r.Header.Set("X-CSRF-Token", header)
		}
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		return a.VerifyCSRF(r, s)
	}
	cases := []struct {
		name                        string
		path, header, param, origin string
		want                        bool
	}{
		{"global header", "/submit", v.Login.Global, "", "", true},
		{"global param", "/anything", "", v.Login.Global, "", true},
		{"per-form", "/submit", "", v.Login.PerForm, "http://app.test", true},
		{"per-form, wrong path", "/other", "", v.Login.PerForm, "", false},
		{"raw session token", "/x", s.CSRFToken, "", "", true},
		{"missing", "/submit", "", "", "", false},
		{"other session", "/submit", v.Guest.Global, "", "", false},
		{"garbage", "/submit", "!!!", "", "", false},
		{"cross origin", "/submit", v.Login.Global, "", "http://evil.test", false},
		{"null origin", "/submit", v.Login.Global, "", "null", false},
	}
	for _, c := range cases {
		if got := post(c.path, c.header, c.param, c.origin); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
	r := req("POST", "/submit", "", url.Values{"authenticity_token": {v.Login.Global}, "name": {"x"}})
	if !a.VerifyCSRF(r, s) || r.PostFormValue("name") != "x" {
		t.Fatal("body must stay readable")
	}
}

func TestCacheStoreSession(t *testing.T) {
	a, cached := vectors(t, "cache")
	got, found, err := a.decodeEntry(cached.Login.RedisValue)
	if err != nil || !found {
		t.Fatal(found, err)
	}
	s := &Session{Data: got.(map[string]any)}
	s.CSRFToken, _ = s.Data["_csrf_token"].(string)
	id, salt, ok := s.Warden("user")
	if !ok || id != int64(1) || salt != cached.Login.Salt || s.Data["greeting"] != "héllo/wörld" {
		t.Fatalf("session = %#v", s.Data)
	}
	r := req("POST", "/submit", "", url.Values{"authenticity_token": {cached.Login.PerForm}})
	if !a.VerifyCSRF(r, s) {
		t.Fatal("per-form token against cache-store session")
	}
}

func TestCacheEntries(t *testing.T) {
	a, v := vectors(t, "cookie")
	if got, found, err := a.decodeEntry(v.Expired); found || err != nil || len(v.Expired) == 0 {
		t.Errorf("expired entry: got=%v found=%v err=%v", got, found, err)
	}
	for name, want := range v.Cache {
		got, found, err := a.decodeEntry(want.Raw)
		if err != nil || !found {
			t.Errorf("%s: found=%v err=%v", name, found, err)
			continue
		}
		if name == "binary" {
			got = base64.StdEncoding.EncodeToString(got.([]byte))
		}
		var x, y any
		b, _ := json.Marshal(got)
		json.Unmarshal(b, &x)
		json.Unmarshal(want.JSON, &y)
		if !reflect.DeepEqual(x, y) {
			t.Errorf("%s: %s, want %s", name, b, want.JSON)
		}
	}
}

func TestMarshalRoundTripAndGarbage(t *testing.T) {
	in := map[string]any{"a": []any{int64(0), int64(122), int64(123), int64(-123), int64(-124), int64(70000),
		int64(1<<30 - 1), int64(1 << 30), int64(-1 << 63), 2.5, true, false, nil, "é"}}
	b, err := MarshalDump(in)
	if err != nil {
		t.Fatal(err)
	}
	out, err := MarshalLoad(b)
	if err != nil || !reflect.DeepEqual(in, out) {
		t.Fatalf("%v %#v", err, out)
	}
	for _, bad := range []string{"", "\x04\b", "\x04\b[\x7f", "\x04\bo:\x06X\x00", "\x04\b[\x06@\x00"} {
		if _, err := MarshalLoad([]byte(bad)); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

// Read by ../test/writes.rb, which hands each entry to Rails' cache coder.
func TestEmitEntries(t *testing.T) {
	a, _ := vectors(t, "cookie")
	data, err := os.ReadFile("../test/writes.json")
	if err != nil {
		t.Fatal(err)
	}
	var values any
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.UseNumber()
	if err := dec.Decode(&values); err != nil {
		t.Fatal(err)
	}
	for _, v := range numbers(values).([]any) {
		b, err := a.encodeEntry(v, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		t.Log("ENTRY " + base64.StdEncoding.EncodeToString(b))
	}
}
