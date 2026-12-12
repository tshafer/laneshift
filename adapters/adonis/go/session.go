// Package adonis lets a Go lane read AdonisJS sessions, auth and CSRF, and share its cache.
// The formats are described in ../DESIGN.md.
package adonis

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// ErrNoSession (a guest): no cookie, a forged or expired one, or nothing stored for it.
var ErrNoSession = errors.New("adonis: no session")

// ErrUndecodable: the cookie is genuine but what is stored for it cannot be read (wrong
// Encrypted flag, encryptor or format). A server error, never a guest (ANY-TO-ANY §3).
var ErrUndecodable = errors.New("adonis: stored session cannot be decoded")

// Config mirrors the app's config/session.ts, encryption.ts and auth.ts.
type Config struct {
	AppKeys     []string // APP_KEY first, then any older keys
	Driver      string   // SESSION_DRIVER: "cookie", "redis" or "database"
	CookieName  string   // default "adonis-session"
	EncryptorID string   // default "gcm"
	Guard       string   // default "web"

	Redis     *redis.Client // driver "redis"
	KeyPrefix string        // the redis connection's keyPrefix
	Encrypted bool          // stores.redis/database({ encrypt: true })
}

type Adonis struct{ cfg Config }

func New(cfg Config) (*Adonis, error) {
	if len(cfg.AppKeys) == 0 {
		return nil, errors.New("adonis: no APP_KEY")
	}
	for _, k := range cfg.AppKeys {
		if len(k) < 16 {
			return nil, errors.New("adonis: APP_KEY must be at least 16 characters")
		}
	}
	switch cfg.Driver {
	case "cookie", "database":
	case "redis":
		if cfg.Redis == nil {
			return nil, errors.New("adonis: driver redis needs Config.Redis")
		}
	default:
		return nil, fmt.Errorf("adonis: unsupported session driver %q", cfg.Driver)
	}
	if cfg.CookieName == "" {
		cfg.CookieName = "adonis-session"
	}
	if cfg.EncryptorID == "" {
		cfg.EncryptorID = "gcm"
	}
	if cfg.Guard == "" {
		cfg.Guard = "web"
	}
	return &Adonis{cfg}, nil
}

type Session struct {
	ID    string
	Data  map[string]any // numbers are json.Number
	guard string
}

// Get reads a dotted path, like session.get('a.b').
func (s *Session) Get(path string) any {
	var v any = s.Data
	for _, part := range strings.Split(path, ".") {
		m, ok := v.(map[string]any)
		if !ok {
			return nil
		}
		v = m[part]
	}
	return v
}

// UserID is the logged-in user of the configured guard.
func (s *Session) UserID() (string, bool) {
	switch id := s.Data["auth_"+s.guard].(type) {
	case json.Number:
		return id.String(), id != "0"
	case string:
		return id, id != ""
	}
	return "", false
}

// SessionID verifies the signed session id cookie.
func (a *Adonis) SessionID(r *http.Request) (string, error) {
	raw, ok := strings.CutPrefix(cookie(r, a.cfg.CookieName), "s:")
	encoded, mac, found := strings.Cut(raw, ".")
	if !ok || !found {
		return "", ErrNoSession
	}
	for _, k := range a.cfg.AppKeys {
		key := sha256.Sum256([]byte(k))
		h := hmac.New(sha256.New, key[:])
		h.Write([]byte(encoded))
		if subtle.ConstantTimeCompare([]byte(b64(h.Sum(nil))), []byte(mac)) == 1 {
			body, err := base64.RawURLEncoding.DecodeString(encoded)
			if err != nil {
				break
			}
			var id string
			if open(body, a.cfg.CookieName, &id) != nil || id == "" {
				break
			}
			return id, nil
		}
	}
	return "", ErrNoSession
}

// Session loads the request's session with the cookie or redis driver. With the database
// driver, fetch `data` yourself (WHERE id = SessionID AND not expired) and call Decode.
func (a *Adonis) Session(r *http.Request) (*Session, error) {
	id, err := a.SessionID(r)
	if err != nil {
		return nil, err
	}
	switch a.cfg.Driver {
	case "cookie":
		stored := cookie(r, id)
		if stored == "" {
			return nil, ErrNoSession
		}
		raw, ok := strings.CutPrefix(stored, "e:")
		plain, found := a.decrypt(raw, id)
		if !ok || !found {
			return nil, ErrUndecodable
		}
		// The encrypted envelope carries no purpose: the name is bound as AAD.
		return a.session(id, plain, "")
	case "redis":
		contents, err := a.cfg.Redis.Get(r.Context(), a.cfg.KeyPrefix+id).Result()
		if errors.Is(err, redis.Nil) {
			return nil, ErrNoSession
		} else if err != nil {
			return nil, err
		}
		return a.Decode(id, contents)
	}
	return nil, errors.New("adonis: use SessionID and Decode with the database driver")
}

// Decode turns a stored value (redis string or sessions.data) into a Session.
func (a *Adonis) Decode(id, contents string) (*Session, error) {
	if a.cfg.Encrypted {
		plain, ok := a.decrypt(contents, id)
		if !ok {
			return nil, ErrUndecodable
		}
		return a.session(id, plain, "")
	}
	return a.session(id, []byte(contents), id)
}

func (a *Adonis) session(id string, envelope []byte, purpose string) (*Session, error) {
	var data map[string]any
	if err := open(envelope, purpose, &data); err != nil {
		return nil, err
	}
	if data == nil {
		return nil, ErrUndecodable
	}
	return &Session{ID: id, Data: data, guard: a.cfg.Guard}, nil
}

// VerifyCSRF is Shield's check: true for safe methods, otherwise the request needs a token
// made from the session's csrf-secret. A form `_csrf` field is read (and the body consumed).
func (a *Adonis) VerifyCSRF(r *http.Request, s *Session) bool {
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	}
	if s == nil {
		return false
	}
	secret, _ := s.Data["csrf-secret"].(string)
	token := r.PostFormValue("_csrf")
	if token == "" {
		token = r.Header.Get("X-Csrf-Token")
	}
	if token == "" {
		header, err := url.PathUnescape(r.Header.Get("X-Xsrf-Token"))
		raw, ok := strings.CutPrefix(header, "e:")
		if plain, found := a.decrypt(raw, "XSRF-TOKEN"); err == nil && ok && found {
			open(plain, "", &token)
		}
	}
	return validToken(secret, token)
}

// CSRFToken mints a token Shield accepts, for forms in pages the lane renders. It is ""
// until AdonisJS has given the session a csrf-secret.
func (s *Session) CSRFToken() string {
	secret, _ := s.Data["csrf-secret"].(string)
	if secret == "" {
		return ""
	}
	return token(rand.Text()[:8], secret)
}

func token(salt, secret string) string {
	sum := sha1.Sum([]byte(salt + "-" + secret))
	return salt + "-" + b64(sum[:])
}

func validToken(secret, got string) bool {
	salt, _, ok := strings.Cut(got, "-")
	return ok && secret != "" && subtle.ConstantTimeCompare([]byte(token(salt, secret)), []byte(got)) == 1
}

// decrypt opens `<id>.[v1:]<ciphertext>.<iv>.<tag>` with any of the keys.
func (a *Adonis) decrypt(value, purpose string) ([]byte, bool) {
	p := strings.Split(value, ".")
	if len(p) != 4 || p[0] != a.cfg.EncryptorID {
		return nil, false
	}
	body, current := strings.CutPrefix(p[1], "v1:")
	ct, err1 := base64.RawURLEncoding.DecodeString(body)
	iv, err2 := base64.RawURLEncoding.DecodeString(p[2])
	tag, err3 := base64.RawURLEncoding.DecodeString(p[3])
	if err1 != nil || err2 != nil || err3 != nil || len(iv) != 12 || len(tag) != 16 {
		return nil, false
	}
	for _, k := range a.cfg.AppKeys {
		sum := sha256.Sum256([]byte(k))
		key := sum[:]
		if current {
			derived, err := hkdf.Key(sha256.New, key, nil, "aes-256-gcm:v1:"+a.cfg.EncryptorID, 32)
			if err != nil {
				return nil, false
			}
			key = derived
		}
		block, err := aes.NewCipher(key)
		if err != nil {
			return nil, false
		}
		gcm, err := cipher.NewGCM(block)
		if err != nil {
			return nil, false
		}
		if plain, err := gcm.Open(nil, iv, append(ct[:len(ct):len(ct)], tag...), []byte(purpose)); err == nil {
			return plain, true
		}
	}
	return nil, false
}

// open unwraps a MessageBuilder envelope, checking purpose and expiry.
func open(envelope []byte, purpose string, message any) error {
	var e struct {
		Message    json.RawMessage `json:"message"`
		Purpose    string          `json:"purpose"`
		ExpiryDate *time.Time      `json:"expiryDate"`
	}
	if json.Unmarshal(envelope, &e) != nil || e.Purpose != purpose || len(e.Message) == 0 {
		return ErrUndecodable
	}
	if e.ExpiryDate != nil && e.ExpiryDate.Before(time.Now()) {
		return ErrNoSession
	}
	d := json.NewDecoder(strings.NewReader(string(e.Message)))
	d.UseNumber()
	if d.Decode(message) != nil {
		return ErrUndecodable
	}
	return nil
}

// cookie returns the first cookie of that name, percent-decoded.
func cookie(r *http.Request, name string) string {
	c, err := r.Cookie(name)
	if err != nil {
		return ""
	}
	v, err := url.PathUnescape(c.Value)
	if err != nil {
		return ""
	}
	return v
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

// Health answers GET /__laneshift/health.
func Health(lane string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "lane": lane})
	}
}
