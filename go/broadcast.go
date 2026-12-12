package laneshift

// Feature 28, broadcasting: publish events to Laravel Reverb or Pusher over the Pusher HTTP API
// (POST /apps/{app_id}/events, signed query) and authorise private/presence channel subscriptions,
// byte-for-byte what pusher/pusher-php-server does for Laravel's PusherBroadcaster.

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// FlexString accepts a JSON string, number or null (PHP exports ports as either).
type FlexString string

// UnmarshalJSON implements json.Unmarshaler.
func (f *FlexString) UnmarshalJSON(b []byte) error {
	s := strings.TrimSpace(string(b))
	switch {
	case s == "null":
		*f = ""
	case strings.HasPrefix(s, `"`):
		var v string
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		*f = FlexString(v)
	default:
		*f = FlexString(s)
	}
	return nil
}

// BroadcastConfig is `broadcast` in the exported config (config/broadcasting.php, REVERB_*/PUSHER_*).
type BroadcastConfig struct {
	Driver string     `json:"driver"` // reverb | pusher
	AppID  FlexString `json:"app_id"`
	Key    string     `json:"key"`
	Secret string     `json:"secret"`
	Host   string     `json:"host"`
	Port   FlexString `json:"port"`
	Scheme string     `json:"scheme"` // http | https
}

// Channel name rules (Laravel's UsePusherChannelConventions and pusher-php-server's validators).
var (
	channelNameRe = regexp.MustCompile(`\A#?[-a-zA-Z0-9_=@,.;]+\z`)
	socketIDRe    = regexp.MustCompile(`\A\d+\.\d+\z`)
)

// PrivateChannel returns "private-<name>".
func PrivateChannel(name string) string { return "private-" + name }

// PresenceChannel returns "presence-<name>".
func PresenceChannel(name string) string { return "presence-" + name }

// IsGuardedChannel is true for private-/presence- channels (the ones that need authorisation).
func IsGuardedChannel(channel string) bool {
	return strings.HasPrefix(channel, "private-") || strings.HasPrefix(channel, "presence-")
}

// NormalizeChannelName strips the private-encrypted-/private-/presence- prefix, like Laravel does
// before matching a channel against Broadcast::channel() patterns.
func NormalizeChannelName(channel string) string {
	for _, p := range []string{"private-encrypted-", "private-", "presence-"} {
		if strings.HasPrefix(channel, p) {
			return strings.Replace(channel, p, "", 1)
		}
	}
	return channel
}

// ChannelUser is the authenticated member of a presence channel.
type ChannelUser struct {
	ID   string
	Info any // user_info; omitted when nil/empty/false/0 (PHP truthiness)
}

// ChannelAuth is the JSON answer of the broadcasting auth endpoint.
type ChannelAuth struct {
	Auth        string `json:"auth"`
	ChannelData string `json:"channel_data,omitempty"`
}

// ErrNotGuarded is returned by Auth for a channel that is not private-/presence-.
var ErrNotGuarded = errors.New("laneshift: only private- and presence- channels need authorisation")

// Broadcast publishes events and signs channel authorisations.
type Broadcast struct {
	cfg  BroadcastConfig
	HTTP *http.Client
	Now  func() time.Time // clock for auth_timestamp
}

// NewBroadcast builds the broadcaster from cfg.Broadcast, falling back to REVERB_* (driver reverb) or
// PUSHER_* (driver pusher) environment variables for empty fields.
func NewBroadcast(cfg *Config) (*Broadcast, error) {
	b := cfg.Broadcast
	if b.Driver == "" {
		b.Driver = os.Getenv("BROADCAST_CONNECTION")
		if b.Driver == "" {
			b.Driver = os.Getenv("BROADCAST_DRIVER")
		}
		if b.Driver == "" {
			b.Driver = "reverb"
		}
	}
	env := "REVERB_"
	if b.Driver == "pusher" {
		env = "PUSHER_"
	}
	if b.AppID == "" {
		b.AppID = FlexString(os.Getenv(env + "APP_ID"))
	}
	if b.Key == "" {
		b.Key = os.Getenv(env + "APP_KEY")
	}
	if b.Secret == "" {
		b.Secret = os.Getenv(env + "APP_SECRET")
	}
	if b.Host == "" {
		b.Host = os.Getenv(env + "HOST")
	}
	if b.Port == "" {
		b.Port = FlexString(os.Getenv(env + "PORT"))
	}
	if b.Scheme == "" {
		b.Scheme = os.Getenv(env + "SCHEME")
	}
	if b.Scheme == "" {
		b.Scheme = "http"
	}
	if b.Host == "" {
		b.Host = "127.0.0.1"
	}
	if b.Port == "" {
		b.Port = "80"
		if b.Scheme == "https" {
			b.Port = "443"
		}
	}
	if b.AppID == "" || b.Key == "" || b.Secret == "" {
		return nil, errors.New("laneshift: broadcast needs app_id, key and secret")
	}
	return &Broadcast{cfg: b, HTTP: &http.Client{Timeout: 10 * time.Second}, Now: time.Now}, nil
}

// Config returns the effective configuration (secret included; do not log it).
func (b *Broadcast) Config() BroadcastConfig { return b.cfg }

// phpJSON encodes like PHP's json_encode defaults: "/" and non-ASCII are escaped, <>&' are not.
func phpJSON(v any) (string, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	s := strings.TrimRight(buf.String(), "\n")
	var out strings.Builder
	for _, r := range s {
		switch {
		case r == '/':
			out.WriteString(`\/`)
		case r > 0x7e || r == 0x7f:
			if r > 0xffff {
				r -= 0x10000
				fmt.Fprintf(&out, `\u%04x\u%04x`, 0xd800+(r>>10), 0xdc00+(r&0x3ff))
			} else {
				fmt.Fprintf(&out, `\u%04x`, r)
			}
		default:
			out.WriteRune(r)
		}
	}
	return out.String(), nil
}

func md5Hex(b []byte) string { h := md5.Sum(b); return hex.EncodeToString(h[:]) }

// signedQuery is Pusher::build_auth_query_params: auth_key, auth_timestamp, auth_version plus extra
// params, sorted, HMAC-SHA256 over "METHOD\npath\nk=v&k=v".
func signedQuery(method, p, key, secret string, ts int64, extra map[string]string) string {
	params := map[string]string{"auth_key": key, "auth_timestamp": strconv.FormatInt(ts, 10), "auth_version": "1.0"}
	for k, v := range extra {
		params[k] = v
	}
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	pairs := make([]string, len(keys))
	for i, k := range keys {
		pairs[i] = k + "=" + params[k]
	}
	joined := strings.Join(pairs, "&")
	sig := hex.EncodeToString(hmacSHA256([]byte(secret), method+"\n"+p+"\n"+joined))
	return joined + "&auth_signature=" + sig
}

// EventRequest builds the signed POST for one trigger call: path, raw query and JSON body.
func (b *Broadcast) EventRequest(channels []string, event string, data any, socketID string, ts time.Time) (path, rawQuery string, body []byte, err error) {
	if len(channels) == 0 {
		return "", "", nil, errors.New("laneshift: no channels")
	}
	for _, c := range channels {
		if !channelNameRe.MatchString(c) {
			return "", "", nil, fmt.Errorf("laneshift: invalid channel name %q", c)
		}
	}
	if socketID != "" && !socketIDRe.MatchString(socketID) {
		return "", "", nil, fmt.Errorf("laneshift: invalid socket id %q", socketID)
	}
	enc, err := phpJSON(data)
	if err != nil {
		return "", "", nil, err
	}
	name, _ := phpJSON(event)
	dataStr, _ := phpJSON(enc) // "data" is the JSON text of the payload, itself a JSON string
	var sb strings.Builder
	sb.WriteString(`{"name":` + name + `,"data":` + dataStr)
	if len(channels) == 1 {
		c, _ := phpJSON(channels[0])
		sb.WriteString(`,"channel":` + c)
	} else {
		c, _ := phpJSON(channels)
		sb.WriteString(`,"channels":` + c)
	}
	if socketID != "" {
		s, _ := phpJSON(socketID)
		sb.WriteString(`,"socket_id":` + s)
	}
	sb.WriteString("}")
	body = []byte(sb.String())
	path = "/apps/" + string(b.cfg.AppID) + "/events"
	rawQuery = signedQuery("POST", path, b.cfg.Key, b.cfg.Secret, ts.Unix(), map[string]string{"body_md5": md5Hex(body)})
	return path, rawQuery, body, nil
}

// Event is Broadcast::event(channels, event_name, data, socket_id): POST /apps/{app_id}/events.
// socketID "" means "send to everyone"; set it to exclude the sender (Laravel's toOthers()).
// More than 100 channels are split into several requests, as PusherBroadcaster does.
func (b *Broadcast) Event(ctx context.Context, channels []string, event string, data any, socketID string) error {
	for start := 0; start < len(channels); start += 100 {
		chunk := channels[start:min(start+100, len(channels))]
		p, q, body, err := b.EventRequest(chunk, event, data, socketID, b.Now())
		if err != nil {
			return err
		}
		u := fmt.Sprintf("%s://%s:%s%s?%s", b.cfg.Scheme, b.cfg.Host, b.cfg.Port, p, q)
		req, err := http.NewRequestWithContext(ctx, "POST", u, bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := b.HTTP.Do(req)
		if err != nil {
			return err
		}
		rb, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		resp.Body.Close()
		if resp.StatusCode != 200 {
			return fmt.Errorf("laneshift: broadcast: %d %s", resp.StatusCode, strings.TrimSpace(string(rb)))
		}
	}
	return nil
}

func truthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case string:
		return x != "" && x != "0"
	case int:
		return x != 0
	case int64:
		return x != 0
	case float64:
		return x != 0
	case map[string]any:
		return len(x) > 0
	case []any:
		return len(x) > 0
	}
	return true
}

// Auth is Broadcast::auth(channel, socket_id, user): the {"auth": "<key>:<sig>"} answer for a
// private channel, plus channel_data for a presence channel (user required).
func (b *Broadcast) Auth(channel, socketID string, user *ChannelUser) (*ChannelAuth, error) {
	if !IsGuardedChannel(channel) {
		return nil, ErrNotGuarded
	}
	if !channelNameRe.MatchString(channel) {
		return nil, fmt.Errorf("laneshift: invalid channel name %q", channel)
	}
	if !socketIDRe.MatchString(socketID) {
		return nil, fmt.Errorf("laneshift: invalid socket id %q", socketID)
	}
	toSign := socketID + ":" + channel
	out := &ChannelAuth{}
	if strings.HasPrefix(channel, "presence-") {
		if user == nil {
			return nil, errors.New("laneshift: presence channels need a user")
		}
		ud := orderedPairs{{"user_id", user.ID}}
		if truthy(user.Info) {
			ud = append(ud, kvPair{"user_info", user.Info})
		}
		cd, err := phpJSON(ud)
		if err != nil {
			return nil, err
		}
		out.ChannelData = cd
		toSign += ":" + cd
	}
	out.Auth = b.cfg.Key + ":" + hex.EncodeToString(hmacSHA256([]byte(b.cfg.Secret), toSign))
	return out, nil
}

// AuthHandler is a ready-made http.Handler for the broadcasting auth endpoint (POST channel_name,
// socket_id). resolve decides who the caller is and whether they may join; returning ok=false is a 403.
// For private channels the returned user may be nil.
func (b *Broadcast) AuthHandler(resolve func(r *http.Request, channel string) (*ChannelUser, bool)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Bad Request", 400)
			return
		}
		ch, sid := r.PostForm.Get("channel_name"), r.PostForm.Get("socket_id")
		u, ok := resolve(r, ch)
		if !ok {
			http.Error(w, "Forbidden", 403)
			return
		}
		a, err := b.Auth(ch, sid, u)
		if err != nil {
			http.Error(w, "Forbidden", 403)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(a)
	})
}

// VerifyEventRequest checks the signature of an incoming Pusher HTTP API request the way Pusher and
// Reverb do (key, version, body_md5, timestamp within 600 s, HMAC). It exists so a dev server or test
// can stand in for Reverb; body is the raw request body.
func VerifyEventRequest(r *http.Request, body []byte, key, secret string, now time.Time) error {
	q := r.URL.Query()
	if q.Get("auth_key") != key {
		return errors.New("unknown auth_key")
	}
	if q.Get("auth_version") != "1.0" {
		return errors.New("bad auth_version")
	}
	ts, err := strconv.ParseInt(q.Get("auth_timestamp"), 10, 64)
	if err != nil || abs64(now.Unix()-ts) > 600 {
		return errors.New("auth_timestamp outside the 600 s window")
	}
	if q.Get("body_md5") != md5Hex(body) {
		return errors.New("body_md5 mismatch")
	}
	extra := map[string]string{}
	for k := range q {
		if k != "auth_key" && k != "auth_timestamp" && k != "auth_version" && k != "auth_signature" {
			extra[k] = q.Get(k)
		}
	}
	want := signedQuery(r.Method, r.URL.Path, key, secret, ts, extra)
	_, wantSig, _ := strings.Cut(want, "&auth_signature=")
	if !hmac.Equal([]byte(wantSig), []byte(q.Get("auth_signature"))) {
		return errors.New("auth_signature mismatch")
	}
	return nil
}

func abs64(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}

// kvPair/orderedPairs encode as a JSON object with insertion order (PHP array order).
type kvPair struct {
	Key string
	Val any
}
type orderedPairs []kvPair

// MarshalJSON implements json.Marshaler.
func (o orderedPairs) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, p := range o {
		if i > 0 {
			b.WriteByte(',')
		}
		for pi, part := range []any{p.Key, p.Val} {
			var eb bytes.Buffer
			enc := json.NewEncoder(&eb)
			enc.SetEscapeHTML(false)
			if err := enc.Encode(part); err != nil {
				return nil, err
			}
			b.Write(bytes.TrimRight(eb.Bytes(), "\n"))
			if pi == 0 {
				b.WriteByte(':')
			}
		}
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}
