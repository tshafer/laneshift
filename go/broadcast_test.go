package laneshift

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

type pusherFixture struct {
	AppID  string `json:"app_id"`
	Key    string `json:"key"`
	Secret string `json:"secret"`
	Events []struct {
		Channels []string        `json:"channels"`
		Name     string          `json:"name"`
		Data     json.RawMessage `json:"data"`
		Socket   *string         `json:"socket"`
		Request  struct {
			Path     string `json:"path"`
			RawQuery string `json:"rawQuery"`
			Body     string `json:"body"`
		} `json:"request"`
	} `json:"events"`
	Auth []struct {
		Channel  string `json:"channel"`
		SocketID string `json:"socket_id"`
		User     *struct {
			ID   string          `json:"id"`
			Info json.RawMessage `json:"info"`
		} `json:"user"`
		Response string `json:"response"`
	} `json:"auth"`
}

func testBroadcast(t *testing.T, fx pusherFixture, host, port string) *Broadcast {
	b, err := NewBroadcast(&Config{Broadcast: BroadcastConfig{Driver: "pusher", AppID: FlexString(fx.AppID), Key: fx.Key,
		Secret: fx.Secret, Host: host, Port: FlexString(port), Scheme: "http"}})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// The request Go builds equals, byte for byte, what pusher-php-server (Laravel's PusherBroadcaster /
// Reverb driver) sent for the same event, including the signature.
func TestBroadcastEventRequestMatchesPusherPhp(t *testing.T) {
	var fx pusherFixture
	r3fixture(t, "pusher.json", &fx)
	b := testBroadcast(t, fx, "", "")
	for _, e := range fx.Events {
		ts := int64(0)
		for _, kv := range strings.Split(e.Request.RawQuery, "&") {
			if v, ok := strings.CutPrefix(kv, "auth_timestamp="); ok {
				ts, _ = strconv.ParseInt(v, 10, 64)
			}
		}
		sock := ""
		if e.Socket != nil {
			sock = *e.Socket
		}
		p, q, body, err := b.EventRequest(e.Channels, e.Name, e.Data, sock, time.Unix(ts, 0))
		if err != nil {
			t.Fatal(err)
		}
		if p != e.Request.Path || q != e.Request.RawQuery || string(body) != e.Request.Body {
			t.Errorf("%s:\n path %s\n query %s\n want  %s\n body  %s\n want  %s", e.Name, p, q, e.Request.RawQuery, body, e.Request.Body)
		}
	}
}

func TestBroadcastAuthMatchesPusherPhp(t *testing.T) {
	var fx pusherFixture
	r3fixture(t, "pusher.json", &fx)
	b := testBroadcast(t, fx, "", "")
	for _, c := range fx.Auth {
		var u *ChannelUser
		if c.User != nil {
			u = &ChannelUser{ID: c.User.ID}
			if len(c.User.Info) > 0 && string(c.User.Info) != "null" && string(c.User.Info) != "[]" {
				u.Info = c.User.Info
			}
		}
		a, err := b.Auth(c.Channel, c.SocketID, u)
		if err != nil {
			t.Fatal(err)
		}
		got, _ := json.Marshal(a)
		// compare as the framework would emit it: same keys, same strings
		var gm, wm map[string]string
		json.Unmarshal(got, &gm)
		json.Unmarshal([]byte(c.Response), &wm)
		if gm["auth"] != wm["auth"] || gm["channel_data"] != wm["channel_data"] {
			t.Errorf("%s:\n got  %v\n want %v", c.Channel, gm, wm)
		}
	}
	for _, bad := range [][3]string{{"orders", "1.2", ""}, {"private-x", "nope", ""}, {"private-a b", "1.2", ""}} {
		if _, err := b.Auth(bad[0], bad[1], nil); err == nil {
			t.Errorf("Auth(%q,%q) should fail", bad[0], bad[1])
		}
	}
	if _, err := b.Auth("presence-r", "1.2", nil); err == nil {
		t.Error("presence without a user must fail")
	}
}

func TestBroadcastAuthHandler(t *testing.T) {
	var fx pusherFixture
	r3fixture(t, "pusher.json", &fx)
	b := testBroadcast(t, fx, "", "")
	h := b.AuthHandler(func(r *http.Request, ch string) (*ChannelUser, bool) {
		if ch == "private-forbidden" {
			return nil, false
		}
		return &ChannelUser{ID: "9", Info: map[string]any{"name": "Ada"}}, true
	})
	post := func(ch string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/broadcasting/auth", strings.NewReader(url.Values{"channel_name": {ch}, "socket_id": {"1234.5678"}}.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := post("presence-room.1"); w.Code != 200 || !strings.Contains(w.Body.String(), `"channel_data"`) {
		t.Errorf("presence: %d %s", w.Code, w.Body)
	}
	if w := post("private-forbidden"); w.Code != 403 {
		t.Errorf("forbidden: %d", w.Code)
	}
	if w := post("public-chan"); w.Code != 403 {
		t.Errorf("unguarded channel: %d", w.Code)
	}
}

// Reverb stands in as an httptest server that verifies the signature exactly as Pusher/Reverb do.
func TestBroadcastEventEndToEnd(t *testing.T) {
	var fx pusherFixture
	r3fixture(t, "pusher.json", &fx)
	var mu sync.Mutex
	var got []map[string]any
	var verifyErr error
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		defer mu.Unlock()
		if err := VerifyEventRequest(r, body, fx.Key, fx.Secret, time.Now()); err != nil {
			verifyErr = err
			http.Error(w, err.Error(), 401)
			return
		}
		var m map[string]any
		json.Unmarshal(body, &m)
		got = append(got, m)
		w.Write([]byte("{}"))
	}))
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	b := testBroadcast(t, fx, u.Hostname(), u.Port())

	if err := b.Event(context.Background(), []string{"orders"}, "OrderShipped", map[string]any{"id": 7}, "1.2"); err != nil {
		t.Fatal(err)
	}
	if verifyErr != nil || len(got) != 1 || got[0]["name"] != "OrderShipped" || got[0]["socket_id"] != "1.2" || got[0]["channel"] != "orders" {
		t.Fatalf("verify=%v got=%v", verifyErr, got)
	}
	// >100 channels are split into 100-channel requests
	var chans []string
	for i := 0; i < 205; i++ {
		chans = append(chans, fmt.Sprintf("c%d", i))
	}
	got = nil
	if err := b.Event(context.Background(), chans, "Big", nil, ""); err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || len(got[0]["channels"].([]any)) != 100 || len(got[2]["channels"].([]any)) != 5 {
		t.Errorf("chunking: %d requests", len(got))
	}
	// wrong secret is rejected by the server and surfaces as an error
	bad := testBroadcast(t, pusherFixture{AppID: fx.AppID, Key: fx.Key, Secret: "nope"}, u.Hostname(), u.Port())
	if err := bad.Event(context.Background(), []string{"x"}, "E", nil, ""); err == nil || !strings.Contains(err.Error(), "401") {
		t.Errorf("bad secret: %v", err)
	}
}

func TestVerifyEventRequestRejects(t *testing.T) {
	var fx pusherFixture
	r3fixture(t, "pusher.json", &fx)
	b := testBroadcast(t, fx, "", "")
	now := time.Unix(1797038573, 0)
	p, q, body, _ := b.EventRequest([]string{"a"}, "E", map[string]any{"k": 1}, "", now)
	mk := func(q string, body []byte) *http.Request {
		return httptest.NewRequest("POST", p+"?"+q, strings.NewReader(string(body)))
	}
	if err := VerifyEventRequest(mk(q, body), body, fx.Key, fx.Secret, now); err != nil {
		t.Fatalf("valid request rejected: %v", err)
	}
	cases := map[string]func() error{
		"tampered body": func() error { return VerifyEventRequest(mk(q, body), []byte(`{"x":1}`), fx.Key, fx.Secret, now) },
		"wrong secret":  func() error { return VerifyEventRequest(mk(q, body), body, fx.Key, "other", now) },
		"wrong key":     func() error { return VerifyEventRequest(mk(q, body), body, "other", fx.Secret, now) },
		"stale":         func() error { return VerifyEventRequest(mk(q, body), body, fx.Key, fx.Secret, now.Add(11*time.Minute)) },
		"tampered sig": func() error {
			return VerifyEventRequest(mk(q[:len(q)-1]+"0", body), body, fx.Key, fx.Secret, now)
		},
	}
	for name, f := range cases {
		if f() == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestChannelHelpers(t *testing.T) {
	if PrivateChannel("a") != "private-a" || PresenceChannel("a") != "presence-a" {
		t.Error("prefixes")
	}
	for ch, want := range map[string]bool{"private-a": true, "presence-a": true, "a": false, "public-a": false, "private-encrypted-a": true} {
		if IsGuardedChannel(ch) != want {
			t.Errorf("IsGuardedChannel(%q) != %v", ch, want)
		}
	}
}
