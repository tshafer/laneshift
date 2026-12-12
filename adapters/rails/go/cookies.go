package rails

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"hash"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

func cookieValue(r *http.Request, name string) (string, bool) {
	c, err := r.Cookie(name)
	if err != nil {
		return "", false
	}
	v, err := url.QueryUnescape(c.Value)
	return v, err == nil && v != ""
}

// openEnvelope unwraps {"_rails":{"message","exp","pur"}}, enforcing purpose and expiry.
func (a *App) openEnvelope(data []byte, cookie string) ([]byte, bool) {
	var e struct {
		Rails *struct {
			Message string  `json:"message"`
			Exp     *string `json:"exp"`
			Pur     string  `json:"pur"`
		} `json:"_rails"`
	}
	if json.Unmarshal(data, &e) != nil || e.Rails == nil || e.Rails.Pur != "cookie."+cookie {
		return nil, false
	}
	if e.Rails.Exp != nil {
		exp, err := time.Parse(time.RFC3339Nano, *e.Rails.Exp)
		if err != nil || !a.Now().Before(exp) {
			return nil, false
		}
	}
	msg, err := b64(e.Rails.Message)
	return msg, err == nil
}

// decryptCookie reverses ActionDispatch's AES-256-GCM encrypted cookie jar.
func (a *App) decryptCookie(r *http.Request, name string) ([]byte, bool) {
	v, ok := cookieValue(r, name)
	if !ok {
		return nil, false
	}
	parts := strings.Split(v, "--")
	if len(parts) != 3 {
		return nil, false
	}
	ct, err1 := b64(parts[0])
	iv, err2 := b64(parts[1])
	tag, err3 := b64(parts[2])
	if err1 != nil || err2 != nil || err3 != nil || len(iv) != 12 || len(tag) != 16 {
		return nil, false
	}
	block, err := aes.NewCipher(a.Cfg.Session.Key)
	if err != nil {
		return nil, false
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, false
	}
	plain, err := gcm.Open(nil, iv, append(ct, tag...), nil)
	if err != nil {
		return nil, false
	}
	return a.openEnvelope(plain, name)
}

// verifySigned reverses ActionDispatch's signed cookie jar.
func (a *App) verifySigned(r *http.Request, name string) ([]byte, bool) {
	v, ok := cookieValue(r, name)
	if !ok {
		return nil, false
	}
	i := strings.LastIndex(v, "--")
	if i < 0 {
		return nil, false
	}
	data, sum := v[:i], v[i+2:]
	var h func() hash.Hash = sha1.New
	if a.Cfg.SignedCookie.Digest == "sha256" {
		h = sha256.New
	}
	mac := hmac.New(h, a.Cfg.SignedCookie.Key)
	mac.Write([]byte(data))
	if !secureEqual([]byte(hex.EncodeToString(mac.Sum(nil))), []byte(sum)) {
		return nil, false
	}
	raw, err := b64(data)
	if err != nil {
		return nil, false
	}
	return a.openEnvelope(raw, name)
}

// RailsSessionID reads the `session_id` cookie of Rails 8's built-in
// authentication. It is only a claim until the `sessions` row is found.
func (a *App) RailsSessionID(r *http.Request) (int64, bool) {
	raw, ok := a.verifySigned(r, "session_id")
	if !ok {
		return 0, false
	}
	id, err := strconv.ParseInt(string(raw), 10, 64)
	return id, err == nil
}
