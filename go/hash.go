package laneshift

import (
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"os"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/bcrypt"
)

// Hash is Illuminate\Hashing (ARCHITECTURE §25): Check verifies bcrypt ($2y$, $2a$, $2b$) and
// argon2id ($argon2id$) hashes made by Laravel; Make produces a bcrypt $2y$ hash.
type Hash struct {
	// Cost is the bcrypt cost for Make and NeedsRehash (HASH_COST, default 12).
	Cost int
	// MaxCost bounds the bcrypt cost Check will verify (0 means 14). Check refuses anything above,
	// so a hash someone controls cannot make the server burn 2^cost rounds.
	MaxCost int
}

// NewHash reads HASH_COST (default 12).
func NewHash() *Hash {
	cost := 12
	if v, err := strconv.Atoi(os.Getenv("HASH_COST")); err == nil && v >= bcrypt.MinCost && v <= bcrypt.MaxCost {
		cost = v
	}
	return &Hash{Cost: cost}
}

func bcryptSecret(plain string) []byte {
	b := []byte(plain)
	if len(b) > 72 { // PHP's password_hash truncates silently
		b = b[:72]
	}
	return b
}

// Make is Hash::make: bcrypt with a $2y$ prefix.
func (h *Hash) Make(plain string) (string, error) {
	cost := h.Cost
	if cost == 0 {
		cost = 12
	}
	out, err := bcrypt.GenerateFromPassword(bcryptSecret(plain), cost)
	if err != nil {
		return "", err
	}
	return "$2y$" + string(out[4:]), nil
}

// Check is Hash::check. An empty or unrecognised hash is false.
func (h *Hash) Check(plain, hashed string) bool {
	switch {
	case strings.HasPrefix(hashed, "$2y$"), strings.HasPrefix(hashed, "$2a$"), strings.HasPrefix(hashed, "$2b$"), strings.HasPrefix(hashed, "$2x$"):
		if c, err := bcrypt.Cost([]byte(hashed)); err != nil || c > h.maxCost() {
			return false
		}
		return bcrypt.CompareHashAndPassword([]byte(hashed), bcryptSecret(plain)) == nil
	case strings.HasPrefix(hashed, "$argon2id$"):
		p, salt, sum, err := parseArgon2(hashed)
		if err != nil {
			return false
		}
		// bound memory, time, lanes and digest size taken from the hash (Laravel's defaults are 65536/4/1)
		if p.m > 256*1024 || p.t > 10 || p.p > 16 || p.m == 0 || p.t == 0 || p.p == 0 || len(sum) < 16 || len(sum) > 64 {
			return false
		}
		got := argon2.IDKey([]byte(plain), salt, p.t, p.m, p.p, uint32(len(sum)))
		return subtle.ConstantTimeCompare(got, sum) == 1
	}
	return false
}

func (h *Hash) maxCost() int {
	if h.MaxCost > 0 {
		return h.MaxCost
	}
	return 14
}

// NeedsRehash is Hash::needsRehash for the bcrypt driver: true unless hashed is bcrypt at Cost.
func (h *Hash) NeedsRehash(hashed string) bool {
	cost := h.Cost
	if cost == 0 {
		cost = 12
	}
	if !strings.HasPrefix(hashed, "$2") {
		return true
	}
	c, err := bcrypt.Cost([]byte(hashed))
	return err != nil || c != cost
}

type argonParams struct {
	m, t uint32
	p    uint8
}

func parseArgon2(hashed string) (argonParams, []byte, []byte, error) {
	var p argonParams
	parts := strings.Split(hashed, "$") // "", argon2id, [v=19], m=..,t=..,p=.., salt, hash
	if len(parts) > 3 && strings.HasPrefix(parts[2], "v=") {
		if parts[2] != "v=19" {
			return p, nil, nil, errors.New("unsupported argon2 version")
		}
		parts = append(parts[:2:2], parts[3:]...)
	}
	if len(parts) != 5 {
		return p, nil, nil, errors.New("bad argon2 hash")
	}
	for _, kvp := range strings.Split(parts[2], ",") {
		k, v, _ := strings.Cut(kvp, "=")
		n, err := strconv.ParseUint(v, 10, 32)
		if err != nil {
			return p, nil, nil, err
		}
		switch k {
		case "m":
			p.m = uint32(n)
		case "t":
			p.t = uint32(n)
		case "p":
			p.p = uint8(n)
		}
	}
	if p.m == 0 || p.t == 0 || p.p == 0 {
		return p, nil, nil, errors.New("bad argon2 params")
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[3])
	if err != nil {
		return p, nil, nil, err
	}
	sum, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(sum) == 0 {
		return p, nil, nil, errors.New("bad argon2 digest")
	}
	return p, salt, sum, nil
}
