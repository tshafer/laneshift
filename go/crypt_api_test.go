package laneshift

import (
	"reflect"
	"testing"
)

func TestCryptMatchesLaravel(t *testing.T) {
	key32 := testAppKey
	key16 := "base64:AAECAwQFBgcICQoLDA0ODw=="
	for _, c := range []struct{ key, php, goCipher string }{
		{key32, "aes-256-cbc", "aes-256-cbc"},
		{key32, "aes-256-gcm", "aes-256-gcm"},
		{key16, "aes-128-cbc", "aes-256-cbc"},
	} {
		t.Run(c.php, func(t *testing.T) {
			cr, err := NewCrypt(c.key)
			if err != nil {
				t.Fatal(err)
			}
			cr.Cipher = c.goCipher
			// Go encrypts, Laravel decrypts (string + serialized)
			p, err := cr.EncryptString("héllo wörld")
			if err != nil {
				t.Fatal(err)
			}
			if r := php3(t, map[string]any{"op": "crypt_decrypt", "key": c.key, "cipher": c.php, "payload": p, "serialize": false}); r["value"] != "héllo wörld" {
				t.Fatalf("laravel decryptString: %v", r)
			}
			p, _ = cr.Encrypt(map[string]any{"n": int64(5), "s": "x", "l": []any{true, nil}})
			r := php3(t, map[string]any{"op": "crypt_decrypt", "key": c.key, "cipher": c.php, "payload": p, "serialize": true})
			want := map[string]any{"n": float64(5), "s": "x", "l": []any{true, nil}}
			if !reflect.DeepEqual(r["value"], want) {
				t.Fatalf("laravel decrypt: %v", r)
			}
			// Laravel encrypts, Go decrypts
			for _, ser := range []bool{false, true} {
				var val any = "from php"
				if ser {
					val = []any{"a", 1}
				}
				r := php3(t, map[string]any{"op": "crypt_encrypt", "key": c.key, "cipher": c.php, "value": val, "serialize": ser})
				if !ser {
					got, err := cr.DecryptString(r["payload"].(string))
					if err != nil || got != "from php" {
						t.Fatalf("decryptString: %q %v", got, err)
					}
					continue
				}
				got, err := cr.Decrypt(r["payload"].(string))
				if err != nil {
					t.Fatal(err)
				}
				a, ok := got.(*Array)
				if !ok || len(a.Values) != 2 {
					t.Fatalf("decrypt: %#v", got)
				}
			}
		})
	}
}

func TestCryptPreviousKeysAndTamper(t *testing.T) {
	old, _ := NewCrypt(testPrevKey)
	p, _ := old.EncryptString("secret")
	cur, _ := NewCrypt(testAppKey, testPrevKey)
	if got, err := cur.DecryptString(p); err != nil || got != "secret" {
		t.Fatalf("previous key: %q %v", got, err)
	}
	only, _ := NewCrypt(testAppKey)
	if _, err := only.DecryptString(p); err == nil {
		t.Fatal("must not decrypt without the previous key")
	}
	if _, err := cur.DecryptString(p[:len(p)-4] + "AAAA"); err == nil {
		t.Fatal("tampered payload accepted")
	}
	// Laravel's old key rotation: payload made by Laravel under the old key
	r := php3(t, map[string]any{"op": "crypt_encrypt", "key": testPrevKey, "cipher": "aes-256-cbc", "value": "rot", "serialize": false})
	if got, err := cur.DecryptString(r["payload"].(string)); err != nil || got != "rot" {
		t.Fatalf("rotation: %q %v", got, err)
	}
}
