package main

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

func testRenderer(t *testing.T) *renderer {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`CREATE TABLE users (id integer primary key, email text)`,
		`CREATE TABLE products (id integer primary key, name text, slug text, description text, price text, stock integer, featured integer, tags text, released_at datetime)`,
		`INSERT INTO products VALUES (1,'Brass <Lamp>','brass-lamp','A lamp','12.50',3,0,'["home","sale"]','2026-01-05 00:00:00')`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	r, err := newRenderer(&app{db: db})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func get(t *testing.T, r *renderer, path string) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	r.routes(mux)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	return w
}

func TestPagesRender(t *testing.T) {
	r := testRenderer(t)
	for path, want := range map[string]string{
		"/lane/go/shop?booted=1":                      `<a href="/lane/go/shop/brass-lamp"><strong>Brass &lt;Lamp&gt;</strong></a>`,
		"/lane/go/shop?booted=1&tag=home":             `<a class="badge" href="/lane/go/shop?tag=home">home</a> `,
		"/lane/go/shop?booted=1&q=la":                 `<p class="mut">Showing “la”`,
		"/lane/go/shop/brass-lamp?booted=1&tag=a%26b": `href="/lane/php/shop/brass-lamp?tag=a%26b"`,
		"/lane/go/shop/brass-lamp?booted=1":           "released Jan 5, 2026",
		"/lane/go/cart?booted=1":                      `<a href="/lane/go/shop">Go shopping.</a>`,
		"/lane/go/shop?booted=1&q=it's+%22x%22":       `value="it&#039;s &quot;x&quot;"`,
	} {
		w := get(t, r, path)
		if w.Code != 200 || !strings.Contains(w.Body.String(), want) {
			t.Errorf("%s: %d, missing %q\n%s", path, w.Code, want, w.Body)
		}
		h := w.Header()
		if !regexp.MustCompile(`^render;dur=\d+\.\d\d$`).MatchString(h.Get("Server-Timing")) || h.Get("Cache-Control") != "no-store" || h.Get("X-Served-By") != "go" {
			t.Errorf("%s: headers %v", path, h)
		}
	}
	w := get(t, r, "/lane/go/shop?booted=1")
	for _, want := range []string{`<a class="pill go" data-lane="go" href="/lane/go/shop" aria-current="true">go</a>`, `data-path="/shop"`, `<a href="/lane/go/shop" aria-current="page">Shop</a>`} {
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("missing %q", want)
		}
	}
	if w := get(t, r, "/lane/go/shop?booted=1&q=zzz"); strings.Contains(w.Body.String(), "brass-lamp") {
		t.Error("q ignored")
	}
	if w := get(t, r, "/lane/go/shop?booted=1&q=%25"); strings.Contains(w.Body.String(), "brass-lamp") {
		t.Error("% in q must be escaped, not a wildcard")
	}
	if w := get(t, r, "/lane/go/shop?booted=1&tag=nope"); strings.Contains(w.Body.String(), "brass-lamp") {
		t.Error("tag filter ignored")
	}
	if w := get(t, r, "/lane/go/shop/missing?booted=1"); w.Code != 404 {
		t.Errorf("missing product: %d", w.Code)
	}
	w = get(t, r, "/lane/go/shop?q=a+b")
	if w.Code != 302 || w.Header().Get("Location") != "/lane/boot?next=%2Flane%2Fgo%2Fshop%3Fq%3Da%2Bb" {
		t.Errorf("no session: %d %q", w.Code, w.Header().Get("Location"))
	}
}
