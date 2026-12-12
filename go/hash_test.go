package laneshift

import (
	"strings"
	"testing"
)

func TestHashMatchesLaravel(t *testing.T) {
	h := &Hash{Cost: 4}
	// Laravel makes, Go checks: bcrypt and argon2id
	for _, algo := range []string{"bcrypt", "argon2id"} {
		r := php3(t, map[string]any{"op": "hash_make", "algo": algo, "plain": "pässword", "cost": 4})
		hashed := r["hash"].(string)
		if !h.Check("pässword", hashed) {
			t.Errorf("%s: Go rejected Laravel's hash %s", algo, hashed)
		}
		if h.Check("wrong", hashed) {
			t.Errorf("%s: Go accepted a wrong password", algo)
		}
	}
	// Go makes, PHP's password_verify (what Hash::check calls) accepts
	m, err := h.Make("s3cret")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(m, "$2y$04$") {
		t.Fatalf("prefix: %s", m)
	}
	if r := php3(t, map[string]any{"op": "hash_check", "plain": "s3cret", "hash": m}); r["ok"] != true {
		t.Fatal("PHP rejected our hash")
	}
	if !h.Check("s3cret", m) || h.Check("S3cret", m) {
		t.Fatal("self check")
	}
	// $2a$/$2b$ spellings of the same hash verify
	for _, pre := range []string{"$2a$", "$2b$"} {
		if !h.Check("s3cret", pre+m[4:]) {
			t.Errorf("%s variant", pre)
		}
	}
	// 72-byte truncation, same as PHP
	long := strings.Repeat("a", 80)
	lh, _ := h.Make(long)
	if r := php3(t, map[string]any{"op": "hash_check", "plain": long, "hash": lh}); r["ok"] != true {
		t.Fatal("long password: PHP rejected")
	}
	if h.Check("", "") || h.Check("x", "$unknown$") || h.Check("x", "$argon2id$garbage") {
		t.Fatal("garbage hashes must not verify")
	}
}

func TestHashNeedsRehash(t *testing.T) {
	h4, h5 := &Hash{Cost: 4}, &Hash{Cost: 5}
	m, _ := h4.Make("x")
	for _, c := range []struct {
		h    *Hash
		hash string
	}{{h4, m}, {h5, m}, {h4, "$argon2id$v=19$m=1024,t=2,p=1$c29tZXNhbHQ$aGFzaGhhc2hoYXNoaGFzaA"}} {
		want := php3(t, map[string]any{"op": "hash_needs_rehash", "hash": c.hash, "cost": c.h.Cost})["needs"].(bool)
		if got := c.h.NeedsRehash(c.hash); got != want {
			t.Errorf("%s cost %d: go %v php %v", c.hash, c.h.Cost, got, want)
		}
	}
}

func TestHashCostFromEnv(t *testing.T) {
	t.Setenv("HASH_COST", "5")
	if NewHash().Cost != 5 {
		t.Fatal("HASH_COST")
	}
	t.Setenv("HASH_COST", "")
	if NewHash().Cost != 12 {
		t.Fatal("default cost")
	}
}

func TestCheckBoundsHashParameters(t *testing.T) {
	h := NewHash()
	// cost 31 and absurd argon2 parameters are refused without doing the work
	if h.Check("x", "$2y$31$abcdefghijklmnopqrstuuabcdefghijklmnopqrstuvwxyz01234") {
		t.Fatal("cost 31 accepted")
	}
	if h.Check("x", "$argon2id$v=19$m=4294967295,t=1,p=1$c29tZXNhbHRzb21lc2FsdA$c29tZWhhc2hzb21laGFzaHNvbWVoYXNoMTIzNDU2") {
		t.Fatal("huge argon2 memory accepted")
	}
	low := &Hash{Cost: 4}
	m, _ := low.Make("pw")
	if !low.Check("pw", m) {
		t.Fatal("normal hash must still verify")
	}
}
