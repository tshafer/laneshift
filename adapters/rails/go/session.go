package rails

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/redis/go-redis/v9"
)

// ErrNoSession means the request carries no usable session (a guest).
var ErrNoSession = errors.New("laneshift: no session")

// Session is a read-only Rails session.
type Session struct {
	Data      map[string]any
	CSRFToken string // session["_csrf_token"]
}

// Warden returns the id and salt Devise stored for a scope.
func (s *Session) Warden(scope string) (id any, salt string, ok bool) {
	v, _ := s.Data["warden.user."+scope+".key"].([]any)
	if len(v) != 2 {
		return nil, "", false
	}
	key, _ := v[0].([]any)
	salt, _ = v[1].(string)
	if len(key) != 1 || key[0] == nil || salt == "" {
		return nil, "", false
	}
	return key[0], salt, true
}

// Session decrypts the cookie (cookie store) or reads Redis (cache store).
func (a *App) Session(r *http.Request) (*Session, error) {
	var data any
	switch a.Cfg.Session.Store {
	case "cookie":
		raw, ok := a.decryptCookie(r, a.Cfg.Session.Cookie)
		if !ok {
			return nil, ErrNoSession
		}
		if bytes.HasPrefix(raw, []byte{4, 8}) {
			return nil, errors.New("laneshift: Marshal cookie session; set cookies_serializer to :json")
		}
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()
		if err := dec.Decode(&data); err != nil {
			return nil, fmt.Errorf("laneshift: session json: %w", err)
		}
		data = numbers(data)
	case "cache":
		sid, ok := cookieValue(r, a.Cfg.Session.Cookie)
		if !ok || len(sid) != 32 || strings.Trim(sid, "0123456789abcdef") != "" {
			return nil, ErrNoSession
		}
		sum := sha256.Sum256([]byte(sid))
		raw, err := a.Redis.Get(r.Context(), a.cacheKey("_session_id:2::"+hex.EncodeToString(sum[:]))).Bytes()
		if errors.Is(err, redis.Nil) {
			return nil, ErrNoSession
		} else if err != nil {
			return nil, err
		}
		v, found, err := a.decodeEntry(raw)
		if err != nil {
			return nil, err
		} else if !found {
			return nil, ErrNoSession
		}
		data = v
	default:
		return nil, fmt.Errorf("laneshift: unknown session store %q", a.Cfg.Session.Store)
	}
	m, ok := data.(map[string]any)
	if !ok {
		return nil, ErrNoSession
	}
	s := &Session{Data: m}
	s.CSRFToken, _ = m["_csrf_token"].(string)
	return s, nil
}

// numbers turns json.Number into int64 or float64, so both stores yield the same types.
func numbers(v any) any {
	switch x := v.(type) {
	case json.Number:
		if i, err := x.Int64(); err == nil {
			return i
		}
		f, _ := x.Float64()
		return f
	case []any:
		for i := range x {
			x[i] = numbers(x[i])
		}
	case map[string]any:
		for k := range x {
			x[k] = numbers(x[k])
		}
	}
	return v
}

func secureEqual(a, b []byte) bool { return subtle.ConstantTimeCompare(a, b) == 1 }

// MethodOverride is Rack::MethodOverride: a POST with `_method` (or
// X-HTTP-Method-Override) of put, patch or delete becomes that method. Wrap your
// router with it, so that routing and VerifyCSRF see the same method: Rails'
// `form_with method: :delete` then reaches your DELETE handler.
func MethodOverride(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			_, m := bodyParams(r)
			if m == "" {
				m = r.Header.Get("X-HTTP-Method-Override")
			}
			switch m = strings.ToUpper(m); m {
			case http.MethodPut, http.MethodPatch, http.MethodDelete:
				r.Method = m
			}
		}
		next.ServeHTTP(w, r)
	})
}

// VerifyCSRF mirrors ActionController's verified_request?: GET and HEAD pass;
// anything else needs a matching Origin and authenticity token.
func (a *App) VerifyCSRF(r *http.Request, s *Session) bool {
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		return true
	}
	if s == nil || (a.Cfg.CSRF.OriginCheck && !originOK(r)) {
		return false
	}
	real, ok := decodeToken(s.CSRFToken)
	if !ok || len(real) != 32 {
		return false
	}
	param, _ := bodyParams(r)
	for _, encoded := range []string{param, r.Header.Get("X-CSRF-Token")} {
		t, ok := decodeToken(encoded)
		switch {
		case !ok:
		case len(t) == 32:
			if secureEqual(t, real) {
				return true
			}
		case len(t) == 64:
			u := make([]byte, 32)
			for i := range u {
				u[i] = t[i] ^ t[32+i]
			}
			if secureEqual(u, real) || secureEqual(u, tokenHMAC(real, "!real_csrf_token")) {
				return true
			}
			if a.Cfg.CSRF.PerForm &&
				secureEqual(u, tokenHMAC(real, strings.TrimSuffix(r.URL.EscapedPath(), "/")+"#"+strings.ToLower(r.Method))) {
				return true
			}
		}
	}
	return false
}

func tokenHMAC(key []byte, id string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(id))
	return m.Sum(nil)
}

var toURLSafe = strings.NewReplacer("+", "-", "/", "_")

func decodeToken(s string) ([]byte, bool) {
	if s == "" {
		return nil, false
	}
	b, err := base64.RawURLEncoding.DecodeString(toURLSafe.Replace(strings.TrimRight(s, "=")))
	return b, err == nil
}

// originOK: Origin is absent or equals the base_url Rails would compute behind the proxy.
func originOK(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	last := func(h string) string {
		p := strings.Split(r.Header.Get(h), ",")
		return strings.TrimSpace(p[len(p)-1])
	}
	scheme, host := last("X-Forwarded-Proto"), last("X-Forwarded-Host")
	if scheme == "" {
		scheme = "http"
	}
	if host == "" {
		host = r.Host
	}
	if scheme == "https" {
		host = strings.TrimSuffix(host, ":443")
	} else {
		host = strings.TrimSuffix(host, ":80")
	}
	return origin == scheme+"://"+host
}

const maxBody = 8 << 20

// bodyParams reads `authenticity_token` and `_method` from the body (or the
// query string) and leaves the body readable for the handler.
func bodyParams(r *http.Request) (token, method string) {
	q := r.URL.Query()
	token = q.Get("authenticity_token")
	if r.Body == nil || r.Body == http.NoBody {
		return token, ""
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxBody))
	r.Body = io.NopCloser(io.MultiReader(bytes.NewReader(body), r.Body))
	if err != nil {
		return token, ""
	}
	var form url.Values
	switch ct := r.Header.Get("Content-Type"); {
	case strings.HasPrefix(ct, "application/x-www-form-urlencoded"):
		form, _ = url.ParseQuery(string(body))
	case strings.HasPrefix(ct, "multipart/form-data"):
		cp := r.Clone(r.Context())
		cp.Body, cp.PostForm, cp.Form, cp.MultipartForm = io.NopCloser(bytes.NewReader(body)), nil, nil, nil
		if cp.ParseMultipartForm(maxBody) == nil {
			form = cp.PostForm
		}
	case strings.HasPrefix(ct, "application/json"):
		var o struct {
			Token string `json:"authenticity_token"`
		}
		if json.Unmarshal(body, &o) == nil && o.Token != "" {
			token = o.Token
		}
	}
	if t := form.Get("authenticity_token"); t != "" {
		token = t
	}
	return token, form.Get("_method")
}
