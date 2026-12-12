package adonis

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
)

type cookies struct {
	IDCookie, DataCookie, WrongPurposeCookie, EncryptedStoreValue, XsrfHeader string
}

type fixtures struct {
	Key, OldKey, SessionID, StoreValue, ExpiredStoreValue, WrongPurposeStoreValue string
	CsrfToken, WrongCsrfToken                                                     string
	Current, Old                                                                  cookies
}

func load(t *testing.T) fixtures {
	t.Helper()
	raw, err := os.ReadFile("../testdata/fixtures.json")
	if err != nil {
		t.Fatal(err)
	}
	var f fixtures
	if err := json.Unmarshal(raw, &f); err != nil { // field names match case-insensitively
		t.Fatal(err)
	}
	return f
}

func app(t *testing.T, cfg Config) *Adonis {
	t.Helper()
	a, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func request(method string, cookies ...string) *http.Request {
	r := httptest.NewRequest(method, "/", nil)
	r.Header.Set("Cookie", strings.Join(cookies, "; "))
	return r
}

func TestCookieSessionAndKeyRotation(t *testing.T) {
	f := load(t)
	a := app(t, Config{AppKeys: []string{f.Key, f.OldKey}, Driver: "cookie"})
	for name, c := range map[string]cookies{"current": f.Current, "old": f.Old} {
		s, err := a.Session(request("GET", c.IDCookie, c.DataCookie))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if id, ok := s.UserID(); !ok || id != "7" || s.ID != f.SessionID || s.Get("name") != "Zoë </script>" {
			t.Fatalf("%s: wrong session %+v", name, s)
		}
	}
}

func TestRejectsForgeries(t *testing.T) {
	f := load(t)
	a := app(t, Config{AppKeys: []string{f.Key}, Driver: "cookie"})
	tampered := f.Current.IDCookie[:len(f.Current.IDCookie)-4] + "AAAA"
	for name, c := range map[string]string{
		"tampered":      tampered,
		"wrong purpose": f.Current.WrongPurposeCookie,
		"unknown key":   f.Old.IDCookie,
		"none":          "",
	} {
		if _, err := a.SessionID(request("GET", c)); err != ErrNoSession {
			t.Errorf("%s: accepted (%v)", name, err)
		}
	}
	// Valid id, data cookie from a key we do not have.
	if _, err := a.Session(request("GET", f.Current.IDCookie, f.Old.DataCookie)); err != ErrUndecodable {
		t.Errorf("foreign data cookie accepted (%v)", err)
	}
}

func TestStoreValues(t *testing.T) {
	f := load(t)
	a := app(t, Config{AppKeys: []string{f.Key}, Driver: "database"})
	s, err := a.Decode(f.SessionID, f.StoreValue)
	if err != nil {
		t.Fatal(err)
	}
	if id, _ := s.UserID(); id != "7" {
		t.Fatalf("user %q", id)
	}
	for v, want := range map[string]error{
		f.ExpiredStoreValue:           ErrNoSession,
		f.WrongPurposeStoreValue:      ErrUndecodable,
		f.Current.EncryptedStoreValue: ErrUndecodable, // Encrypted is off
		"garbage":                     ErrUndecodable,
	} {
		if _, err := a.Decode(f.SessionID, v); err != want {
			t.Errorf("%.20s: got %v, want %v", v, err, want)
		}
	}
	enc := app(t, Config{AppKeys: []string{f.Key}, Driver: "database", Encrypted: true})
	if _, err := enc.Decode(f.SessionID, f.Current.EncryptedStoreValue); err != nil {
		t.Error("encrypted value:", err)
	}
	if _, err := enc.Decode("other", f.Current.EncryptedStoreValue); err != ErrUndecodable {
		t.Error("encrypted value opened under another session id")
	}
}

func TestCSRF(t *testing.T) {
	f := load(t)
	a := app(t, Config{AppKeys: []string{f.Key}, Driver: "database"})
	s, err := a.Decode(f.SessionID, f.StoreValue)
	if err != nil {
		t.Fatal(err)
	}
	post := func(header, value string) bool {
		r := request("POST")
		r.Header.Set(header, value)
		return a.VerifyCSRF(r, s)
	}
	if !post("X-Csrf-Token", f.CsrfToken) || !post("X-Xsrf-Token", f.Current.XsrfHeader) {
		t.Error("valid token rejected")
	}
	form := httptest.NewRequest("POST", "/", strings.NewReader(url.Values{"_csrf": {f.CsrfToken}}.Encode()))
	form.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if !a.VerifyCSRF(form, s) {
		t.Error("_csrf field rejected")
	}
	if post("X-Csrf-Token", f.WrongCsrfToken) || post("X-Csrf-Token", "") || post("X-Xsrf-Token", f.Old.XsrfHeader) {
		t.Error("bad token accepted")
	}
	if minted := s.CSRFToken(); !post("X-Csrf-Token", minted) || minted == s.CSRFToken() {
		t.Error("minted token rejected, or not fresh")
	}
	if a.VerifyCSRF(request("POST"), nil) || !a.VerifyCSRF(request("GET"), nil) {
		t.Error("method handling")
	}
}
