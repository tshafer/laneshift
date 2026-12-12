package laneshift

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

type vcase struct {
	name     string
	data     string
	rules    [][2]string
	messages map[string]string
	attrs    map[string]string
}

func decodeNum(t *testing.T, s string) any {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(s))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		t.Fatalf("bad case json %q: %v", s, err)
	}
	return v
}

// compareWithLaravel runs the same case through real Illuminate and the Go validator.
func compareWithLaravel(t *testing.T, c vcase, db string, pv PresenceVerifier) {
	t.Helper()
	data := decodeNum(t, c.data)
	cmd := map[string]any{"op": "validate", "data": data, "rules": c.rules}
	if c.messages != nil {
		cmd["messages"] = c.messages
	}
	if c.attrs != nil {
		cmd["attributes"] = c.attrs
	}
	if db != "" {
		cmd["db"] = db
	}
	want := php3(t, cmd)

	frs := make([]FieldRule, len(c.rules))
	for i, r := range c.rules {
		frs[i] = FieldRule{Field: r[0], Rules: r[1]}
	}
	v := ValidatorMakeOrdered(data, frs)
	v.Messages, v.Attributes, v.DB = c.messages, c.attrs, pv
	got, errs := v.Validate()

	if want["passes"].(bool) {
		if errs != nil {
			t.Errorf("%s: Laravel passes, Go fails: %s", c.name, mustJSON(errs))
			return
		}
		wantV := normJSON(t, want["validated"])
		gotV := normJSON(t, map[string]any(got))
		if !reflect.DeepEqual(wantV, gotV) {
			t.Errorf("%s: validated differs\n php: %v\n  go: %v", c.name, wantV, gotV)
		}
		return
	}
	if errs == nil {
		t.Errorf("%s: Laravel fails (%v), Go passes", c.name, want["errors"])
		return
	}
	var wf []string
	for _, f := range want["fields"].([]any) {
		wf = append(wf, f.(string))
	}
	if !reflect.DeepEqual(wf, errs.Fields()) {
		t.Errorf("%s: field order\n php: %v\n  go: %v", c.name, wf, errs.Fields())
	}
	if !reflect.DeepEqual(normJSON(t, want["errors"]), normJSON(t, mustDecode(t, mustJSON(errs))["errors"])) {
		t.Errorf("%s: messages differ\n php: %v\n  go: %s", c.name, want["errors"], mustJSON(errs))
	}
	if want["message"] != errs.Message() {
		t.Errorf("%s: summary\n php: %v\n  go: %v", c.name, want["message"], errs.Message())
	}
}

func mustJSON(v any) string { b, _ := json.Marshal(v); return string(b) }

func mustDecode(t *testing.T, s string) map[string]any {
	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func normJSON(t *testing.T, v any) any {
	var out any
	if err := json.Unmarshal([]byte(mustJSON(v)), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func rl(pairs ...string) [][2]string {
	var out [][2]string
	for i := 0; i+1 < len(pairs); i += 2 {
		out = append(out, [2]string{pairs[i], pairs[i+1]})
	}
	return out
}

func TestValidationAgainstLaravel(t *testing.T) {
	cases := []vcase{
		{name: "basics-pass", data: `{"name":"Ada","age":36,"email":"ada@example.com"}`,
			rules: rl("name", "required|string|min:2|max:50", "age", "required|integer|between:18,99", "email", "required|email")},
		{name: "basics-fail", data: `{"name":"A","age":7,"email":"nope"}`,
			rules: rl("name", "required|string|min:2", "age", "required|integer|between:18,99", "email", "required|email")},
		{name: "required-missing-and-empty", data: `{"a":"","b":null,"c":"  ","d":[]}`,
			rules: rl("a", "required", "b", "required", "c", "required", "d", "required", "e", "required")},
		{name: "order-of-fields", data: `{}`, rules: rl("zeta", "required", "alpha", "required", "mid", "required")},
		{name: "multiple-errors-one-field", data: `{"x":"ab"}`, rules: rl("x", "integer|min:5|max:1|email")},
		{name: "bail", data: `{"x":"ab"}`, rules: rl("x", "bail|integer|min:5|email")},
		{name: "required-stops-chain", data: `{}`, rules: rl("x", "required|integer|min:3")},
		{name: "nullable", data: `{"a":null,"b":null}`, rules: rl("a", "nullable|integer", "b", "integer")},
		{name: "sometimes", data: `{"a":"x"}`, rules: rl("a", "sometimes|integer", "b", "sometimes|required")},
		{name: "size-types", data: `{"s":"hello","n":5,"l":[1,2,3],"f":"5"}`,
			rules: rl("s", "min:6", "n", "numeric|min:6", "l", "array|min:4", "f", "min:3")},
		{name: "max-types", data: `{"s":"hello","n":50,"l":[1,2,3]}`,
			rules: rl("s", "max:3", "n", "integer|max:10", "l", "array|max:2")},
		{name: "between-types", data: `{"s":"hello","n":50,"l":[1,2,3]}`,
			rules: rl("s", "between:10,20", "n", "numeric|between:1,10", "l", "array|between:5,6")},
		{name: "size-types2", data: `{"s":"hello","n":50,"l":[1,2,3]}`,
			rules: rl("s", "size:3", "n", "numeric|size:10", "l", "array|size:2")},
		{name: "in-not-in", data: `{"a":"x","b":"y","c":3}`, rules: rl("a", "in:p,q", "b", "not_in:y,z", "c", "in:1,2,3")},
		{name: "booleans", data: `{"a":true,"b":"1","c":"yes","d":0,"e":"false"}`,
			rules: rl("a", "boolean", "b", "boolean", "c", "boolean", "d", "boolean", "e", "boolean")},
		{name: "accepted-declined", data: `{"a":"yes","b":"no","c":"maybe","d":1,"e":true}`,
			rules: rl("a", "accepted", "b", "declined", "c", "accepted", "d", "accepted", "e", "declined")},
		{name: "confirmed", data: `{"password":"abc","password_confirmation":"abd","pin":"1","pin_confirmation":"1"}`,
			rules: rl("password", "confirmed", "pin", "confirmed")},
		{name: "same-different", data: `{"a":"1","b":"1","c":"2","d":"2"}`,
			rules: rl("a", "same:c", "b", "different:a", "c", "different:a", "d", "same:c")},
		{name: "digits", data: `{"a":"1234","b":"12a4","c":12345}`,
			rules: rl("a", "digits:4", "b", "digits:4", "c", "digits:4")},
		{name: "digits-between", data: `{"a":"12","b":"123456"}`, rules: rl("a", "digits_between:3,5", "b", "digits_between:3,5")},
		{name: "alpha-family", data: `{"a":"abc","b":"ab1","c":"a-b_1","d":"ä ö","e":"éa","f":12}`,
			rules: rl("a", "alpha", "b", "alpha", "c", "alpha_dash", "d", "alpha_num", "e", "alpha", "f", "alpha_num")},
		{name: "alpha-ascii", data: `{"a":"éa","b":"abc"}`, rules: rl("a", "alpha:ascii", "b", "alpha:ascii")},
		{name: "regex", data: `{"a":"abc123","b":"ABC","c":5}`,
			rules: rl("a", `regex:/^[a-z]+\d+$/`, "b", `regex:/^[a-z]+$/i`, "c", `not_regex:/^\d+$/`)},
		{name: "regex-with-pipe-free-alt", data: `{"a":"cat","b":"fish"}`, rules: rl("a", `regex:/^(cat)$/`, "b", `regex:/^(cat)$/`)},
		{name: "uuid", data: `{"a":"550e8400-e29b-41d4-a716-446655440000","b":"nope","c":"550e8400-e29b-11d4-a716-446655440000"}`,
			rules: rl("a", "uuid", "b", "uuid", "c", "uuid:4")},
		{name: "array-keys", data: `{"a":{"x":1,"y":2},"b":{"x":1,"z":2},"c":"s"}`,
			rules: rl("a", "array:x,y", "b", "array:x,y", "c", "array")},
		{name: "string-integer-numeric", data: `{"a":5,"b":"5","c":"5.5","d":"1e3","e":" 5","f":"abc","g":5.0,"h":true}`,
			rules: rl("a", "string", "b", "integer", "c", "integer", "d", "numeric", "e", "numeric", "f", "numeric", "g", "integer", "h", "integer")},
		{name: "integer-strict", data: `{"a":5,"b":"5"}`, rules: rl("a", "integer:strict", "b", "integer:strict")},
		{name: "present-filled", data: `{"a":"","b":null,"c":"x"}`,
			rules: rl("a", "present", "b", "present", "c", "present", "d", "present", "a2", "filled", "a", "filled", "c", "filled")},
		{name: "wildcard", data: `{"items":[{"name":"a","qty":1},{"name":"","qty":"x"},{"qty":3}]}`,
			rules: rl("items", "required|array", "items.*.name", "required|string", "items.*.qty", "required|integer|min:2")},
		{name: "wildcard-empty", data: `{"items":[]}`, rules: rl("items.*.name", "required")},
		{name: "wildcard-attributes", data: `{"tags":["a","","c"]}`,
			rules: rl("tags.*", "required|min:1"), attrs: map[string]string{"tags.*": "tag"}},
		{name: "dotted", data: `{"user":{"email":"bad","age":"x"}}`, rules: rl("user.email", "email", "user.age", "integer")},
		{name: "custom-messages", data: `{"a":"","b":"x"}`, rules: rl("a", "required", "b", "min:3"),
			messages: map[string]string{"a.required": "Give me :attribute!", "min": ":Attribute needs :min chars"}},
		{name: "custom-attributes", data: `{"first_name":""}`, rules: rl("first_name", "required"),
			attrs: map[string]string{"first_name": "given name"}},
		{name: "snake-attribute-names", data: `{"firstName":"","user_id":""}`, rules: rl("firstName", "required", "user_id", "required")},
		{name: "same-message-other", data: `{"a":"1","b":"2"}`, rules: rl("a", "same:b")},
		{name: "summary-two", data: `{"a":"","b":""}`, rules: rl("a", "required", "b", "required")},
		{name: "summary-many", data: `{}`, rules: rl("a", "required", "b", "required", "c", "required", "d", "required")},
		{name: "validated-subset", data: `{"a":"1","b":"2","extra":"zzz","n":{"x":1,"y":2}}`, rules: rl("a", "required", "n.x", "integer")},
		{name: "validated-wildcard", data: `{"rows":[{"id":1,"junk":9},{"id":2,"junk":8}]}`, rules: rl("rows.*.id", "integer")},
		{name: "urls", data: `{"a":"https://example.com/path?q=1#x","b":"example.com","c":"ftp://user:pw@host.org:21/f","d":"http://","e":"http://localhost","f":"//x.com","g":"https://exa mple.com","h":"mailto:x@y.z"}`,
			rules: rl("a", "url", "b", "url", "c", "url", "d", "url", "e", "url", "f", "url", "g", "url", "h", "url")},
		{name: "url-protocols", data: `{"a":"https://x.com","b":"ftp://x.com"}`, rules: rl("a", "url:https", "b", "url:https")},
		{name: "emails", data: `{"a":"a@b.co","b":"a@b","c":"a b@c.com","d":"\"a b\"@c.com","e":"a..b@c.com","f":".a@c.com","g":"a@-b.com","h":"a+tag@sub.example.org","i":"é@example.com","j":"a@[127.0.0.1]","k":"@c.com","l":"a@","m":"a@c..com","n":"a@b.c.","o":"plain"}`,
			rules: rl("a", "email", "b", "email", "c", "email", "d", "email", "e", "email", "f", "email", "g", "email", "h", "email", "i", "email", "j", "email", "k", "email", "l", "email", "m", "email", "n", "email", "o", "email")},
		{name: "dates", data: `{"a":"2024-02-29","b":"2023-02-29","c":"2024-13-01","d":"tomorrow","e":"2024-05-01 10:30:00","f":"05/17/2024","g":"17 May 2024","h":"May 17, 2024","i":"2024-05-01T10:30:00Z","j":"nonsense","k":"2024-05-01 25:00:00","l":"20240517","m":"2024/05/17","n":5}`,
			rules: rl("a", "date", "b", "date", "c", "date", "d", "date", "e", "date", "f", "date", "g", "date", "h", "date", "i", "date", "j", "date", "k", "date", "l", "date", "m", "date", "n", "date")},
		{name: "wildcard-between-fields", data: `{"a":{"x":{"n":"1"},"y":{"n":"zz"}}}`, rules: rl("a.*.n", "integer")},
		{name: "min-numeric-string-without-numeric-rule", data: `{"a":"15"}`, rules: rl("a", "min:20")},
		{name: "integer-min-decimal", data: `{"a":"15.5","b":1.5}`, rules: rl("a", "numeric|min:15.6", "b", "numeric|max:1.4")},
		{name: "not-in-array", data: `{"a":["x","y"]}`, rules: rl("a", "not_in:y")},
		{name: "in-array", data: `{"a":["x","y"],"b":["x","q"]}`, rules: rl("a", "array|in:x,y", "b", "array|in:x,y")},
		{name: "literal-dotted-key", data: `{"a.b":"x","c":{"d":"y"}}`, rules: rl("a.b", "integer", "c.d", "integer")},
		{name: "huge-exponent", data: `{"a":"1e999999999"}`, rules: rl("a", "numeric|min:1")},
		{name: "unicode-length", data: `{"a":"日本語"}`, rules: rl("a", "min:4")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { compareWithLaravel(t, c, "", nil) })
	}
}

func seedDB(t *testing.T) (string, *sql.DB) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "v.sqlite")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`CREATE TABLE users (id INTEGER PRIMARY KEY, email TEXT, name TEXT, deleted_at TEXT)`,
		`INSERT INTO users VALUES (1,'ada@example.com','Ada',NULL),(2,'bob@example.com','Bob',NULL),(3,'gone@example.com','Gone','2020-01-01')`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() { db.Close() })
	return path, db
}

func TestValidationPresenceAgainstLaravel(t *testing.T) {
	path, db := seedDB(t)
	pv := &SQLPresence{DB: db}
	cases := []vcase{
		{name: "unique-hit", data: `{"email":"ada@example.com"}`, rules: rl("email", "unique:users")},
		{name: "unique-miss", data: `{"email":"new@example.com"}`, rules: rl("email", "unique:users")},
		{name: "unique-column", data: `{"mail":"ada@example.com"}`, rules: rl("mail", "unique:users,email")},
		{name: "unique-ignore", data: `{"email":"ada@example.com"}`, rules: rl("email", "unique:users,email,1")},
		{name: "unique-ignore-other", data: `{"email":"ada@example.com"}`, rules: rl("email", "unique:users,email,2")},
		{name: "unique-ignore-idcol", data: `{"email":"ada@example.com"}`, rules: rl("email", "unique:users,email,1,id")},
		{name: "unique-extra", data: `{"email":"gone@example.com"}`, rules: rl("email", "unique:users,email,NULL,id,deleted_at,NULL")},
		{name: "exists-hit", data: `{"email":"bob@example.com"}`, rules: rl("email", "exists:users")},
		{name: "exists-miss", data: `{"email":"nobody@example.com"}`, rules: rl("email", "exists:users")},
		{name: "exists-column", data: `{"u":"Bob"}`, rules: rl("u", "exists:users,name")},
		{name: "exists-extra", data: `{"email":"gone@example.com"}`, rules: rl("email", "exists:users,email,deleted_at,NULL")},
		{name: "exists-array", data: `{"ids":[1,2]}`, rules: rl("ids", "array", "ids.*", "exists:users,id")},
		{name: "exists-array-bad", data: `{"ids":[1,99]}`, rules: rl("ids.*", "exists:users,id")},
		{name: "presence-after-failure", data: `{"email":"nope"}`, rules: rl("email", "email|unique:users")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { compareWithLaravel(t, c, path, pv) })
	}
}

func TestValidationNoPresenceVerifier(t *testing.T) {
	v := ValidatorMake(map[string]any{"a": "x"}, map[string]string{"a": "exists:users"})
	_, errs := v.Validate()
	if errs == nil || errs.Err == nil {
		t.Fatal("exists without a DB must report an error")
	}
	rec := httptest.NewRecorder()
	errs.Write(rec)
	if rec.Code != 500 {
		t.Errorf("code %d", rec.Code)
	}
}

func TestValidationErrorJSONOrderAndShape(t *testing.T) {
	v := ValidatorMakeOrdered(map[string]any{}, []FieldRule{{Field: "zeta", Rules: "required"}, {Field: "alpha", Rules: "required"}})
	_, errs := v.Validate()
	got := mustJSON(errs)
	want := `{"message":"The zeta field is required. (and 1 more error)","errors":{"zeta":["The zeta field is required."],"alpha":["The alpha field is required."]}}`
	if got != want {
		t.Errorf("\n got %s\nwant %s", got, want)
	}
}

func TestValidateRequest(t *testing.T) {
	do := func(ct, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/x", bytes.NewBufferString(body))
		r.Header.Set("Content-Type", ct)
		w := httptest.NewRecorder()
		out, ok := ValidateRequest(w, r, map[string]string{"name": "required|string", "age": "required|integer|min:18"}, nil)
		if ok {
			w.WriteHeader(200)
			w.Write([]byte(mustJSON(out)))
		}
		return w
	}
	w := do("application/json", `{"name":"Ada","age":30,"extra":1}`)
	if w.Code != 200 || w.Body.String() != `{"age":30,"name":"Ada"}` {
		t.Errorf("json ok: %d %s", w.Code, w.Body)
	}
	w = do("application/json", `{"name":"Ada","age":5}`)
	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), `"age":["The age field must be at least 18."]`) {
		t.Errorf("json bad: %d %s", w.Code, w.Body)
	}
	w = do("application/x-www-form-urlencoded", "name=Ada&age=30")
	if w.Code != 200 {
		t.Errorf("form ok: %d %s", w.Code, w.Body)
	}
	w = do("application/x-www-form-urlencoded", "name=&age=abc")
	if w.Code != 422 {
		t.Errorf("form bad: %d", w.Code)
	}
}
