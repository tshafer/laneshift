package laneshift

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
)

// Crypt is the Illuminate\Encryption\Encrypter facade surface (ARCHITECTURE §25): Encrypt/Decrypt
// (PHP serialize() round trip), EncryptString/DecryptString (raw strings). Decryption accepts
// AES-128/256-CBC and AES-128/256-GCM payloads under the current key or any previous key.
// Encryption uses Cipher: "aes-256-cbc" (default; the key length picks 128/256) or "aes-256-gcm".
type Crypt struct {
	enc    *Encrypter
	Cipher string
}

// NewCrypt builds a Crypt from APP_KEY and APP_PREVIOUS_KEYS.
func NewCrypt(key string, previous ...string) (*Crypt, error) {
	e, err := NewEncrypter(key, previous...)
	if err != nil {
		return nil, err
	}
	return &Crypt{enc: e, Cipher: "aes-256-cbc"}, nil
}

// NewCryptFromConfig uses cfg.App.Key and cfg.App.PreviousKeys.
func NewCryptFromConfig(cfg *Config) (*Crypt, error) {
	return NewCrypt(cfg.App.Key, cfg.App.PreviousKeys...)
}

// EncryptString is Crypt::encryptString.
func (c *Crypt) EncryptString(value string) (string, error) { return c.encrypt([]byte(value)) }

// DecryptString is Crypt::decryptString.
func (c *Crypt) DecryptString(payload string) (string, error) {
	b, err := c.enc.Decrypt(payload)
	return string(b), err
}

// Encrypt is Crypt::encrypt(value): the value is serialize()d first. Supported values are those of
// PHPSerialize (nil, bool, ints, floats, string, []any, map[string]any).
func (c *Crypt) Encrypt(value any) (string, error) {
	b, err := PHPSerialize(value)
	if err != nil {
		return "", err
	}
	return c.encrypt(b)
}

// Decrypt is Crypt::decrypt(payload): decrypts and unserialize()s. Arrays come back as *Array.
func (c *Crypt) Decrypt(payload string) (any, error) {
	b, err := c.enc.Decrypt(payload)
	if err != nil {
		return nil, err
	}
	return PHPUnserialize(b)
}

func (c *Crypt) encrypt(plain []byte) (string, error) {
	if !strings.EqualFold(c.Cipher, "aes-256-gcm") && !strings.EqualFold(c.Cipher, "aes-128-gcm") {
		return c.enc.Encrypt(plain)
	}
	key := c.enc.keys[0]
	blk, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	g, err := cipher.NewGCM(blk)
	if err != nil {
		return "", err
	}
	iv := make([]byte, g.NonceSize())
	if _, err := rand.Read(iv); err != nil {
		return "", err
	}
	sealed := g.Seal(nil, iv, plain, nil)
	n := len(sealed) - g.Overhead()
	p := encPayload{
		IV:    base64.StdEncoding.EncodeToString(iv),
		Value: base64.StdEncoding.EncodeToString(sealed[:n]),
		MAC:   "",
		Tag:   base64.StdEncoding.EncodeToString(sealed[n:]),
	}
	j, err := json.Marshal(p)
	if err != nil {
		return "", errors.New("laneshift: could not encrypt")
	}
	return base64.StdEncoding.EncodeToString(j), nil
}
